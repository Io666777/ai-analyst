package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// echoService - подставной сервис: отвечает именем и тем, что получил.
func echoService(name string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, _ = io.WriteString(w, strings.Join([]string{
			name, r.Method, r.URL.RequestURI(), r.Header.Get("X-Session-Id"), string(body),
		}, "|"))
	}))
}

func testConfig(services ...service) config {
	return config{FrontendURL: "http://localhost:3000", Services: services}
}

func call(router http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func TestRoutes(t *testing.T) {
	backend := echoService("backend")
	defer backend.Close()
	ingestion := echoService("ingestion")
	defer ingestion.Close()
	router := newRouter(testConfig(
		service{name: "backend", url: backend.URL, healthPath: "/api/health"},
		service{name: "ingestion", url: ingestion.URL, healthPath: "/health"},
	))
	session := map[string]string{"X-Session-Id": "session-1"}

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		want   string
	}{
		{"upload goes to ingestion", http.MethodPost, "/api/files", "file-bytes",
			"ingestion|POST|/api/files|session-1|file-bytes"},
		{"everything else goes to backend", http.MethodDelete, "/api/session", "",
			"backend|DELETE|/api/session|session-1|"},
		{"query is passed as is", http.MethodGet, "/api/analysis/top?top=5&worst=true", "",
			"backend|GET|/api/analysis/top?top=5&worst=true|session-1|"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := call(router, tt.method, tt.path, tt.body, session)
			if response.Code != http.StatusOK || response.Body.String() != tt.want {
				t.Errorf("got %d %q, want 200 %q", response.Code, response.Body.String(), tt.want)
			}
		})
	}
}

func TestOwnRoutes(t *testing.T) {
	// /health и /api/health отвечает сам шлюз - сервисы для этого не нужны
	router := newRouter(testConfig(service{name: "backend", url: "http://127.0.0.1:1", healthPath: "/api/health"}))
	for _, path := range []string{"/health", "/api/health"} {
		response := call(router, http.MethodGet, path, "", nil)
		if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "ok") {
			t.Errorf("GET %s: got %d %q", path, response.Code, response.Body.String())
		}
	}
}

func TestServiceDown(t *testing.T) {
	// Сервис не отвечает - шлюз возвращает 502 и работает дальше
	router := newRouter(testConfig(service{name: "backend", url: "http://127.0.0.1:1", healthPath: "/api/health"}))
	if response := call(router, http.MethodGet, "/api/session", "", nil); response.Code != http.StatusBadGateway {
		t.Errorf("got %d, want 502", response.Code)
	}
}

func TestCORS(t *testing.T) {
	backend := echoService("backend")
	defer backend.Close()
	router := newRouter(testConfig(service{name: "backend", url: backend.URL, healthPath: "/api/health"}))
	frontend := "http://localhost:3000"

	// Предзапрос: шлюз отвечает сам, до сервиса дело не доходит
	preflight := map[string]string{"Origin": frontend, "Access-Control-Request-Method": "DELETE"}
	response := call(router, http.MethodOptions, "/api/session", "", preflight)
	if response.Code != http.StatusNoContent || response.Header().Get("Access-Control-Allow-Origin") != frontend {
		t.Errorf("preflight from frontend: got %d %q", response.Code, response.Header())
	}

	// Обычный запрос: отвечает сервис, заголовки для фронта приложены
	response = call(router, http.MethodGet, "/api/options", "", map[string]string{"Origin": frontend})
	if response.Code != http.StatusOK || response.Header().Get("Access-Control-Expose-Headers") != "X-Error-Code" {
		t.Errorf("request from frontend: got %d %q", response.Code, response.Header())
	}

	// Чужой источник: CORS не разрешён, запрос до сервиса доходит
	response = call(router, http.MethodOptions, "/api/session", "", map[string]string{
		"Origin": "http://foreign.example", "Access-Control-Request-Method": "DELETE",
	})
	if response.Code != http.StatusOK || response.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("request from foreign origin: got %d %q", response.Code, response.Header())
	}
}

func TestServicesHealth(t *testing.T) {
	live := echoService("live")
	defer live.Close()
	sick := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer sick.Close()
	dead := echoService("dead")
	dead.Close() // адрес остаётся, за ним уже никто не отвечает

	services := []service{
		{name: "backend", url: live.URL, healthPath: "/api/health"},
		{name: "storage", url: sick.URL, healthPath: "/health"},
		{name: "ingestion", url: dead.URL, healthPath: "/health"},
	}
	response := call(newRouter(testConfig(services...)), http.MethodGet, "/health/services", "", nil)
	if response.Code != http.StatusServiceUnavailable {
		t.Errorf("got %d, want 503", response.Code)
	}
	body := response.Body.String()
	for _, want := range []string{
		`"gateway":"ok"`, `"backend":"ok"`, `"storage":"unavailable"`, `"ingestion":"unavailable"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("want %s in %s", want, body)
		}
	}

	response = call(newRouter(testConfig(services[0])), http.MethodGet, "/health/services", "", nil)
	if response.Code != http.StatusOK {
		t.Errorf("all services up: got %d %s", response.Code, response.Body.String())
	}
}

# Go-шлюз

Go собирает вызовы микросервисов в одной точке: принимает запрос фронтенда и передаёт его
нужному сервису. Сам шлюз ничего не проверяет, не считает и не меняет в запросах. Например,
ограничения загрузки и ошибки файла определяет `data-ingestion-service`.

## Маршруты

| Вызов на шлюзе | Куда |
| --- | --- |
| `POST /api/files` | Data Ingestion Service |
| `/api/...` (остальное) | Python API |
| `GET /health`, `GET /api/health` | сам шлюз |
| `GET /health/services` | сам шлюз: спрашивает сервисы, живы ли они |

Список маршрутов - таблица `routes` в `routes.go`. Чтобы подключить новый сервис, добавьте
его адрес в `config.go` и строку в таблицу.

## Адреса по умолчанию

| Компонент | Адрес |
| --- | --- |
| Storage Service | `http://127.0.0.1:8002` |
| Python API | `http://127.0.0.1:8000` |
| Data Ingestion Service | `http://127.0.0.1:8003` |
| Go Gateway | `http://127.0.0.1:8080` |

## Запуск

Запусти каждую команду в отдельном терминале из корня проекта.

Storage Service

```powershell
python -m pip install -r services/storage-service/requirements.txt
python -m uvicorn main:app --app-dir services/storage-service --host 127.0.0.1 --port 8002
```

Python API

```powershell
& .\backend\venv\Scripts\python.exe -m uvicorn app.api.main:app --app-dir backend --host 127.0.0.1 --port 8000
```

Data Ingestion Service

```powershell
python -m pip install -r services/data-ingestion-service/requirements.txt
python -m uvicorn main:app --app-dir services/data-ingestion-service --host 127.0.0.1 --port 8003
```

Go Gateway

```powershell
Set-Location go-service
go run .
```

Для изменения адресов есть переменные `STORAGE_SERVICE_URL`,
`BACKEND_API_URL` и `INGESTION_SERVICE_URL`. Адрес шлюза задаёт `GATEWAY_ADDR`
(по умолчанию `127.0.0.1:8080`), адрес фронта для запросов из браузера - `FRONTEND_URL`
(по умолчанию `http://localhost:3000`). Файл SQLite по умолчанию создаётся в
`services/storage-service/data/storage.sqlite3`. Его путь меняется через `STORAGE_DB_PATH`.

`GET /health/services` показывает состояние шлюза и трёх сервисов: хранения, аналитики
и процесса загрузки.

## Проверки

```powershell
Set-Location go-service
go test ./...
```

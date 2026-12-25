# Go-шлюз и сервис импорта

Шлюз принимает `POST /api/files` и передаёт файл
в сервис импорта, сохраняет таблицу через сервис хранения и передаёт её Python API для
создания рабочей сессии. Хранилище записывает таблицу в SQLite и возвращает `dataset_id`.
Разметка, аналитика и прогноз продолжают работать в `backend`.

По умолчанию адрес сервиса `http://127.0.0.1:8001`. Для другого адреса задайте
`FILE_IMPORT_SERVICE_URL` перед запуском Go.

Адрес хранилища по умолчанию — `http://127.0.0.1:8002`. Его можно изменить через
`STORAGE_SERVICE_URL`. Путь к SQLite настраивается переменной `STORAGE_DB_PATH`.

При открытии примера шлюз также отправляет файл в сервис импорта. Для примеров используется
сохранённая эталонная разметка колонок.

## Локальный запуск

Из корня проекта установите зависимости и запустите сервис в отдельном окне.

```powershell
python -m pip install -r services/file-import-service/requirements.txt
python -m uvicorn main:app --app-dir services/file-import-service --host 127.0.0.1 --port 8001
```

В другом окне запустите хранилище.

```powershell
python -m pip install -r services/storage-service/requirements.txt
python -m uvicorn main:app --app-dir services/storage-service --host 127.0.0.1 --port 8002
```

В третьем окне запустите Python API из корня проекта.

```powershell
& .\backend\venv\Scripts\python.exe -m uvicorn app.api.main:app --app-dir backend --host 127.0.0.1 --port 8000
```

В другом окне из `go-service` запустите шлюз.

```powershell
$env:FILE_IMPORT_SERVICE_URL = "http://127.0.0.1:8001"
go run .
```

Go передаёт остальные `/api/...` запросы в Python API. Для другого адреса задайте
`BACKEND_API_URL` перед запуском шлюза.

Адрес `GET /health/services` проверяет шлюз, Python API, сервис импорта и хранилище.
При недоступной зависимости шлюз возвращает HTTP 503.

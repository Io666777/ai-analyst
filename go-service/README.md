# Go-шлюз и сервис импорта

Шлюз принимает `POST /api/files` и передаёт файл
в сервис импорта, получает таблицу, предложенные роли и уверенность, затем отправляет их
Python worker для создания сессии. Адрес читается при запуске из `config.go`.
Разметка, аналитика и прогноз продолжают работать в `backend`.

По умолчанию адрес сервиса `http://127.0.0.1:8001`. Для другого адреса задайте
`FILE_IMPORT_SERVICE_URL` перед запуском Go.

При открытии примера шлюз также отправляет файл в сервис импорта. Для примеров используется
сохранённая эталонная разметка колонок.

## Локальный запуск

Из корня проекта установите зависимости и запустите сервис в отдельном окне.

```powershell
python -m pip install -r services/file-import-service/requirements.txt
python -m uvicorn main:app --app-dir services/file-import-service --host 127.0.0.1 --port 8001
```

В другом окне из `go-service` запустите шлюз.

```powershell
$env:FILE_IMPORT_SERVICE_URL = "http://127.0.0.1:8001"
go run .
```

Для Python worker шлюз использует `PYTHON_EXECUTABLE`, окружение `backend/venv` или системный
Python. В нём должны быть установлены зависимости из `backend/requirements-deploy.txt`.

Адрес `GET /health/services` проверяет шлюз, Python worker и сервис импорта. Ответ содержит
состояния `ok`, `unavailable`, `timeout`, `busy` или `disabled` для отключённого импорта.
При недоступной зависимости шлюз возвращает HTTP 503. Проверка запускает Python worker,
если он ещё не запущен, и может ждать завершения текущей команды.

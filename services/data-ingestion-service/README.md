# Сервис процесса загрузки

Принимает файл от Go-шлюза (`POST /api/files`), сам читает таблицу и роли колонок
(в состав сервиса вошёл бывший file-import-service), сохраняет набор через сервис хранения
и просит Python API создать рабочую сессию.

Ответ совпадает с ответом загрузки Python API: номер сессии, колонки и предложенная
разметка. Ошибки чтения файла (`400`, `413`) сервис определяет сам; ошибки соседних
сервисов передаются с их текстом.

## Запуск

Команда в отдельном терминале из корня проекта:

```powershell
python -m pip install -r services/data-ingestion-service/requirements.txt
python -m uvicorn main:app --app-dir services/data-ingestion-service --host 127.0.0.1 --port 8003
```

Сервис хранения по умолчанию `http://127.0.0.1:8002`, Python API `http://127.0.0.1:8000`.
Их меняют переменные `STORAGE_SERVICE_URL` и `BACKEND_API_URL`. Остальные команды запуска -
в [README шлюза](../../go-service/README.md).

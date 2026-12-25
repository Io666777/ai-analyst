# Локальное хранилище

Сервис сохраняет наборы после чтения файла в SQLite. При первом обращении он создаёт
папку `data` и файл `storage.sqlite3` рядом с `main.py`. Для другого расположения задайте
переменную `STORAGE_DB_PATH`.

## Запуск

```powershell
python -m pip install -r services/storage-service/requirements.txt
python -m uvicorn main:app --app-dir services/storage-service --host 127.0.0.1 --port 8002
```

Маршруты `GET /health`, `POST /datasets`, `GET /datasets`, `GET /datasets/{id}` и
`DELETE /datasets/{id}`.

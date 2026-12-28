"""Сервис процесса загрузки: чтение файла, сохранение набора и открытие рабочей сессии.

Раньше чтение было отдельным file-import-service: для одного файла это лишний сетевой
прыжок, поэтому код чтения вошёл сюда. Хранение и аналитика - соседние сервисы.
"""

import os
import tempfile
from pathlib import Path

import httpx
from fastapi import FastAPI, HTTPException, UploadFile, status
from starlette.concurrency import run_in_threadpool

from column_detection import detect_roles
from readers import load

STORAGE_SERVICE_URL = os.environ.get("STORAGE_SERVICE_URL", "http://127.0.0.1:8002").rstrip("/")
BACKEND_API_URL = os.environ.get("BACKEND_API_URL", "http://127.0.0.1:8000").rstrip("/")
MAX_UPLOAD_BYTES = 20 * 1024 * 1024
ALLOWED_SUFFIXES = {".csv", ".xlsx", ".xls"}

app = FastAPI(title="Data ingestion service")


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok"}


def error_detail(response: httpx.Response, fallback: str) -> str:
    # Текст ошибки соседнего сервиса из поля detail его JSON-ответа. Без этого сырой JSON
    # соседа попадает в наш detail вторым слоем, и фронт показывает его пользователю как есть
    try:
        body = response.json()
    except ValueError:  # сосед ответил не JSON (ошибка прокси, HTML-страница...)
        body = None
    detail = body.get("detail") if isinstance(body, dict) else None
    return detail if isinstance(detail, str) and detail else fallback


def parse_table(name: str, data: bytes) -> dict:
    """Файл -> таблица первого листа, роли колонок и уверенность в них."""
    try:
        # Функциям чтения нужен путь: файл кладём во временную папку, читаем,
        # и папка удаляется вместе с ним. На диск сервера ничего не попадает
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / name  # имя без чужих папок: "../x.csv" -> "x.csv"
            path.write_bytes(data)
            sheets = load(path)
        if not sheets:
            raise ValueError("В файле нет данных")
        table = next(iter(sheets.values()))
        guesses = detect_roles(table)
        return {
            "table": table.to_json(orient="table", date_format="iso", index=False),
            "mapping": {str(column): role for column, (role, _) in guesses.items()},
            "confidence": {str(column): score for column, (_, score) in guesses.items()},
        }
    except ValueError as error:
        raise HTTPException(status.HTTP_400_BAD_REQUEST, str(error)) from None


@app.post("/api/files")
async def upload_file(file: UploadFile) -> dict:
    """Принять файл и довести до рабочей сессии: прочитать, сохранить, открыть."""
    name = Path(file.filename or "").name
    if Path(name).suffix.lower() not in ALLOWED_SUFFIXES:
        raise HTTPException(status.HTTP_400_BAD_REQUEST, "Нужен файл Excel (.xlsx, .xls) или CSV")
    data = await file.read(MAX_UPLOAD_BYTES + 1)  # на байт больше лимита - чтобы заметить превышение
    if len(data) > MAX_UPLOAD_BYTES:
        raise HTTPException(status.HTTP_413_CONTENT_TOO_LARGE, "Файл больше 20 МБ")

    # Чтение файла - тяжёлая работа pandas: в отдельном потоке, чтобы не блокировать
    # обработку других запросов
    parsed = await run_in_threadpool(parse_table, name, data)

    try:
        async with httpx.AsyncClient(timeout=120) as client:
            stored_response = await client.post(
                f"{STORAGE_SERVICE_URL}/datasets",
                json={"file_name": name, **parsed},
            )
            if stored_response.is_error:
                raise HTTPException(
                    stored_response.status_code,
                    error_detail(stored_response, "Не удалось сохранить набор данных"),
                )
            dataset_id = stored_response.json()["dataset_id"]

            opened_response = await client.post(
                f"{BACKEND_API_URL}/api/datasets/open",
                json={"dataset_id": dataset_id, "name": name, **parsed},
            )
            if opened_response.is_error:
                raise HTTPException(
                    opened_response.status_code,
                    error_detail(opened_response, "Не удалось открыть набор данных"),
                )
            # Ответ backend'а возвращаем как есть: у фронта с ним один контракт
            return opened_response.json()
    except httpx.HTTPError as error:
        raise HTTPException(
            status.HTTP_502_BAD_GATEWAY, "Сервис хранения или аналитика недоступны"
        ) from error

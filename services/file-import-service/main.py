"""HTTP-сервис чтения файлов. Сессии и расчёты остаются в backend."""

import tempfile
from pathlib import Path

from fastapi import FastAPI, HTTPException, UploadFile, status

from column_detection import detect_roles
from readers import load

MAX_UPLOAD_BYTES = 20 * 1024 * 1024
app = FastAPI(title="File import service")


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok"}


@app.post("/parse")
def parse(file: UploadFile) -> dict:
    name = Path(file.filename or "").name
    if Path(name).suffix.lower() not in (".csv", ".xlsx", ".xls"):
        raise HTTPException(status.HTTP_400_BAD_REQUEST, "Нужен файл Excel (.xlsx, .xls) или CSV")
    data = file.file.read(MAX_UPLOAD_BYTES + 1)
    if len(data) > MAX_UPLOAD_BYTES:
        raise HTTPException(status.HTTP_413_CONTENT_TOO_LARGE, "Файл больше 20 МБ")
    try:
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / name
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

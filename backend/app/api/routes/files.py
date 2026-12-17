"""Ручки загрузки: свой файл или тестовый пример -> новая сессия и колонки для разметки."""

import json
from pathlib import Path

from fastapi import APIRouter, HTTPException, UploadFile, status

from app.api.schemas import ExampleInfo, FileOpened
from app.config import SYNTHETIC_DIR
from app.data import EXCEL_SUFFIXES
from app.session_files import open_table, open_upload, read_table

router = APIRouter(tags=["загрузка"])

ALLOWED_SUFFIXES = (".csv", *EXCEL_SUFFIXES)
MAX_UPLOAD_BYTES = 20 * 1024 * 1024  # 20 МБ: больше - отказ, иначе одной загрузкой забить память

# Тестовые бизнесы из data/synthetic: файл -> как назвать его пользователю
EXAMPLES = {
    "shop.xlsx": "Магазин: пиво, вода, снеки, хлеб - 2 года",
    "cafe.csv": "Кафе: кофе, десерты, обеды - 2 года",
    "salon.xlsx": "Салон красоты: стрижки, маникюр - 1 год",
}


@router.post("/files", summary="Загрузить свой файл")
def upload_file(file: UploadFile) -> FileOpened:
    """Excel или CSV до 20 МБ. Файл читается в память сервера и на диск не записывается."""
    name = file.filename or ""
    if Path(name).suffix.lower() not in ALLOWED_SUFFIXES:
        raise HTTPException(status.HTTP_400_BAD_REQUEST, "Нужен файл Excel (.xlsx, .xls) или CSV")
    data = file.file.read(MAX_UPLOAD_BYTES + 1)  # на байт больше лимита - чтобы заметить превышение
    if len(data) > MAX_UPLOAD_BYTES:
        raise HTTPException(
            status.HTTP_413_CONTENT_TOO_LARGE,
            f"Файл больше {MAX_UPLOAD_BYTES // (1024 * 1024)} МБ",
        )
    try:
        return open_upload(name, data)
    except ValueError as error:
        raise HTTPException(status.HTTP_400_BAD_REQUEST, str(error)) from None


@router.get("/examples", summary="Тестовые примеры")
def list_examples() -> list[ExampleInfo]:
    """Бизнесы с выдуманными данными - чтобы посмотреть программу без своего файла."""
    return [ExampleInfo(name=name, title=title) for name, title in EXAMPLES.items()]


@router.post("/examples/{name}", summary="Открыть тестовый пример")
def open_example(name: str) -> FileOpened:
    """Как загрузка своего файла, но разметка колонок уже готова (эталон из data/synthetic)."""
    if name not in EXAMPLES:
        raise HTTPException(status.HTTP_404_NOT_FOUND, f"Нет примера «{name}»")
    path = SYNTHETIC_DIR / name
    mapping = json.loads(path.with_suffix(".json").read_text(encoding="utf-8"))
    return open_table(name, read_table(name, path.read_bytes()), mapping)

"""Чтение таблицы, предпросмотр и создание сессии."""

import tempfile
from pathlib import Path

import pandas as pd

from app.api.schemas import ColumnPreview, FileOpened
from app.storage.sessions import store
from app.data import detect_roles, load

EXAMPLES_SHOWN = 3


def read_table(name: str, data: bytes) -> pd.DataFrame:
    # Файл -> таблица первого листа, без сохранения на диск сервера. Функциям чтения нужен путь,
    # поэтому файл кладём во временную папку, читаем, и папка удаляется вместе с ним
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder) / Path(name).name  # имя без чужих папок: "../x.csv" -> "x.csv"
        path.write_bytes(data)
        sheets = load(path)
    if not sheets:
        raise ValueError("В файле нет данных")
    return next(iter(sheets.values()))


def preview(table: pd.DataFrame) -> list[ColumnPreview]:
    # Колонки с первыми непустыми значениями - для экрана разметки
    return [
        ColumnPreview(
            name=str(column),
            examples=[str(value) for value in table[column].dropna().head(EXAMPLES_SHOWN)],
        )
        for column in table.columns
    ]


def open_table(
    name: str,
    table: pd.DataFrame,
    mapping: dict[str, str],
    confidence: dict[str, float] | None = None,
    dataset_id: str | None = None,
) -> FileOpened:
    # Таблица -> новая сессия и всё, что нужно фронту для разметки
    session_id = store.create(name, table, dataset_id=dataset_id)
    return FileOpened(
        session_id=session_id,
        dataset_id=dataset_id,
        file_name=name,
        rows=len(table),
        columns=preview(table),
        mapping=mapping,
        confidence=confidence,
    )

def open_detected_table(name: str, table: pd.DataFrame) -> FileOpened:
    guesses = detect_roles(table)
    return open_table(
        name,
        table,
        mapping={str(column): role for column, (role, _) in guesses.items()},
        confidence={str(column): confidence for column, (_, confidence) in guesses.items()},
    )


def open_upload(name: str, data: bytes) -> FileOpened:
    return open_detected_table(name, read_table(name, data))

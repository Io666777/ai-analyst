"""Локальное SQLite-хранилище импортированных наборов данных."""

import json
import os
import sqlite3
import uuid
from pathlib import Path
from typing import Any

from fastapi import FastAPI, HTTPException, status
from pydantic import BaseModel, Field

DEFAULT_DB_PATH = Path(__file__).parent / "data" / "storage.sqlite3"
DB_PATH = Path(os.environ.get("STORAGE_DB_PATH", str(DEFAULT_DB_PATH)))
app = FastAPI(title="Storage service")


class DatasetInput(BaseModel):
    file_name: str
    table: str
    mapping: dict[str, str]
    confidence: dict[str, float] = Field(default_factory=dict)


def connect() -> sqlite3.Connection:
    DB_PATH.parent.mkdir(parents=True, exist_ok=True)
    connection = sqlite3.connect(DB_PATH, timeout=10)
    connection.row_factory = sqlite3.Row
    connection.execute(
        """CREATE TABLE IF NOT EXISTS datasets (
            id TEXT PRIMARY KEY,
            file_name TEXT NOT NULL,
            table_json TEXT NOT NULL,
            mapping_json TEXT NOT NULL,
            confidence_json TEXT NOT NULL,
            created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
        )"""
    )
    return connection


def as_dict(row: sqlite3.Row) -> dict[str, Any]:
    return {
        "dataset_id": row["id"],
        "file_name": row["file_name"],
        "table": row["table_json"],
        "mapping": json.loads(row["mapping_json"]),
        "confidence": json.loads(row["confidence_json"]),
        "created_at": row["created_at"],
    }


@app.get("/health")
def health() -> dict[str, str]:
    try:
        with connect() as connection:
            connection.execute("SELECT 1")
    except sqlite3.Error as error:
        raise HTTPException(status.HTTP_503_SERVICE_UNAVAILABLE, "Хранилище недоступно") from error
    return {"status": "ok"}


@app.post("/datasets", status_code=status.HTTP_201_CREATED)
def create_dataset(dataset: DatasetInput) -> dict[str, str]:
    if not dataset.table:
        raise HTTPException(status.HTTP_422_UNPROCESSABLE_ENTITY, "Нужна таблица")
    dataset_id = str(uuid.uuid4())
    try:
        with connect() as connection:
            connection.execute(
                """INSERT INTO datasets
                   (id, file_name, table_json, mapping_json, confidence_json)
                   VALUES (?, ?, ?, ?, ?)""",
                (
                    dataset_id,
                    dataset.file_name,
                    dataset.table,
                    json.dumps(dataset.mapping, ensure_ascii=False),
                    json.dumps(dataset.confidence, ensure_ascii=False),
                ),
            )
    except sqlite3.Error as error:
        raise HTTPException(status.HTTP_503_SERVICE_UNAVAILABLE, "Не удалось сохранить набор") from error
    return {"dataset_id": dataset_id}


@app.get("/datasets")
def list_datasets() -> list[dict[str, str]]:
    with connect() as connection:
        rows = connection.execute(
            "SELECT id, file_name, created_at FROM datasets ORDER BY created_at DESC"
        ).fetchall()
    return [
        {"dataset_id": row["id"], "file_name": row["file_name"], "created_at": row["created_at"]}
        for row in rows
    ]


@app.get("/datasets/{dataset_id}")
def get_dataset(dataset_id: str) -> dict[str, Any]:
    with connect() as connection:
        row = connection.execute("SELECT * FROM datasets WHERE id = ?", (dataset_id,)).fetchone()
    if row is None:
        raise HTTPException(status.HTTP_404_NOT_FOUND, "Набор данных не найден")
    return as_dict(row)


@app.delete("/datasets/{dataset_id}", status_code=status.HTTP_204_NO_CONTENT)
def delete_dataset(dataset_id: str) -> None:
    with connect() as connection:
        result = connection.execute("DELETE FROM datasets WHERE id = ?", (dataset_id,))
    if result.rowcount == 0:
        raise HTTPException(status.HTTP_404_NOT_FOUND, "Набор данных не найден")

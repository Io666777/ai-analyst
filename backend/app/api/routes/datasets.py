"""Создание рабочей сессии из набора, сохранённого сервисом хранения."""

from io import StringIO

import pandas as pd
from fastapi import APIRouter
from pydantic import BaseModel, Field

from app.session_files import open_table

router = APIRouter(tags=["наборы данных"])


class OpenDatasetRequest(BaseModel):
    dataset_id: str
    name: str
    table: str
    mapping: dict[str, str]
    confidence: dict[str, float] = Field(default_factory=dict)


@router.post("/datasets/open")
def open_dataset(request: OpenDatasetRequest) -> dict:
    """Создать временную аналитическую сессию для уже сохранённой таблицы."""
    table = pd.read_json(StringIO(request.table), orient="table")
    return open_table(
        request.name,
        table,
        request.mapping,
        request.confidence,
        request.dataset_id,
    ).model_dump(mode="json")

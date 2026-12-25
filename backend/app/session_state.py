"""Состояние набора данных во время работы пользователя."""

import threading
from dataclasses import dataclass, field
from typing import Any

import pandas as pd

from app.config import CURRENCY
from app.forecast import COUNTRY


@dataclass
class Session:
    # Всё, что сервер помнит об одном пользователе
    file_name: str
    table: pd.DataFrame  # таблица из файла, как есть
    dataset_id: str | None = None
    mapping: dict[str, str] | None = None  # роли колонок - после разметки
    prepared: pd.DataFrame | None = None  # все события после разметки и очистки
    events: pd.DataFrame | None = None  # события для анализа: prepared минус исключённые
    report: dict | None = None  # отчёт о подготовке
    exclude: list[str] = field(default_factory=list)  # служебные строки, которые не учитывать
    currency: str = CURRENCY
    country: str = COUNTRY
    cache: dict[Any, Any] = field(default_factory=dict)  # посчитанное: прогноз и т.п.
    last_used: float = 0.0  # когда к сессии обращались в последний раз
    # Долгие расчёты (прогноз) одной сессии - по очереди: двойной клик не считает дважды
    lock: threading.Lock = field(default_factory=threading.Lock)

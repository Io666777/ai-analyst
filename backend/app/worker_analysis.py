"""Проверка параметров команд аналитики и вызов расчётов."""

from datetime import date

from pydantic import BaseModel, Field

from app import session_analysis


class Period(BaseModel):
    date_from: date
    date_to: date


class TopParams(BaseModel):
    by: str = "object"
    top: int = Field(default=10, ge=1, le=session_analysis.MAX_TOP)
    worst: bool = False
    date_from: date | None = None
    date_to: date | None = None


class Search(BaseModel):
    q: str = Field(min_length=1, max_length=100)


class ItemParams(Search):
    all_matches: bool = Field(default=False, validation_alias="all")


class ItemDaysParams(ItemParams, Period):
    pass


class CompareParams(BaseModel):
    first_from: date
    first_to: date
    second_from: date
    second_to: date


ANALYSIS_COMMANDS = {
    "daily": (session_analysis.daily, Period),
    "top": (session_analysis.top, TopParams),
    "catalog": (session_analysis.catalog, None),
    "items": (session_analysis.search_items, Search),
    "item": (session_analysis.item, ItemParams),
    "item_days": (session_analysis.item_by_days, ItemDaysParams),
    "compare": (session_analysis.compare, CompareParams),
    "forecast": (session_analysis.forecast, None),
}

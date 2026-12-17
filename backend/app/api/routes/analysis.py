"""HTTP-адаптер аналитики для существующего FastAPI."""

from datetime import date
from typing import Annotated

from fastapi import APIRouter, HTTPException, Query

from app import session_analysis
from app.api.dependencies import PreparedSession
from app.api.schemas import (
    Catalog,
    Comparison,
    Daily,
    Forecast,
    ItemDays,
    ItemDetail,
    ItemsFound,
    Overview,
    Top,
)
from app.operation_error import OperationError
from app.session_overview import build_overview

router = APIRouter(prefix="/analysis", tags=["анализ"])

MAX_TOP = session_analysis.MAX_TOP
ItemQuery = Annotated[
    str, Query(min_length=1, max_length=100, description="Название, его часть или артикул")
]


@router.get("/overview", summary="Обзор: как прошёл месяц и выручка по месяцам")
def overview(session: PreparedSession) -> Overview:
    return Overview.model_validate(build_overview(session))


@router.get("/daily", summary="Выручка по дням периода")
def daily(
    session: PreparedSession,
    date_from: Annotated[date, Query(description="С какого дня")],
    date_to: Annotated[date, Query(description="По какой день, включительно")],
) -> Daily:
    try:
        return session_analysis.daily(session, date_from, date_to)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None


@router.get("/top", summary="Топ: лучшие или худшие товары, категории, бренды")
def top(
    session: PreparedSession,
    by: Annotated[str, Query(description="Поле из списка available")] = "object",
    top: Annotated[int, Query(ge=1, le=MAX_TOP, description="Сколько строк")] = 10,
    worst: Annotated[bool, Query(description="true - худшие вместо лучших")] = False,
    date_from: Annotated[date | None, Query(description="С какого дня; нет - с начала")] = None,
    date_to: Annotated[date | None, Query(description="По какой день; нет - до конца")] = None,
) -> Top:
    try:
        return session_analysis.top(session, by, top, worst, date_from, date_to)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None


@router.get("/catalog", summary="Все товары - список под поиском")
def catalog(session: PreparedSession) -> Catalog:
    try:
        return session_analysis.catalog(session)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None


@router.get("/items", summary="Поиск товара: подсказки при вводе")
def search_items(session: PreparedSession, q: ItemQuery) -> ItemsFound:
    try:
        return session_analysis.search_items(session, q)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None


@router.get("/item/days", summary="Товар по дням периода")
def item_by_days(
    session: PreparedSession,
    q: ItemQuery,
    date_from: Annotated[date, Query(description="С какого дня")],
    date_to: Annotated[date, Query(description="По какой день, включительно")],
    all_matches: Annotated[
        bool, Query(alias="all", description="true - все подходящие товары вместе")
    ] = False,
) -> ItemDays:
    try:
        return session_analysis.item_by_days(session, q, date_from, date_to, all_matches)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None


@router.get("/item", summary="Товар: всё о нём")
def item(
    session: PreparedSession,
    q: ItemQuery,
    # В адресе - ?all=true, в коде - all_matches: имя all занято встроенной функцией Python
    all_matches: Annotated[
        bool, Query(alias="all", description="true - все подходящие товары вместе")
    ] = False,
) -> ItemDetail:
    try:
        return session_analysis.item(session, q, all_matches)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None


@router.get("/compare", summary="Сравнение двух периодов")
def compare(
    session: PreparedSession,
    first_from: Annotated[date, Query(description="Первый период (было): с")],
    first_to: Annotated[date, Query(description="Первый период: по, включительно")],
    second_from: Annotated[date, Query(description="Второй период (стало): с")],
    second_to: Annotated[date, Query(description="Второй период: по, включительно")],
) -> Comparison:
    try:
        return session_analysis.compare(session, first_from, first_to, second_from, second_to)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None


@router.post("/forecast", summary="Прогноз: посчитать или отдать уже посчитанный")
def forecast(session: PreparedSession) -> Forecast:
    try:
        return session_analysis.forecast(session)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None

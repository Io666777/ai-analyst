"""Обзор подготовленной таблицы для обоих HTTP-интерфейсов."""

import pandas as pd

from app.analytics import by_period, incomplete_periods, last_full_month_vs_previous
from app.session_state import Session

MONTH_FORMAT = "%Y-%m"
NOT_PREPARED = "Сначала разметьте колонки файла"


class SessionNotPreparedError(Exception):
    pass


def series_points(series: pd.Series, period_format: str) -> list[dict]:
    return [
        {"period": f"{moment:{period_format}}", "value": round(float(value), 2)}
        for moment, value in series.items()
    ]


def month_summary(month: dict) -> dict:
    return {
        "month": month["месяц"],
        "previous_month": month["прошлый_месяц"],
        "before": month["было"],
        "after": month["стало"],
        "change": month["изменение"],
        "change_percent": month["изменение_%"],
        "per_day_before": month["в_день_было"],
        "per_day_after": month["в_день_стало"],
        "per_day_change_percent": month["изменение_в_день_%"],
    }


def build_overview(session: Session) -> dict:
    events = session.events
    if events is None:
        raise SessionNotPreparedError(NOT_PREPARED)
    try:
        last_month, note = month_summary(last_full_month_vs_previous(events)), None
    except ValueError as error:  # меньше двух полных месяцев - сравнивать не с чем
        last_month, note = None, str(error)

    return {
        "currency": session.currency,
        "date_from": events["date"].min().date().isoformat(),
        "date_to": events["date"].max().date().isoformat(),
        "total": round(float(events["amount"].sum()), 2),
        "last_month": last_month,
        "last_month_note": note,
        "monthly": series_points(by_period(events, "месяц", full_periods_only=True), MONTH_FORMAT),
        "incomplete": incomplete_periods(events),
    }

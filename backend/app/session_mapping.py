"""Подготовка данных сессии после подтверждения разметки."""

from app.session_state import Session
from app.data import ROLE_CHOICES, ROLE_IGNORE, available_fields, prepare_table, suggest_exclusions

ROLE_LABELS = {**dict(ROLE_CHOICES), ROLE_IGNORE: "не нужна"}
NO_AMOUNT = "Нужна колонка с суммой - или цена и количество, тогда сумма посчитается сама"


def apply_mapping(session: Session, mapping: dict[str, str]) -> dict:
    unknown = sorted(set(mapping.values()) - ROLE_LABELS.keys())
    if unknown:
        raise ValueError(f"Неизвестные роли: {', '.join(unknown)}")

    events, report = prepare_table(session.table, mapping)
    if events.empty:
        raise ValueError("После очистки не осталось ни одной строки")
    if "amount" not in available_fields(events):
        raise ValueError(NO_AMOUNT)

    result = {
        "report": {
            "rows_before": report["строк_было"],
            "removed_totals_and_empty": report["удалено_итоговых_и_пустых"],
            "removed_without_date": report["удалено_без_даты"],
            "rows_after": report["строк_стало"],
            "empty_values": report["пустых_значений"],
        },
        "fields": report["поля"],
        "date_from": events["date"].min().date().isoformat(),
        "date_to": events["date"].max().date().isoformat(),
        "suggested_exclusions": suggest_exclusions(events),
    }

    session.mapping = mapping
    session.prepared = session.events = events
    session.report = report
    session.exclude = []
    session.cache.clear()
    return result

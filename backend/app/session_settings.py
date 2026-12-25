"""Справочник и настройки подготовленной таблицы."""

from app.api.schemas import Choice, Options, SettingsApplied, SettingsRequest
from app.session_state import Session
from app.config import CURRENCY
from app.data import exclude_objects
from app.forecast import COUNTRY, COUNTRY_NAMES
from app.operation_error import OperationError
from app.session_mapping import ROLE_LABELS


def get_options() -> Options:
    """Из чего выбирают при разметке и настройке - фронт не держит эти списки у себя."""
    return Options(
        roles=[Choice(value=value, label=label) for value, label in ROLE_LABELS.items()],
        countries=[Choice(value=code, label=name) for code, name in COUNTRY_NAMES.items()],
        default_country=COUNTRY,
        default_currency=CURRENCY,
    )


def set_settings(request: SettingsRequest, session: Session) -> SettingsApplied:
    """Служебные строки, которые не учитывать, валюта и страна праздников для прогноза."""
    country = request.country.upper()
    if country not in COUNTRY_NAMES:
        raise OperationError(
            400,
            f"Нет праздников для страны «{request.country}». Есть: {', '.join(COUNTRY_NAMES)}",
        )
    events, excluded = exclude_objects(session.prepared, request.exclude)

    session.events = events
    session.exclude = request.exclude
    session.currency = request.currency.strip()
    session.country = country
    session.cache.clear()  # прогноз при других настройках получится другим

    return SettingsApplied(
        exclude=session.exclude,
        currency=session.currency,
        country=session.country,
        excluded_rows=excluded["исключено_строк"],
        excluded_amount=excluded["исключено_на_сумму"],
    )

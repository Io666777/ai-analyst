"""Зависимости ручек: то, что FastAPI подставляет в ручку сам, до её вызова.

Ручке нужна сессия -> она объявляет параметр session: CurrentSession, а номер из заголовка,
поиск и ошибка "сессия устарела" - здесь, в одном месте.
"""

from typing import Annotated

from fastapi import Depends, Header, HTTPException, status

from app.session_state import Session
from app.storage.sessions import SessionNotFoundError, store

SESSION_EXPIRED = "Сессия устарела или удалена - загрузите файл заново"
NOT_PREPARED = "Сначала разметьте колонки файла"

# Машинный код ошибки - в заголовке ответа. По нему фронт отличает "сессия устарела"
# от другой 404 ("товар не найден"), не сравнивая тексты: текст можно поменять, код - нет
ERROR_CODE_HEADER = "X-Error-Code"
SESSION_EXPIRED_CODE = "session-expired"


def session_expired_error() -> HTTPException:
    # 404 "сессия устарела" с машинным кодом: фронт вернёт пользователя к загрузке файла
    return HTTPException(
        status.HTTP_404_NOT_FOUND,
        SESSION_EXPIRED,
        headers={ERROR_CODE_HEADER: SESSION_EXPIRED_CODE},
    )


def current_session_id(
    x_session_id: Annotated[
        str, Header(description="Номер сессии, который вернула загрузка файла")
    ],
) -> str:
    # Номер сессии из заголовка X-Session-Id (FastAPI сам переводит x_session_id в X-Session-Id)
    return x_session_id


def current_session(session_id: Annotated[str, Depends(current_session_id)]) -> Session:
    # Сессия по номеру. Нет такой - 404 с понятным текстом: фронт предложит загрузить файл заново
    try:
        return store.get(session_id)
    except SessionNotFoundError:
        raise session_expired_error() from None


def prepared_session(session: Annotated[Session, Depends(current_session)]) -> Session:
    # Сессия с уже размеченными данными - для настроек и разделов анализа.
    # Разметки ещё нет - 409: запрос правильный, но для него рано
    if session.events is None:
        raise HTTPException(status.HTTP_409_CONFLICT, NOT_PREPARED)
    return session


# Короткие имена для параметров ручек
SessionId = Annotated[str, Depends(current_session_id)]
CurrentSession = Annotated[Session, Depends(current_session)]
PreparedSession = Annotated[Session, Depends(prepared_session)]

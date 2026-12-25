"""Совместимый путь импорта для прежних потребителей."""

from app.session_state import Session
from app.storage.sessions import (
    MAX_SESSIONS,
    SESSION_ID_BYTES,
    SESSION_TTL_SECONDS,
    SessionNotFoundError,
    SessionStore,
    store,
)

__all__ = [
    "Session", "SessionStore", "SessionNotFoundError", "store",
    "MAX_SESSIONS", "SESSION_ID_BYTES", "SESSION_TTL_SECONDS",
]

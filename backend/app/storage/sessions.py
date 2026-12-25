"""Хранилище сессий в памяти процесса с ограничением срока жизни."""

import secrets
import threading
import time
from collections import OrderedDict
from collections.abc import Callable

import pandas as pd

from app.session_state import Session

SESSION_TTL_SECONDS = 30 * 60
MAX_SESSIONS = 20
SESSION_ID_BYTES = 24


class SessionNotFoundError(Exception):
    # Номера нет: устарел, удалён или выдуман
    pass


class SessionStore:
    def __init__(
        self,
        ttl: float = SESSION_TTL_SECONDS,
        max_sessions: int = MAX_SESSIONS,
        clock: Callable[[], float] = time.monotonic,
    ) -> None:
        # clock - откуда брать время. В тестах подставляем свои часы и "переводим стрелки"
        self.ttl = ttl
        self.max_sessions = max_sessions
        self.clock = clock
        # Порядок - по последнему использованию: в начале самые давние
        self._sessions: OrderedDict[str, Session] = OrderedDict()
        # Запросы обрабатываются параллельно - словарь меняет только один поток за раз
        self._lock = threading.Lock()

    def create(self, file_name: str, table: pd.DataFrame, dataset_id: str | None = None) -> str:
        # Новая сессия -> её номер. Нет места - вытесняем самую давно не использованную
        with self._lock:
            self._forget_expired()
            while len(self._sessions) >= self.max_sessions:
                self._sessions.popitem(last=False)
            session_id = secrets.token_urlsafe(SESSION_ID_BYTES)
            self._sessions[session_id] = Session(
                file_name, table, dataset_id=dataset_id, last_used=self.clock()
            )
            return session_id

    def get(self, session_id: str) -> Session:
        # Сессия по номеру. Обращение продлевает ей жизнь ещё на полчаса
        with self._lock:
            self._forget_expired()
            session = self._sessions.get(session_id)
            if session is None:
                raise SessionNotFoundError(session_id)
            session.last_used = self.clock()
            self._sessions.move_to_end(session_id)  # теперь она самая свежая
            return session

    def delete(self, session_id: str) -> None:
        # "Удалить мои данные": сессия и всё в ней исчезают сразу
        with self._lock:
            if self._sessions.pop(session_id, None) is None:
                raise SessionNotFoundError(session_id)

    def __len__(self) -> int:
        return len(self._sessions)

    def _forget_expired(self) -> None:
        # Забываем сессии, к которым не обращались дольше ttl. Вызывается под блокировкой.
        # Сессии упорядочены по последнему использованию - достаточно смотреть с начала
        now = self.clock()
        while self._sessions:
            oldest = next(iter(self._sessions.values()))
            if now - oldest.last_used <= self.ttl:
                break
            self._sessions.popitem(last=False)


store = SessionStore()  # одно хранилище на весь сервер

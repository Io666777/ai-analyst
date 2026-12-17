"""Принимает команды Go и отвечает одной строкой JSON на каждую команду."""

import base64
import json
import sys
import traceback
from contextlib import redirect_stdout

with redirect_stdout(sys.stderr):
    from pydantic import ValidationError

    from app.api.schemas import SettingsRequest
    from app.api.sessions import SessionNotFoundError, store
    from app.config import SYNTHETIC_DIR
    from app.data import load
    from app.operation_error import OperationError
    from app.session_files import open_table, open_upload
    from app.session_mapping import apply_mapping
    from app.session_overview import NOT_PREPARED, SessionNotPreparedError, build_overview
    from app.session_settings import get_options, set_settings
    from app.worker_analysis import ANALYSIS_COMMANDS


def open_example(name: str) -> dict:
    path = SYNTHETIC_DIR / name
    mapping = json.loads(path.with_suffix(".json").read_text(encoding="utf-8"))
    tables = load(path)
    if not tables:
        raise ValueError("В файле нет данных")
    return open_table(name, next(iter(tables.values())), mapping).model_dump(mode="json")


def execute(command: dict) -> dict:
    action = command["action"]
    if action == "ping":
        return {"status": "ok"}
    if action == "open_example":
        return open_example(command["name"])
    if action == "upload":
        data = base64.b64decode(command.get("data", ""), validate=True)
        return open_upload(command["name"], data).model_dump(mode="json")
    if action == "options":
        return get_options().model_dump(mode="json")
    if action == "delete_session":
        store.delete(command["session_id"])
        return {}

    session = store.get(command["session_id"])
    if action == "set_mapping":
        return apply_mapping(session, command["mapping"])
    if action == "overview":
        return build_overview(session)
    if session.events is None:
        raise SessionNotPreparedError(NOT_PREPARED)
    if action == "settings":
        request = SettingsRequest.model_validate_json(command.get("body", ""))
        return set_settings(request, session).model_dump(mode="json")
    operation, params_model = ANALYSIS_COMMANDS[action]
    params = params_model.model_validate(command.get("query", {})).model_dump() if params_model else {}
    return operation(session, **params).model_dump(mode="json")


def main() -> None:
    for line in sys.stdin:
        try:
            with redirect_stdout(sys.stderr):
                result = execute(json.loads(line))
            reply = {"result": result}
        except SessionNotFoundError:
            reply = {
                "error": "Сессия устарела или удалена - загрузите файл заново",
                "code": "session-expired",
            }
        except SessionNotPreparedError as error:
            reply = {"error": str(error), "code": "session-not-prepared"}
        except OperationError as error:
            reply = {"error": error.detail, "status": error.status}
        except ValidationError as error:
            reply = {"error": str(error), "status": 422}
        except ValueError as error:
            reply = {"error": str(error), "code": "invalid-input"}
        except Exception:
            traceback.print_exc(file=sys.stderr)
            reply = {"error": "Не удалось выполнить команду Python"}
        print(json.dumps(reply), flush=True)


if __name__ == "__main__":
    main()

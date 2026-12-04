"""Принимает команды Go и отвечает одной строкой JSON на каждую команду."""

import json
import sys
import traceback
from contextlib import redirect_stdout

with redirect_stdout(sys.stderr):
    from app.api.sessions import store
    from app.config import SYNTHETIC_DIR
    from app.data import load


def open_example(name: str) -> dict:
    path = SYNTHETIC_DIR / name
    mapping = json.loads(path.with_suffix(".json").read_text(encoding="utf-8"))
    tables = load(path)
    if not tables:
        raise ValueError("В файле нет данных")

    table = next(iter(tables.values()))
    columns = [
        {"name": str(column), "examples": [str(value) for value in table[column].dropna().head(3)]}
        for column in table.columns
    ]
    return {
        "session_id": store.create(name, table),
        "file_name": name,
        "rows": len(table),
        "columns": columns,
        "mapping": mapping,
        "confidence": None,
    }


def main() -> None:
    for line in sys.stdin:
        try:
            command = json.loads(line)
            if command["action"] != "open_example":
                raise ValueError("Неизвестная команда")
            with redirect_stdout(sys.stderr):
                result = open_example(command["name"])
            reply = {"result": result}
        except Exception:
            traceback.print_exc(file=sys.stderr)
            reply = {"error": "Не удалось выполнить команду Python"}
        print(json.dumps(reply), flush=True)


if __name__ == "__main__":
    main()

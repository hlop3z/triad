import re
from dataclasses import dataclass


def check_search():
    # region search
    path = "  /users/42.json "
    path = path.strip()
    assert path.startswith("/users/")
    assert path.endswith(".json")
    assert "42" in path
    assert path.find("42") == 7  # -1 when it isn't there
    assert path.removeprefix("/users/") == "42.json"
    assert path.replace("users", "people") == "/people/42.json"
    assert path.upper() == "/USERS/42.JSON"
    # endregion


def check_split():
    # region split
    key, found, value = "host=a=b".partition("=")
    assert (key, value) == ("host", "a=b")
    words = " a  b "
    assert words.split() == ["a", "b"]
    assert "a\nb\n".splitlines() == ["a", "b"]
    names = ["Ada", "Lin"]
    assert ", ".join(names) == "Ada, Lin"
    # endregion
    assert found


def check_format():
    # region format
    price, count, name = 1234.5678, 42, "Ada"
    assert f"{price:.2f}" == "1234.57"
    assert f"{count:05}" == "00042"
    assert f"{count:x}" == "2a"
    assert f"{name:<6}|" == "Ada   |"
    assert f"{name:>6}|" == "   Ada|"
    assert f"{1234567:,}" == "1,234,567"
    # endregion


@dataclass
class User:
    name: str
    age: int


def check_debug():
    # region debug
    user = User("Ada", 36)
    assert f"{user}" == "User(name='Ada', age=36)"
    assert f"{user.age=}" == "user.age=36"
    assert f"{user.name!r}" == "'Ada'"
    # endregion


def check_regex():
    # region regex
    entry = re.compile(r"(?P<level>[A-Z]+) id=(?P<id>\d+)")

    match = entry.search("12:00 WARN id=42")
    assert match is not None  # None when nothing matches
    assert (match["level"], match["id"]) == ("WARN", "42")

    assert re.sub(r"\d+", "#", "a1 b22") == "a# b#"
    # endregion

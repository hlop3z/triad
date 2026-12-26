from typing import Final


def check_variables():
    # region variables
    MAX_USERS: Final = 100  # checked by type checkers only
    name = "Ada"  # the type is inferred, and can change
    count: int = 0
    count += 1
    # endregion
    assert (MAX_USERS, name, count) == (100, "Ada", 1)


def check_strings():
    # region strings
    name = "José"
    row = "a,b"
    greeting = f"Hi, {name}!"
    assert len(name) == 4  # characters
    assert len(name.encode()) == 5  # bytes
    assert name[3] == "é"
    assert row.split(",") == ["a", "b"]
    # endregion
    assert greeting == "Hi, José!"


def check_convert():
    # region convert
    n = int("42")  # raises ValueError
    text = str(n)
    ratio = n / 5  # 8.4: `/` always gives a float
    whole = n // 5  # 8
    # endregion
    assert (text, ratio, whole) == ("42", 8.4, 8)


def check_control():
    n = 7
    # region control
    size = "big" if n > 5 else "small"

    total = 0
    for i in range(3):
        total += i

    while total < 10:
        total += 1
    # endregion
    assert (size, total) == ("big", 10)

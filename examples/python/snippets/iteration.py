from collections.abc import Iterator
from dataclasses import dataclass


@dataclass
class User:
    name: str
    active: bool


# region pipeline
def active_names(users: list[User]) -> list[str]:
    return sorted(user.name.upper() for user in users if user.active)


# endregion


# region lazy
def countdown(start: int) -> Iterator[int]:
    while start > 0:
        yield start
        start -= 1


# endregion


def check_iteration():
    users = [User("Lin", True), User("Bob", False), User("Ada", True)]
    assert active_names(users) == ["ADA", "LIN"]
    assert list(countdown(3)) == [3, 2, 1]
    names, seen = ["Ada", "Lin"], []
    # region index
    for i, name in enumerate(names):
        seen.append(f"{i}: {name}")
    # endregion
    assert seen == ["0: Ada", "1: Lin"]

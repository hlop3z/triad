from collections.abc import Iterable
from typing import Protocol


# region define
class Priced(Protocol):
    def cents(self) -> int: ...


class Book:
    def cents(self) -> int:
        return 900


class Ticket:
    def cents(self) -> int:
        return 2500


# endregion


# region use
def total(things: Iterable[Priced]) -> int:
    return sum(thing.cents() for thing in things)


# endregion


def check_behavior():
    # region mix
    assert total([Book(), Ticket()]) == 3400
    # endregion

from copy import deepcopy
from dataclasses import dataclass


@dataclass
class Point:
    x: int


def check_assign():
    # region assign
    a = Point(1)
    b = a  # two names for one object
    b.x = 9
    assert a.x == 9
    # endregion


def check_copy():
    # region copy
    rows = [[1], [2]]
    shallow = rows.copy()  # new list, same inner lists
    deep = deepcopy(rows)
    rows[0].append(9)
    assert shallow == [[1, 9], [2]]
    assert deep == [[1], [2]]
    # endregion


# region change
def move_right(point: Point) -> None:
    point.x += 1  # changes the caller's object


# endregion


def check_change():
    point = Point(1)
    move_right(point)
    assert point.x == 2

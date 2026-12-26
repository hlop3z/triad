from collections.abc import Callable


# region options
def connect(host: str, *, port: int = 5432, tls: bool = True) -> str:
    return f"{host}:{port} tls={tls}"


# endregion


# region variadic
def add(*nums: int) -> int:
    return sum(nums)


# endregion


# region closure
def counter() -> Callable[[], int]:
    count = 0

    def tick() -> int:
        nonlocal count
        count += 1
        return count

    return tick


# endregion


def check_functions():
    # region call
    assert connect("db", tls=False) == "db:5432 tls=False"
    # endregion
    # region spread
    nums = [1, 2, 3]
    assert add(*nums) == 6
    # endregion
    tick = counter()
    assert (tick(), tick()) == (1, 2)

import functools
import time
from collections.abc import Callable


# region wrap
def timed[**P, R](func: Callable[P, R]) -> Callable[P, R]:
    @functools.wraps(func)
    def wrapper(*args: P.args, **kwargs: P.kwargs) -> R:
        start = time.perf_counter()
        try:
            return func(*args, **kwargs)
        finally:
            print(f"{func.__name__} took {time.perf_counter() - start:.3f}s")

    return wrapper


@timed
def load_report() -> str:
    return "report"


# endregion


def check_decorators():
    assert load_report() == "report"
    assert load_report.__name__ == "load_report"

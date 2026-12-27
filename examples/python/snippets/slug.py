import doctest
import sys


# region doc
def slugify(title: str) -> str:
    """Turn a title into the last part of a URL.

    >>> slugify("Hello  World")
    'hello-world'
    """
    return "-".join(title.lower().split())


# endregion


def check_docs():
    result = doctest.testmod(sys.modules[__name__])
    assert (result.failed, result.attempted) == (0, 1)

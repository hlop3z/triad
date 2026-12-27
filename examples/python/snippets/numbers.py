import json
import math
from decimal import ROUND_HALF_UP, Decimal


def check_overflow():
    # region overflow
    biggest = 2**63 - 1  # the largest 64-bit integer
    assert biggest + 1 == 9223372036854775808  # Python integers just grow
    # endregion


def check_narrow():
    # region narrow
    n = 300
    assert not 0 <= n <= 255  # check the range yourself
    try:
        n.to_bytes(1)
    except OverflowError:
        pass  # raised when you pack it into one byte
    # endregion


def check_floats():
    # region floats
    total = 0.1 + 0.2
    assert total != 0.3  # it's 0.30000000000000004
    assert math.isclose(total, 0.3)
    # endregion


# region cents
def split(cents: int, people: int) -> list[int]:
    """Split a bill without losing a cent."""
    share, left = divmod(cents, people)
    return [share + (i < left) for i in range(people)]


# endregion


def check_cents():
    assert split(1000, 3) == [334, 333, 333]


def check_decimal():
    # region decimal
    price = Decimal("19.99")  # from text, never from a float
    tax = (price * Decimal("0.0825")).quantize(Decimal("0.01"), ROUND_HALF_UP)
    assert str(tax) == "1.65"
    assert str(price + tax) == "21.64"
    # endregion


def check_rounding():
    assert [round(x) for x in (0.5, 1.5, 2.5, -2.5)] == [0, 2, 2, -2]


def check_ids():
    # region ids
    order = {"id": str(9007199254740993)}
    assert json.dumps(order) == '{"id": "9007199254740993"}'
    # endregion
    assert float(9007199254740993) == 9007199254740992

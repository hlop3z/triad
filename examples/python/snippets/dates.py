import time
from datetime import UTC, datetime, timedelta
from zoneinfo import ZoneInfo


def check_now():
    # region now
    now = datetime.now(UTC)

    start = time.monotonic()
    # ... work ...
    seconds = time.monotonic() - start
    # endregion
    assert now.tzinfo is UTC
    assert seconds >= 0


def check_parse():
    # region parse
    at = datetime.fromisoformat("2026-03-01T14:30:00Z")
    day = datetime.strptime("01/03/2026", "%d/%m/%Y").date()
    # endregion
    assert at == datetime(2026, 3, 1, 14, 30, tzinfo=UTC)
    assert day == at.date()
    # region format
    assert at.isoformat() == "2026-03-01T14:30:00+00:00"
    assert f"{at:%d %b %Y, %H:%M}" == "01 Mar 2026, 14:30"
    # endregion
    # region zone
    local = at.astimezone(ZoneInfo("America/New_York"))
    assert f"{local:%H:%M}" == "09:30"
    assert local == at  # the same moment
    # endregion
    # region math
    end = at + timedelta(minutes=90)
    assert end > at
    assert end - at == timedelta(hours=1.5)
    assert (end - at).total_seconds() == 5400
    # endregion


def check_tomorrow():
    # region tomorrow
    # Clocks in New York go forward on 8 March 2026.
    new_york = ZoneInfo("America/New_York")
    today = datetime(2026, 3, 7, 9, 0, tzinfo=new_york)

    tomorrow = today + timedelta(days=1)
    assert f"{tomorrow:%d %H:%M}" == "08 09:00"

    # Even timedelta(hours=24) gives 09:00. For real hours, go through UTC.
    later = (today.astimezone(UTC) + timedelta(hours=24)).astimezone(new_york)
    assert f"{later:%d %H:%M}" == "08 10:00"
    # endregion
    assert today + timedelta(hours=24) == tomorrow
    assert tomorrow - today == timedelta(hours=24)  # really 23


def check_naive():
    try:
        _ = datetime(2026, 1, 1) < datetime.now(UTC)
    except TypeError:
        return
    raise AssertionError

use std::time::{Duration, Instant};

use jiff::{
    SignedDuration, Timestamp, ToSpan,
    civil::{Date, date},
};

#[test]
fn now() {
    // region now
    let now = Timestamp::now(); // always UTC

    let start = Instant::now();
    // ... work ...
    let elapsed = start.elapsed();
    // endregion
    assert!(now > Timestamp::UNIX_EPOCH);
    assert!(elapsed >= Duration::ZERO);
}

#[test]
fn parse() -> Result<(), jiff::Error> {
    // region parse
    let at: Timestamp = "2026-03-01T14:30:00Z".parse()?;
    let day = Date::strptime("%d/%m/%Y", "01/03/2026")?;
    // endregion
    assert_eq!(day, date(2026, 3, 1));

    // region format
    assert_eq!(at.to_string(), "2026-03-01T14:30:00Z");
    assert_eq!(at.strftime("%d %b %Y, %H:%M").to_string(), "01 Mar 2026, 14:30");
    // endregion

    // region zone
    let local = at.in_tz("America/New_York")?;
    assert_eq!(local.strftime("%H:%M").to_string(), "09:30");
    assert_eq!(local.timestamp(), at); // the same moment
    // endregion

    // region math
    let end = at + 90.minutes();
    assert!(end > at);
    assert_eq!(end.duration_since(at), SignedDuration::from_mins(90));
    assert_eq!(end.duration_since(at).as_secs(), 5400);
    // endregion
    Ok(())
}

#[test]
fn tomorrow() -> Result<(), jiff::Error> {
    // region tomorrow
    // Clocks in New York go forward on 8 March 2026.
    let today = date(2026, 3, 7).at(9, 0, 0, 0).in_tz("America/New_York")?;

    let tomorrow = &today + 1.day();
    assert_eq!(tomorrow.strftime("%d %H:%M").to_string(), "08 09:00");

    let later = &today + 24.hours();
    assert_eq!(later.strftime("%d %H:%M").to_string(), "08 10:00");
    // endregion
    assert_eq!(date(2026, 1, 31) + 1.month(), date(2026, 2, 28));
    Ok(())
}

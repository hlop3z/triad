use rust_decimal::{Decimal, RoundingStrategy};
use serde::{Serialize, Serializer};

#[test]
fn overflow() {
    // region overflow
    let biggest = i64::MAX;
    assert_eq!(biggest.checked_add(1), None); // tells you
    assert_eq!(biggest.saturating_add(1), i64::MAX); // stops at the limit
    assert_eq!(biggest.wrapping_add(1), i64::MIN); // wraps around
    // endregion
}

#[test]
fn narrow() {
    // region narrow
    let n: i32 = 300;
    assert_eq!(n as u8, 44); // the extra bits are dropped
    assert!(u8::try_from(n).is_err()); // prefer this
    // endregion
    assert_eq!(300.7_f64 as u8, 255);
}

#[test]
fn floats() {
    // region floats
    let total: f64 = 0.1 + 0.2;
    assert!(total != 0.3);
    assert!((total - 0.3).abs() < 1e-9);
    // endregion
}

// region cents
/// Splits a bill without losing a cent.
fn split(cents: u64, people: u64) -> Vec<u64> {
    let (share, left) = (cents / people, cents % people);
    (0..people).map(|i| share + u64::from(i < left)).collect()
}
// endregion

#[test]
fn cents() {
    assert_eq!(split(1000, 3), [334, 333, 333]);
}

#[test]
fn decimal() -> Result<(), rust_decimal::Error> {
    // region decimal
    let price: Decimal = "19.99".parse()?;
    let rate: Decimal = "0.0825".parse()?;
    let tax = (price * rate)
        .round_dp_with_strategy(2, RoundingStrategy::MidpointAwayFromZero);
    assert_eq!(tax.to_string(), "1.65");
    assert_eq!((price + tax).to_string(), "21.64");
    // endregion
    let half: Decimal = "2.5".parse()?;
    assert_eq!(half.round().to_string(), "2");
    Ok(())
}

#[test]
fn rounding() {
    assert_eq!((2.5_f64.round(), (-2.5_f64).round()), (3.0, -3.0));
    assert_eq!(2.5_f64.round_ties_even(), 2.0);
    assert_eq!(-2.9_f64 as i32, -2);
}

#[test]
fn ids() -> Result<(), serde_json::Error> {
    // region ids
    fn as_text<S: Serializer>(id: &i64, out: S) -> Result<S::Ok, S::Error> {
        out.collect_str(id)
    }

    #[derive(Serialize)]
    struct Order {
        #[serde(serialize_with = "as_text")]
        id: i64,
    }

    let text = serde_json::to_string(&Order { id: 9007199254740993 })?;
    assert_eq!(text, r#"{"id":"9007199254740993"}"#);
    // endregion
    Ok(())
}

// region code
pub trait Rates {
    fn per_kilo(&self, country: &str) -> u32;
}

#[derive(Debug, PartialEq, thiserror::Error)]
#[error("weight must be positive")]
pub struct NoWeight;

/// The shipping price in cents. Orders of 20 kg or more get 10% off.
pub fn quote(rates: &impl Rates, country: &str, kilos: u32) -> Result<u32, NoWeight> {
    if kilos == 0 {
        return Err(NoWeight);
    }
    let price = rates.per_kilo(country) * kilos;
    Ok(if kilos >= 20 { price * 9 / 10 } else { price })
}
// endregion

// region test
#[cfg(test)]
mod tests {
    use super::*;
    use std::cell::RefCell;

    #[derive(Default)]
    struct FakeRates {
        asked: RefCell<Vec<String>>, // lets a `&self` method record calls
    }

    impl Rates for FakeRates {
        fn per_kilo(&self, country: &str) -> u32 {
            self.asked.borrow_mut().push(country.to_string());
            100
        }
    }

    #[test]
    fn price() {
        let cases = [
            ("one kilo", 1, 100),
            ("just under the discount", 19, 1900),
            ("discount starts", 20, 1800),
        ];
        for (name, kilos, want) in cases {
            assert_eq!(quote(&FakeRates::default(), "PT", kilos), Ok(want), "{name}");
        }
    }

    #[test]
    fn asks_for_the_right_country() {
        let rates = FakeRates::default();
        quote(&rates, "PT", 1).unwrap();
        assert_eq!(*rates.asked.borrow(), ["PT"]);
    }

    #[test]
    fn rejects_a_weight_of_zero() {
        assert_eq!(quote(&FakeRates::default(), "PT", 0), Err(NoWeight));
    }
}
// endregion

#[test]
fn variables() {
    // region variables
    const MAX_USERS: u32 = 100; // fixed at compile time
    let name = "Ada"; // the type is inferred; the value can't change
    let mut count = 0; // `mut` allows changes
    count += 1;
    // endregion
    assert_eq!((MAX_USERS, name, count), (100, "Ada", 1));
}

#[test]
fn strings() {
    // region strings
    let name = "José";
    let greeting = format!("Hi, {name}!");
    assert_eq!(name.len(), 5); // bytes
    assert_eq!(name.chars().count(), 4); // characters
    assert_eq!(name.chars().nth(3), Some('é')); // name[3] doesn't compile
    assert_eq!("a,b".split(',').collect::<Vec<_>>(), ["a", "b"]);
    // endregion
    assert_eq!(greeting, "Hi, José!");
}

#[test]
fn convert() -> Result<(), std::num::ParseIntError> {
    // region convert
    let n: i32 = "42".parse()?;
    let text = n.to_string();
    let ratio = f64::from(n) / 5.0; // 8.4
    let whole = n / 5; // 8: i32 / i32 gives an i32
    // endregion
    assert_eq!((text.as_str(), ratio, whole), ("42", 8.4, 8));
    Ok(())
}

#[test]
fn control() {
    let n = 7;
    // region control
    let size = if n > 5 { "big" } else { "small" }; // `if` gives a value

    let mut total = 0;
    for i in 0..3 {
        total += i;
    }

    while total < 10 {
        total += 1;
    }
    // endregion
    assert_eq!((size, total), ("big", 10));
}

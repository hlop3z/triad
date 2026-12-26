// region types
enum Payment {
    Card { last4: String },
    Transfer { bank: String, days: u32 },
}

fn describe(payment: &Payment) -> String {
    match payment {
        Payment::Card { last4 } => format!("card ending {last4}"),
        Payment::Transfer { bank, days } if *days > 1 => {
            format!("{bank}, arrives in {days} days")
        }
        Payment::Transfer { bank, .. } => format!("{bank}, arrives tomorrow"),
    } // leave out a variant and this doesn't compile
}
// endregion

// region command
fn run(text: &str) -> String {
    let args: Vec<&str> = text.split_whitespace().collect();
    match args.as_slice() {
        ["quit"] => "bye".to_string(),
        ["move", x, y] => format!("to {x},{y}"),
        _ => "unknown command".to_string(),
    }
}
// endregion

#[test]
fn branching() {
    let transfer = |days| Payment::Transfer { bank: "ACME".into(), days };
    assert_eq!(describe(&Payment::Card { last4: "4242".into() }), "card ending 4242");
    assert_eq!(describe(&transfer(3)), "ACME, arrives in 3 days");
    assert_eq!(describe(&transfer(1)), "ACME, arrives tomorrow");
    assert_eq!(
        ["quit", "move 3 4", "move 3"].map(run),
        ["bye", "to 3,4", "unknown command"]
    );
}

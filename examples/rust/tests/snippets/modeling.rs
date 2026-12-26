// region model
struct Item {
    name: String,
    cents: u32,
    quantity: u32,
}

struct Order {
    items: Vec<Item>,
}

impl Order {
    fn total(&self) -> u32 {
        self.items.iter().map(|item| item.cents * item.quantity).sum()
    }
}
// endregion

// region variants
enum Payment {
    Card { last4: String },
    Cash,
}
// endregion

// region reuse
struct User {
    name: String,
}

impl User {
    fn greeting(&self) -> String {
        format!("Hi, {}", self.name)
    }
}

struct Admin {
    user: User, // an Admin has a User: call admin.user.greeting()
    level: u8,
}
// endregion

#[test]
fn modeling() {
    let item =
        |name: &str, cents, quantity| Item { name: name.into(), cents, quantity };
    let order = Order { items: vec![item("pen", 150, 2), item("book", 900, 1)] };
    assert_eq!(order.total(), 1200);
    assert_eq!(order.items[0].name, "pen");
    let digits = |payment| match payment {
        Payment::Card { last4 } => last4.len(),
        Payment::Cash => 0,
    };
    assert_eq!(digits(Payment::Card { last4: "4242".into() }), 4);
    assert_eq!(digits(Payment::Cash), 0);
    let admin = Admin { user: User { name: "Ada".into() }, level: 1 };
    assert_eq!((admin.user.greeting().as_str(), admin.level), ("Hi, Ada", 1));
}

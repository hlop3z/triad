struct User {
    name: String,
    active: bool,
}

// region pipeline
fn active_names(users: &[User]) -> Vec<String> {
    let mut names: Vec<String> = users
        .iter()
        .filter(|user| user.active)
        .map(|user| user.name.to_uppercase())
        .collect();
    names.sort();
    names
}
// endregion

// region lazy
fn countdown(start: u32) -> impl Iterator<Item = u32> {
    (1..=start).rev()
}

// When no adapter fits, supply the next item yourself.
fn halves(start: u32) -> impl Iterator<Item = u32> {
    std::iter::successors(Some(start), |n| (*n > 1).then_some(n / 2))
}
// endregion

#[test]
fn iteration() {
    let user = |name: &str, active| User { name: name.into(), active };
    assert_eq!(
        active_names(&[user("Lin", true), user("Bob", false), user("Ada", true)]),
        ["ADA", "LIN"]
    );
    assert_eq!(countdown(3).collect::<Vec<_>>(), [3, 2, 1]);
    assert_eq!(halves(8).collect::<Vec<_>>(), [8, 4, 2, 1]);
    let (names, mut seen) = (["Ada", "Lin"], Vec::new());
    // region index
    for (i, name) in names.iter().enumerate() {
        seen.push(format!("{i}: {name}"));
    }
    // endregion
    assert_eq!(seen, ["0: Ada", "1: Lin"]);
}

#[test]
fn borrow_or_move() {
    // region modes
    let mut names = vec!["ada".to_string()];
    for name in &names {
        println!("{name}"); // borrows each item
    }
    for name in &mut names {
        name.push('!'); // changes each item in place
    }
    for name in names {
        drop(name); // takes each item; `names` is gone afterwards
    }
    // endregion
}

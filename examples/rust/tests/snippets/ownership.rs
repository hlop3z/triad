use std::rc::Rc;

// region move
fn archive(report: String) -> usize {
    report.len()
} // report is freed here

#[test]
fn moving() {
    let report = String::from("Q3");
    archive(report);
    // println!("{report}"); // error[E0382]: borrow of moved value
}
// endregion

// region borrow
fn count_words(report: &str) -> usize {
    report.split_whitespace().count()
}

#[test]
fn borrowing() {
    let report = String::from("sales are up");
    assert_eq!(count_words(&report), 3);
    assert_eq!(report, "sales are up"); // still ours
}
// endregion

#[test]
fn rule() {
    // region rule
    let mut names = vec!["Ada".to_string()];
    let first = &names[0];
    // names.push("Lin".into()); // error[E0502]: `first` still points into names
    println!("{first}"); // last use of `first`, so the borrow ends here
    names.push("Lin".into()); // fine
    // endregion
    assert_eq!(names.len(), 2);
}

// region lifetime
fn longest<'a>(a: &'a str, b: &'a str) -> &'a str {
    if a.len() >= b.len() { a } else { b }
}
// endregion

#[test]
fn lifetimes() {
    assert_eq!(longest("go", "rust"), "rust");
}

#[test]
fn shared() {
    // region shared
    let config = Rc::new("debug".to_string());
    let for_logger = Rc::clone(&config); // another owner, not another string
    assert_eq!(Rc::strong_count(&config), 2);
    // endregion
    assert_eq!(*for_logger, "debug");
}

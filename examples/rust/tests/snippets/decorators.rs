use std::time::Instant;

// region wrap
fn timed<T>(name: &str, f: impl FnOnce() -> T) -> T {
    let start = Instant::now();
    let result = f();
    println!("{name} took {:?}", start.elapsed());
    result
}

fn load_report() -> String {
    timed("load_report", || "report".to_string())
}
// endregion

#[test]
fn decorators() {
    assert_eq!(load_report(), "report");
}

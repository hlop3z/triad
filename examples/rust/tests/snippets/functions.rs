// region options
struct Options {
    port: u16,
    tls: bool,
}

impl Default for Options {
    fn default() -> Self {
        Self { port: 5432, tls: true }
    }
}

fn connect(host: &str, options: Options) -> String {
    format!("{host}:{} tls={}", options.port, options.tls)
}
// endregion

// region variadic
fn add(nums: &[i32]) -> i32 {
    nums.iter().sum() // no variadic functions: take a slice
}
// endregion

// region closure
fn counter() -> impl FnMut() -> u32 {
    let mut count = 0;
    move || {
        count += 1;
        count
    }
}
// endregion

#[test]
fn functions() {
    // region call
    let text = connect("db", Options { tls: false, ..Default::default() });
    assert_eq!(text, "db:5432 tls=false");
    // endregion
    // region spread
    let nums = vec![1, 2, 3];
    assert_eq!(add(&nums), 6);
    // endregion
    let mut tick = counter();
    assert_eq!((tick(), tick()), (1, 2));
}

use std::sync::LazyLock;

use regex::Regex;

#[test]
fn search() {
    // region search
    let path = "  /users/42.json ";
    let path = path.trim();
    assert!(path.starts_with("/users/"));
    assert!(path.ends_with(".json"));
    assert!(path.contains("42"));
    assert_eq!(path.find("42"), Some(7)); // None when it isn't there
    assert_eq!(path.strip_prefix("/users/"), Some("42.json"));
    assert_eq!(path.replace("users", "people"), "/people/42.json");
    assert_eq!(path.to_uppercase(), "/USERS/42.JSON");
    // endregion
}

#[test]
fn split() {
    // region split
    assert_eq!("host=a=b".split_once('='), Some(("host", "a=b")));
    let words: Vec<&str> = " a  b ".split_whitespace().collect();
    assert_eq!(words, ["a", "b"]);
    let lines: Vec<&str> = "a\nb\n".lines().collect();
    assert_eq!(lines, ["a", "b"]);
    assert_eq!(["a", "b"].join(", "), "a, b");
    // endregion
}

#[test]
fn format() {
    // region format
    let (price, count, name) = (1234.5678, 42, "Ada");
    assert_eq!(format!("{price:.2}"), "1234.57");
    assert_eq!(format!("{count:05}"), "00042");
    assert_eq!(format!("{count:x}"), "2a");
    assert_eq!(format!("{name:<6}|"), "Ada   |");
    assert_eq!(format!("{name:>6}|"), "   Ada|");
    // 1,234,567 needs a crate, such as num-format
    // endregion
}

#[test]
fn debug() {
    // region debug
    #[derive(Debug)] // `{}` needs Display, which you write yourself
    struct User {
        name: String,
        age: u32,
    }

    let user = User { name: "Ada".into(), age: 36 };
    assert_eq!(format!("{user:?}"), r#"User { name: "Ada", age: 36 }"#);
    println!("{user:#?}"); // one field per line
    dbg!(&user.age); // prints the file, line, expression and value
    assert_eq!(format!("{:?}", user.name), r#""Ada""#);
    // endregion
}

// region regex
static ENTRY: LazyLock<Regex> =
    LazyLock::new(|| Regex::new(r"(?<level>[A-Z]+) id=(?<id>\d+)").unwrap());

fn parse(line: &str) -> Option<(&str, &str)> {
    let m = ENTRY.captures(line)?; // None when nothing matches
    Some((m.name("level")?.as_str(), m.name("id")?.as_str()))
}

static DIGITS: LazyLock<Regex> = LazyLock::new(|| Regex::new(r"\d+").unwrap());

fn hide(text: &str) -> String {
    DIGITS.replace_all(text, "#").into_owned()
}
// endregion

#[test]
fn regex() {
    assert_eq!(parse("12:00 WARN id=42"), Some(("WARN", "42")));
    assert_eq!(parse("nothing"), None);
    assert_eq!(hide("a1 b22"), "a# b#");
}

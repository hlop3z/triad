use std::collections::HashMap;

#[test]
fn default() {
    let settings = HashMap::from([("retries", 0)]);
    // region default
    let retries = settings.get("retries").copied().unwrap_or(3); // 0: the key exists
    let timeout = settings.get("timeout").copied().unwrap_or(30); // 30: it doesn't
    // endregion
    assert_eq!((retries, timeout), (0, 30));
}

// region field
struct User {
    name: String,
    nickname: Option<String>,
}

fn display_name(user: &User) -> &str {
    user.nickname.as_deref().unwrap_or(&user.name)
}
// endregion

// region chain
fn initial(user: Option<&User>) -> Option<char> {
    let nickname = user?.nickname.as_ref()?; // `?` returns None early
    nickname.chars().next()
}
// endregion

#[test]
fn field() {
    let mut user = User { name: "Ada".into(), nickname: None };
    assert_eq!(display_name(&user), "Ada");
    assert_eq!(initial(Some(&user)), None);
    user.nickname = Some("Countess".into());
    assert_eq!(display_name(&user), "Countess");
    assert_eq!(initial(Some(&user)), Some('C'));
    assert_eq!(initial(None), None);
}

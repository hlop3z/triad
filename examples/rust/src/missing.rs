pub struct User {
    pub name: String,
}

pub fn find_user(id: u64) -> Option<User> {
    (id == 1).then(|| User { name: "Ada".into() })
}

pub fn greet(id: u64) {
    // region use
    if let Some(user) = find_user(id) {
        println!("{}", user.name);
    }
    // endregion
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn absence_is_none() {
        assert_eq!(find_user(1).map(|user| user.name).as_deref(), Some("Ada"));
        assert!(find_user(2).is_none());
        greet(1);
        greet(2);
    }
}

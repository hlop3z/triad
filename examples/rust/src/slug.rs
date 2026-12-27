//! Makes URL parts from titles.

// region doc
/// Turns a title into the last part of a URL.
///
/// ```
/// use triad_examples::slug::slugify;
///
/// assert_eq!(slugify("Hello  World"), "hello-world");
/// ```
pub fn slugify(title: &str) -> String {
    title.to_lowercase().split_whitespace().collect::<Vec<_>>().join("-")
}
// endregion

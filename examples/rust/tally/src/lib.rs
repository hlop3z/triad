// region code
//! The logic. It knows nothing about files, arguments or printing.

use std::{cmp::Reverse, collections::HashMap};

/// The most common words, most frequent first.
pub fn top_words(text: &str, limit: usize) -> Vec<(String, usize)> {
    let mut counts: HashMap<String, usize> = HashMap::new();
    for word in text.split_whitespace() {
        *counts.entry(word.to_lowercase()).or_default() += 1;
    }
    let mut words: Vec<_> = counts.into_iter().collect();
    words.sort_by_key(|(word, count)| (Reverse(*count), word.clone()));
    words.truncate(limit);
    words
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn counts() {
        assert_eq!(
            top_words("b a\nB c\n", 2),
            [("b".to_string(), 2), ("a".to_string(), 1)]
        );
    }
}

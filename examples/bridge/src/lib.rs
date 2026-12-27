// region rust
use pyo3::{exceptions::PyValueError, prelude::*};

// Plain Rust. It knows nothing about Python.
fn distance(a: &str, b: &[char]) -> usize {
    let mut row: Vec<usize> = (0..=b.len()).collect();
    for (i, x) in a.chars().enumerate() {
        let mut corner = row[0];
        row[0] = i + 1;
        for (j, y) in b.iter().enumerate() {
            let change = corner + usize::from(x != *y);
            corner = row[j + 1];
            row[j + 1] = change.min(corner + 1).min(row[j] + 1);
        }
    }
    row[b.len()]
}

/// The Python module. Its name must match the one in Cargo.toml.
#[pymodule]
mod closest {
    use super::*;

    /// Return the most similar option, and how many edits away it is.
    #[pyfunction]
    fn closest(
        py: Python<'_>,
        word: &str,
        options: Vec<String>,
    ) -> PyResult<(String, usize)> {
        let word: Vec<char> = word.chars().collect();
        // Let other Python threads run while Rust works.
        py.detach(|| {
            options
                .into_iter()
                .map(|option| {
                    let edits = distance(&option, &word);
                    (option, edits)
                })
                .min_by_key(|(_, edits)| *edits)
        })
        .ok_or_else(|| PyValueError::new_err("options is empty"))
    }
}
// endregion

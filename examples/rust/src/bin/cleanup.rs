// region program
use std::{
    io::{self, Write},
    path::Path,
};

use tempfile::NamedTempFile;

/// Writes a whole new version of path, or leaves the old one alone.
fn replace_file(
    path: &Path,
    write: impl FnOnce(&mut NamedTempFile) -> io::Result<()>,
) -> io::Result<()> {
    let folder = match path.parent() {
        Some(parent) if !parent.as_os_str().is_empty() => parent,
        _ => Path::new("."),
    };
    // If we return early, dropping this deletes the temporary file.
    let mut file = NamedTempFile::new_in(folder)?;
    write(&mut file)?;
    file.as_file().sync_all()?;
    file.persist(path)?; // readers see the old file or the new one
    Ok(())
}

fn main() -> io::Result<()> {
    replace_file(Path::new("settings.txt"), |file| writeln!(file, "theme=dark"))
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn replaces_or_leaves_alone() {
        let dir = tempfile::tempdir().unwrap();
        let path = dir.path().join("settings.txt");
        replace_file(&path, |file| write!(file, "new")).unwrap();
        let failed = replace_file(&path, |file| {
            write!(file, "half")?;
            Err(io::Error::other("boom"))
        });
        assert!(failed.is_err());
        assert_eq!(std::fs::read_to_string(&path).unwrap(), "new");
        assert_eq!(std::fs::read_dir(dir.path()).unwrap().count(), 1);
    }
}

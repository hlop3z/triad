use std::{
    fs::File,
    io::{self, BufRead, BufReader},
    num::{NonZeroU16, ParseIntError},
    path::Path,
};

// region fail
fn parse_port(text: &str) -> Result<NonZeroU16, ParseIntError> {
    text.parse() // the type already rules out 0 and 65536
}
// endregion

// region behavior
trait Notifier {
    fn send(&self, text: &str) -> String;
}

struct Email;

impl Notifier for Email {
    fn send(&self, text: &str) -> String {
        format!("email: {text}")
    }
}

fn alert(notifier: &impl Notifier) -> String {
    notifier.send("disk full")
}
// endregion

// region change
#[derive(Default)]
struct Post {
    tags: Vec<String>,
}

// called as add_tag(&mut post, "rust")
fn add_tag(post: &mut Post, tag: &str) {
    post.tags.push(tag.to_string());
}
// endregion

async fn fetch_user() -> io::Result<String> {
    Ok("Ada".into())
}

async fn fetch_orders() -> io::Result<u32> {
    Ok(3)
}

// region together
async fn load() -> io::Result<(String, u32)> {
    tokio::try_join!(fetch_user(), fetch_orders())
}
// endregion

// region cleanup
fn first_line(path: &Path) -> io::Result<String> {
    let mut reader = BufReader::new(File::open(path)?);
    let mut line = String::new();
    reader.read_line(&mut line)?;
    Ok(line.trim_end().to_string())
} // reader goes out of scope, so the file closes
// endregion

#[tokio::test]
async fn think() {
    assert_eq!(parse_port("80").unwrap().get(), 80);
    for bad in ["x", "0", "65536"] {
        assert!(parse_port(bad).is_err(), "{bad}");
    }
    assert_eq!(alert(&Email), "email: disk full");
    let mut post = Post::default();
    add_tag(&mut post, "rust");
    assert_eq!(post.tags, ["rust"]);
    assert_eq!(load().await.unwrap(), ("Ada".to_string(), 3));
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("a.txt");
    std::fs::write(&path, "one\ntwo\n").unwrap();
    assert_eq!(first_line(&path).unwrap(), "one");
}

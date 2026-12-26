// region program
use std::time::Duration;

use anyhow::bail;
use futures::{StreamExt, stream};

/// Runs work on every item. Results keep the order of the items.
async fn run_all<T, R, F>(items: Vec<T>, limit: usize, work: impl Fn(T) -> F) -> Vec<R>
where
    F: Future<Output = R>,
{
    stream::iter(items).map(work).buffered(limit).collect().await
}

async fn resize(name: &str) -> anyhow::Result<String> {
    tokio::time::sleep(Duration::from_millis(10)).await; // stands in for real work
    if name.ends_with(".txt") {
        bail!("{name} is not an image");
    }
    Ok(format!("small-{name}"))
}

#[tokio::main]
async fn main() {
    let names = vec!["a.png", "notes.txt", "b.png"];
    // Each result is Ok or Err, so one failure doesn't stop the others.
    for result in run_all(names, 2, resize).await {
        match result {
            Ok(name) => println!("{name}"),
            Err(err) => println!("error: {err}"),
        }
    }
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;
    use std::cell::Cell;

    #[tokio::test]
    async fn keeps_order_and_errors() {
        let results = run_all(vec!["a.png", "notes.txt", "b.png"], 2, resize).await;
        let text: Vec<_> =
            results.into_iter().map(|r| r.unwrap_or_else(|e| e.to_string())).collect();
        assert_eq!(text, ["small-a.png", "notes.txt is not an image", "small-b.png"]);
    }

    #[tokio::test]
    async fn respects_the_limit() {
        let (running, peak) = (Cell::new(0), Cell::new(0));
        run_all((0..10).collect(), 2, |_: i32| async {
            running.set(running.get() + 1);
            peak.set(peak.get().max(running.get()));
            tokio::time::sleep(Duration::from_millis(1)).await;
            running.set(running.get() - 1);
        })
        .await;
        assert_eq!(peak.get(), 2);
    }
}

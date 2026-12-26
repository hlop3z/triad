use std::{cell::Cell, error::Error, future::pending, io};

use triad_examples::errors::{Store, find_user, handle};

#[derive(Clone, Copy)]
enum Step {
    Found,
    Missing,
    Lost,
    Hang,
}

/// Plays back one step per call; the last step repeats.
struct FakeStore {
    steps: &'static [Step],
    calls: Cell<usize>,
}

impl FakeStore {
    fn new(steps: &'static [Step]) -> Self {
        Self {
            steps,
            calls: Cell::new(0),
        }
    }
}

impl Store for FakeStore {
    async fn fetch(&self, _id: u64) -> io::Result<Option<String>> {
        let step = self.steps[self.calls.get().min(self.steps.len() - 1)];
        self.calls.set(self.calls.get() + 1);
        match step {
            Step::Found => Ok(Some("Ada".into())),
            Step::Missing => Ok(None),
            Step::Lost => Err(io::ErrorKind::ConnectionReset.into()),
            Step::Hang => pending().await,
        }
    }
}

async fn check(steps: &'static [Step], status: u16, calls: usize) {
    let store = FakeStore::new(steps);
    assert_eq!(handle(&store, 42).await.0, status);
    assert_eq!(store.calls.get(), calls);
}

// `start_paused` uses a fake clock, so nothing really waits.
#[tokio::test(start_paused = true)]
async fn success_after_retry() {
    check(&[Step::Lost, Step::Found], 200, 2).await;
}

#[tokio::test(start_paused = true)]
async fn not_found_is_not_retried() {
    check(&[Step::Missing], 404, 1).await;
}

#[tokio::test(start_paused = true)]
async fn retries_run_out() {
    check(&[Step::Lost], 503, 3).await;
}

#[tokio::test(start_paused = true)]
async fn deadline() {
    check(&[Step::Hang], 503, 1).await;
}

#[tokio::test]
async fn cause_is_kept() {
    let err = find_user(&FakeStore::new(&[Step::Lost]), 42)
        .await
        .unwrap_err();
    assert!(err.source().is_some());
}

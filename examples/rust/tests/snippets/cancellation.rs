use std::{
    sync::{
        Arc,
        atomic::{AtomicBool, Ordering},
    },
    time::Duration,
};

use tokio::time::{sleep, timeout};

async fn slow() -> String {
    sleep(Duration::from_secs(60)).await;
    "done".to_string()
}

// region timeout
async fn fetch() -> String {
    match timeout(Duration::from_millis(50), slow()).await {
        Ok(text) => text,
        Err(_elapsed) => "too slow".to_string(), // `slow` was dropped, so it stopped
    }
}
// endregion

// region cooperate
struct CleanUp(Arc<AtomicBool>);

impl Drop for CleanUp {
    fn drop(&mut self) {
        self.0.store(true, Ordering::Relaxed);
    }
}

async fn worker(cleaned: Arc<AtomicBool>) {
    let _clean_up = CleanUp(cleaned); // dropped when the task is, at any .await
    loop {
        sleep(Duration::from_millis(10)).await;
    }
}

async fn stop_worker(cleaned: Arc<AtomicBool>) {
    let task = tokio::spawn(worker(cleaned));
    sleep(Duration::from_millis(20)).await;
    task.abort();
    let _ = task.await; // the error only says it was cancelled, which we asked for
}
// endregion

#[tokio::test(start_paused = true)]
async fn cancellation() {
    assert_eq!(fetch().await, "too slow");
    let cleaned = Arc::new(AtomicBool::new(false));
    stop_worker(cleaned.clone()).await;
    assert!(cleaned.load(Ordering::Relaxed));
}

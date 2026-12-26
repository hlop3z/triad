use std::{
    collections::HashMap,
    sync::{Mutex, PoisonError},
    thread,
};

// region counter
#[derive(Default)]
struct Counter {
    hits: Mutex<HashMap<String, u32>>, // the lock holds the data
}

impl Counter {
    fn add(&self, page: &str) {
        let mut hits = self.hits.lock().unwrap_or_else(PoisonError::into_inner);
        *hits.entry(page.to_string()).or_default() += 1;
    } // unlocked here

    fn get(&self, page: &str) -> u32 {
        let hits = self.hits.lock().unwrap_or_else(PoisonError::into_inner);
        hits.get(page).copied().unwrap_or_default()
    }
}
// endregion

// region use
fn count() -> u32 {
    let counter = Counter::default();
    thread::scope(|scope| {
        for _ in 0..50 {
            scope.spawn(|| counter.add("/"));
        }
    }); // waits for every thread
    counter.get("/")
}
// endregion

#[test]
fn shared() {
    assert_eq!(count(), 50);
}

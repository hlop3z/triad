use std::thread;

use tokio::sync::mpsc;

// region channel
async fn produce(numbers: mpsc::Sender<u32>) {
    for n in 0..3 {
        if numbers.send(n).await.is_err() {
            return; // the receiver has gone
        }
    }
} // dropping the sender closes the channel

async fn consume() -> u32 {
    let (sender, mut receiver) = mpsc::channel(1);
    tokio::spawn(produce(sender));

    let mut total = 0;
    while let Some(n) = receiver.recv().await {
        total += n;
    }
    total
}
// endregion

// region cpu
fn count_primes(limit: u32) -> usize {
    (2..limit).filter(|n| (2..*n).all(|d| n % d != 0)).count()
}

fn count_all(limits: &[u32]) -> Vec<usize> {
    thread::scope(|scope| {
        let threads: Vec<_> =
            limits.iter().map(|limit| scope.spawn(|| count_primes(*limit))).collect();
        threads
            .into_iter()
            .map(|thread| thread.join().expect("a worker panicked"))
            .collect()
    })
}
// endregion

#[tokio::test]
async fn concurrency() {
    assert_eq!(consume().await, 3);
    assert_eq!(count_all(&[10, 20]), [4, 8]);
}

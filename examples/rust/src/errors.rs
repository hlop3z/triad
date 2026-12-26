use std::{io, time::Duration};

use anyhow::Context;

// region define
#[derive(Debug, thiserror::Error)]
#[non_exhaustive] // new variants won't break callers
pub enum UserError {
    #[error("user {0} not found")]
    NotFound(u64),
    // The message leaves out the source, so reports don't print it twice.
    #[error("user store unavailable while fetching user {id}")]
    Unavailable { id: u64, source: io::Error },
}

// endregion

impl UserError {
    pub fn is_retryable(&self) -> bool {
        matches!(self, Self::Unavailable { .. })
    }
}

pub trait Store {
    fn fetch(&self, id: u64) -> impl Future<Output = io::Result<Option<String>>>;
}

// region translate
pub async fn find_user(store: &impl Store, id: u64) -> Result<String, UserError> {
    store
        .fetch(id)
        .await
        .map_err(|source| UserError::Unavailable { id, source })?
        .ok_or(UserError::NotFound(id))
}

// endregion

/// Application code: `anyhow` adds context, and the typed error stays inside.
pub async fn find_user_with_retry(
    store: &impl Store,
    id: u64,
    attempts: u32,
) -> anyhow::Result<String> {
    let retry = async {
        let mut attempt = 1;
        loop {
            match find_user(store, id).await {
                Err(e) if e.is_retryable() && attempt < attempts => {
                    let cap = 50 * 2u64.pow(attempt);
                    tokio::time::sleep(Duration::from_millis(fastrand::u64(0..cap)))
                        .await;
                    attempt += 1;
                }
                result => return result,
            }
        }
    };
    // One deadline for all attempts. On expiry the future is dropped.
    let name = tokio::time::timeout(Duration::from_secs(2), retry)
        .await
        .context("find user: deadline exceeded")?
        .context("find user")?;
    Ok(name)
}

// region boundary
/// The boundary: log once, and return a safe message.
pub async fn handle(store: &impl Store, id: u64) -> (u16, String) {
    let err = match find_user_with_retry(store, id, 3).await {
        Ok(name) => return (200, name),
        Err(err) => err,
    };
    if let Some(UserError::NotFound(_)) = err.downcast_ref() {
        return (404, "User not found.".into());
    }
    eprintln!("find user failed user_id={id} err={err:#}"); // use `tracing` in real code
    let temporary = err.is::<tokio::time::error::Elapsed>()
        || err.downcast_ref().is_some_and(UserError::is_retryable);
    if temporary {
        (503, "Please try again shortly.".into())
    } else {
        (500, "Something went wrong.".into())
    }
}
// endregion

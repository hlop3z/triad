// region program
use std::time::Duration;

use anyhow::Context;
use reqwest::{Client, StatusCode};
use serde::Deserialize;

#[derive(Debug, Deserialize)]
struct User {
    name: String,
}

async fn fetch_user(
    client: &Client,
    base_url: &str,
    id: u64,
) -> reqwest::Result<Option<User>> {
    let response = client.get(format!("{base_url}/users/{id}")).send().await?;
    if response.status() == StatusCode::NOT_FOUND {
        return Ok(None);
    }
    // send() doesn't fail for 4xx or 5xx, so ask it to.
    response.error_for_status()?.json().await.map(Some)
}

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    let client = Client::builder().timeout(Duration::from_secs(5)).build()?;
    let user = fetch_user(&client, "https://jsonplaceholder.typicode.com", 1)
        .await
        .context("fetch user 1")?;
    match user {
        Some(user) => println!("{}", user.name),
        None => println!("no such user"),
    }
    Ok(()) // an error here prints its causes and exits with 1
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;
    use axum::{Router, routing::get};

    #[tokio::test]
    async fn fetches() {
        let app = Router::new()
            .route("/users/1", get(|| async { r#"{"name":"Ada"}"# }))
            .route("/users/3", get(|| async { StatusCode::INTERNAL_SERVER_ERROR }))
            .route("/users/4", get(|| async { "not json" }))
            .route(
                "/users/5",
                get(|| async { std::future::pending::<String>().await }),
            );
        let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
        let url = format!("http://{}", listener.local_addr().unwrap());
        tokio::spawn(async { axum::serve(listener, app).await });
        let client =
            Client::builder().timeout(Duration::from_millis(300)).build().unwrap();

        assert_eq!(fetch_user(&client, &url, 1).await.unwrap().unwrap().name, "Ada");
        assert!(fetch_user(&client, &url, 2).await.unwrap().is_none());
        assert!(fetch_user(&client, &url, 3).await.unwrap_err().is_status());
        assert!(fetch_user(&client, &url, 4).await.unwrap_err().is_decode());
        assert!(fetch_user(&client, &url, 5).await.unwrap_err().is_timeout());
    }
}

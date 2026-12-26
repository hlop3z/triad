// region program
use std::sync::{Arc, Mutex, PoisonError};

use axum::{
    Json, Router,
    extract::{Path, State},
    http::StatusCode,
    response::{IntoResponse, Response},
    routing::{get, post},
};
use serde::{Deserialize, Serialize};
use serde_json::json;

#[derive(Deserialize)]
struct NewNote {
    text: String,
}

#[derive(Clone, Serialize)]
struct Note {
    id: usize,
    text: String,
}

type Notes = Arc<Mutex<Vec<Note>>>; // shared by every request

enum ApiError {
    NotFound,
    EmptyText,
}

impl IntoResponse for ApiError {
    fn into_response(self) -> Response {
        let (status, detail) = match self {
            Self::NotFound => (StatusCode::NOT_FOUND, "note not found"),
            Self::EmptyText => (StatusCode::UNPROCESSABLE_ENTITY, "text is required"),
        };
        (status, Json(json!({ "detail": detail }))).into_response()
    }
}

// Json(new) rejects a bad body before this function runs.
async fn create(
    State(notes): State<Notes>,
    Json(new): Json<NewNote>,
) -> Result<(StatusCode, Json<Note>), ApiError> {
    if new.text.is_empty() {
        return Err(ApiError::EmptyText);
    }
    let mut notes = notes.lock().unwrap_or_else(PoisonError::into_inner);
    let note = Note { id: notes.len() + 1, text: new.text };
    notes.push(note.clone());
    Ok((StatusCode::CREATED, Json(note)))
}

async fn read(
    State(notes): State<Notes>,
    Path(id): Path<usize>,
) -> Result<Json<Note>, ApiError> {
    let notes = notes.lock().unwrap_or_else(PoisonError::into_inner);
    notes.iter().find(|note| note.id == id).cloned().map(Json).ok_or(ApiError::NotFound)
}

fn app() -> Router {
    Router::new()
        .route("/notes", post(create))
        .route("/notes/{id}", get(read))
        .with_state(Notes::default())
}

#[tokio::main]
async fn main() -> std::io::Result<()> {
    let listener = tokio::net::TcpListener::bind("localhost:8000").await?;
    axum::serve(listener, app()).await
}
// endregion

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn api() {
        let listener = tokio::net::TcpListener::bind("127.0.0.1:0").await.unwrap();
        let url = format!("http://{}/notes", listener.local_addr().unwrap());
        tokio::spawn(async { axum::serve(listener, app()).await });
        let client = reqwest::Client::new();
        let post = |text| client.post(&url).json(&json!({ "text": text })).send();

        let created = post("hi").await.unwrap();
        assert_eq!(created.status(), 201);
        let note =
            reqwest::get(format!("{url}/1")).await.unwrap().text().await.unwrap();
        assert_eq!(note, r#"{"id":1,"text":"hi"}"#);
        assert_eq!(reqwest::get(format!("{url}/2")).await.unwrap().status(), 404);
        assert_eq!(post("").await.unwrap().status(), 422);
    }
}

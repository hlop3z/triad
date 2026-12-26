from itertools import count

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field


class NewNote(BaseModel):
    text: str = Field(min_length=1)


class Note(NewNote):
    id: int


def create_app() -> FastAPI:
    app = FastAPI()
    notes: dict[int, Note] = {}
    ids = count(1)

    @app.post("/notes", status_code=201)
    async def create(new: NewNote) -> Note:  # invalid input gets a 422 by itself
        note = Note(id=next(ids), text=new.text)
        notes[note.id] = note
        return note

    @app.get("/notes/{note_id}")
    async def read(note_id: int) -> Note:
        if note_id not in notes:
            raise HTTPException(404, "note not found")
        return notes[note_id]

    return app


# Run it with: fastapi dev json_api.py
app = create_app()

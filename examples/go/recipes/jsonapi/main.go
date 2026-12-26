package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type Note struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

type Server struct {
	mu    sync.Mutex // each request runs in its own goroutine
	notes []Note
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notes", s.create)
	mux.HandleFunc("GET /notes/{id}", s.read)
	return mux
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var note Note
	body := http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(body).Decode(&note); err != nil {
		writeError(w, http.StatusBadRequest, "body must be a JSON note")
		return
	}
	if note.Text == "" {
		writeError(w, http.StatusUnprocessableEntity, "text is required")
		return
	}
	s.mu.Lock()
	note.ID = len(s.notes) + 1
	s.notes = append(s.notes, note)
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, note)
}

func (s *Server) read(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "id must be a number")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if id < 1 || id > len(s.notes) {
		writeError(w, http.StatusNotFound, "note not found")
		return
	}
	writeJSON(w, http.StatusOK, s.notes[id-1])
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"detail": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err) // too late to change the status
	}
}

func main() {
	server := &http.Server{
		Addr:              "localhost:8000",
		Handler:           (&Server{}).routes(),
		ReadHeaderTimeout: 5 * time.Second, // there is no timeout by default
	}
	log.Fatal(server.ListenAndServe())
}

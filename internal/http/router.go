package httpx

import (
	"example.com/notes-docs/internal/http/handlers"
	"github.com/go-chi/chi/v5"
	"os"
)

func NewRouter(h *handlers.Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(BearerGuard(os.Getenv("API_TOKEN")))
	r.Post("/api/v1/notes", h.CreateNote)
	r.Get("/api/v1/notes", h.ListNotes)
	r.Get("/api/v1/notes/{id}", h.GetNote)
	r.Patch("/api/v1/notes/{id}", h.PatchNote)
	r.Delete("/api/v1/notes/{id}", h.DeleteNote)
	return r
}

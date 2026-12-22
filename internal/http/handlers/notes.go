package handlers

import (
	"encoding/json"
	"errors"
	"example.com/notes-docs/internal/core"
	"example.com/notes-docs/internal/core/service"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
	"strings"
)

type Handler struct{ Service *service.Service }

// @Summary Создать заметку
// @Tags notes
// @Accept json
// @Produce json
// @Param input body core.NoteCreate true "Новая заметка"
// @Success 201 {object} core.Note
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Failure 401 {object} map[string]string
// @Router /notes [post]
func (h *Handler) CreateNote(w http.ResponseWriter, r *http.Request) {
	var in core.NoteCreate
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeErr(w, 400, "invalid_json")
		return
	}
	n, e := h.Service.Create(in)
	if e != nil {
		serviceError(w, e)
		return
	}
	writeJSON(w, 201, n)
}

// @Summary Получить заметку
// @Tags notes
// @Produce json
// @Param id path int true "ID заметки"
// @Success 200 {object} core.Note
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Failure 401 {object} map[string]string
// @Router /notes/{id} [get]
func (h *Handler) GetNote(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if e != nil || id <= 0 {
		writeErr(w, 400, "invalid_id")
		return
	}
	n, e := h.Service.Get(id)
	if e != nil {
		serviceError(w, e)
		return
	}
	writeJSON(w, 200, n)
}

// @Summary Список заметок
// @Param page query int false "Номер страницы" default(1) minimum(1)
// @Param limit query int false "Размер страницы" default(20) minimum(1) maximum(100)
// @Param q query string false "Поиск по title"
// @Header 200 {integer} X-Total-Count "Всего совпадений"
// @Failure 400 {object} map[string]string
// @Tags notes
// @Produce json
// @Success 200 {array} core.Note
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Failure 401 {object} map[string]string
// @Router /notes [get]
func (h *Handler) ListNotes(w http.ResponseWriter, r *http.Request) {
	items, e := h.Service.List()
	if e != nil {
		serviceError(w, e)
		return
	}
	page, limit := 1, 20
	var err error
	if raw := r.URL.Query().Get("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil || page < 1 || page > 1000000 {
			writeErr(w, 400, "invalid_page")
			return
		}
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 100 {
			writeErr(w, 400, "invalid_limit")
			return
		}
	}
	q := strings.ToLower(r.URL.Query().Get("q"))
	filtered := make([]core.Note, 0)
	for _, n := range items {
		if strings.Contains(strings.ToLower(n.Title), q) {
			filtered = append(filtered, n)
		}
	}
	w.Header().Set("X-Total-Count", strconv.Itoa(len(filtered)))
	offset := (page - 1) * limit
	if offset >= len(filtered) {
		writeJSON(w, 200, []core.Note{})
		return
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	writeJSON(w, 200, filtered[offset:end])
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
func serviceError(w http.ResponseWriter, e error) {
	switch {
	case errors.Is(e, core.ErrNotFound):
		writeErr(w, 404, "not_found")
	case errors.Is(e, core.ErrInvalid):
		writeErr(w, 400, "invalid_note")
	default:
		writeErr(w, 500, "internal_error")
	}
}

// @Summary Частично обновить заметку
// @Tags notes
// @Accept json
// @Produce json
// @Param id path int true "ID заметки"
// @Param input body core.NoteUpdate true "Поля для изменения"
// @Success 200 {object} core.Note
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Failure 401 {object} map[string]string
// @Router /notes/{id} [patch]
func (h *Handler) PatchNote(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if e != nil || id <= 0 {
		writeErr(w, 400, "invalid_id")
		return
	}
	var in core.NoteUpdate
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		writeErr(w, 400, "invalid_json")
		return
	}
	n, e := h.Service.Patch(id, in)
	if e != nil {
		serviceError(w, e)
		return
	}
	writeJSON(w, 200, n)
}

// @Summary Удалить заметку
// @Tags notes
// @Param id path int true "ID заметки"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Failure 401 {object} map[string]string
// @Router /notes/{id} [delete]
func (h *Handler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if e != nil || id <= 0 {
		writeErr(w, 400, "invalid_id")
		return
	}
	if e = h.Service.Delete(id); e != nil {
		serviceError(w, e)
		return
	}
	w.WriteHeader(204)
}

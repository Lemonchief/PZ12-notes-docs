package httpx_test

import (
	"encoding/json"
	"example.com/notes-docs/internal/core"
	"example.com/notes-docs/internal/core/service"
	"example.com/notes-docs/internal/http"
	"example.com/notes-docs/internal/http/handlers"
	"example.com/notes-docs/internal/repo"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCRUD(t *testing.T) {
	t.Setenv("API_TOKEN", "test-token")
	r := httpx.NewRouter(&handlers.Handler{Service: service.New(repo.NewNoteRepoMem())})
	request := func(method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		q := httptest.NewRequest(method, path, strings.NewReader(body))
		q.Header.Set("Authorization", "Bearer test-token")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w
	}
	request("GET", "/api/v1/notes", "", 200)
	first := request("POST", "/api/v1/notes", `{"title":"Test","content":"One"}`, 201)
	var original core.Note
	if e := json.Unmarshal(first.Body.Bytes(), &original); e != nil {
		t.Fatal(e)
	}
	updated := request("PATCH", "/api/v1/notes/1", `{"content":"Two"}`, 200)
	var got core.Note
	if e := json.Unmarshal(updated.Body.Bytes(), &got); e != nil {
		t.Fatal(e)
	}
	if got.Title != "Test" || got.Content != "Two" || !got.CreatedAt.Equal(original.CreatedAt) || got.UpdatedAt == nil {
		t.Fatalf("PATCH: %+v", got)
	}
	request("GET", "/api/v1/notes/1", "", 200)
	request("DELETE", "/api/v1/notes/1", "", 204)
	request("GET", "/api/v1/notes/1", "", 404)
	request("POST", "/api/v1/notes", `{"title":" "}`, 400)
	request("GET", "/api/v1/notes/bad", "", 400)
	request("PATCH", "/api/v1/notes/99", `{}`, 404)
}

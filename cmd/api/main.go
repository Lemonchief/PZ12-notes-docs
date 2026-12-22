// @title Notes API
// @version 1.0
// @description REST API для заметок
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите Bearer и значение API_TOKEN через пробел
package main

import (
	_ "example.com/notes-docs/docs"
	"example.com/notes-docs/internal/core/service"
	"example.com/notes-docs/internal/http"
	"example.com/notes-docs/internal/http/handlers"
	"example.com/notes-docs/internal/repo"
	httpSwagger "github.com/swaggo/http-swagger"
	"log"
	"net/http"
	"os"
)

func main() {
	if os.Getenv("API_TOKEN") == "" {
		log.Fatal("API_TOKEN is required")
	}
	h := &handlers.Handler{Service: service.New(repo.NewNoteRepoMem())}
	r := httpx.NewRouter(h)
	r.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/index.html", http.StatusFound)
	})
	r.Get("/docs/*", httpSwagger.WrapHandler)
	r.Get("/redoc", httpx.Redoc)
	r.Get("/assets/redoc.js", httpx.RedocScript)
	r.Get("/openapi.yaml", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "api/openapi.yaml") })
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

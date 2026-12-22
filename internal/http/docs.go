package httpx

import (
	"crypto/subtle"
	_ "embed"
	"net/http"
	"strings"
)

//go:embed assets/redoc.standalone.js
var redoc []byte

func BearerGuard(token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/v1/") && (token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(401)
				w.Write([]byte(`{"error":"unauthorized"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
func Redoc(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`<!doctype html><html><head><meta charset="utf-8"><title>Notes API ReDoc</title></head><body><div id="redoc-container"></div><script type="module">import {init} from "/assets/redoc.js";init("/openapi.yaml",{disableTelemetry:true},document.getElementById("redoc-container"));</script></body></html>`))
}
func RedocScript(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript")
	w.Write(redoc)
}

package middleware

import (
    "fmt"
    "net/http"
)

// LoggingMiddleware логирует каждый HTTP-запрос
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Printf("[LOG] %s %s\n", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

package middleware

import (
    "os"
    "context"
    "net/http"
    "strings"

    "github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "userID"

var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Получаем заголовок Authorization
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
            http.Error(w, "Отсутствует токен", http.StatusUnauthorized)
            return
        }

        // Извлекаем сам токен
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")

        // Парсим и проверяем токен
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            // Убедимся, что используется ожидаемый метод подписи
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, jwt.ErrSignatureInvalid
            }
            return jwtSecret, nil
        })

        if err != nil || !token.Valid {
            http.Error(w, "Неверный токен", http.StatusUnauthorized)
            return
        }

        // Получаем claims и user_id
        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok || !token.Valid {
            http.Error(w, "Ошибка авторизации", http.StatusUnauthorized)
            return
        }

        userIDFloat, ok := claims["user_id"].(float64)
        if !ok {
            http.Error(w, "Плохой токен", http.StatusUnauthorized)
            return
        }

        // Добавляем user_id в контекст запроса
        ctx := context.WithValue(r.Context(), userIDKey, int(userIDFloat))
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// GetUserID извлекает userID из контекста
func GetUserID(r *http.Request) (int, bool) {
    id, ok := r.Context().Value(userIDKey).(int)
    return id, ok
}

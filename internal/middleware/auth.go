package middleware

import (
	"app_chat/pkg/auth"
	"app_chat/internal/handler"
	"context"
	"net/http"
	"strings"
	"encoding/json"
)

// contextKey is a custom type for context keys to avoid collisions
type contextKey string

const (
	// UserIDKey is the key for storing user ID in context
	UserIDKey contextKey = "userID"
	// UserEmailKey is the key for storing user email in context
	UserEmailKey contextKey = "userEmail"
	// UserNameKey is the key for storing username in context
	UserNameKey contextKey = "username"
)

// AuthMiddleware provides JWT authentication
type AuthMiddleware struct {
	jwtManager *auth.JWTManager
}

// NewAuthMiddleware creates a new auth middleware instance
func NewAuthMiddleware(jwtManager *auth.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

// RequireAuth is a middleware that requires valid JWT token
func (m *AuthMiddleware) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Реализовать проверку JWT токена
		// Шаги:
		// 1. Извлечь токен из заголовка Authorization (Bearer токен)
		// 2. Валидировать токен через jwtManager
		// 3. Обработать ошибки валидации (истек, невалидный и т.д.)
		// 4. Добавить данные пользователя в контекст (UserIDKey, UserEmailKey, UserNameKey)
		// 5. Передать управление следующему handler
		authHeader := ""

		// Извлекаем токен из заголовка Authorization
		authHeader = r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
		}

		// Валидировать токен через jwtManager
		token := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := m.jwtManager.ValidateToken(token)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
		}

		// Добавить данные пользователя в контекст (UserIDKey, UserEmailKey, UserNameKey)
		ctx := context.WithValue(r.Context(), string(UserIDKey), claims.UserID)
		ctx = context.WithValue(ctx, string(UserEmailKey), claims.Email)
		ctx = context.WithValue(ctx, string(UserNameKey), claims.Username)

		// Передать управление следующему handler
		next.ServeHTTP(w, r.WithContext(ctx))
		// next(w, r.WithContext(ctx))
	}
}

// OptionalAuth is a middleware that extracts JWT token if present, but doesn't require it
func (m *AuthMiddleware) OptionalAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO: Реализовать опциональную проверку JWT токена
		// Шаги:
		// 1. Попытаться извлечь токен из заголовка
		// 2. Если токен есть - валидировать его
		// 3. Если токен валидный - добавить данные в контекст
		// 4. Если токена нет или он невалидный - продолжить как анонимный
		// 5. В любом случае передать управление следующему handler

		is_ok := true
		authHeader := ""

		// Извлекаем токен из заголовка Authorization
		if is_ok {
			authHeader = r.Header.Get("Authorization")
			if authHeader == "" {
				is_ok = false
			}
		}

		if is_ok {
			if !strings.HasPrefix(authHeader, "Bearer ") {
				is_ok = false
			}
		}

		// Валидировать токен через jwtManager
		var claims *auth.Claims
		var err error

		if is_ok {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err = m.jwtManager.ValidateToken(token)
			if err != nil {
				is_ok = false
			}
		}

		if is_ok {
			// Добавить данные пользователя в контекст (UserIDKey, UserEmailKey, UserNameKey)
			ctx := context.WithValue(r.Context(), "UserIDKey", claims.UserID)
			ctx = context.WithValue(ctx, "UserEmailKey", claims.Email)
			ctx = context.WithValue(ctx, "UserNameKey", claims.Username)

			// Передать управление следующему handler
			next(w, r.WithContext(ctx))
		} else {
			next(w, r)
		}
	}
}

// extractToken извлекает JWT токен из заголовка Authorization
func extractToken(r *http.Request) string {
	// TODO: Извлечь JWT токен из заголовка Authorization
	// Формат: "Bearer <token>"
	token := ""

	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}

	return token
}

// GetUserIDFromContext извлекает ID пользователя из контекста
func GetUserIDFromContext(ctx context.Context) (int, bool) {
	// TODO: Извлечь userID из контекста (ключ UserIDKey)
	user_id, ok := ctx.Value("UserIDKey").(int)
	return user_id, ok
}

// GetUserEmailFromContext извлекает email пользователя из контекста
func GetUserEmailFromContext(ctx context.Context) (string, bool) {
	// TODO: Извлечь email из контекста (ключ UserEmailKey)
	email, ok := ctx.Value("UserEmailKey").(string)
	return email, ok
}

// GetUsernameFromContext извлекает username из контекста
func GetUsernameFromContext(ctx context.Context) (string, bool) {
	// TODO: Извлечь username из контекста (ключ UserNameKey)
	user_name, ok := ctx.Value("UserNameKey").(string)
	return user_name, ok
}

// writeJSONError отправляет ошибку в формате JSON
func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	// TODO: Отправить ошибку в формате JSON
	// Создать структуру ErrorResponse и отправить как JSON
	err := handler.ErrorResponse{
		 Message: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(err)
}

// Вспомогательные функции для упрощения использования middleware

// Chain позволяет объединить несколько middleware в цепочку
func Chain(handler http.HandlerFunc, middlewares ...func(http.HandlerFunc) http.HandlerFunc) http.HandlerFunc {
	// TODO: Реализовать объединение middleware в цепочку
	// Применить их в правильном порядке
	for _, f := range middlewares {
		handler = f(handler)
	}

	return handler
}

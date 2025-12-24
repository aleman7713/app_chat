package handler

import (
	"context"
	"net/http"
	"encoding/json"
	"app_chat/internal/model"
	"app_chat/internal/repository"
	"app_chat/internal/service"
)

type AuthHandler struct {
	userService *service.UserService
}

type ErrorResponse struct {
	Message string    `json:"message"`
}

func NewAuthHandler(userService *service.UserService) *AuthHandler {
	return &AuthHandler{
		userService: userService,
	}
}

// Register обрабатывает запрос на регистрацию нового пользователя
// POST /api/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать обработку регистрации
	// Шаги:
	// 1. Проверить метод запроса (должен быть POST)
	// 2. Декодировать JSON тело в UserCreateRequest
	// 3. Вызвать userService.Register
	// 4. Обработать ошибки (ErrUserAlreadyExists -> 409 Conflict)
	// 5. Вернуть JSON ответ с токеном (201 Created)
	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reg model.UserCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		writeError(w, "Неверный формат данных: " + err.Error(), http.StatusBadRequest)
		return
	}

	token, err := h.userService.Register(r.Context(), &reg)
	if err != nil {
		if err == repository.ErrUserExists {
			writeError(w, err.Error(), http.StatusConflict)
			return
		}

		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeOK(w, token, http.StatusCreated)
}

// Login обрабатывает запрос на вход пользователя
// POST /api/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать обработку входа
	// Шаги:
	// 1. Проверить метод запроса (должен быть POST)
	// 2. Декодировать JSON тело в UserLoginRequest
	// 3. Вызвать userService.Login
	// 4. Обработать ошибки (ErrInvalidCredentials -> 401 Unauthorized)
	// 5. Вернуть JSON ответ с токеном (200 OK)
	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reg model.UserLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		writeError(w, "Неверный формат данных: " + err.Error(), http.StatusBadRequest)
		return
	}

	token, err := h.userService.Login(r.Context(), &reg)
	if err != nil {
			if err == service.ErrInvalidCredentials {
			writeError(w, err.Error(), http.StatusUnauthorized)
			return
		}

		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeOK(w, token, http.StatusOK)
}

// GetProfile возвращает профиль текущего пользователя (опционально)
// Этот метод не используется в эталонной реализации
func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// TODO: Опционально - реализовать получение профиля
	// Этот эндпоинт не обязателен для базовой реализации

	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// writeError отправляет JSON ответ с ошибкой
func writeError(w http.ResponseWriter, message string, statusCode int) {
	// TODO: Реализовать отправку ошибки в формате JSON
	// Создать структуру ErrorResponse и отправить как JSON
	// http.Error(w, message, statusCode)

	err := ErrorResponse{Message: message}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(err)
}

func writeOK(w http.ResponseWriter, object any, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(object)	
}


// getUserIDFromContext извлекает ID пользователя из контекста
func getUserIDFromContext(ctx context.Context) (int, bool) {
	// TODO: Извлечь userID из контекста
	// Ключ устанавливается в auth middleware
	claims, ok := ctx.Value("userID").(int)
	return claims, ok
}

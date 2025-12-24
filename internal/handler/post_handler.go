package handler

import (
	"app_chat/internal/service"
	"app_chat/internal/model"
	"net/http"
	"encoding/json"
	"strconv"
	"github.com/go-chi/chi/v5"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler(postService *service.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

// Create обрабатывает создание нового поста
// POST /api/posts
// Требует аутентификации
func (h *PostHandler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать создание поста
	// Шаги:
	// 1. Проверить метод запроса (должен быть POST)
	// 2. Получить userID из контекста (установлен middleware)
	// 3. Декодировать JSON тело в PostCreateRequest
	// 4. Создать пост через postService.Create
	// 5. Вернуть созданный пост как JSON (201 Created)

	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		writeError(w, "Пользователь не авторизован", http.StatusUnauthorized)
		return
	}

	var reg model.PostCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		writeError(w, "Неверный формат данных: " + err.Error(), http.StatusBadRequest)
		return
	}

	post, err := h.postService.Create(r.Context(), userID, &reg)
	if err != nil {
		writePostError(err, w)
		return
	}

	writeOK(w, post, http.StatusCreated)
}

// GetByID возвращает пост по ID
// GET /api/posts/{id}
// Не требует аутентификации
func (h *PostHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать получение поста по ID
	// Шаги:
	// 1. Проверить метод запроса (должен быть GET)
	// 2. Извлечь ID из URL пути
	// 3. Получить пост через postService.GetByID
	// 4. Обработать ошибки (ErrPostNotFound -> 404)
	// 5. Вернуть пост как JSON (200 OK)

	if r.Method != http.MethodGet {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, ok := getPathInt(r, "id")
	if !ok {
		writeError(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	post, err := h.postService.GetByID(r.Context(), id)
	if err != nil {
		writePostError(err, w)
		return
	}

	writeOK(w, post, http.StatusOK)
}

func writePostError(err error, w http.ResponseWriter) {

	if err == service.ErrForbidden {
		writeError(w, err.Error(), http.StatusForbidden)
		return
	}
	if err == service.ErrPostNotFound {
		writeError(w, err.Error(), http.StatusNotFound)
		return
	}
	if err == service.ErrUnauthorized {
		writeError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	writeError(w, err.Error(), http.StatusInternalServerError)
}

func getQueryInt(r *http.Request, name string) (int, bool) {
	var value int
	var err error
	var strValue = ""

	// Проверяем все параметры запроса
	for key, values := range r.URL.Query() {
		if key == name {
			for _, value := range values {
				strValue = value
			}
		}		
	}


	if strValue = r.URL.Query().Get(name); strValue != "" {
		value, err = strconv.Atoi(strValue)
	}
	if (strValue != "") && (err == nil) {
		return value, true
	} else {
		return value, false
	}
}

// GetAll возвращает список постов с пагинацией
// GET /api/posts?limit=10&offset=0
// Не требует аутентификации
func (h *PostHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать получение списка постов
	// Шаги:
	// 1. Проверить метод запроса (должен быть GET)
	// 2. Извлечь параметры пагинации из query string
	// 3. Получить посты через postService.GetAll
	// 4. Создать ответ с метаданными пагинации
	// 5. Вернуть список постов как JSON (200 OK)

	if r.Method != http.MethodGet {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	limit, ok := getQueryInt(r, "limit")
	if !ok {
		writeError(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}
	offset, ok := getQueryInt(r, "offset")
	if !ok {
		writeError(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	posts, count, err := h.postService.GetAll(r.Context(), limit, offset)
	if err != nil {
		writePostError(err, w)
		return
	}


	type DataPost struct {
		Limit 	int 			`json:"limit"`
		Offset 	int 			`json:"offset"`
		Count 	int 			`json:"count"`
		Posts 	[]*model.Post 	`json:"posts"`
	}	

	data := DataPost{
		Limit: limit,
		Offset: offset,
		Count: count,
		Posts: posts,
	}

	writeOK(w, data, http.StatusOK)
}

// Update обновляет пост
// PUT /api/posts/{id}
// Требует аутентификации, может обновить только автор
func (h *PostHandler) Update(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать обновление поста
	// Шаги:
	// 1. Проверить метод запроса (должен быть PUT)
	// 2. Получить userID из контекста
	// 3. Извлечь ID поста из URL
	// 4. Декодировать JSON тело в PostUpdateRequest
	// 5. Обновить через postService.Update
	// 6. Обработать ошибки (404 для не найден, 403 для чужого поста)
	// 7. Вернуть обновленный пост как JSON (200 OK)

	if r.Method != http.MethodPut {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		writeError(w, "В контексте нет ID пользователя - userID", http.StatusUnauthorized)
		return
	}
	postID, ok := getPathInt(r, "id")
	if !ok {
		writeError(w, "Не удалось определить ID поста из URL - " + r.URL.Path, http.StatusBadRequest)
		return
	}

	var reg model.PostUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		writeError(w, "Неверный формат данных: " + err.Error(), http.StatusBadRequest)
		return
	}

	post, err := h.postService.Update(r.Context(), postID, userID, &reg)
	if err != nil {
		writePostError(err, w)
		return
	}

	writeOK(w, post, http.StatusOK)
}

// Delete удаляет пост
// DELETE /api/posts/{id}
// Требует аутентификации, может удалить только автор
func (h *PostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать удаление поста
	// Шаги:
	// 1. Проверить метод запроса (должен быть DELETE)
	// 2. Получить userID из контекста
	// 3. Извлечь ID поста из URL
	// 4. Удалить через postService.Delete
	// 5. Обработать ошибки (404 для не найден, 403 для чужого поста)
	// 6. Вернуть 204 No Content при успехе

	if r.Method != http.MethodDelete {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := getUserIDFromContext(r.Context())
	if !ok {
		writeError(w, "В контексте нет ID пользователя - userID", http.StatusUnauthorized)
		return
	}

	postID, ok := getPathInt(r, "id")
	if !ok {
		writeError(w, "Не удалось определить ID поста из URL - " + r.URL.Path, http.StatusBadRequest)
		return
	}

	err := h.postService.Delete(r.Context(), postID, userID)
	if err != nil {
		writePostError(err, w)
		return
	}

	w.WriteHeader(http.StatusNoContent)	
}

// GetByAuthor возвращает посты конкретного автора
// GET /api/posts/author/{authorID}?limit=10&offset=0
// Не требует аутентификации
func (h *PostHandler) GetByAuthor(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать получение постов автора
	// Шаги:
	// 1. Проверить метод запроса (должен быть GET)
	// 2. Извлечь ID автора из URL
	// 3. Извлечь параметры пагинации из query string
	// 4. Получить посты через postService.GetByAuthor
	// 5. Создать ответ с метаданными и списком постов
	// 6. Вернуть как JSON (200 OK)

	if r.Method != http.MethodGet {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authorID, ok := getPathInt(r, "id")
	if !ok {
		writeError(w, "Не удалось определить ID автора из URL - " + r.URL.Path, http.StatusBadRequest)
		return
	}

	limit, ok := getQueryInt(r, "limit")
	if !ok {
		writeError(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}
	offset, ok := getQueryInt(r, "offset")
	if !ok {
		writeError(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	posts, count, err := h.postService.GetByAuthor(r.Context(), authorID, limit, offset)
	if err != nil {
		writePostError(err, w)
		return
	}

	type DataPost struct {
		Limit 	int 			`json:"limit"`
		Offset 	int 			`json:"offset"`
		Count 	int 			`json:"count"`
		Posts 	[]*model.Post 	`json:"posts"`
	}	

	data := DataPost{
		Limit: limit,
		Offset: offset,
		Count: count,
		Posts: posts,
	}

	writeOK(w, data, http.StatusOK)
}

// extractIDFromPath извлекает ID из пути URL
func extractIDFromPath(path, prefix string) string {
	// TODO: Реализовать извлечение ID из пути
	// Пример: path = "/api/posts/123", prefix = "/api/posts/"
	// Должен вернуть "123"

	return path[len(prefix):]
}

func getPathInt(r *http.Request, name string) (int, bool) {

	str := chi.URLParam(r, name)
	if str == "" {
		return 0, false
	}
	value, err := strconv.Atoi(str)
	if err != nil {
		return 0, false
	}

	return value, true
}

package service

import (
	"app_chat/internal/model"
	"app_chat/internal/repository"
	"context"
	"errors"
	"fmt"
)

var (
	ErrPostNotFound = errors.New("post not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

type PostService struct {
	postRepo repository.PostRepository
	userRepo repository.UserRepository
}

func NewPostService(postRepo repository.PostRepository, userRepo repository.UserRepository) *PostService {
	return &PostService{
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

func (s *PostService) Create(ctx context.Context, userID int, req *model.PostCreateRequest) (*model.Post, error) {
	// TODO: Создать новый пост
	// Шаги:
	// 1. Валидация данных (title не пустой и <= 200 символов, content не пустой)
	// 2. Создать модель поста с данными из запроса и userID
	// 3. Сохранить через репозиторий
	// 4. Вернуть созданный пост

	// Валидация данных
	if err := validatePostCreateRequest(req); err != nil {
		return nil, fmt.Errorf("Валидация данных не пройдена: " + err.Error())
	}

	post := model.Post{
		Title: req.Title,
		Content: req.Content,
		AuthorID: userID,
	}

	// Сохранить пост через репозиторий
	if err := s.postRepo.Create(ctx, &post); err != nil {
		return nil, fmt.Errorf("Error in postRepo.Create: " + err.Error())
	}

	return &post, nil
}

func (s *PostService) GetByID(ctx context.Context, id int) (*model.Post, error) {
	// TODO: Получить пост по ID
	// Шаги:
	// 1. Получить пост через репозиторий
	// 2. Опционально: загрузить информацию об авторе
	// 3. Вернуть пост
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("Error in postRepo.GetByID: " + err.Error())
	}

	return post, nil
}

func (s *PostService) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, int, error) {
	// TODO: Получить список постов с пагинацией
	// Шаги:
	// 1. Валидировать и нормализовать параметры пагинации (limit по умолчанию 10, максимум 100)
	// 2. Получить посты через репозиторий
	// 3. Получить общее количество для пагинации
	// 4. Опционально: обогатить данные информацией об авторах
	// 5. Вернуть посты и общее количество


	if limit <= 0 {
		limit = 10
	}	
	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		return nil, 0, fmt.Errorf("Error offset value: %d", offset)
	}	


	posts, err := s.postRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("Error in postRepo.GetByID: " + err.Error())
	}

	count, err := s.postRepo.GetTotalCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("Error in postRepo.GetTotalCount: " + err.Error())
	}

	return posts, count, nil
}

func (s *PostService) Update(ctx context.Context, id int, userID int, req *model.PostUpdateRequest) (*model.Post, error) {
	// TODO: Обновить пост
	// Шаги:
	// 1. Получить существующий пост
	// 2. Проверить что userID является автором (иначе ErrForbidden)
	// 3. Валидировать новые данные (если предоставлены)
	// 4. Обновить только измененные поля
	// 5. Сохранить через репозиторий
	// 6. Вернуть обновленный пост

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("Error in postRepo.GetByID: " + err.Error())
	}

	if post.AuthorID != userID {
		return nil, ErrForbidden
	}

	if err := validatePostUpdateRequest(req); err != nil {
		return nil, fmt.Errorf("Data no correct: " + err.Error())
	}

	if post.Title != req.Title {
		post.Title = req.Title
	}
	if post.Content != req.Content {
		post.Content = req.Content
	}

	if err = s.postRepo.Update(ctx, post); err != nil {
		return nil, fmt.Errorf("Error in postRepo.Update: " + err.Error())
	}

	return post, nil
}

func (s *PostService) Delete(ctx context.Context, id int, userID int) error {
	// TODO: Удалить пост
	// Шаги:
	// 1. Найти пост и проверить существование
	// 2. Проверить что userID является автором
	// 3. Удалить через репозиторий
	// 4. Вернуть соответствующую ошибку при неудаче

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("Error in postRepo.GetByID: " + err.Error())
	}

	if post.AuthorID != userID {
		return ErrForbidden
	}

	if err = s.postRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("Error in postRepo.Delete: " + err.Error())
	}

	return nil
}

func (s *PostService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, int, error) {
	// TODO: Получить посты конкретного автора
	// Шаги:
	// 1. Валидировать параметры пагинации
	// 2. Получить посты автора через репозиторий
	// 3. Получить общее количество постов автора
	// 4. Опционально: добавить информацию об авторе к постам
	// 5. Вернуть результат с общим количеством

	if limit <= 0 {
		limit = 10
	}	
	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		return nil, 0, fmt.Errorf("Error offset value: %d", offset)
	}	

	posts, err := s.postRepo.GetByAuthor(ctx, authorID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("Error in postRepo.GetByAuthor: " + err.Error())
	}

	count, err := s.postRepo.GetByAuthorTotalCount(ctx, authorID)
	if err != nil {
		return nil, 0, fmt.Errorf("Error in postRepo.GetByAuthorTotalCount: " + err.Error())
	}

	return posts, count, nil
}

// validatePostCreateRequest проверяет корректность данных для создания поста
func validatePostCreateRequest(req *model.PostCreateRequest) error {
	// TODO: Реализовать валидацию title и content
	// Валидация данных (title не пустой и <= 200 символов, content не пустой)
	if req.Title == "" {
		return fmt.Errorf("Title is required")
	}
	if req.Content == "" {
		return fmt.Errorf("Content is required")
	}

	if len(req.Title) > 200 {
		return fmt.Errorf("Title must be at least 200 characters long")
	}

	return nil
}

// validatePostUpdateRequest проверяет корректность данных для обновления поста
func validatePostUpdateRequest(req *model.PostUpdateRequest) error {
	// TODO: Реализовать валидацию опциональных полей
	// Валидация данных (title не пустой и <= 200 символов, content не пустой)
	if req.Title == "" {
		return fmt.Errorf("Title is required")
	}
	if req.Content == "" {
		return fmt.Errorf("Content is required")
	}

	if len(req.Title) > 200 {
		return fmt.Errorf("Title must be at least 200 characters long")
	}

	return nil
}

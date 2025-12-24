package service

import (
	"app_chat/internal/model"
	"app_chat/internal/repository"
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrCommentNotFound = errors.New("comment not found")
	ErrPostNotExists   = errors.New("post does not exist")
)

type CommentService struct {
	commentRepo repository.CommentRepository
	postRepo    repository.PostRepository
	userRepo    repository.UserRepository
}

func NewCommentService(
	commentRepo repository.CommentRepository,
	postRepo repository.PostRepository,
	userRepo repository.UserRepository,
) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
		userRepo:    userRepo,
	}
}

func (s *CommentService) Create(ctx context.Context, postID, userID int, req *model.CommentCreateRequest) (*model.Comment, error) {
	// TODO: Создать новый комментарий
	// Шаги:
	// 1. Валидация данных (content не пустой и <= 1000 символов)
	// 2. Проверить что пост существует
	// 3. Создать модель комментария с userID как автором
	// 4. Сохранить через репозиторий
	// 5. Опционально: обогатить ответ информацией об авторе
	// 6. Вернуть созданный комментарий

	// Валидация данных
	if err := validateCommentCreateRequest(req); err != nil {
		return nil, fmt.Errorf("Валидация данных не пройдена: " + err.Error())
	}

	if _, err := s.postRepo.GetByID(ctx, postID); err != nil {
		return nil, fmt.Errorf("Error in postRepo.GetByID: " + err.Error())
	}

	comm := model.Comment{
		PostID: postID,
		Content: req.Content,
		AuthorID: userID,
	}

	// Сохранить комментарий через репозиторий
	if err := s.commentRepo.Create(ctx, &comm); err != nil {
		return nil, fmt.Errorf("Error in commentRepo.Create: " + err.Error())
	}

	return &comm, nil
}

func (s *CommentService) GetByID(ctx context.Context, id int) (*model.Comment, error) {
	// TODO: Получить комментарий по ID
	// Шаги:
	// 1. Получить комментарий через репозиторий
	// 2. Опционально: добавить информацию об авторе
	// 3. Вернуть результат или ErrCommentNotFound

	comm, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("Error in commentRepo.GetByID: " + err.Error())
	}

	return comm, nil	
}

func (s *CommentService) GetByPost(ctx context.Context, postID int, limit, offset int) ([]*model.Comment, int, error) {
	// TODO: Получить комментарии к посту с пагинацией
	// Шаги:
	// 1. Валидировать параметры пагинации (limit по умолчанию 20, максимум 100)
	// 2. Опционально: проверить существование поста
	// 3. Получить комментарии через репозиторий
	// 4. Получить общее количество для пагинации
	// 5. Опционально: обогатить данные информацией об авторах
	// 6. Вернуть комментарии и общее количество

	if limit <= 0 {
		limit = 10
	}	
	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		return nil, 0, fmt.Errorf("Error offset value: %d", offset)
	}	


	comms, err := s.commentRepo.GetByPostID(ctx, postID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("Error in commentRepo.GetByPostID: " + err.Error())
	}

	count, err := s.commentRepo.GetCountByPostID(ctx, postID)
	if err != nil {
		return nil, 0, fmt.Errorf("Error in commentRepo.GetTotalCount: " + err.Error())
	}

	return comms, count, nil
}

func (s *CommentService) Update(ctx context.Context, id int, userID int, req *model.CommentUpdateRequest) (*model.Comment, error) {
	// TODO: Обновить комментарий
	// Шаги:
	// 1. Найти существующий комментарий
	// 2. Проверить что userID является автором (иначе ErrForbidden)
	// 3. Валидировать новый content
	// 4. Обновить content и временную метку
	// 5. Сохранить через репозиторий
	// 6. Опционально: добавить информацию об авторе
	// 7. Вернуть обновленный комментарий

	comm, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("Error in commentRepo.GetByID: " + err.Error())
	}

	if comm.AuthorID != userID {
		return nil, ErrForbidden
	}

	if err := validateCommentUpdateRequest(req); err != nil {
		return nil, fmt.Errorf("Data no correct: " + err.Error())
	}

	comm.Content = req.Content
	comm.UpdatedAt = time.Now()

	if err = s.commentRepo.Update(ctx, comm); err != nil {
		return nil, fmt.Errorf("Error in commentRepo.Update: " + err.Error())
	}

	return comm, nil
}

func (s *CommentService) Delete(ctx context.Context, id int, userID int) error {
	// TODO: Удалить комментарий
	// Шаги:
	// 1. Найти комментарий и проверить существование
	// 2. Проверить что userID является автором
	// 3. Удалить через репозиторий
	// 4. Вернуть соответствующую ошибку при неудаче

	comm, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("Error in commentRepo.GetByID: " + err.Error())
	}

	if comm.AuthorID != userID {
		return ErrForbidden
	}

	if err = s.commentRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("Error in commentRepo.Delete: " + err.Error())
	}

	return nil
}

func (s *CommentService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Comment, int, error) {
	// TODO: Получить комментарии конкретного автора
	// Шаги:
	// 1. Валидировать параметры пагинации
	// 2. Получить комментарии автора через репозиторий
	// 3. Получить общее количество комментариев автора
	// 4. Опционально: добавить информацию об авторе
	// 5. Вернуть результат с общим количеством

	return nil, 0, fmt.Errorf("not implemented")
}

// validateCommentCreateRequest проверяет корректность данных для создания комментария
func validateCommentCreateRequest(req *model.CommentCreateRequest) error {
	// TODO: Реализовать валидацию content и PostID
	if req.Content == "" {
		return fmt.Errorf("Content is required")
	}

	if len(req.Content) > 1000 {
		return fmt.Errorf("Title must be at least 1000 characters long")
	}

	return nil
}

// validateCommentUpdateRequest проверяет корректность данных для обновления комментария
func validateCommentUpdateRequest(req *model.CommentUpdateRequest) error {
	// TODO: Реализовать валидацию content
	if req.Content == "" {
		return fmt.Errorf("Content is required")
	}

	if len(req.Content) > 1000 {
		return fmt.Errorf("Title must be at least 1000 characters long")
	}

	return nil
}

package service

import (
	"app_chat/internal/model"
	"app_chat/internal/repository"
	"app_chat/pkg/auth"
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
)

type UserService struct {
	userRepo   repository.UserRepository
	jwtManager *auth.JWTManager
}

func NewUserService(userRepo repository.UserRepository, jwtManager *auth.JWTManager) *UserService {
	return &UserService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

func (s *UserService) Register(ctx context.Context, req *model.UserCreateRequest) (*model.TokenResponse, error) {
	// TODO: Реализовать регистрацию пользователя
	// Шаги:
	// 1. Валидация входных данных (username >= 3 символов, email валидный, пароль >= 6 символов)
	// 2. Проверить уникальность email через репозиторий
	// 3. Проверить уникальность username через репозиторий
	// 4. Захешировать пароль используя пакет auth
	// 5. Создать модель пользователя с хешированным паролем
	// 6. Сохранить пользователя через репозиторий
	// 7. Сгенерировать JWT токен для нового пользователя
	// 8. Вернуть TokenResponse с токеном и данными пользователя

	// Валидация данных
	if err := validateUserCreateRequest(req); err != nil {
		return nil, fmt.Errorf("Валидация данных не пройдена: " + err.Error())
	}

	// Проверить уникальность email
	user, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if user != nil {
		return nil, fmt.Errorf("Email не уникален")
	}

	// Проверить уникальность username
	user, _ = s.userRepo.GetByUsername(ctx, req.Username)
	if user != nil {
		return nil, fmt.Errorf("Username не уникален")
	}

	// Захешировать пароль используя пакет auth
    hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("Error in auth.HashPassword: " + err.Error())
	}

	// Создать модель пользователя с хешированным паролем
	user2 := model.User{
		Username: req.Username,
		Email: req.Email,
		Password: hash,
	}

	// Сохранить пользователя через репозиторий
	if err = s.userRepo.Create(ctx, &user2); err != nil {
		return nil, fmt.Errorf("Error in userRepo.Create: " + err.Error())
	}

	// Сгенерировать JWT токен для нового пользователя
	token, date_created, err := s.jwtManager.GenerateToken(user2.ID, user2.Email, user2.Username)

	result := model.TokenResponse{
		Token: token,
		ExpiresAt: date_created.Add(60 * time.Minute),
		User: model.UserResponse{
			ID: user2.ID,
			Username: user2.Username,
			Email: user2.Email,
			CreatedAt: user2.CreatedAt,
		},
	}

	return &result, nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	// TODO: Добавьте дополнительные проверки если необходимо
	// Идеи для улучшения:
	// - проверка наличия цифр
	// - проверка наличия заглавных букв
	// - проверка наличие специальных символов

	var is_ok bool

	// Проверка наличия цифр
	is_ok, _ = regexp.MatchString(`\d`, password)
	if !is_ok {
		return errors.New("password не содержит цифр")
	}

	// Проверка наличия заглавных букв
	is_ok, _ = regexp.MatchString(`[A-Z]`, password)
	if !is_ok {
		return errors.New("password не содержит заглавных букв")
	}

	// Проверка наличия специальных символов
	pattern := `[!@#$%^&*()_+={}\[\]:;"'<>,.?/\\|~-]`
	is_ok, _ = regexp.MatchString(pattern, password)
	if !is_ok {
		return errors.New("password не содержит специальных символов")
	}

	return nil
}

func validateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}

	// TODO: Добавьте более строгую валидацию email если необходимо
	// Можно использовать regexp.MatchString() для проверки формата
	pattern := `^\w+@\w+\.\w+$`

	is_ok, _ := regexp.MatchString(pattern, email)
	if !is_ok {
		return errors.New("email некорректно заполнен")
	}

	return nil
}

func (s *UserService) Login(ctx context.Context, req *model.UserLoginRequest) (*model.TokenResponse, error) {
	// TODO: Реализовать вход пользователя
	// Шаги:
	// 1. Валидация входных данных
	// 2. Найти пользователя по email через репозиторий
	// 3. Проверить пароль используя функцию из пакета auth
	// 4. Сгенерировать JWT токен при успешной аутентификации
	// 5. Вернуть TokenResponse
	// ВАЖНО: При ошибке не раскрывать, что именно неправильно (email или пароль)

	// Валидация данных
	if err := validateUserLoginRequest(req); err != nil {
		return nil, fmt.Errorf("Валидация данных не пройдена: " + err.Error())
	}

	// Найти пользователя по email через репозиторий
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("Email or Password are not correct!")
	}

	if ok := auth.CheckPassword(req.Password, user.Password); !ok {
		return nil, fmt.Errorf("Email or Password are not correct!")
	}

	// Сгенерировать JWT токен для нового пользователя
	token, tt, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Username)

	result := model.TokenResponse{
		Token: token,
		ExpiresAt: tt.Add(60 * time.Minute),
		User: model.UserResponse{
			ID: user.ID,
			Username: user.Username,
			Email: user.Email,
			CreatedAt: tt,
		},
	}

	return &result, nil
}

func (s *UserService) GetByID(ctx context.Context, id int) (*model.User, error) {
	// TODO: Получить пользователя по ID через репозиторий
	user, err := s.userRepo.GetByID(ctx, id)
	return user, err
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	// TODO: Получить пользователя по email через репозиторий
	user, err := s.userRepo.GetByEmail(ctx, email)
	return user, err
}

// validateUserCreateRequest проверяет корректность данных для регистрации
func validateUserCreateRequest(req *model.UserCreateRequest) error {
	// TODO: Реализовать проверку всех полей

	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	if req.Username == "" {
		return fmt.Errorf("username is required")
	}
	if req.Password == "" {
		return fmt.Errorf("password is required")
	}

	// TODO: Добавьте дополнительные проверки
	// - Используйте ValidateEmail() и ValidatePassword() из auth.go
	// - Проверьте длину username (например, минимум 3 символа)
	// - Проверьте что username содержит только допустимые символы

	if err := validateEmail(req.Email); err != nil {
		return fmt.Errorf("email is incorrect: " + err.Error())
	}
	if err := auth.ValidatePasswordStrength(req.Password); err != nil {
		return fmt.Errorf("password is incorrect: " + err.Error())
	}
	if len(req.Username) < 3 {
		return fmt.Errorf("username must be at least 3 characters long")
	}
	// Проверяем, не содержатся ли запрещенные символы
	match, _ := regexp.MatchString(`^[a-z0-9._-]+$`, req.Username)
	if !match {
		return fmt.Errorf("username содержит запрещённые символы")
	}

	return nil
}

// validateUserLoginRequest проверяет корректность данных для входа
func validateUserLoginRequest(req *model.UserLoginRequest) error {
	if req.Email == "" {
		return fmt.Errorf("email is required")
	}
	if req.Password == "" {
		return fmt.Errorf("password is required")
	}

	// TODO: Добавьте дополнительные проверки
	// - Используйте ValidateEmail() и ValidatePassword() из auth.go
	// - Проверьте длину username (например, минимум 3 символа)
	// - Проверьте что username содержит только допустимые символы

	if err := validateEmail(req.Email); err != nil {
		return fmt.Errorf("email is incorrect: " + err.Error())
	}
	if err := validatePassword(req.Password); err != nil {
		return fmt.Errorf("password is incorrect: " + err.Error())
	}

	return nil
}

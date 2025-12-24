package auth

import (
	"errors"
	"regexp"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmptyPassword    = errors.New("password cannot be empty")
	ErrPasswordTooShort = errors.New("password is too short")
)

// HashPassword хеширует пароль используя bcrypt
func HashPassword(password string) (string, error) {
	// TODO: Реализовать хеширование пароля
	// Шаги:
	// 1. Проверить что пароль не пустой
	// 2. Использовать bcrypt для хеширования
	// 3. Выбрать подходящий cost factor (например, 10-12)
	// 4. Вернуть хешированный пароль как строку
	//
	// Подсказка: используйте golang.org/x/crypto/bcrypt

	b_password := []byte(password)

	hashedPassword, err := bcrypt.GenerateFromPassword(b_password, bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

// CheckPassword проверяет соответствие пароля и его хеша
func CheckPassword(password, hash string) bool {
	// TODO: Реализовать проверку пароля
	// Шаги:
	// 1. Сравнить пароль с хешом используя bcrypt
	// 2. Вернуть true если пароль совпадает, false если нет
	// 3. При ошибке вернуть false
	//
	// Подсказка: bcrypt.CompareHashAndPassword

	b_password := []byte(password) // The password a user enters
	b_hash := []byte(hash)

	// CompareHashAndPassword compares the stored hash with the plain-text password.
	// It returns nil on success, or an error on failure (e.g., "hashed password is not the hash of the given password").
	err := bcrypt.CompareHashAndPassword(b_hash, b_password)

	return (err == nil)
}

// ValidatePasswordStrength проверяет надежность пароля
func ValidatePasswordStrength(password string) error {
	// TODO: Реализовать проверку надежности пароля
	// Требования:
	// - Минимум 6 символов
	// - Опционально: содержит буквы и цифры
	// - Опционально: содержит заглавные и строчные буквы
	//
	// Вернуть соответствующую ошибку или nil

	if len(password) < 6 {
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

// GenerateRandomPassword генерирует случайный пароль (опциональное задание)
func GenerateRandomPassword(length int) (string, error) {
	// TODO: Реализовать генерацию случайного пароля
	// Шаги:
	// 1. Создать набор допустимых символов
	// 2. Сгенерировать случайную последовательность заданной длины
	// 3. Вернуть пароль как строку
	//
	// Подсказка: используйте crypto/rand для криптографически стойкой генерации

	return "", errors.New("not implemented")
}

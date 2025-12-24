package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
)

// Config содержит параметры подключения к PostgreSQL
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// NewPostgresDB создает новое подключение к PostgreSQL
func NewPostgresDB(cfg Config) (*sql.DB, error) {
	// TODO: Реализовать подключение к PostgreSQL
	// Шаги:
	// 1. Сформировать строку подключения (DSN) из параметров конфигурации
	// 2. Открыть соединение с БД используя sql.Open("postgres", dsn)
	// 3. Проверить соединение методом Ping()
	// 4. Настроить пул соединений (SetMaxOpenConns, SetMaxIdleConns)
	// 5. Вернуть подключение или ошибку
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.SSLMode,
	)

	var err error
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	return db, nil
}

// Migrate выполняет миграции базы данных
func Migrate(db *sql.DB) error {

	// Считываем скрипт из 001_init_schema.sql
	sql, err := os.ReadFile("../../migrations/001_init_schema.sql")
	if err != nil {
		return err
	}

	// Выполняем миграцию в транзакции
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("Невозможно создать транзакцию: %s", err.Error())
	}
	defer tx.Rollback()

	_, err = tx.Exec(string(sql))
	if err != nil {
		return fmt.Errorf("Миграция не была выполнена: %s", err.Error())
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("Не удалось выполнить Commit: %s", err.Error())
	}

	return nil
}

// CheckConnection проверяет соединение с базой данных
func CheckConnection(db *sql.DB) error {
	// TODO: Реализовать проверку соединения
	// Использовать db.Ping() для проверки

	return fmt.Errorf("not implemented")
}

// GetDSN формирует строку подключения к PostgreSQL
func GetDSN(cfg Config) string {
	// TODO: Сформировать DSN строку
	// Формат: "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s"

	return ""
}

// Close закрывает соединение с базой данных
func Close(db *sql.DB) error {
	// TODO: Корректно закрыть соединение

	return fmt.Errorf("not implemented")
}

// TestConnection выполняет тестовый запрос к БД (опциональное задание)
func TestConnection(db *sql.DB) error {
	// TODO: Выполнить простой запрос для проверки работы БД
	// Например: SELECT 1

	return fmt.Errorf("not implemented")
}

package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"app_chat/pkg/database"	
	"app_chat/pkg/auth"	
	"app_chat/internal/repository"	
	"app_chat/internal/service"	
	"app_chat/internal/handler"	
	"app_chat/internal/middleware"	
)

func main() {
	// Загружаем конфигурацию из .env файла
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	// TODO: Загрузить конфигурацию из переменных окружения
	cfg := loadConfig()

	// TODO: Подключиться к базе данных
	// - Создать database.Config из параметров конфигурации
	config := database.Config{
		Host: cfg.DBHost,
		Port: cfg.DBPort,
		User: cfg.DBUser,
		Password: cfg.DBPassword,
		DBName: cfg.DBName,
		SSLMode: cfg.DBSSLMode,
	}

	// - Вызвать database.NewPostgresDB
	db, err := database.NewPostgresDB(config)

	// - Обработать ошибки подключения
	if (err != nil) {
		log.Fatalf("Не подключиться к БД: %s", err.Error())
		return
	}
	// - Не забыть defer db.Close()
	defer db.Close()


	// TODO: Выполнить миграции базы данных
	database.Migrate(db)

	// TODO: Инициализировать JWT менеджер
	// Создать jwtManager через auth.NewJWTManager
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiryHours)
	authMW := middleware.NewAuthMiddleware(jwtManager)

	// TODO: Создать слои приложения
	// 1. Репозитории (передать db)
	user_repo := repository.NewUserRepo(db)
	post_repo := repository.NewPostRepo(db)
	comment_repo := repository.NewCommentRepo(db)

	// 2. Сервисы (передать репозитории и jwtManager)
	user_service := service.NewUserService(user_repo, jwtManager)
	post_service := service.NewPostService(post_repo, user_repo)
	comment_service := service.NewCommentService(comment_repo, post_repo, user_repo)

	// 3. Хендлеры (передать сервисы)
    auth_handler := handler.NewAuthHandler(user_service)
	post_handler := handler.NewPostHandler(post_service)
	comment_handler := handler.NewCommentHandler(comment_service)

	// 4. Middleware (передать необходимые зависимости)

	// Настраиваем маршруты
	router := chi.NewRouter()

	// TODO: Настроить middleware
	// - Добавить глобальные middleware (logging, recovery, CORS)
	log2 := log.New(os.Stdout, "APP-CHAT: ", log.Ldate|log.Ltime|log.Lshortfile)
	mw := middleware.NewLoggingMiddleware(log2)

	// TODO: Настроить маршруты
	// Публичные эндпоинты:
	// - POST /api/register
	router.Post("/api/register", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(auth_handler.Register)))))

	// - POST /api/login
	router.Post("/api/login", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(auth_handler.Login)))))

	// - GET /api/posts
	router.Get("/api/posts", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(post_handler.GetAll)))))

	// - GET /api/posts/{id}
	router.Get("/api/posts/{id}", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(post_handler.GetByID)))))

	// - GET /api/posts/{id}/comments
	router.Get("/api/posts/{id}/comments", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(comment_handler.GetByPost)))))
	

	// Защищенные эндпоинты (требуют JWT):

	// - POST /api/posts
/*
	router.Post("/api/posts", func(w http.ResponseWriter, r *http.Request) {
		func1 := mw.Logger(mw.Recovery(mw.CORS(mw.RequestID(
			authMW.RequireAuth(post_handler.Create)))))
		func1(w, r)
	})
*/
	router.Post("/api/posts", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(
						authMW.RequireAuth(post_handler.Create))))))

	// - PUT /api/posts/{id}
	router.Put("/api/posts/{id}", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(
						authMW.RequireAuth(post_handler.Update))))))

	// - DELETE /api/posts/{id}
	router.Delete("/api/posts/{id}", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(
						authMW.RequireAuth(post_handler.Delete))))))

	// - POST /api/posts/{id}/comments
	router.Post("/api/posts/{id}/comments", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(
						authMW.RequireAuth(comment_handler.Create))))))

	// - PUT /api/comments/{id}
	router.Put("/api/comments/{id}", 
		mw.Logger(
			mw.Recovery(
				mw.CORS(
					mw.RequestID(
						authMW.RequireAuth(comment_handler.Update))))))

	// Health check эндпоинт
	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"blog-api"}`))
	})

	// TODO: Запустить HTTP сервер
	// - Сформировать адрес из конфигурации
	// - Вывести информацию о запуске
	// - Запустить сервер и обработать ошибки

	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}

// Config представляет конфигурацию приложения
type Config struct {
	// Server
	ServerHost string
	ServerPort int

	// Database
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// JWT
	JWTSecret      string
	JWTExpiryHours int

	// Cache
	CacheTTLMinutes int
}

// loadConfig загружает конфигурацию из переменных окружения
func loadConfig() *Config {

	conf := Config{
		ServerHost: getEnv("SERVER_HOST", "localhost"),
		ServerPort: getEnvAsInt("SERVER_PORT", 8080),

		DBHost: getEnv("DB_HOST", "localhost"),
		DBPort: getEnvAsInt("DB_PORT", 5432),
		DBUser: getEnv("DB_USER", "bloguser"),
		DBPassword: getEnv("DB_PASSWORD", "blogpassword"),
		DBName: getEnv("DB_NAME", "blogdb"),
		DBSSLMode: getEnv("DB_SSLMODE", "disable"),

		JWTSecret: getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		JWTExpiryHours: getEnvAsInt("JWT_EXPIRY_HOURS", 24),

		CacheTTLMinutes: getEnvAsInt("CACHE_TTL_MINUTES", 5),
	}

	return &conf // Заменить на правильную реализацию
}

// getEnv получает значение переменной окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt получает значение переменной окружения как int или возвращает значение по умолчанию
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

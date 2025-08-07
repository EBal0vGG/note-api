// @title Note API
// @version 1.0
// @description API для управления заметками (CRUD + аутентификация)
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	// "github.com/joho/godotenv"

	"note-api/internal/handlers"
	"note-api/internal/middleware"
	"note-api/internal/utils"

	_ "note-api/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	// // Загружаем .env
	// if err := godotenv.Load(); err != nil {
	//     log.Println("Не удалось загрузить .env файл")
	// }

	// Подключение к БД
	db, err := utils.ConnectDB()
	if err != nil {
		log.Fatal("Ошибка подключения к базе данных:", err)
	}
	defer db.Close()

	// Создание маршрутизатора
	r := mux.NewRouter()
	r.Use(middleware.LoggingMiddleware)

	// Публичные маршруты
	r.HandleFunc("/register", handlers.RegisterHandler(db)).Methods("POST")
	r.HandleFunc("/login", handlers.LoginHandler(db)).Methods("POST")

	// Защищённые маршруты
	notesRouter := r.PathPrefix("/notes").Subrouter()
	notesRouter.Use(middleware.AuthMiddleware)
	notesRouter.HandleFunc("", handlers.CreateNoteHandler(db)).Methods("POST")
	notesRouter.HandleFunc("", handlers.GetNotesHandler(db)).Methods("GET")
	notesRouter.HandleFunc("/{id}", handlers.UpdateNoteHandler(db)).Methods("PUT")
	notesRouter.HandleFunc("/{id}", handlers.DeleteNoteHandler(db)).Methods("DELETE")

	r.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong\n"))
	})

	// Swagger UI по адресу /swagger/index.html
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Создаём сервер
	srv := &http.Server{
		Addr:    ":" + os.Getenv("PORT"),
		Handler: r,
	}

	// Канал для ловли сигнала завершения
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Запускаем сервер в отдельной горутине
	go func() {
		log.Println("Сервер запущен на порту", os.Getenv("PORT"))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()

	// Ожидаем сигнал завершения
	<-stop
	log.Println("\nЗавершение работы сервера...")

	// Контекст с таймаутом для graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка при завершении сервера: %v", err)
	}

	log.Println("Сервер остановлен корректно")
}

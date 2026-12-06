package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/AntonRadchenko/WebPet1/internal/config"
	"github.com/AntonRadchenko/WebPet1/internal/db"
	"github.com/AntonRadchenko/WebPet1/internal/task"
	"github.com/AntonRadchenko/WebPet1/internal/tx"
	"github.com/AntonRadchenko/WebPet1/internal/user"
	"github.com/AntonRadchenko/WebPet1/internal/web/httperr"
	"github.com/AntonRadchenko/WebPet1/internal/web/tasks"
	"github.com/AntonRadchenko/WebPet1/internal/web/users" // users пакет // users API
)

// 5. верхний слой (все связывается вместе)

func main() {
	// загружаем конфиг
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("ошибка загрузки конфигурации: %v", err)
	}
	log.Println("Конфигурация успешно загружена")

	if err := run(&cfg); err != nil {
		log.Fatalf("ошибка сборки программы: %v", err)
	}
}

func run(cfg *config.Config) error {
	// инициализируем логгер
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	// инициализируем бд
	database, err := db.New(cfg)
	if err != nil {
		return fmt.Errorf("ошибка подключения к БД: %w", err)
	}

	gormTxManager := tx.NewGormManager(database)
	// собираем слои
	// tasks-слои (repo -> loggingRepo -> service)
	// users-слои (repo -> loggingRepo -> service)

	tasksRepo := task.NewGormRepository(database)
	logTasksRepo := task.NewLoggingRepo(tasksRepo, logger)

	usersRepo := user.NewGormRepository(database)
	logUsersRepo := user.NewLoggingRepo(usersRepo, logger)

	usersService := user.NewService(
		logUsersRepo,
		logTasksRepo,
		gormTxManager,
		user.WithTimeout(cfg.DBTimeout),
	)

	tasksService := task.NewService(
		logTasksRepo,
		usersService,
		gormTxManager,
		task.WithTimeout(cfg.DBTimeout),
		task.WithLogger(logger),
		task.WithMaxTasksPerUser(cfg.MaxTasksPerUser),
	)

	// создаём handlers (TaskHandler и UserHandler)
	taskHandler := tasks.NewTaskHandler(tasksService)
	userHandler := users.NewUserHandler(usersService, tasksService)

	// оборачиваем API-хендлеры в strict-server
	strictTaskHandler := tasks.NewStrictHandlerWithOptions(taskHandler, nil,
		tasks.StrictHTTPServerOptions{
			ResponseErrorHandlerFunc: httperr.Handle,
		})
	strictUserHandler := users.NewStrictHandlerWithOptions(userHandler, nil,
		users.StrictHTTPServerOptions{
			ResponseErrorHandlerFunc: httperr.Handle,
		})

	// создаём наш router
	mux := http.NewServeMux()

	// регистрируем OpenAPI маршруты в mux
	tasks.HandlerFromMux(strictTaskHandler, mux)
	users.HandlerFromMux(strictUserHandler, mux)

	// запускаем сервер
	addr := ":" + cfg.HTTPPort
	log.Printf("Server is running on %s", addr)

	// создаем сервер с кастомными таймаутами:
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// включаем контекст, который ждет нажатия ctrl+c
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	// запускаем сервер в фоне (в горутине)
	errChan := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()

	select {
	case err := <-errChan:
		return err
	case <-ctx.Done():
		// сигнал получили и select завершает работу
	}

	// уже после сигнала остановки переходим на этот кусок кода.
	// даем серверу дедлайн 10 секунд на завершение оставшихся запросов
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// вежливо тушим сервер
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("ошибка при остановке сервера: %w", err)
	}

	log.Println("Сервер успешно остановлен")
	return nil
}

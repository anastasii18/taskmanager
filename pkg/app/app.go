package app

import (
	"context"
	"log"
	"net/http"
	"taskmanager/pkg/db"
	"time"

	"github.com/go-faster/errors"
)

type Config struct {
	HttpPort      string
	DbUri         string
	RedisAddress  string
	JwtSecret     string
	MigrationsDir string
}

type App struct {
	Config      *Config
	diContainer *diContainer
}

func New(ctx context.Context, config *Config) (*App, error) {
	a := &App{Config: config, diContainer: NewDiContainer()}
	_, err := a.diContainer.NewServer(config)
	if err != nil {
		return nil, err
	}

	// 1. Инициализируем репозиторий (установит соединение с БД)
	repo, err := a.diContainer.NewRepo(config)
	if err != nil {
		return nil, errors.Wrap(err, "failed to init db")
	}

	log.Println("Запуск миграций базы данных...")
	migrationsDir := config.MigrationsDir
	if migrationsDir == "" {
		migrationsDir = "pkg/db/migrations"
	}

	if err := db.Migrate(repo.GetDB(), migrationsDir); err != nil {
		return nil, errors.Wrap(err, "failed to run migrations")
	}
	log.Println("Миграции успешно применены!")

	return a, nil
}

func (a *App) Start(ctx context.Context) {
	go func() {
		log.Printf("HTTP-сервер запущен на порту %s\n", a.Config.HttpPort)
		err := a.diContainer.Server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("Ошибка запуска сервера: %v\n", err)
		}
	}()
}

func (a *App) Stop() {
	if a.diContainer.Server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := a.diContainer.Server.Shutdown(ctx); err != nil {
			log.Printf("Ошибка при плавной остановке сервера: %v\n", err)
		}
	}
	if a.diContainer.Repo != nil {
		_ = a.diContainer.Repo.GetDB().Close()
	}
	if a.diContainer.Cache != nil {
		_ = a.diContainer.Cache.Close()
	}
}

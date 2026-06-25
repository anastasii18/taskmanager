package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"taskmanager/pkg/app"

	"github.com/joho/godotenv"
)

func main() {
	config, err := initConfig()
	if err != nil {
		log.Fatal(err)
	}

	appCtx, appCancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer appCancel()

	a, err := app.New(appCtx, config)
	if err != nil {
		log.Fatalf("Не удалось создать приложение: %v", err)
	}

	a.Start(appCtx)

	<-appCtx.Done()
	log.Println("Получен сигнал завершения. Останавливаем сервер...")
	a.Stop()
	log.Println("Сервер успешно остановлен")
}

func initConfig() (*app.Config, error) {
	_ = godotenv.Load()

	return &app.Config{
		HttpPort:      os.Getenv("HTTP_PORT"),
		DbUri:         os.Getenv("MYSQL_DSN"),
		RedisAddress:  os.Getenv("REDIS_ADDRESS"),
		JwtSecret:     os.Getenv("JWT_SECRET"),
		MigrationsDir: os.Getenv("MIGRATIONS_DIR"),
	}, nil
}

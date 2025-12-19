package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/artemch2003/activity-service/config"
	"github.com/artemch2003/activity-service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	// Обязательное требование: структурированные логи через slog.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	storage := bootstrap.InitPGStorage(cfg)
	redis := bootstrap.InitRedis(cfg)
	producer := bootstrap.InitKafkaProducer(cfg)

	activityService := bootstrap.InitActivityService(storage, redis, producer, cfg)
	activityAPI := bootstrap.InitActivityServiceAPI(activityService)

	bootstrap.AppRun(*activityAPI, storage, redis, producer)
}

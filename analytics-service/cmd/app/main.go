package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/artemch2003/analytics-service/config"
	"github.com/artemch2003/analytics-service/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	storage := bootstrap.InitPGStorage(cfg)
	redis := bootstrap.InitRedis(cfg)

	analyticsService := bootstrap.InitAnalyticsService(storage, redis, cfg)
	processor := bootstrap.InitActivityUpsertProcessor(analyticsService, redis, cfg)
	consumer := bootstrap.InitActivityUpsertConsumer(cfg, processor)
	analyticsAPI := bootstrap.InitAnalyticsServiceAPI(analyticsService)

	defer storage.Close()
	defer redis.Close()

	bootstrap.AppRun(*analyticsAPI, consumer)
}

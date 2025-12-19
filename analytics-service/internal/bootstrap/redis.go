package bootstrap

import (
	"fmt"
	"log"

	"github.com/artemch2003/analytics-service/config"
	"github.com/artemch2003/analytics-service/internal/redisstore"
)

func InitRedis(cfg *config.Config) *redisstore.Store {
	addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
	s, err := redisstore.New(addr, cfg.Redis.DB)
	if err != nil {
		log.Panicf("ошибка инициализации redis, %v", err)
		panic(err)
	}
	return s
}

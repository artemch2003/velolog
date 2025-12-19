package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
	Database           DatabaseConfig           `yaml:"database"`
	Redis              RedisConfig              `yaml:"redis"`
	Kafka              KafkaConfig              `yaml:"kafka"`
	AnalyticsSettings  AnalyticsServiceSettings  `yaml:"analytics_settings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type RedisConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	DB   int    `yaml:"db"`
}

type KafkaConfig struct {
	Host               string `yaml:"host"`
	Port               int    `yaml:"port"`
	ActivityUpsertTopic string `yaml:"activity_upsert_topic"`
	ActivityDLQTopic    string `yaml:"activity_dlq_topic"`
}

type AnalyticsServiceSettings struct {
	IdemEventTTLHours      int `yaml:"idem_event_ttl_hours"`
	DashboardCacheTTLMin   int `yaml:"dashboard_cache_ttl_min"`
	PlanCacheTTLMin        int `yaml:"plan_cache_ttl_min"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
	}
	return &cfg, nil
}



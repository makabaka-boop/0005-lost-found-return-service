package config

import (
	"os"
	"time"
)

// Config 保存服务运行所需配置。
type Config struct {
	DatabaseURL       string
	Addr              string
	SchedulerInterval time.Duration
	SchedulerOverdue  time.Duration
}

// Load 从环境变量读取配置，提供合理默认值。
func Load() Config {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	return Config{
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		Addr:              addr,
		SchedulerInterval: parseDuration(os.Getenv("SCHEDULER_INTERVAL"), time.Hour),
		SchedulerOverdue:  parseDuration(os.Getenv("SCHEDULER_OVERDUE"), 30*24*time.Hour),
	}
}

func parseDuration(s string, def time.Duration) time.Duration {
	if s == "" {
		return def
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return d
}

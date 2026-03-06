package config

import (
	"os"
	"strconv"
)

// Config 应用程序配置
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Scheduler SchedulerConfig
}

// ServerConfig HTTP服务器配置
type ServerConfig struct {
	Address string
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Path string
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	ConcurrentJobs int
	JobTimeout     int // 秒
}

// Load 加载配置
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Address: getEnv("SERVER_ADDRESS", ":8080"),
		},
		Database: DatabaseConfig{
			Path: getEnv("DB_PATH", "./cron.db"),
		},
		Scheduler: SchedulerConfig{
			ConcurrentJobs: getEnvInt("SCHEDULER_CONCURRENT_JOBS", 10),
			JobTimeout:     getEnvInt("SCHEDULER_JOB_TIMEOUT", 300), // 5分钟
		},
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt 获取整数环境变量
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
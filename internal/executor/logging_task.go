package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
)

// LoggingTask 日志记录任务执行器
type LoggingTask struct{}

// LoggingConfig 日志任务配置
type LoggingConfig struct {
	Type    TaskType `json:"type"`
	Message string   `json:"message"`
	Level   string   `json:"level"` // info, warn, error
}

// NewLoggingTask 创建新的日志任务执行器
func NewLoggingTask() *LoggingTask {
	return &LoggingTask{}
}

// Name 返回执行器名称
func (t *LoggingTask) Name() string {
	return "logging"
}

// Execute 执行日志记录
func (t *LoggingTask) Execute(ctx context.Context, taskData string) (string, error) {
	var config LoggingConfig
	if err := json.Unmarshal([]byte(taskData), &config); err != nil {
		// 如果解析失败，直接记录原始数据
		config.Message = taskData
		config.Level = "info"
	}

	// 添加时间戳
	timestamp := time.Now().Format(time.RFC3339)

	// 根据级别记录日志
	var output string
	switch config.Level {
	case "error":
		log.Printf("[ERROR] %s - %s", timestamp, config.Message)
		output = fmt.Sprintf("[ERROR] %s - %s", timestamp, config.Message)
	case "warn":
		log.Printf("[WARN] %s - %s", timestamp, config.Message)
		output = fmt.Sprintf("[WARN] %s - %s", timestamp, config.Message)
	default:
		log.Printf("[INFO] %s - %s", timestamp, config.Message)
		output = fmt.Sprintf("[INFO] %s - %s", timestamp, config.Message)
	}

	return output, nil
}

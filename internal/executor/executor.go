package executor

import (
	"context"
	"encoding/json"
	"fmt"
)

// TaskExecutor 任务执行器接口
type TaskExecutor interface {
	// Execute 执行任务
	Execute(ctx context.Context, taskData string) (output string, err error)
	// Name 返回执行器名称
	Name() string
}

// TaskType 任务类型
type TaskType string

const (
	TaskTypeHTTP    TaskType = "http"
	TaskTypeShell   TaskType = "shell"
	TaskTypeData    TaskType = "data"
	TaskTypeLogging TaskType = "logging"
)

// TaskConfig 任务配置基础结构
type TaskConfig struct {
	Type TaskType `json:"type"`
}

// ExecutorRegistry 执行器注册表
type ExecutorRegistry struct {
	executors map[TaskType]TaskExecutor
}

// NewExecutorRegistry 创建新的执行器注册表
func NewExecutorRegistry() *ExecutorRegistry {
	return &ExecutorRegistry{
		executors: make(map[TaskType]TaskExecutor),
	}
}

// Register 注册执行器
func (r *ExecutorRegistry) Register(taskType TaskType, executor TaskExecutor) {
	r.executors[taskType] = executor
}

// Get 获取执行器
func (r *ExecutorRegistry) Get(taskType TaskType) (TaskExecutor, bool) {
	executor, ok := r.executors[taskType]
	return executor, ok
}

// Execute 执行任务
func (r *ExecutorRegistry) Execute(ctx context.Context, taskData string) (string, error) {
	// 解析任务类型
	var config TaskConfig
	if err := json.Unmarshal([]byte(taskData), &config); err != nil {
		// 如果解析失败，当作日志任务处理
		return fmt.Sprintf("Executed with raw data: %s", taskData), nil
	}

	// 获取对应的执行器
	executor, ok := r.Get(config.Type)
	if !ok {
		return "", fmt.Errorf("unknown task type: %s", config.Type)
	}

	// 执行任务
	return executor.Execute(ctx, taskData)
}

// DefaultRegistry 默认执行器注册表
var DefaultRegistry = NewExecutorRegistry()

func init() {
	// 注册默认执行器
	DefaultRegistry.Register(TaskTypeHTTP, NewHTTPTask())
	DefaultRegistry.Register(TaskTypeShell, NewShellTask())
	DefaultRegistry.Register(TaskTypeData, NewDataTask())
	DefaultRegistry.Register(TaskTypeLogging, NewLoggingTask())
}

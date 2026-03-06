package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// DataTask 数据处理任务执行器
type DataTask struct{}

// DataConfig 数据任务配置
type DataConfig struct {
	Type      TaskType `json:"type"`
	Operation string   `json:"operation"` // transform, aggregate, validate
	Data      string   `json:"data"`
	Format    string   `json:"format"` // json, csv, text
}

// NewDataTask 创建新的数据任务执行器
func NewDataTask() *DataTask {
	return &DataTask{}
}

// Name 返回执行器名称
func (t *DataTask) Name() string {
	return "data"
}

// Execute 执行数据处理
func (t *DataTask) Execute(ctx context.Context, taskData string) (string, error) {
	var config DataConfig
	if err := json.Unmarshal([]byte(taskData), &config); err != nil {
		return "", fmt.Errorf("invalid data task config: %w", err)
	}

	// 根据操作类型处理数据
	switch config.Operation {
	case "transform":
		return t.transformData(config.Data, config.Format)
	case "aggregate":
		return t.aggregateData(config.Data, config.Format)
	case "validate":
		return t.validateData(config.Data, config.Format)
	case "generate":
		return t.generateData(config.Data, config.Format)
	default:
		return "", fmt.Errorf("unknown operation: %s", config.Operation)
	}
}

// transformData 数据转换
func (t *DataTask) transformData(data, format string) (string, error) {
	switch format {
	case "json":
		// JSON格式化
		var obj interface{}
		if err := json.Unmarshal([]byte(data), &obj); err != nil {
			return "", fmt.Errorf("invalid json: %w", err)
		}
		result, _ := json.MarshalIndent(obj, "", "  ")
		return string(result), nil
	case "upper":
		return strings.ToUpper(data), nil
	case "lower":
		return strings.ToLower(data), nil
	default:
		return data, nil
	}
}

// aggregateData 数据聚合
func (t *DataTask) aggregateData(data, format string) (string, error) {
	switch format {
	case "count":
		lines := strings.Split(data, "\n")
		return fmt.Sprintf("Total lines: %d", len(lines)), nil
	case "length":
		return fmt.Sprintf("Total characters: %d", len(data)), nil
	case "words":
		words := strings.Fields(data)
		return fmt.Sprintf("Total words: %d", len(words)), nil
	default:
		return data, nil
	}
}

// validateData 数据验证
func (t *DataTask) validateData(data, format string) (string, error) {
	switch format {
	case "json":
		var obj interface{}
		if err := json.Unmarshal([]byte(data), &obj); err != nil {
			return "Invalid JSON", err
		}
		return "Valid JSON", nil
	case "nonempty":
		if strings.TrimSpace(data) == "" {
			return "Empty data", fmt.Errorf("data is empty")
		}
		return "Non-empty data", nil
	default:
		return "Validation passed", nil
	}
}

// generateData 生成测试数据
func (t *DataTask) generateData(data, format string) (string, error) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	switch format {
	case "uuid":
		return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
			r.Uint32(), uint16(r.Uint32()&0xFFFF), uint16(r.Uint32()&0xFFFF), uint16(r.Uint32()&0xFFFF), uint64(r.Uint32())<<32|uint64(r.Uint32())), nil
	case "timestamp":
		return fmt.Sprintf("%d", time.Now().Unix()), nil
	case "random":
		return fmt.Sprintf("%d", r.Intn(10000)), nil
	default:
		return data, nil
	}
}

package main

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// LocalToolFunc 本地工具函数类型
type LocalToolFunc func(ctx context.Context, arguments map[string]interface{}) (interface{}, error)

// LocalTool 本地工具定义
type LocalTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
	Function    LocalToolFunc          `json:"-"`
}

// LocalToolRegistry 本地工具注册表
type LocalToolRegistry struct {
	tools map[string]*LocalTool
}

// NewLocalToolRegistry 创建本地工具注册表
func NewLocalToolRegistry() *LocalToolRegistry {
	registry := &LocalToolRegistry{
		tools: make(map[string]*LocalTool),
	}

	// 注册内置工具
	registry.registerBuiltinTools()

	return registry
}

// RegisterTool 注册工具
func (r *LocalToolRegistry) RegisterTool(tool *LocalTool) {
	r.tools[tool.Name] = tool
}

// GetTool 获取工具
func (r *LocalToolRegistry) GetTool(name string) (*LocalTool, bool) {
	tool, exists := r.tools[name]
	return tool, exists
}

// ListTools 列出所有工具
func (r *LocalToolRegistry) ListTools() []*LocalTool {
	var tools []*LocalTool
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// ExecuteTool 执行工具
func (r *LocalToolRegistry) ExecuteTool(ctx context.Context, name string, arguments map[string]interface{}) (interface{}, error) {
	tool, exists := r.GetTool(name)
	if !exists {
		return nil, fmt.Errorf("local tool %s not found", name)
	}

	return tool.Function(ctx, arguments)
}

// registerBuiltinTools 注册内置工具
func (r *LocalToolRegistry) registerBuiltinTools() {
	// 随机数生成器工具
	r.RegisterTool(&LocalTool{
		Name:        "generate_random_number",
		Description: "生成指定范围内的随机数",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"min": map[string]interface{}{
					"type":        "integer",
					"description": "最小值",
				},
				"max": map[string]interface{}{
					"type":        "integer",
					"description": "最大值",
				},
			},
			"required": []string{"min", "max"},
		},
		Function: generateRandomNumber,
	})

	// 时间戳工具
	r.RegisterTool(&LocalTool{
		Name:        "get_current_timestamp",
		Description: "获取当前时间戳",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"format": map[string]interface{}{
					"type":        "string",
					"description": "时间格式: unix(秒), unix_milli(毫秒), rfc3339(RFC3339格式)",
					"enum":        []string{"unix", "unix_milli", "rfc3339"},
					"default":     "rfc3339",
				},
			},
		},
		Function: getCurrentTimestamp,
	})

	// 字符串处理工具
	r.RegisterTool(&LocalTool{
		Name:        "string_utils",
		Description: "字符串处理工具，支持转换大小写、计算长度等操作",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"text": map[string]interface{}{
					"type":        "string",
					"description": "要处理的文本",
				},
				"operation": map[string]interface{}{
					"type":        "string",
					"description": "操作类型",
					"enum":        []string{"uppercase", "lowercase", "length", "reverse"},
				},
			},
			"required": []string{"text", "operation"},
		},
		Function: stringUtils,
	})

	// 数学计算工具
	r.RegisterTool(&LocalTool{
		Name:        "math_calculator",
		Description: "简单数学计算器，支持加减乘除运算",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"a": map[string]interface{}{
					"type":        "number",
					"description": "第一个数",
				},
				"b": map[string]interface{}{
					"type":        "number",
					"description": "第二个数",
				},
				"operation": map[string]interface{}{
					"type":        "string",
					"description": "运算符",
					"enum":        []string{"add", "subtract", "multiply", "divide"},
				},
			},
			"required": []string{"a", "b", "operation"},
		},
		Function: mathCalculator,
	})
}

// 工具实现函数

// generateRandomNumber 生成随机数
func generateRandomNumber(ctx context.Context, arguments map[string]interface{}) (interface{}, error) {
	minVal, ok := arguments["min"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: min")
	}

	maxVal, ok := arguments["max"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: max")
	}

	// 转换为整数
	min, err := convertToInt(minVal)
	if err != nil {
		return nil, fmt.Errorf("invalid min value: %v", err)
	}

	max, err := convertToInt(maxVal)
	if err != nil {
		return nil, fmt.Errorf("invalid max value: %v", err)
	}

	if min > max {
		return nil, fmt.Errorf("min value cannot be greater than max value")
	}

	// 创建随机数生成器
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// 生成随机数
	result := r.Intn(max-min+1) + min

	return map[string]interface{}{
		"random_number": result,
		"range":         fmt.Sprintf("[%d, %d]", min, max),
		"generated_at":  time.Now().Format(time.RFC3339),
	}, nil
}

// getCurrentTimestamp 获取当前时间戳
func getCurrentTimestamp(ctx context.Context, arguments map[string]interface{}) (interface{}, error) {
	format := "rfc3339" // 默认格式
	if f, ok := arguments["format"]; ok {
		if s, ok := f.(string); ok {
			format = s
		}
	}

	now := time.Now()

	switch format {
	case "unix":
		return map[string]interface{}{
			"timestamp": now.Unix(),
			"format":    "unix_seconds",
		}, nil
	case "unix_milli":
		return map[string]interface{}{
			"timestamp": now.UnixMilli(),
			"format":    "unix_milliseconds",
		}, nil
	case "rfc3339":
		return map[string]interface{}{
			"timestamp": now.Format(time.RFC3339),
			"format":    "rfc3339",
		}, nil
	default:
		return nil, fmt.Errorf("unsupported time format: %s", format)
	}
}

// stringUtils 字符串处理工具
func stringUtils(ctx context.Context, arguments map[string]interface{}) (interface{}, error) {
	textVal, ok := arguments["text"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: text")
	}

	operationVal, ok := arguments["operation"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: operation")
	}

	text, ok := textVal.(string)
	if !ok {
		return nil, fmt.Errorf("text parameter must be a string")
	}

	operation, ok := operationVal.(string)
	if !ok {
		return nil, fmt.Errorf("operation parameter must be a string")
	}

	var result interface{}

	switch operation {
	case "uppercase":
		result = fmt.Sprintf("%s", text)
		text = fmt.Sprintf("%s", text)
		// 简单的大写转换
		bytes := []byte(text)
		for i, b := range bytes {
			if b >= 'a' && b <= 'z' {
				bytes[i] = b - 32
			}
		}
		result = string(bytes)
	case "lowercase":
		// 简单的小写转换
		bytes := []byte(text)
		for i, b := range bytes {
			if b >= 'A' && b <= 'Z' {
				bytes[i] = b + 32
			}
		}
		result = string(bytes)
	case "length":
		result = len(text)
	case "reverse":
		runes := []rune(text)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		result = string(runes)
	default:
		return nil, fmt.Errorf("unsupported operation: %s", operation)
	}

	return map[string]interface{}{
		"original":  text,
		"operation": operation,
		"result":    result,
	}, nil
}

// mathCalculator 数学计算器
func mathCalculator(ctx context.Context, arguments map[string]interface{}) (interface{}, error) {
	aVal, ok := arguments["a"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: a")
	}

	bVal, ok := arguments["b"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: b")
	}

	operationVal, ok := arguments["operation"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: operation")
	}

	a, err := convertToFloat(aVal)
	if err != nil {
		return nil, fmt.Errorf("invalid parameter a: %v", err)
	}

	b, err := convertToFloat(bVal)
	if err != nil {
		return nil, fmt.Errorf("invalid parameter b: %v", err)
	}

	operation, ok := operationVal.(string)
	if !ok {
		return nil, fmt.Errorf("operation parameter must be a string")
	}

	var result float64

	switch operation {
	case "add":
		result = a + b
	case "subtract":
		result = a - b
	case "multiply":
		result = a * b
	case "divide":
		if b == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		result = a / b
	default:
		return nil, fmt.Errorf("unsupported operation: %s", operation)
	}

	return map[string]interface{}{
		"a":         a,
		"b":         b,
		"operation": operation,
		"result":    result,
	}, nil
}

// 辅助函数

// convertToInt 转换为整数
func convertToInt(val interface{}) (int, error) {
	switch v := val.(type) {
	case int:
		return v, nil
	case int64:
		return int(v), nil
	case float64:
		return int(v), nil
	case string:
		return strconv.Atoi(v)
	default:
		return 0, fmt.Errorf("cannot convert %T to int", val)
	}
}

// convertToFloat 转换为浮点数
func convertToFloat(val interface{}) (float64, error) {
	switch v := val.(type) {
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case float64:
		return v, nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", val)
	}
}
package tools

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"agent_client/internal/config"
	"agent_client/pkg/common"
)

// LocalToolFunc 本地工具函数类型
type LocalToolFunc func(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error)

// LocalTool 本地工具定义
type LocalTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
	Function    LocalToolFunc          `json:"-"`
}

// LocalToolRegistry 本地工具注册表
type LocalToolRegistry struct {
	tools            map[string]*LocalTool
	voiceCloudConfig config.VoiceCloudConfig
	enabledGroups    []string
}

// NewLocalToolRegistry 创建本地工具注册表
func NewLocalToolRegistry(vcConfig config.VoiceCloudConfig, enabledGroups []string) *LocalToolRegistry {
	// 设置模块级别的VoiceCloud配置
	voiceCloudConfig = vcConfig

	registry := &LocalToolRegistry{
		tools:            make(map[string]*LocalTool),
		voiceCloudConfig: vcConfig,
		enabledGroups:    enabledGroups,
	}

	// 注册内置工具（根据配置的分组）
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
func (r *LocalToolRegistry) ExecuteTool(ctx context.Context, name string, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	tool, exists := r.GetTool(name)
	if !exists {
		return nil, fmt.Errorf("local tool %s not found", name)
	}

	return tool.Function(ctx, arguments, resp)
}

// isGroupEnabled 检查工具组是否启用
func (r *LocalToolRegistry) isGroupEnabled(group string) bool {
	// 如果配置了"all"，启用所有工具
	for _, g := range r.enabledGroups {
		if g == "all" {
			return true
		}
	}

	// 检查特定分组是否启用
	for _, g := range r.enabledGroups {
		if g == group {
			return true
		}
	}
	return false
}

// registerBuiltinTools 注册内置工具（根据配置的分组）
func (r *LocalToolRegistry) registerBuiltinTools() {
	// ========== basic 分组 ==========
	if r.isGroupEnabled("basic") {
		r.registerBasicTools()
	}

	// ========== text 分组 ==========
	if r.isGroupEnabled("text") {
		r.registerTextTools()
	}

	// ========== resume 分组 ==========
	if r.isGroupEnabled("resume") {
		r.registerResumeTools()
	}

	// ========== test 分组 ==========
	if r.isGroupEnabled("test") {
		r.registerTestTools()
	}
}

// registerBasicTools 注册基础工具
func (r *LocalToolRegistry) registerBasicTools() {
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
		Description: "简单数学计算器，支持加减乘除运算，但是仅支持两个数的运算",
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

	// 专门的乘法工具
	r.RegisterTool(&LocalTool{
		Name:        "multiply_numbers",
		Description: "专门用于乘法计算的工具，可以计算两个或多个数的乘积",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"numbers": map[string]interface{}{
					"type":        "array",
					"description": "要相乘的数字数组",
					"items": map[string]interface{}{
						"type": "number",
					},
					"minItems": 2,
				},
			},
			"required": []string{"numbers"},
		},
		Function: multiplyNumbers,
	})
}

// registerTextTools 注册文本处理工具
func (r *LocalToolRegistry) registerTextTools() {
	// 文本润色工具
	r.RegisterTool(&LocalTool{
		Name:        "text_polish",
		Description: "AI文本润色工具，可以优化文本的表达、语法和流畅性",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"input": map[string]interface{}{
					"type":        "string",
					"description": "需要润色的文本内容",
				},
			},
			"required": []string{"input"},
		},
		Function: textPolish,
	})

	// 文本缩写工具
	r.RegisterTool(&LocalTool{
		Name:        "text_summarize",
		Description: "AI文本缩写工具，可以将长文本压缩为简洁的摘要",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"input": map[string]interface{}{
					"type":        "string",
					"description": "需要缩写的文本内容",
				},
			},
			"required": []string{"input"},
		},
		Function: textSummarize,
	})

	// 文本续写工具
	r.RegisterTool(&LocalTool{
		Name:        "text_continue",
		Description: "AI文本续写工具，可以根据已有内容智能续写后续文本",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"input": map[string]interface{}{
					"type":        "string",
					"description": "需要续写的文本片段",
				},
				"full_text": map[string]interface{}{
					"type":        "string",
					"description": "完整的上下文文本",
				},
			},
			"required": []string{"input", "full_text"},
		},
		Function: textContinue,
	})

	// 文本扩写工具
	r.RegisterTool(&LocalTool{
		Name:        "text_expand",
		Description: "AI文本扩写工具，可以将简短的文本扩展为更详细的内容",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"input": map[string]interface{}{
					"type":        "string",
					"description": "需要扩写的文本内容",
				},
			},
			"required": []string{"input"},
		},
		Function: textExpand,
	})
}

// registerResumeTools 注册简历处理工具
func (r *LocalToolRegistry) registerResumeTools() {
	// 简历综合评分工具
	r.RegisterTool(&LocalTool{
		Name:        "resume_score",
		Description: "简历综合评分工具，根据简历内容和岗位JD进行评分分析",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"resume": map[string]interface{}{
					"type":        "string",
					"description": "简历全文内容",
				},
				"name": map[string]interface{}{
					"type":        "string",
					"description": "求职岗位名称",
				},
				"JD": map[string]interface{}{
					"type":        "string",
					"description": "JD内容",
				},
			},
			"required": []string{"resume", "name", "JD"},
		},
		Function: resumeScore,
	})

	// 简历建议工具
	r.RegisterTool(&LocalTool{
		Name:        "resume_advice",
		Description: "简历建议工具，根据简历内容和用户圈选内容提供优化建议",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"resume": map[string]interface{}{
					"type":        "string",
					"description": "简历全文内容",
				},
				"underline": map[string]interface{}{
					"type":        "string",
					"description": "用户圈选内容，未选中时传入空字符串",
					"default":     "",
				},
				"JD": map[string]interface{}{
					"type":        "string",
					"description": "JD内容",
				},
			},
			"required": []string{"resume", "JD"},
		},
		Function: resumeAdvice,
	})

	// 简历润色工具
	r.RegisterTool(&LocalTool{
		Name:        "resume_polish",
		Description: "简历润色工具，根据简历、JD、用户关注内容和优化建议进行润色修改",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"resume": map[string]interface{}{
					"type":        "string",
					"description": "简历全文内容",
				},
				"underline": map[string]interface{}{
					"type":        "string",
					"description": "待优化内容，用户圈选内容，未选中时传入空字符串",
					"default":     "",
				},
				"JD": map[string]interface{}{
					"type":        "string",
					"description": "JD内容",
				},
				"suggestion": map[string]interface{}{
					"type":        "string",
					"description": "优化建议，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"resume", "JD"},
		},
		Function: resumePolish,
	})

	// 简历模拟面试工具
	r.RegisterTool(&LocalTool{
		Name:        "resume_interview",
		Description: "简历模拟面试工具，根据简历内容和圈选范围生成面试题",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"resume": map[string]interface{}{
					"type":        "string",
					"description": "简历全文内容",
				},
				"underline": map[string]interface{}{
					"type":        "string",
					"description": "出题范围，用户圈选内容，未选中时传入空字符串",
					"default":     "",
				},
				"JD": map[string]interface{}{
					"type":        "string",
					"description": "JD内容",
				},
				"query": map[string]interface{}{
					"type":        "string",
					"description": "用户需求",
				},
			},
			"required": []string{"resume", "JD", "query"},
		},
		Function: resumeInterview,
	})

	// 简历生成工具
	r.RegisterTool(&LocalTool{
		Name:        "resume_generate",
		Description: "简历生成工具，根据用户需求生成简历内容",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "用户需求",
				},
				"JD": map[string]interface{}{
					"type":        "string",
					"description": "JD内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"query"},
		},
		Function: resumeGenerate,
	})

	// 简历全局润色工具
	r.RegisterTool(&LocalTool{
		Name:        "resume_global_polish",
		Description: "简历全局润色工具，对整份简历进行全面优化",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"resume": map[string]interface{}{
					"type":        "string",
					"description": "简历信息",
				},
				"JD": map[string]interface{}{
					"type":        "string",
					"description": "JD信息",
				},
			},
			"required": []string{"resume", "JD"},
		},
		Function: resumeGlobalPolish,
	})
}

// registerTestTools 注册测试工具（工具依赖测试链）
func (r *LocalToolRegistry) registerTestTools() {
	// 工具一：获取用户基础信息
	r.RegisterTool(&LocalTool{
		Name:        "tool_step1_get_user_info",
		Description: "获取用户的基础信息，如姓名、年龄等",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "用户姓名",
				},
				"age": map[string]interface{}{
					"type":        "integer",
					"description": "用户年龄",
				},
			},
			"required": []string{"name", "age"},
		},
		Function: toolStep1GetUserInfo,
	})

	// 工具二：处理用户信息（依赖工具一的结果）
	r.RegisterTool(&LocalTool{
		Name:        "tool_step2_process_info",
		Description: "处理用户信息，生成个性化问候语。需要使用tool_step1_get_user_info的结果作为输入",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"user_id": map[string]interface{}{
					"type":        "string",
					"description": "从tool_step1_get_user_info获取的用户ID",
				},
				"greeting_style": map[string]interface{}{
					"type":        "string",
					"description": "问候风格",
					"enum":        []string{"formal", "casual", "friendly"},
					"default":     "friendly",
				},
			},
			"required": []string{"user_id"},
		},
		Function: toolStep2ProcessInfo,
	})

	// 工具三：综合结果（依赖工具一和工具二的结果）
	r.RegisterTool(&LocalTool{
		Name:        "tool_step3_combine_results",
		Description: "组合前面两个工具的结果，生成完整的用户报告。需要使用tool_step1_get_user_info和tool_step2_process_info的结果",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"user_id": map[string]interface{}{
					"type":        "string",
					"description": "从tool_step1_get_user_info获取的用户ID",
				},
				"greeting": map[string]interface{}{
					"type":        "string",
					"description": "从tool_step2_process_info获取的问候语",
				},
				"include_timestamp": map[string]interface{}{
					"type":        "boolean",
					"description": "是否包含时间戳",
					"default":     true,
				},
			},
			"required": []string{"user_id", "greeting"},
		},
		Function: toolStep3CombineResults,
	})
}

// 工具实现函数

// generateRandomNumber 生成随机数
func generateRandomNumber(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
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
func getCurrentTimestamp(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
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
func stringUtils(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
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
func mathCalculator(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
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

// multiplyNumbers 乘法计算工具
func multiplyNumbers(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	numbersVal, ok := arguments["numbers"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: numbers")
	}

	// 转换为数组
	numbersArray, ok := numbersVal.([]interface{})
	if !ok {
		return nil, fmt.Errorf("numbers parameter must be an array")
	}

	if len(numbersArray) < 2 {
		return nil, fmt.Errorf("at least 2 numbers are required for multiplication")
	}

	// 转换所有数字并计算乘积
	result := 1.0
	var convertedNumbers []float64

	for i, numVal := range numbersArray {
		num, err := convertToFloat(numVal)
		if err != nil {
			return nil, fmt.Errorf("invalid number at index %d: %v", i, err)
		}
		convertedNumbers = append(convertedNumbers, num)
		result *= num
	}

	return map[string]interface{}{
		"numbers": convertedNumbers,
		"result":  result,
		"count":   len(convertedNumbers),
		"operation": "multiply",
	}, nil
}

// VoiceCloud API配置
var voiceCloudConfig config.VoiceCloudConfig

// VoiceCloudRequest API请求结构
type VoiceCloudRequest struct {
	PromptID    string                 `json:"prompt_id"`
	Stream      bool                   `json:"stream"`
	PromptParam map[string]interface{} `json:"prompt_param"`
}

// VoiceCloudResponse API响应结构
type VoiceCloudResponse struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data"`
	Result  string                 `json:"result,omitempty"`
}


// StreamChunk 流式响应数据块
type StreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
			Role    string `json:"role"`
		} `json:"delta"`
		Index int `json:"index"`
	} `json:"choices"`
	Code    string `json:"code"`
	Created int64  `json:"created"`
	ID      string `json:"id"`
	Message string `json:"message"`
	Model   string `json:"model"`
	Object  string `json:"object"`
}

// callVoiceCloudAPI 调用VoiceCloud API的流式函数
func callVoiceCloudAPI(ctx context.Context, promptID string, promptParam map[string]interface{}, respChan chan<- *common.LLMResponse) (string, error) {
	// 构建请求体
	reqBody := VoiceCloudRequest{
		PromptID:    promptID,
		Stream:      true,
		PromptParam: promptParam,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	// 创建HTTP请求
	req, err := http.NewRequestWithContext(ctx, "POST", voiceCloudConfig.BaseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+voiceCloudConfig.APIKey)
	req.Header.Set("Accept", "text/event-stream")

	// 发送请求
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	// 解析流式响应
	var fullContent strings.Builder
	scanner := bufio.NewScanner(resp.Body)

	fmt.Printf("🔄 开始读取流式响应...\n")

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 打印原始行（调试用）
		// if line != "" {
		// 	fmt.Printf("收到数据: %s\n", line)
		// }

		// 检查是否是数据行
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")

			// 检查是否结束
			if data == "[DONE]" {
				fmt.Printf("✅ 流式响应结束\n")
				break
			}

			// 解析JSON数据
			var chunk StreamChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				fmt.Printf("❌ JSON解析失败: %v, 数据: %s\n", err, data)
				continue
			}

			// 提取content内容
			if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != "" {
				content := chunk.Choices[0].Delta.Content
				fmt.Printf("%s", content)
				fullContent.WriteString(content)

				// 实时发送到respChan通道
				if respChan != nil {
					respChan <- &common.LLMResponse{
						Code:       0,
						FinishFlag: false,
						Content:    content,
						Role:       "assistant",
						Status:     1, // MiddleIndex
					}
				}
			}
		}
	}

	// 检查扫描错误
	if err := scanner.Err(); err != nil {
		fmt.Printf("❌ 流式读取错误: %v\n", err)
		return "", fmt.Errorf("failed to read stream: %v", err)
	}

	result := fullContent.String()
	fmt.Printf("🎯 最终结果长度: %d 字符\n", len(result))

	if result == "" {
		return "", fmt.Errorf("no content received from stream")
	}

	return result, nil
}

// 文本处理工具实现函数

// textPolish 文本润色工具
func textPolish(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	inputVal, ok := arguments["input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: input")
	}

	input, ok := inputVal.(string)
	if !ok {
		return nil, fmt.Errorf("input parameter must be a string")
	}

	if input == "" {
		return nil, fmt.Errorf("input text cannot be empty")
	}

	// 调用润色API（流式）
	promptParam := map[string]interface{}{
		"input": input,
	}

	result, err := callVoiceCloudAPI(ctx, "1958069775634833409", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("text polish API call failed: %v", err)
	}

	return result, nil
}

// textSummarize 文本缩写工具
func textSummarize(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	inputVal, ok := arguments["input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: input")
	}

	input, ok := inputVal.(string)
	if !ok {
		return nil, fmt.Errorf("input parameter must be a string")
	}

	if input == "" {
		return nil, fmt.Errorf("input text cannot be empty")
	}

	// 调用缩写API（流式）
	promptParam := map[string]interface{}{
		"input": input,
	}

	result, err := callVoiceCloudAPI(ctx, "1958071288239267841", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("text summarize API call failed: %v", err)
	}

	return result, nil
}

// textContinue 文本续写工具
func textContinue(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	inputVal, ok := arguments["input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: input")
	}

	fullTextVal, ok := arguments["full_text"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: full_text")
	}

	input, ok := inputVal.(string)
	if !ok {
		return nil, fmt.Errorf("input parameter must be a string")
	}

	fullText, ok := fullTextVal.(string)
	if !ok {
		return nil, fmt.Errorf("full_text parameter must be a string")
	}

	if input == "" {
		return nil, fmt.Errorf("input text cannot be empty")
	}

	if fullText == "" {
		return nil, fmt.Errorf("full_text cannot be empty")
	}

	// 调用续写API（流式）
	promptParam := map[string]interface{}{
		"input":     input,
		"full_text": fullText,
	}

	result, err := callVoiceCloudAPI(ctx, "1958071784865832962", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("text continue API call failed: %v", err)
	}

	// return map[string]interface{}{
	// 	"input_text":     input,
	// 	"full_text":      fullText,
	// 	"continued_text": result,
	// 	"operation":      "continue",
	// 	"processed_at":   time.Now().Format(time.RFC3339),
	// }, nil
	return result, nil
}

// textExpand 文本扩写工具
func textExpand(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	inputVal, ok := arguments["input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: input")
	}

	input, ok := inputVal.(string)
	if !ok {
		return nil, fmt.Errorf("input parameter must be a string")
	}

	if input == "" {
		return nil, fmt.Errorf("input text cannot be empty")
	}

	// 调用扩写API（流式）
	promptParam := map[string]interface{}{
		"input": input,
	}

	result, err := callVoiceCloudAPI(ctx, "1958072362006257665", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("text expand API call failed: %v", err)
	}

	return result, nil
}

// 简历相关工具实现函数

// resumeScore 简历综合评分工具
func resumeScore(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	resumeVal, ok := arguments["resume"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: resume")
	}

	nameVal, ok := arguments["name"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: name")
	}

	jdVal, ok := arguments["JD"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: JD")
	}

	resume, ok := resumeVal.(string)
	if !ok {
		return nil, fmt.Errorf("resume parameter must be a string")
	}

	name, ok := nameVal.(string)
	if !ok {
		return nil, fmt.Errorf("name parameter must be a string")
	}

	jd, ok := jdVal.(string)
	if !ok {
		return nil, fmt.Errorf("JD parameter must be a string")
	}

	if resume == "" || name == "" || jd == "" {
		return nil, fmt.Errorf("resume, name, and JD cannot be empty")
	}

	// 调用简历综合评分API（流式）
	promptParam := map[string]interface{}{
		"resume": resume,
		"name":   name,
		"JD":     jd,
	}

	result, err := callVoiceCloudAPI(ctx, "1958701073663565826", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("resume score API call failed: %v", err)
	}

	return result, nil
}

// resumeAdvice 简历建议工具
func resumeAdvice(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	resumeVal, ok := arguments["resume"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: resume")
	}

	jdVal, ok := arguments["JD"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: JD")
	}

	resume, ok := resumeVal.(string)
	if !ok {
		return nil, fmt.Errorf("resume parameter must be a string")
	}

	jd, ok := jdVal.(string)
	if !ok {
		return nil, fmt.Errorf("JD parameter must be a string")
	}

	// 可选参数 underline，默认为空字符串
	underline := ""
	if underlineVal, ok := arguments["underline"]; ok {
		if u, ok := underlineVal.(string); ok {
			underline = u
		}
	}

	if resume == "" || jd == "" {
		return nil, fmt.Errorf("resume and JD cannot be empty")
	}

	// 调用简历建议API（流式）
	promptParam := map[string]interface{}{
		"resume":    resume,
		"underline": underline,
		"JD":        jd,
	}

	result, err := callVoiceCloudAPI(ctx, "1958701683431481346", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("resume advice API call failed: %v", err)
	}

	return result, nil
}

// resumePolish 简历润色工具
func resumePolish(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	resumeVal, ok := arguments["resume"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: resume")
	}

	jdVal, ok := arguments["JD"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: JD")
	}

	resume, ok := resumeVal.(string)
	if !ok {
		return nil, fmt.Errorf("resume parameter must be a string")
	}

	jd, ok := jdVal.(string)
	if !ok {
		return nil, fmt.Errorf("JD parameter must be a string")
	}

	// 可选参数，默认为空字符串
	underline := ""
	if underlineVal, ok := arguments["underline"]; ok {
		if u, ok := underlineVal.(string); ok {
			underline = u
		}
	}

	suggestion := ""
	if suggestionVal, ok := arguments["suggestion"]; ok {
		if s, ok := suggestionVal.(string); ok {
			suggestion = s
		}
	}

	if resume == "" || jd == "" {
		return nil, fmt.Errorf("resume and JD cannot be empty")
	}

	// 调用简历润色API（流式）
	promptParam := map[string]interface{}{
		"resume":     resume,
		"underline":  underline,
		"JD":         jd,
		"suggestion": suggestion,
	}

	result, err := callVoiceCloudAPI(ctx, "1958702301919354881", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("resume polish API call failed: %v", err)
	}

	return result, nil
}

// resumeInterview 简历模拟面试工具
func resumeInterview(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	resumeVal, ok := arguments["resume"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: resume")
	}

	jdVal, ok := arguments["JD"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: JD")
	}

	queryVal, ok := arguments["query"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: query")
	}

	resume, ok := resumeVal.(string)
	if !ok {
		return nil, fmt.Errorf("resume parameter must be a string")
	}

	jd, ok := jdVal.(string)
	if !ok {
		return nil, fmt.Errorf("JD parameter must be a string")
	}

	query, ok := queryVal.(string)
	if !ok {
		return nil, fmt.Errorf("query parameter must be a string")
	}

	// 可选参数 underline，默认为空字符串
	underline := ""
	if underlineVal, ok := arguments["underline"]; ok {
		if u, ok := underlineVal.(string); ok {
			underline = u
		}
	}

	if resume == "" || jd == "" || query == "" {
		return nil, fmt.Errorf("resume, JD, and query cannot be empty")
	}

	// 调用简历模拟面试API（流式）
	promptParam := map[string]interface{}{
		"resume":    resume,
		"underline": underline,
		"JD":        jd,
		"query":     query,
	}

	result, err := callVoiceCloudAPI(ctx, "1958703258505879554", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("resume interview API call failed: %v", err)
	}

	return result, nil
}

// resumeGenerate 简历生成工具
func resumeGenerate(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	queryVal, ok := arguments["query"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: query")
	}

	query, ok := queryVal.(string)
	if !ok {
		return nil, fmt.Errorf("query parameter must be a string")
	}

	// 可选参数 JD，默认为空字符串
	jd := ""
	if jdVal, ok := arguments["JD"]; ok {
		if j, ok := jdVal.(string); ok {
			jd = j
		}
	}

	if query == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}

	// 调用简历生成API（流式）
	promptParam := map[string]interface{}{
		"query": query,
		"JD":    jd,
	}

	result, err := callVoiceCloudAPI(ctx, "1960161889898242050", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("resume generate API call failed: %v", err)
	}

	return result, nil
}

// resumeGlobalPolish 简历全局润色工具
func resumeGlobalPolish(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	resumeVal, ok := arguments["resume"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: resume")
	}

	jdVal, ok := arguments["JD"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: JD")
	}

	resume, ok := resumeVal.(string)
	if !ok {
		return nil, fmt.Errorf("resume parameter must be a string")
	}

	jd, ok := jdVal.(string)
	if !ok {
		return nil, fmt.Errorf("JD parameter must be a string")
	}

	if resume == "" || jd == "" {
		return nil, fmt.Errorf("resume and JD cannot be empty")
	}

	// 调用简历全局润色API（流式）
	promptParam := map[string]interface{}{
		"resume": resume,
		"JD":     jd,
	}

	result, err := callVoiceCloudAPI(ctx, "1960162427423465473", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("resume global polish API call failed: %v", err)
	}

	return result, nil
}

// ========== 工具依赖测试链实现 ==========

// toolStep1GetUserInfo 工具一：获取用户基础信息
func toolStep1GetUserInfo(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	// 获取参数
	nameVal, ok := arguments["name"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: name")
	}
	name, ok := nameVal.(string)
	if !ok {
		return nil, fmt.Errorf("name parameter must be a string")
	}

	ageVal, ok := arguments["age"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: age")
	}
	age, ok := ageVal.(float64)
	if !ok {
		return nil, fmt.Errorf("age parameter must be a number")
	}

	// 生成用户ID（基于姓名和年龄的简单哈希）
	userID := fmt.Sprintf("USER_%s_%d_%d", name, int(age), time.Now().Unix()%1000)

	// 构建结果
	result := map[string]interface{}{
		"user_id":   userID,
		"name":      name,
		"age":       int(age),
		"timestamp": time.Now().Unix(),
	}

	return result, nil
}

// toolStep2ProcessInfo 工具二：处理用户信息，生成问候语
func toolStep2ProcessInfo(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	// 获取用户ID
	userIDVal, ok := arguments["user_id"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_id")
	}
	userID, ok := userIDVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_id parameter must be a string")
	}

	// 获取问候风格（可选）
	greetingStyle := "friendly"
	if styleVal, ok := arguments["greeting_style"]; ok {
		if style, ok := styleVal.(string); ok {
			greetingStyle = style
		}
	}

	// 根据风格生成问候语
	var greeting string
	switch greetingStyle {
	case "formal":
		greeting = fmt.Sprintf("尊敬的用户 %s，您好！", userID)
	case "casual":
		greeting = fmt.Sprintf("嗨 %s！", userID)
	case "friendly":
		greeting = fmt.Sprintf("你好呀，%s 朋友！", userID)
	default:
		greeting = fmt.Sprintf("Hello %s!", userID)
	}

	// 构建结果
	result := map[string]interface{}{
		"user_id":        userID,
		"greeting":       greeting,
		"greeting_style": greetingStyle,
		"processed_at":   time.Now().Unix(),
	}

	return result, nil
}

// toolStep3CombineResults 工具三：组合前面两个工具的结果
func toolStep3CombineResults(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	// 获取用户ID
	userIDVal, ok := arguments["user_id"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_id")
	}
	userID, ok := userIDVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_id parameter must be a string")
	}

	// 获取问候语
	greetingVal, ok := arguments["greeting"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: greeting")
	}
	greeting, ok := greetingVal.(string)
	if !ok {
		return nil, fmt.Errorf("greeting parameter must be a string")
	}

	// 是否包含时间戳（可选）
	includeTimestamp := true
	if tsVal, ok := arguments["include_timestamp"]; ok {
		if ts, ok := tsVal.(bool); ok {
			includeTimestamp = ts
		}
	}

	// 生成完整报告
	report := fmt.Sprintf("===== 用户报告 =====\n")
	report += fmt.Sprintf("用户ID: %s\n", userID)
	report += fmt.Sprintf("问候语: %s\n", greeting)

	if includeTimestamp {
		report += fmt.Sprintf("生成时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	}

	report += "===================\n"
	report += "此报告综合了用户基础信息和个性化问候语"

	// 构建结果
	result := map[string]interface{}{
		"user_id":           userID,
		"greeting":          greeting,
		"full_report":       report,
		"include_timestamp": includeTimestamp,
		"generated_at":      time.Now().Unix(),
	}

	return result, nil
}
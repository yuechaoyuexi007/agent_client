package tools

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

	// ========== resume 分组 ==========
	if r.isGroupEnabled("resume") {
		r.registerResumeTools()
	}

	// ========== email 分组 ==========
	if r.isGroupEnabled("email") {
		r.registerEmailTools()
	}

	// ========== writing 分组 ==========
	if r.isGroupEnabled("writing") {
		r.registerWritingTools()
	}

	// ========== document 分组 ==========
	if r.isGroupEnabled("document") {
		r.registerDocumentTools()
	}

	// ========== test 分组 ==========
	if r.isGroupEnabled("test") {
		r.registerTestTools()
	}
}

// ###################  工具注册 ####################

// registerBasicTools 注册基础工具
func (r *LocalToolRegistry) registerBasicTools() {
	// 获取当前日期工具
	r.RegisterTool(&LocalTool{
		Name:        "get_current_date",
		Description: "获取当前日期，支持多种格式",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"format": map[string]interface{}{
					"type":        "string",
					"description": "日期格式: date(2006-01-02), datetime(2006-01-02 15:04:05), iso8601(ISO8601格式), custom(自定义格式)",
					"enum":        []string{"date", "datetime", "iso8601", "custom"},
					"default":     "date",
				},
				"custom_format": map[string]interface{}{
					"type":        "string",
					"description": "自定义日期格式，仅当format为custom时有效，使用Go时间格式",
				},
			},
		},
		Function: getCurrentDate,
	})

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

	// 翻译工具
	r.RegisterTool(&LocalTool{
		Name:        "text_translate",
		Description: "中英文翻译工具，根据用户要求进行中译英或英译中",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"text": map[string]interface{}{
					"type":        "string",
					"description": "需要翻译的文本内容",
				},
				"requirement": map[string]interface{}{
					"type":        "string",
					"description": "用户的翻译要求，如目标语言、翻译风格等",
				},
			},
			"required": []string{"text", "requirement"},
		},
		Function: textTranslate,
	})

	// 图片生成工具
	r.RegisterTool(&LocalTool{
		Name:        "image_generate",
		Description: "AI图片生成工具，支持文生图和图生图两种模式。可以根据文本描述生成图片，也可以基于参考图片进行图片生成",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "图片生成的文本描述（prompt），描述你想要生成的图片内容",
				},
				"image_url": map[string]interface{}{
					"type":        "string",
					"description": "参考图片URL（可选），如果提供则使用图生图模式，根据参考图片生成新图片",
				},
			},
			"required": []string{"query"},
		},
		Function: imageGenerate,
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

	// 简历优化工具，根据修改建议进行优化
	r.RegisterTool(&LocalTool{
		Name:        "resume_optimize",
		Description: "简历优化工具,该工具依赖于简历简易工具。根据简历全文内容、JD(岗位描述)、用户关注内容(选中内容)和优化建议(resume_advice工具(简历优化建议工具)的结果)进行优化修改",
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
					"description": "优化建议，resume_advice工具(简历优化建议工具)的结果",			
				},
			},
			"required": []string{"resume", "JD","suggestion"},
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

	// 简历全局润色工具  这个工具待定还是否保留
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

// registerEmailTools 注册邮件处理工具
func (r *LocalToolRegistry) registerEmailTools() {
	// 邮件助手-生成
	r.RegisterTool(&LocalTool{
		Name:        "email_generate",
		Description: "邮件生成工具，根据用户输入和参考信息生成邮件内容",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"user_input": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的邮件生成需求，包括邮件主题、收件人、目的等信息",
				},
				"reference_content": map[string]interface{}{
					"type":        "string",
					"description": "参考信息，可以是搜索结果或PDF解析内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"user_input"},
		},
		Function: emailGenerate,
	})

	// 邮件助手-扩写
	r.RegisterTool(&LocalTool{
		Name:        "email_expand",
		Description: "邮件扩写工具，将选中的邮件内容进行扩写，使其更详细丰富",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"original_content": map[string]interface{}{
					"type":        "string",
					"description": "需要扩写的内容（划词内容）",
				},
				"user_input": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的扩写要求",
				},
				"full_context": map[string]interface{}{
					"type":        "string",
					"description": "邮件全文内容",
				},
				"reference_content": map[string]interface{}{
					"type":        "string",
					"description": "参考信息，可以是搜索结果或PDF解析内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"original_content", "user_input", "full_context"},
		},
		Function: emailExpand,
	})

	// 邮件助手-缩写
	r.RegisterTool(&LocalTool{
		Name:        "email_summarize",
		Description: "邮件缩写工具，将选中的邮件内容进行缩写，使其更简洁",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"original_content": map[string]interface{}{
					"type":        "string",
					"description": "需要缩写的内容（划词内容）",
				},
				"user_input": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的缩写要求",
				},
				"full_context": map[string]interface{}{
					"type":        "string",
					"description": "邮件全文内容",
				},
				"reference_content": map[string]interface{}{
					"type":        "string",
					"description": "参考信息，可以是搜索结果或PDF解析内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"original_content", "user_input", "full_context"},
		},
		Function: emailSummarize,
	})

	// 邮件助手-润色
	r.RegisterTool(&LocalTool{
		Name:        "email_polish",
		Description: "邮件润色工具，对选中的邮件内容进行润色优化，提升表达质量",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"original_content": map[string]interface{}{
					"type":        "string",
					"description": "需要润色的内容（划词内容）",
				},
				"user_input": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的润色要求",
				},
				"full_context": map[string]interface{}{
					"type":        "string",
					"description": "邮件全文内容",
				},
				"reference_content": map[string]interface{}{
					"type":        "string",
					"description": "参考信息，可以是搜索结果或PDF解析内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"original_content", "user_input", "full_context"},
		},
		Function: emailPolish,
	})
}

// registerWritingTools 注册通用写作工具
func (r *LocalToolRegistry) registerWritingTools() {
	// 文章写作工具
	r.RegisterTool(&LocalTool{
		Name:        "article_write",
		Description: "文章写作工具，根据用户输入生成一篇完整的文章",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的文章写作需求，包括主题、要点、风格、字数等要求",
				},
			},
			"required": []string{"query"},
		},
		Function: articleWrite,
	})
}

// registerDocumentTools 注册文书写作工具
func (r *LocalToolRegistry) registerDocumentTools() {
	// 文书助手-生成
	r.RegisterTool(&LocalTool{
		Name:        "document_generate",
		Description: "文书生成工具，根据用户输入和参考信息生成文书内容",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"user_input": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的文书生成需求，包括文书类型、目的、要点等信息",
				},
				"reference_content": map[string]interface{}{
					"type":        "string",
					"description": "参考信息，可以是搜索结果或PDF解析内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"user_input"},
		},
		Function: documentGenerate,
	})

	// 文书助手-扩写
	r.RegisterTool(&LocalTool{
		Name:        "document_expand",
		Description: "文书扩写工具，将选中的文书内容进行扩写，使其更详细丰富",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"original_content": map[string]interface{}{
					"type":        "string",
					"description": "需要扩写的内容（划词内容）",
				},
				"user_input": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的扩写要求",
				},
				"full_context": map[string]interface{}{
					"type":        "string",
					"description": "文书全文内容",
				},
				"reference_content": map[string]interface{}{
					"type":        "string",
					"description": "参考信息，可以是搜索结果或PDF解析内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"original_content", "user_input", "full_context"},
		},
		Function: documentExpand,
	})

	// 文书助手-缩写
	r.RegisterTool(&LocalTool{
		Name:        "document_summarize",
		Description: "文书缩写工具，将选中的文书内容进行缩写，使其更简洁",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"original_content": map[string]interface{}{
					"type":        "string",
					"description": "需要缩写的内容（划词内容）",
				},
				"user_input": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的缩写要求",
				},
				"full_context": map[string]interface{}{
					"type":        "string",
					"description": "文书全文内容",
				},
				"reference_content": map[string]interface{}{
					"type":        "string",
					"description": "参考信息，可以是搜索结果或PDF解析内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"original_content", "user_input", "full_context"},
		},
		Function: documentSummarize,
	})

	// 文书助手-润色
	r.RegisterTool(&LocalTool{
		Name:        "document_polish",
		Description: "文书润色工具，对选中的文书内容进行润色优化，提升表达质量",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"original_content": map[string]interface{}{
					"type":        "string",
					"description": "需要润色的内容（划词内容）",
				},
				"user_input": map[string]interface{}{
					"type":        "string",
					"description": "用户输入的润色要求",
				},
				"full_context": map[string]interface{}{
					"type":        "string",
					"description": "文书全文内容",
				},
				"reference_content": map[string]interface{}{
					"type":        "string",
					"description": "参考信息，可以是搜索结果或PDF解析内容，没有时传入空字符串",
					"default":     "",
				},
			},
			"required": []string{"original_content", "user_input", "full_context"},
		},
		Function: documentPolish,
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

//################### 工具实现函数 ######################

// getCurrentDate 获取当前日期
func getCurrentDate(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	format := "date" // 默认格式
	if f, ok := arguments["format"]; ok {
		if s, ok := f.(string); ok {
			format = s
		}
	}

	now := time.Now()

	switch format {
	case "date":
		return map[string]interface{}{
			"date":   now.Format("2006-01-02"),
			"format": "date",
		}, nil
	case "datetime":
		return map[string]interface{}{
			"date":   now.Format("2006-01-02 15:04:05"),
			"format": "datetime",
		}, nil
	case "iso8601":
		return map[string]interface{}{
			"date":   now.Format(time.RFC3339),
			"format": "iso8601",
		}, nil
	case "custom":
		customFormat := "2006-01-02" // 默认自定义格式
		if cf, ok := arguments["custom_format"]; ok {
			if cfs, ok := cf.(string); ok && cfs != "" {
				customFormat = cfs
			}
		}
		return map[string]interface{}{
			"date":          now.Format(customFormat),
			"format":        "custom",
			"custom_format": customFormat,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported date format: %s", format)
	}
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
						Role:       "tool",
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

// textTranslate 翻译工具
func textTranslate(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	textVal, ok := arguments["text"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: text")
	}

	requirementVal, ok := arguments["requirement"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: requirement")
	}

	text, ok := textVal.(string)
	if !ok {
		return nil, fmt.Errorf("text parameter must be a string")
	}

	requirement, ok := requirementVal.(string)
	if !ok {
		return nil, fmt.Errorf("requirement parameter must be a string")
	}

	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	if requirement == "" {
		return nil, fmt.Errorf("requirement cannot be empty")
	}

	// 调用翻译API（流式）- 暂时使用文本润色的prompt_id作为示例
	promptParam := map[string]interface{}{
		"input":       text,
		"requirement": requirement,
	}

	result, err := callVoiceCloudAPI(ctx, "1958069775634833409", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("text translate API call failed: %v", err)
	}

	return result, nil
}

// ImageGenerateRequest 图片生成API请求结构
type ImageGenerateRequest struct {
	Model     string                 `json:"model"`
	Platform  string                 `json:"platform"`
	ExtParams map[string]interface{} `json:"extParams"`
}

// ImageGenerateResponse 图片生成API响应结构
type ImageGenerateResponse struct {
	Created int64 `json:"created"`
	Data    []struct {
		URL string `json:"url"`
	} `json:"data"`
}

// imageGenerate 图片生成工具
func imageGenerate(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	// 获取必需参数：query
	queryVal, ok := arguments["query"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: query")
	}

	query, ok := queryVal.(string)
	if !ok {
		return nil, fmt.Errorf("query parameter must be a string")
	}

	if query == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}

	// 获取可选参数：image_url
	imageURL := ""
	if imageURLVal, ok := arguments["image_url"]; ok {
		if url, ok := imageURLVal.(string); ok {
			imageURL = url
		}
	}

	// 构建请求参数
	extParams := map[string]interface{}{
		"prompt":          query,
		"response_format": "url",
		"size":            "1024x1024",
		"seed":            12,
		"watermark":       true,
	}

	// 如果提供了参考图片URL，使用图生图模式
	if imageURL != "" {
		extParams["image"] = imageURL
		fmt.Printf("🎨 图生图模式 - 参考图片: %s\n", imageURL)
	} else {
		fmt.Printf("🎨 文生图模式\n")
	}

	// 构建请求体
	reqBody := ImageGenerateRequest{
		Model:     "doubao-seedream-4.0",
		Platform:  "volces",
		ExtParams: extParams,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	// 创建HTTP请求
	apiURL := "https://imodel.xfinfr.com/api/v1/images/generate"
	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer sk-5tHfhxVl47DHljvkPfDBxF8PBQ0nCIGd ")

	// 发送请求
	client := &http.Client{Timeout: 60 * time.Second}
	httpResp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer httpResp.Body.Close()

	// 检查HTTP状态码
	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("API request failed with status %d: %s", httpResp.StatusCode, string(respBody))
	}

	// 解析响应
	var apiResp ImageGenerateResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	// 提取图片URL
	if len(apiResp.Data) == 0 || apiResp.Data[0].URL == "" {
		return nil, fmt.Errorf("no image URL in response")
	}

	imageResultURL := apiResp.Data[0].URL
	fmt.Printf("✅ 图片生成成功！URL: %s\n", imageResultURL)

	// 返回图片URL
	return map[string]interface{}{
		"image_url": imageResultURL,
		"prompt":    query,
		"mode":      map[bool]string{true: "图生图", false: "文生图"}[imageURL != ""],
	}, nil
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

// ========== 邮件处理工具实现 ==========

// emailGenerate 邮件生成工具
func emailGenerate(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	userInputVal, ok := arguments["user_input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_input")
	}

	userInput, ok := userInputVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_input parameter must be a string")
	}

	if userInput == "" {
		return nil, fmt.Errorf("user_input cannot be empty")
	}

	// 可选参数 reference_content，默认为空字符串
	referenceContent := ""
	if refVal, ok := arguments["reference_content"]; ok {
		if ref, ok := refVal.(string); ok {
			referenceContent = ref
		}
	}

	// 调用邮件生成API（流式）
	promptParam := map[string]interface{}{
		"user_input":        userInput,
		"reference_content": referenceContent,
	}

	result, err := callVoiceCloudAPI(ctx, "1978751460996456449", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("email generate API call failed: %v", err)
	}

	return result, nil
}

// emailExpand 邮件扩写工具
func emailExpand(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	originalContentVal, ok := arguments["original_content"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: original_content")
	}

	userInputVal, ok := arguments["user_input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_input")
	}

	fullContextVal, ok := arguments["full_context"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: full_context")
	}

	originalContent, ok := originalContentVal.(string)
	if !ok {
		return nil, fmt.Errorf("original_content parameter must be a string")
	}

	userInput, ok := userInputVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_input parameter must be a string")
	}

	fullContext, ok := fullContextVal.(string)
	if !ok {
		return nil, fmt.Errorf("full_context parameter must be a string")
	}

	// 可选参数 reference_content，默认为空字符串
	referenceContent := ""
	if refVal, ok := arguments["reference_content"]; ok {
		if ref, ok := refVal.(string); ok {
			referenceContent = ref
		}
	}

	if originalContent == "" || userInput == "" || fullContext == "" {
		return nil, fmt.Errorf("original_content, user_input, and full_context cannot be empty")
	}

	// 调用邮件扩写API（流式）
	promptParam := map[string]interface{}{
		"original_content":  originalContent,
		"user_input":        userInput,
		"full_context":      fullContext,
		"reference_content": referenceContent,
	}

	result, err := callVoiceCloudAPI(ctx, "1978751736499314689", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("email expand API call failed: %v", err)
	}

	return result, nil
}

// emailSummarize 邮件缩写工具
func emailSummarize(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	originalContentVal, ok := arguments["original_content"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: original_content")
	}

	userInputVal, ok := arguments["user_input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_input")
	}

	fullContextVal, ok := arguments["full_context"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: full_context")
	}

	originalContent, ok := originalContentVal.(string)
	if !ok {
		return nil, fmt.Errorf("original_content parameter must be a string")
	}

	userInput, ok := userInputVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_input parameter must be a string")
	}

	fullContext, ok := fullContextVal.(string)
	if !ok {
		return nil, fmt.Errorf("full_context parameter must be a string")
	}

	// 可选参数 reference_content，默认为空字符串
	referenceContent := ""
	if refVal, ok := arguments["reference_content"]; ok {
		if ref, ok := refVal.(string); ok {
			referenceContent = ref
		}
	}

	if originalContent == "" || userInput == "" || fullContext == "" {
		return nil, fmt.Errorf("original_content, user_input, and full_context cannot be empty")
	}

	// 调用邮件缩写API（流式）
	promptParam := map[string]interface{}{
		"original_content":  originalContent,
		"user_input":        userInput,
		"full_context":      fullContext,
		"reference_content": referenceContent,
	}

	result, err := callVoiceCloudAPI(ctx, "1978752202230636546", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("email summarize API call failed: %v", err)
	}

	return result, nil
}

// emailPolish 邮件润色工具
func emailPolish(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	originalContentVal, ok := arguments["original_content"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: original_content")
	}

	userInputVal, ok := arguments["user_input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_input")
	}

	fullContextVal, ok := arguments["full_context"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: full_context")
	}

	originalContent, ok := originalContentVal.(string)
	if !ok {
		return nil, fmt.Errorf("original_content parameter must be a string")
	}

	userInput, ok := userInputVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_input parameter must be a string")
	}

	fullContext, ok := fullContextVal.(string)
	if !ok {
		return nil, fmt.Errorf("full_context parameter must be a string")
	}

	// 可选参数 reference_content，默认为空字符串
	referenceContent := ""
	if refVal, ok := arguments["reference_content"]; ok {
		if ref, ok := refVal.(string); ok {
			referenceContent = ref
		}
	}

	if originalContent == "" || userInput == "" || fullContext == "" {
		return nil, fmt.Errorf("original_content, user_input, and full_context cannot be empty")
	}

	// 调用邮件润色API（流式）
	promptParam := map[string]interface{}{
		"original_content":  originalContent,
		"user_input":        userInput,
		"full_context":      fullContext,
		"reference_content": referenceContent,
	}

	result, err := callVoiceCloudAPI(ctx, "1978752497941651458", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("email polish API call failed: %v", err)
	}

	return result, nil
}

// ========== 通用写作工具实现 ==========

// articleWrite 文章写作工具
func articleWrite(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	queryVal, ok := arguments["query"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: query")
	}

	query, ok := queryVal.(string)
	if !ok {
		return nil, fmt.Errorf("query parameter must be a string")
	}

	if query == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}

	// 调用文章写作API（流式）- 暂时使用简历生成的prompt_id作为示例
	promptParam := map[string]interface{}{
		"query": query,
	}

	result, err := callVoiceCloudAPI(ctx, "1960161889898242050", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("article write API call failed: %v", err)
	}

	return result, nil
}

// ========== 文书写作工具实现 ==========

// documentGenerate 文书生成工具
func documentGenerate(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	userInputVal, ok := arguments["user_input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_input")
	}

	userInput, ok := userInputVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_input parameter must be a string")
	}

	if userInput == "" {
		return nil, fmt.Errorf("user_input cannot be empty")
	}

	// 可选参数 reference_content，默认为空字符串
	referenceContent := ""
	if refVal, ok := arguments["reference_content"]; ok {
		if ref, ok := refVal.(string); ok {
			referenceContent = ref
		}
	}

	// 调用文书生成API（流式）
	promptParam := map[string]interface{}{
		"user_input":        userInput,
		"reference_content": referenceContent,
	}

	result, err := callVoiceCloudAPI(ctx, "1978746258855731202", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("document generate API call failed: %v", err)
	}

	return result, nil
}

// documentExpand 文书扩写工具
func documentExpand(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	originalContentVal, ok := arguments["original_content"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: original_content")
	}

	userInputVal, ok := arguments["user_input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_input")
	}

	fullContextVal, ok := arguments["full_context"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: full_context")
	}

	originalContent, ok := originalContentVal.(string)
	if !ok {
		return nil, fmt.Errorf("original_content parameter must be a string")
	}

	userInput, ok := userInputVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_input parameter must be a string")
	}

	fullContext, ok := fullContextVal.(string)
	if !ok {
		return nil, fmt.Errorf("full_context parameter must be a string")
	}

	// 可选参数 reference_content，默认为空字符串
	referenceContent := ""
	if refVal, ok := arguments["reference_content"]; ok {
		if ref, ok := refVal.(string); ok {
			referenceContent = ref
		}
	}

	if originalContent == "" || userInput == "" || fullContext == "" {
		return nil, fmt.Errorf("original_content, user_input, and full_context cannot be empty")
	}

	// 调用文书扩写API（流式）
	promptParam := map[string]interface{}{
		"original_content":  originalContent,
		"user_input":        userInput,
		"full_context":      fullContext,
		"reference_content": referenceContent,
	}

	result, err := callVoiceCloudAPI(ctx, "1978746738637971457", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("document expand API call failed: %v", err)
	}

	return result, nil
}

// documentSummarize 文书缩写工具
func documentSummarize(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	originalContentVal, ok := arguments["original_content"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: original_content")
	}

	userInputVal, ok := arguments["user_input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_input")
	}

	fullContextVal, ok := arguments["full_context"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: full_context")
	}

	originalContent, ok := originalContentVal.(string)
	if !ok {
		return nil, fmt.Errorf("original_content parameter must be a string")
	}

	userInput, ok := userInputVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_input parameter must be a string")
	}

	fullContext, ok := fullContextVal.(string)
	if !ok {
		return nil, fmt.Errorf("full_context parameter must be a string")
	}

	// 可选参数 reference_content，默认为空字符串
	referenceContent := ""
	if refVal, ok := arguments["reference_content"]; ok {
		if ref, ok := refVal.(string); ok {
			referenceContent = ref
		}
	}

	if originalContent == "" || userInput == "" || fullContext == "" {
		return nil, fmt.Errorf("original_content, user_input, and full_context cannot be empty")
	}

	// 调用文书缩写API（流式）
	promptParam := map[string]interface{}{
		"original_content":  originalContent,
		"user_input":        userInput,
		"full_context":      fullContext,
		"reference_content": referenceContent,
	}

	result, err := callVoiceCloudAPI(ctx, "1978747188229611522", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("document summarize API call failed: %v", err)
	}

	return result, nil
}

// documentPolish 文书润色工具
func documentPolish(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
	originalContentVal, ok := arguments["original_content"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: original_content")
	}

	userInputVal, ok := arguments["user_input"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: user_input")
	}

	fullContextVal, ok := arguments["full_context"]
	if !ok {
		return nil, fmt.Errorf("missing required parameter: full_context")
	}

	originalContent, ok := originalContentVal.(string)
	if !ok {
		return nil, fmt.Errorf("original_content parameter must be a string")
	}

	userInput, ok := userInputVal.(string)
	if !ok {
		return nil, fmt.Errorf("user_input parameter must be a string")
	}

	fullContext, ok := fullContextVal.(string)
	if !ok {
		return nil, fmt.Errorf("full_context parameter must be a string")
	}

	// 可选参数 reference_content，默认为空字符串
	referenceContent := ""
	if refVal, ok := arguments["reference_content"]; ok {
		if ref, ok := refVal.(string); ok {
			referenceContent = ref
		}
	}

	if originalContent == "" || userInput == "" || fullContext == "" {
		return nil, fmt.Errorf("original_content, user_input, and full_context cannot be empty")
	}

	// 调用文书润色API（流式）
	promptParam := map[string]interface{}{
		"original_content":  originalContent,
		"user_input":        userInput,
		"full_context":      fullContext,
		"reference_content": referenceContent,
	}

	result, err := callVoiceCloudAPI(ctx, "1978747411492413441", promptParam, resp)
	if err != nil {
		return nil, fmt.Errorf("document polish API call failed: %v", err)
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
	report := "===== 用户报告 =====\n"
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
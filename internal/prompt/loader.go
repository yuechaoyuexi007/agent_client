package prompt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// PromptDir prompt文件目录
	PromptDir = "prompt"

	// 特殊配置
	BasicGroup             = "basic"              // 基础工具组，总是存在
	AllGroup               = "all"                // 全部工具组
	GeneralAssistantPrompt = "general_assistant.md" // 通用助手（降级选项）
)

// GetSystemPrompt 根据启用的工具组选择合适的system prompt
// 选择策略：
// 1. 过滤掉basic（因为它总是存在）
// 2. 如果剩余恰好1个其他分组 → 使用该分组的prompt文件
// 3. 如果剩余0个或多于1个 → 使用通用prompt
// 4. 如果对应文件不存在 → 降级到通用prompt
func GetSystemPrompt(enabledGroups []string) (string, string, error) {
	promptFile := selectPromptFile(enabledGroups)
	promptPath := filepath.Join(PromptDir, promptFile)

	content, err := os.ReadFile(promptPath)
	if err != nil {
		// 如果文件不存在，尝试使用通用prompt作为降级方案
		if os.IsNotExist(err) && promptFile != GeneralAssistantPrompt {
			fallbackPath := filepath.Join(PromptDir, GeneralAssistantPrompt)
			content, err = os.ReadFile(fallbackPath)
			if err != nil {
				return "", "", fmt.Errorf("无法加载prompt文件 %s 和降级文件 %s: %v", promptPath, fallbackPath, err)
			}
			return string(content), GeneralAssistantPrompt, nil
		}
		return "", "", fmt.Errorf("无法加载prompt文件 %s: %v", promptPath, err)
	}

	return string(content), promptFile, nil
}

// selectPromptFile 根据工具组选择prompt文件（配置驱动）
func selectPromptFile(enabledGroups []string) string {
	// 如果没有配置工具组，使用通用prompt
	if len(enabledGroups) == 0 {
		return GeneralAssistantPrompt
	}

	// 如果配置了all，使用通用prompt
	for _, group := range enabledGroups {
		if group == AllGroup {
			return GeneralAssistantPrompt
		}
	}

	// 过滤掉basic，因为它总是存在且不影响助手类型选择
	var nonBasicGroups []string
	for _, group := range enabledGroups {
		if group != BasicGroup {
			nonBasicGroups = append(nonBasicGroups, group)
		}
	}

	// 如果剩余恰好1个其他分组，使用该分组的prompt
	if len(nonBasicGroups) == 1 {
		groupName := nonBasicGroups[0]
		return fmt.Sprintf("%s_assistant.md", groupName)
	}

	// 如果剩余0个或多于1个，使用通用prompt
	return GeneralAssistantPrompt
}

// GetPromptType 获取prompt类型的友好名称
func GetPromptType(promptFile string) string {
	// 移除 _assistant.md 后缀获取类型名
	if strings.HasSuffix(promptFile, "_assistant.md") {
		typeName := strings.TrimSuffix(promptFile, "_assistant.md")
		switch typeName {
		case "text":
			return "文本处理助手"
		case "resume":
			return "简历优化助手"
		case "basic":
			return "基础工具助手"
		case "general":
			return "通用助手"
		default:
			// 返回首字母大写的类型名
			return strings.Title(typeName) + "助手"
		}
	}
	return "未知类型"
}

package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "agent_client/mcp"

    "github.com/sashabaranov/go-openai"
)

func main() {
    ctx := context.Background()

    // 创建OpenAI客户端
    openaiClient := NewOpenaiCli()

    // 配置MCP服务器
    mcpConfigs := []*mcp.MCPServerConfig{
        {
            Name:      "test-mcp",
            Transport: "http",
            URL:       "http://172.31.114.60:7004/mcp",
            Headers: map[string]string{
                "Accept": "application/json, text/event-stream",
            },
            Enabled: true,
            Timeout: struct {
                Seconds int64 `json:"seconds"`
            }{Seconds: 30},
        },
    }

    // 创建MCP管理器
    mcpManager := mcp.NewMCPManager(mcpConfigs)
    defer mcpManager.CloseAll()

    // 获取所有会话
    sessions := mcpManager.ListSessions()
    var mcpSessions []*mcp.Session
    for _, session := range sessions {
        mcpSessions = append(mcpSessions, session)
    }

    // 创建本地工具注册表
    localRegistry := NewLocalToolRegistry()
    fmt.Printf("本地工具注册表已创建，包含 %d 个工具\n", len(localRegistry.ListTools()))

    // 准备对话消息
    messages := []LLMMessage{
        {
            Role:    openai.ChatMessageRoleUser,
            Content: "请生成一个1到100之间的随机数，然后计算5+10的结果，最后把'Hello World'转换为大写",
        },
    }

    fmt.Println("开始与AI助手对话...")

    // 使用流式聊天与工具支持
    respChan, err := openaiClient.ChatStreamWithTools(ctx, messages, mcpSessions, localRegistry)
    if err != nil {
        log.Fatalf("创建聊天流失败: %v", err)
    }

    // 处理响应
    go func() {
        for response := range respChan {
            if response.Code != 0 {
                fmt.Printf("错误: %s\n", response.Msg)
                continue
            }

            if response.FinishFlag {
                fmt.Println("\n对话结束")
                return
            }

            if response.Content != "" {
                fmt.Print(response.Content)
            }

            if response.ReasoningContent != "" {
                fmt.Printf("[推理] %s\n", response.ReasoningContent)
            }

            if len(response.ToolCalls) > 0 {
                fmt.Printf("\n[工具调用] %d个工具被调用\n", len(response.ToolCalls))
            }

            if response.ToolCallID != "" {
                fmt.Printf("\n [工具结果] %s\n", response.Content)
            }
        }
    }()

    // 等待一段时间让流式响应完成
    time.Sleep(10 * time.Second)

    // 演示其他功能
    fmt.Println("\n\n=== 演示普通聊天 ===")
    simpleMessages := []LLMMessage{
        {
            Role:    openai.ChatMessageRoleUser,
            Content: "请用一句话介绍Go语言",
        },
    }

    // 非流式聊天
    response, err := openaiClient.Chat(ctx, simpleMessages, 0.7)
    if err != nil {
        log.Printf("聊天失败: %v", err)
    } else {
        fmt.Printf("AI回复: %s\n", response.Content)
        if response.Usage != nil {
            fmt.Printf("Token使用情况 - 输入: %d, 输出: %d, 总计: %d\n",
                response.Usage.PromptTokens,
                response.Usage.CompletionTokens,
                response.Usage.TotalTokens)
        }
    }

    // 演示流式聊天
    fmt.Println("\n=== 演示流式聊天 ===")
    streamChan, err := openaiClient.ChatStream(ctx, simpleMessages, 0.7)
    if err != nil {
        log.Printf("创建流式聊天失败: %v", err)
    } else {
        fmt.Print("流式回复: ")
        for streamResp := range streamChan {
            if streamResp.Code != 0 {
                fmt.Printf("\n错误: %s\n", streamResp.Msg)
                break
            }
            if streamResp.FinishFlag {
                fmt.Println("\n流式聊天结束")
                break
            }
            fmt.Print(streamResp.Content)
            time.Sleep(50 * time.Millisecond)
        }
    }
    fmt.Println("\n程序执行完成")
}

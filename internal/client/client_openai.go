package client

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "os"
    "strings"
    "sync"
    "time"

    "agent_client/internal/config"
    "agent_client/internal/logger"
    "agent_client/internal/tools"
    "agent_client/internal/utils"
    "agent_client/pkg/common"
    "agent_client/pkg/mcp"

    "github.com/google/uuid"
    "github.com/sashabaranov/go-openai"
)

type OpenaiCli struct {
    client *openai.Client
    model  string
    round  int32
}

func NewOpenaiCli(cfg config.OpenAIConfig) *OpenaiCli {
    openaiConf := openai.DefaultConfig(cfg.APIKey)
    openaiConf.BaseURL = cfg.BaseURL
    return &OpenaiCli{
        client: openai.NewClientWithConfig(openaiConf),
        model:  cfg.Model,
        round:  cfg.MaxRounds,
    }
}

func (q *OpenaiCli) Chat(ctx context.Context, messages []common.LLMMessage, temp float64) (res *common.LLMResponse, err error) {
    chatMessages := LLMMessagesToOpenAIChatCompletionMessages(messages)
    resp, err := q.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
        Model:       q.model,
        Temperature: float32(temp),
        Messages:    chatMessages,
    })
    if err != nil {
        return nil, fmt.Errorf("Qwen7B.Chat error: %w", err)
    }
    if len(resp.Choices) == 0 {
        return &common.LLMResponse{
            Code:       -1,
            FinishFlag: true,
            Content:    "",
            Status:     common.LastIndex,
            SID:        resp.ID,
            Usage: &common.Usage{
                QuestionTokens:   0,
                PromptTokens:     resp.Usage.PromptTokens,
                CompletionTokens: resp.Usage.CompletionTokens,
                TotalTokens:      resp.Usage.TotalTokens,
            },
        }, nil
    }

    return &common.LLMResponse{
        Code:       0,
        FinishFlag: true,
        Content:    resp.Choices[0].Message.Content,
        Status:     common.LastIndex,
        SID:        resp.ID,
        Usage: &common.Usage{
            QuestionTokens:   0,
            PromptTokens:     resp.Usage.PromptTokens,
            CompletionTokens: resp.Usage.CompletionTokens,
            TotalTokens:      resp.Usage.TotalTokens,
        },
    }, nil
}

func (q *OpenaiCli) ChatStream(ctx context.Context, messages []common.LLMMessage, temp float64) (chan *common.LLMResponse, error) {
    resp := make(chan *common.LLMResponse, 1024)
    utils.SafeGo(ctx, func() {
        var err error
        code := new(int)
        *code = 0
        chatMessages := LLMMessagesToOpenAIChatCompletionMessages(messages)
        stream, err := q.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
            Model:       q.model,
            Temperature: float32(temp),
            Messages:    chatMessages,
            Stream:      true,
        })
        if err != nil {
            resp <- &common.LLMResponse{Code: 1, FinishFlag: true}
            return
        }
        defer func(stream *openai.ChatCompletionStream) {
            err := stream.Close()
            if err != nil {
                return
            }
        }(stream)
        for {
            response, err := stream.Recv()
            if errors.Is(err, io.EOF) {
                resp <- &common.LLMResponse{Code: 0, FinishFlag: true}
                return
            }
            if err != nil {
                *code = 1
                resp <- &common.LLMResponse{Code: 1, FinishFlag: true}
                return
            }
            if len(response.Choices) == 0 || len(response.Choices[0].Delta.Content) == 0 {
                // fmt.PrintF("Qwen7B.ChatStream response.Choices is empty, response:%+v", response)
                continue
            }
            resp <- &common.LLMResponse{Code: 0, FinishFlag: false, Content: response.Choices[0].Delta.Content}
        }
    })
    return resp, nil
}

func (q *OpenaiCli) ChatWithPrompt(ctx context.Context, promptId string, promptParam map[string]any) (*common.LLMResponse, error) {
    var err error
    code := new(int)
    *code = 0
    resp, err := q.client.CreateChatCompletionWithPrompt(ctx, openai.ChatCompletionRequest{
        PromptId:         promptId,
        PromptParam:      promptParam,
        FrequencyPenalty: 0.6,
        PresencePenalty:  0.4, // 惩罚值，防止重复
    })
    if err != nil {
        return nil, err
    }
    if len(resp.Choices) == 0 {
        *code = 1
        return &common.LLMResponse{
            Code:       1,
            FinishFlag: true,
            Content:    "",
            Status:     common.LastIndex,
            SID:        resp.ID,
            Usage: &common.Usage{
                QuestionTokens:   0,
                PromptTokens:     resp.Usage.PromptTokens,
                CompletionTokens: resp.Usage.CompletionTokens,
                TotalTokens:      resp.Usage.TotalTokens,
            },
        }, nil
    }
    return &common.LLMResponse{
        Code:       0,
        FinishFlag: true,
        Content:    resp.Choices[0].Message.Content,
        Status:     common.LastIndex,
        SID:        resp.ID,
        Usage: &common.Usage{
            QuestionTokens:   0,
            PromptTokens:     resp.Usage.PromptTokens,
            CompletionTokens: resp.Usage.CompletionTokens,
            TotalTokens:      resp.Usage.TotalTokens,
        },
    }, nil
}

func (q *OpenaiCli) ChatStreamWithPrompt(ctx context.Context, promptId string, promptParam map[string]any) (chan *common.LLMResponse, error) {
    resp := make(chan *common.LLMResponse, 1024)
    utils.SafeGo(ctx, func() {
        var err error
        code := new(int)
        *code = 0
        stream, err := q.client.CreateChatCompletionStreamWithPrompt(ctx, openai.ChatCompletionRequest{
            Stream:      true,
            PromptId:    promptId,
            PromptParam: promptParam,
        })
        if err != nil {
            resp <- &common.LLMResponse{Code: 1, FinishFlag: true}
            return
        }
        defer func(stream *openai.ChatCompletionStream) {
            err := stream.Close()
            if err != nil {
                return
            }
        }(stream)
        for {
            response, err := stream.Recv()
            if errors.Is(err, io.EOF) {
                resp <- &common.LLMResponse{Code: 0, FinishFlag: true}
                return
            }
            if err != nil {
                *code = 1
                resp <- &common.LLMResponse{Code: 1, FinishFlag: true}
                return
            }
            if len(response.Choices) == 0 || len(response.Choices[0].Delta.Content) == 0 {
                continue
            }
            resp <- &common.LLMResponse{Code: 0, FinishFlag: false, Content: response.Choices[0].Delta.Content, ReasoningContent: response.Choices[0].Delta.ReasoningContent}
        }
    })
    return resp, nil
}

func (q *OpenaiCli) ChatStreamWithTools(ctx context.Context, messages []common.LLMMessage, tools []*mcp.Session, localRegistry *tools.LocalToolRegistry, is_tool_show bool, reasoning bool) (chan *common.LLMResponse, error) {
    resp := make(chan *common.LLMResponse, 1024)
    utils.SafeGo(ctx, func() {
        // 复制消息避免修改原始数组
        currentMessages := make([]common.LLMMessage, len(messages))
        copy(currentMessages, messages)

        // 收集所有可用工具
        availableTools := q.collectAvailableTools(ctx, tools, localRegistry)

        // 工具调用循环
        for round := int32(0); round < q.round; round++ {

            // 创建OpenAI工具定义
            openaiTools := q.convertToOpenAITools(availableTools)

            chatMessages := LLMMessagesToOpenAIChatCompletionMessages(currentMessages)
            // fmt.Printf("[DEBUG] Round %d - chatMessages 内容: %+v\n", round, chatMessages)

            // 调试：将每轮的消息写入文件
            debugDir := "./debug_messages"
            os.MkdirAll(debugDir, 0755)
            debugFile := fmt.Sprintf("%s/round_%d_%s.json", debugDir, round, time.Now().Format("20060102_150405"))
            if debugData, err := json.MarshalIndent(map[string]interface{}{
                "round":        round,
                "timestamp":    time.Now().Format("2006-01-02 15:04:05"),
                "model":        q.model,
                "tool_count":   len(openaiTools),
                "messages":     chatMessages,
            }, "", "  "); err == nil {
                os.WriteFile(debugFile, debugData, 0644)
            }

            // 根据轮次和reasoning参数选择模型
            selectedModel := q.model
            if round == 0 && reasoning {
                selectedModel = "deepseek-r1-pub" // 第一轮启用深度思考模型
            }

            // 创建流式请求
            stream, err := q.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
                Model:      selectedModel,
                Messages:   chatMessages,
                Tools:      openaiTools,
                ToolChoice: "auto",
                Stream:     true,
                MaxTokens:  4096,
            })

            if err != nil {
                resp <- &common.LLMResponse{Code: 1, FinishFlag: true, Role: openai.ChatMessageRoleAssistant}
                return
            }

            // 处理流式响应，可能带用工具，也可能不带有工具，涉及到模型对工具结果的解释或者描述
            toolCalls, content, finished := q.processToolStream(ctx, stream, resp, round == 0,is_tool_show)

            stream.Close()

            // 如果没有工具调用，结束循环
            if len(toolCalls) == 0 {
                if !finished {
                    resp <- &common.LLMResponse{Code: 0, FinishFlag: false, Role: openai.ChatMessageRoleAssistant}
                }
                break
            }

            // 添加助手消息（包含工具调用的声明和模型的普通内容回复，role都是assistant）
            assistantMsg := common.LLMMessage{
                Role:      openai.ChatMessageRoleAssistant,
                Content:   content,
                ToolCalls: toolCalls,
            }
            currentMessages = append(currentMessages, assistantMsg)

            // 并发执行工具调用并添加结果消息
            toolResultAdded := false
            if len(toolCalls) > 0 {
                // 为此批工具生成唯一的执行ID
                executionID := uuid.New().String()

                // 创建工具结果收集通道和同步机制
                type toolResult struct {
                    toolCall openai.ToolCall
                    result   string
                    err      error
                }

                resultsChan := make(chan toolResult, len(toolCalls))

                

                // 并发执行所有工具
                var wg sync.WaitGroup
                for _, toolCall := range toolCalls {
                    wg.Add(1)
                    // 捕获toolCall变量避免循环变量问题
                    tc := toolCall
                    utils.SafeGo(ctx, func() {
                        defer wg.Done()

                        // 为每个工具创建专用通道
                        toolResp := make(chan *common.LLMResponse, 100)

                        // 启动工具专用流转发器
                        utils.SafeGo(ctx, func() {
                            q.forwardToolStream(ctx, tc.Function.Name, executionID, tc.ID, toolResp, resp)
                        })

                        // 执行工具
                        logger.ToolInfo("", fmt.Sprintf("开始执行工具: %s (callID: %s)", tc.Function.Name, tc.ID), map[string]interface{}{
                            "tool_name": tc.Function.Name,
                            "tool_call_id": tc.ID,
                            "execution_id": executionID,
                            "unique_tool_id": fmt.Sprintf("%s-%s", executionID, tc.ID), // 组合唯一标识
                        })
                        // 发送工具执行开始通知
                        q.mergeToolStreams(ctx, toolCalls, executionID, resp,tc)
                        result, err := q.executeToolCall(ctx, tc, tools, localRegistry, toolResp)
                        if err != nil {
                            logger.ToolError("", fmt.Sprintf("工具执行失败: %s (callID: %s)", tc.Function.Name, tc.ID), map[string]interface{}{
                                "tool_name": tc.Function.Name,
                                "tool_call_id": tc.ID,
                                "error": err.Error(),
                                "execution_id": executionID,
                                "unique_tool_id": fmt.Sprintf("%s-%s", executionID, tc.ID),
                            })
                        } else {
                            logger.ToolInfo("", fmt.Sprintf("工具执行成功: %s (callID: %s)", tc.Function.Name, tc.ID), map[string]interface{}{
                                "tool_name": tc.Function.Name,
                                "tool_call_id": tc.ID,
                                "result_length": len(result),
                                "execution_id": executionID,
                                "unique_tool_id": fmt.Sprintf("%s-%s", executionID, tc.ID),
                            })
                        }
                        close(toolResp) // 通知流转发器工具执行完成

                        // 发送结果
                        resultsChan <- toolResult{
                            toolCall: tc,
                            result:   result,
                            err:      err,
                        }
                    })
                }

                // 等待所有工具执行完成
                utils.SafeGo(ctx, func() {
                    wg.Wait()
                    close(resultsChan)
                })
                
                // 收集结果并添加到消息历史
                for result := range resultsChan {
                    if result.err != nil {
                        continue
                    }
                    if len(result.result) == 0 {
                        result.result = "Tool call result is empty"
                    }

                    // 添加工具结果消息
                    toolResultMsg := common.LLMMessage{
                        Role:       openai.ChatMessageRoleTool,
                        Content:    result.result,
                        Name:       result.toolCall.Function.Name,
                        ToolCallID: result.toolCall.ID,
                    }
                    currentMessages = append(currentMessages, toolResultMsg)
                    toolResultAdded = true
                }

                // 所有工具结果已收集完成
            }

            // 如果没有成功执行任何工具，结束循环
            if !toolResultAdded {
                resp <- &common.LLMResponse{Code: 0, FinishFlag: false, Role: openai.ChatMessageRoleAssistant} // todo False
                break
            }

            // 如果是最后一轮，再调用一次LLM获取最终回复
            if round == q.round-1 {
                fmt.Printf("走到最后一轮了，调用LLM获取最终回复\n")
                q.getFinalResponse(ctx, currentMessages, resp)
                break
            }
        }

        resp <- &common.LLMResponse{Code: 0, FinishFlag: true, Role: openai.ChatMessageRoleAssistant}
    })
    return resp, nil
}

// ToolInfo 工具信息结构
type ToolInfo struct {
    Name        string                 `json:"name"`
    Description string                 `json:"description"`
    Parameters  map[string]interface{} `json:"parameters"`
    Session     *mcp.Session           `json:"-"`
    IsLocal     bool                   `json:"is_local"`     // 标识是否为本地工具
    LocalTool   *tools.LocalTool       `json:"-"`           // 本地工具引用
}

// collectAvailableTools 收集所有可用工具
func (q *OpenaiCli) collectAvailableTools(ctx context.Context, tools []*mcp.Session, localRegistry *tools.LocalToolRegistry) []ToolInfo {
    var availableTools []ToolInfo

    // 首先添加本地工具
    if localRegistry != nil {
        localTools := localRegistry.ListTools()
        for _, localTool := range localTools {
            toolInfo := ToolInfo{
                Name:        localTool.Name,
                Description: localTool.Description,
                Parameters:  localTool.Parameters,
                Session:     nil,
                IsLocal:     true,
                LocalTool:   localTool,
            }
            availableTools = append(availableTools, toolInfo)
        }
        fmt.Printf("Loaded %d local tools\n", len(localTools))
    }

    for _, session := range tools {
        if !session.IsConnected() {
            fmt.Printf("MCP session %s is not connected, skipping", session.GetServerName())
            continue
        }

        // 获取工具列表
        toolsList, err := session.ListTools(ctx)
        if err != nil {
            fmt.Printf("Failed to list tools from session %s: %v", session.GetServerName(), err)
            continue
        }

        for _, tool := range toolsList {
            // 将JSON Schema转换为map[string]interface{}
            var parameters map[string]interface{}
            if tool.InputSchema != nil {
                schemaBytes, err := json.Marshal(tool.InputSchema)
                if err == nil {
                    json.Unmarshal(schemaBytes, &parameters)
                }
            }
            if parameters == nil {
                parameters = make(map[string]interface{})
            }

            toolInfo := ToolInfo{
                Name:        tool.Name,
                Description: tool.Description,
                Parameters:  parameters,
                Session:     session,
                IsLocal:     false,
                LocalTool:   nil,
            }
            availableTools = append(availableTools, toolInfo)
        }
    }

    fmt.Printf("Collected %d available tools", len(availableTools))
    return availableTools
}

// convertToOpenAITools 将工具信息转换为OpenAI工具格式
func (q *OpenaiCli) convertToOpenAITools(tools []ToolInfo) []openai.Tool {
    var openaiTools []openai.Tool

    for _, tool := range tools {
        openaiTool := openai.Tool{
            Type: openai.ToolTypeFunction,
            Function: &openai.FunctionDefinition{
                Name:        tool.Name,
                Description: tool.Description,
                Parameters:  tool.Parameters,
            },
        }
        openaiTools = append(openaiTools, openaiTool)
    }

    return openaiTools
}

// processToolStream 处理流式响应并收集工具调用
func (q *OpenaiCli) processToolStream(ctx context.Context, stream *openai.ChatCompletionStream, resp chan *common.LLMResponse, isFirstRound bool,is_tool_show bool) ([]openai.ToolCall, string, bool) {
    var toolCalls []openai.ToolCall
    var content strings.Builder
    finished := false
    messageID := uuid.New().String()
    for {
        response, err := stream.Recv()
        if errors.Is(err, io.EOF) {
            finished = true
            break
        }

        if err != nil {
            fmt.Printf("ChatStreamWithTools stream error:%s", err.Error())
            resp <- &common.LLMResponse{Code: 1, FinishFlag: false, Role: openai.ChatMessageRoleAssistant}
            return nil, "", true
        }

        if len(response.Choices) == 0 {
            continue
        }

        choice := response.Choices[0]

        if len(choice.Delta.ReasoningContent) > 0 {
            resp <- &common.LLMResponse{
                Code:             0,
                FinishFlag:       false,
                Role:             choice.Delta.Role,  // 这个地方应该是assistant
                MessageID:        messageID,
                ReasoningContent: choice.Delta.ReasoningContent,
                Status:           common.MiddleIndex,
            }
            fmt.Printf("收到推理内容: %s\n", choice.Delta.ReasoningContent)
            fmt.Printf("角色是: %s\n", choice.Delta.Role)
        }
        // 处理内容
        if len(choice.Delta.Content) > 0 {
            if isFirstRound {
                content.WriteString(choice.Delta.Content)
                // 流式输出内容
                resp <- &common.LLMResponse{
                    Code:       0,
                    FinishFlag: false,
                    MessageID:  messageID,
                    Role:       choice.Delta.Role,// 这个地方应该是assistant
                    Content:    choice.Delta.Content,
                    Status:     common.MiddleIndex,
                }
                fmt.Printf("角色是: %s\n", choice.Delta.Role)
            } else {
                // 调试的时候用
                fmt.Printf("非第一轮有非工具调用的内容了，直接break，不再调用工具了\n")
                fmt.Printf("内容是: %s\n", choice.Delta.Content)
                resp <- &common.LLMResponse{
                    Code:       0,
                    FinishFlag: false,
                    MessageID:  messageID,
                    Role:       choice.Delta.Role,// 这个地方应该是assistant
                    Content:    choice.Delta.Content,
                    Status:     common.MiddleIndex,
                }
                // break // 如果有内容,并且不是第一轮，说明不再调用工具了，直接返回，不要模型对工具的解释，这对工具的要求就比较高了
            }
            
            //不阻止模型总结了，
            // resp <- &common.LLMResponse{
            //     Code:       0,
            //     FinishFlag: false,
            //     MessageID:  messageID,
            //     Role:       choice.Delta.Role,// 这个地方应该是assistant
            //     Content:    choice.Delta.Content,
            //     Status:     common.MiddleIndex,
            // }
        }

        // 处理工具调用
        if len(choice.Delta.ToolCalls) > 0 {
            for _, deltaToolCall := range choice.Delta.ToolCalls {
                // 确保toolCalls数组足够大
                if deltaToolCall.Index == nil {
                    continue
                }
                for len(toolCalls) <= *deltaToolCall.Index {
                    toolCalls = append(toolCalls, openai.ToolCall{})
                }

                // 更新工具调用信息
                toolCall := &toolCalls[*deltaToolCall.Index]
                if deltaToolCall.ID != "" {
                    toolCall.ID = deltaToolCall.ID
                }
                if deltaToolCall.Type != "" {
                    toolCall.Type = deltaToolCall.Type
                }
                if deltaToolCall.Function.Name != "" {
                    toolCall.Function.Name = deltaToolCall.Function.Name
                    // 流式返回工具名称
                    if is_tool_show {
                        resp <- &common.LLMResponse{
                            Code:       0,
                            FinishFlag: false,
                            MessageID:  messageID,
                            Role:       openai.ChatMessageRoleAssistant,
                            Content:    fmt.Sprintf("\n🔧 调用工具: %s\n", deltaToolCall.Function.Name),
                            Status:     common.MiddleIndex,
                            ToolCallID: deltaToolCall.ID,
                            IsToolData: true,      // 标识是否为工具相关数据
                        }                        
                    }
                    
                }
                if deltaToolCall.Function.Arguments != "" {
                    toolCall.Function.Arguments += deltaToolCall.Function.Arguments
                    // 流式返回工具参数增量
                    if is_tool_show {
                        resp <- &common.LLMResponse{
                            Code:       0,
                            FinishFlag: false,
                            MessageID:  messageID,
                            Role:       openai.ChatMessageRoleAssistant,
                            Content:    deltaToolCall.Function.Arguments,
                            Status:     common.MiddleIndex,
                            ToolCallID: deltaToolCall.ID,
                            IsToolData: true,      // 标识是否为工具相关数据
                        }
                    }                
                }

            }
        }
    }
    // 返回最终结果
    resp <- &common.LLMResponse{
        Code:       0,
        FinishFlag: false,
        MessageID:  messageID,
        Role:       openai.ChatMessageRoleAssistant,
        ToolCalls:  toolCalls,
        Status:     common.MiddleIndex,
    }
    return toolCalls, content.String(), finished
}

// executeToolCall 执行工具调用
func (q *OpenaiCli) executeToolCall(ctx context.Context, toolCall openai.ToolCall, tools []*mcp.Session, localRegistry *tools.LocalToolRegistry, resp chan *common.LLMResponse) (string, error) {
    // 解析工具参数
    messageID := uuid.New().String()
    var arguments map[string]interface{}
    if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &arguments); err != nil {
        return "", fmt.Errorf("failed to parse tool arguments: %w", err)
    }

    // 首先检查是否为本地工具
    if localRegistry != nil {
        if _, exists := localRegistry.GetTool(toolCall.Function.Name); exists {
            logger.ToolInfo("", fmt.Sprintf("调用本地工具: %s (callID: %s)", toolCall.Function.Name, toolCall.ID), map[string]interface{}{
                "tool_name": toolCall.Function.Name,
                "tool_call_id": toolCall.ID,
                "arguments": arguments,
            })

            result, err := localRegistry.ExecuteTool(ctx, toolCall.Function.Name, arguments, resp)
            if err != nil {
                logger.ToolError("", fmt.Sprintf("本地工具执行失败: %s (callID: %s)", toolCall.Function.Name, toolCall.ID), map[string]interface{}{
                    "tool_name": toolCall.Function.Name,
                    "tool_call_id": toolCall.ID,
                    "error": err.Error(),
                })
                resp <- &common.LLMResponse{
                    Code:       1,
                    FinishFlag: false,
                    Role:       openai.ChatMessageRoleUser,
                    MessageID:  messageID,
                    ToolCallID: toolCall.ID,
                    Content:    fmt.Sprintf("工具执行失败: %v", err),
                    Status:     common.MiddleIndex,
                }
                // 发送一个工具调用结束标志 即使是错了也得给标识
                resp <- &common.LLMResponse{
                    Code:       1,
                    MessageID:  messageID,
                    FinishFlag: false,
                    Content:    "<tool-end>",
                    Role:       "tool",
                    Status:     1, // MiddleIndex
                }
                return "", err
            }

            // 将结果转换为JSON字符串
            var resultStr string
            if resultBytes, err := json.Marshal(result); err == nil {
                resultStr = string(resultBytes)
            } else {
                resultStr = fmt.Sprintf("%v", result)
            }

            // 发送一个工具调用结束标志
            resp <- &common.LLMResponse{
                Code:       0,
                MessageID:  messageID,
                FinishFlag: false,
                Content:    "<tool-end>",
                Role:       "tool",
                Status:     1, // MiddleIndex
            }

            return resultStr, nil
        }
    }

    // 查找对应的MCP会话
    var targetSession *mcp.Session
    for _, session := range tools {
        if !session.IsConnected() {
            continue
        }

        // 检查这个会话是否有该工具
        toolsList, err := session.ListTools(ctx)
        if err != nil {
            continue
        }

        for _, tool := range toolsList {
            if tool.Name == toolCall.Function.Name {
                targetSession = session
                break
            }
        }

        if targetSession != nil {
            break
        }
    }

    if targetSession == nil {
        logger.ToolError("", fmt.Sprintf("工具未找到: %s (callID: %s)", toolCall.Function.Name, toolCall.ID), map[string]interface{}{
            "tool_name": toolCall.Function.Name,
            "tool_call_id": toolCall.ID,
            "available_sessions": len(tools),
        })
        return "", fmt.Errorf("tool %s not found in any connected session", toolCall.Function.Name)
    }

    // 调用MCP工具
    logger.ToolInfo("", fmt.Sprintf("调用MCP工具: %s (callID: %s)", toolCall.Function.Name, toolCall.ID), map[string]interface{}{
        "tool_name": toolCall.Function.Name,
        "tool_call_id": toolCall.ID,
        "arguments": arguments,
    })

    result, _, err := targetSession.CallTool(ctx, toolCall.Function.Name, arguments, resp)

    // 根据执行结果设置状态码
    var code int32
    if err != nil {
        code = 1
    }

    // 发结束标识，即使是错了，也得发一个，让前端知道
    resp <- &common.LLMResponse{
        Code:       code,
        MessageID:  messageID,
        FinishFlag: false,
        Content:    "<tool-end>",
        Role:       "tool",
        Status:     1, // MiddleIndex
    }

    if err != nil {
        logger.ToolError("", fmt.Sprintf("MCP工具执行失败: %s (callID: %s)", toolCall.Function.Name, toolCall.ID), map[string]interface{}{
            "tool_name": toolCall.Function.Name,
            "tool_call_id": toolCall.ID,
            "error": err.Error(),
        })
        return "", fmt.Errorf("tool execution failed: %w", err)
    }
    logger.ToolInfo("", fmt.Sprintf("MCP工具执行成功: %s (callID: %s)", toolCall.Function.Name, toolCall.ID), map[string]interface{}{
        "tool_name": toolCall.Function.Name,
        "tool_call_id": toolCall.ID,
        "result_length": len(fmt.Sprintf("%v", result)),
    })

    // 移除调试输出，改为日志记录

    // 处理结果 - 将所有内容拼接为字符串
    if len(result.Content) > 0 {
        var resultText strings.Builder
        for i, content := range result.Content {
            if i > 0 {
                resultText.WriteString("\n")
            }

            // 将内容转换为字符串
            contentBytes, err := json.Marshal(content)
            if err == nil {
                var contentMap map[string]interface{}
                if json.Unmarshal(contentBytes, &contentMap) == nil {
                    if text, ok := contentMap["text"].(string); ok {
                        resultText.WriteString(text)
                    } else {
                        resultText.WriteString(string(contentBytes))
                    }
                } else {
                    resultText.WriteString(string(contentBytes))
                }
            }
        }
        resp <- &common.LLMResponse{
            Code:       0,
            FinishFlag: false,
            Role:       openai.ChatMessageRoleTool,
            MessageID:  messageID,
            Content:    resultText.String(),
            ToolCallID: toolCall.ID,
            Status:     common.MiddleIndex,
        }
        return resultText.String(), nil
    } else {
        // 为空时返回空的
        resp <- &common.LLMResponse{
            Code:       0,
            FinishFlag: false,
            Role:       openai.ChatMessageRoleTool,
            MessageID:  messageID,
            Content:    "",
            ToolCallID: toolCall.ID,
            Status:     common.MiddleIndex,
        }
    }

    // 如果没有内容，返回空字符串
    return "", nil
}

// getFinalResponse 获取最终回复
func (q *OpenaiCli) getFinalResponse(ctx context.Context, messages []common.LLMMessage, resp chan *common.LLMResponse) {
    messageID := uuid.New().String()
    chatMessages := LLMMessagesToOpenAIChatCompletionMessages(messages)

    stream, err := q.client.CreateChatCompletionStream(ctx, openai.ChatCompletionRequest{
        Model:    q.model,
        Messages: chatMessages,
        Stream:   true,
    })

    if err != nil {
        fmt.Printf("getFinalResponse error:%s", err.Error())
        return
    }

    defer func() {
        if err := stream.Close(); err != nil {
            fmt.Printf("Failed to close stream: %v", err)
        }
    }()

    for {
        response, err := stream.Recv()
        if errors.Is(err, io.EOF) {
            break
        }

        if err != nil {
            fmt.Printf("getFinalResponse stream error:%s", err.Error())
            return
        }

        if len(response.Choices) == 0 || len(response.Choices[0].Delta.Content) == 0 {
            continue
        }

        resp <- &common.LLMResponse{
            Code:       0,
            FinishFlag: false,
            MessageID:  messageID,

            Role:    response.Choices[0].Delta.Role,
            Content: response.Choices[0].Delta.Content,
            Status:  common.MiddleIndex,
        }
    }
}

// forwardToolStream 转发工具流到主响应通道，添加工具标识信息
func (q *OpenaiCli) forwardToolStream(ctx context.Context, toolName, executionID, toolCallID string, toolResp <-chan *common.LLMResponse, resp chan<- *common.LLMResponse) {
    for {
        select {
        case <-ctx.Done():
            return
        case toolMsg, ok := <-toolResp:
            if !ok {
                // 工具通道已关闭，结束转发
                return
            }
            if toolMsg == nil {
                continue
            }

            // 为工具响应添加标识信息
            toolMsg.ToolExecutionID = executionID
            toolMsg.ToolName = toolName
            toolMsg.ToolCallID = toolCallID  // 添加工具调用唯一标识  这个是后续解析每个工具的流式不混乱的关键设置 现在先不做
            toolMsg.IsToolData = true

            // 转发到主响应通道
            select {
            case resp <- toolMsg:
            case <-ctx.Done():
                return
            }
        }
    }
}


// 现在把这个作为工具调用的起始阶段，Role是tool，Content是工具调用开始标识
func (q *OpenaiCli) mergeToolStreams(_ context.Context, toolCalls []openai.ToolCall, executionID string, resp chan<- *common.LLMResponse,tc openai.ToolCall) {
    
    // 发送工具执行开始或者结束通知
    resp <- &common.LLMResponse{
        Code:            0,
        FinishFlag:      false,
        Role:           "tool",
        // Content:        fmt.Sprintf("\n🔧 开始执行 %d 个工具...\n", len(toolCalls)),
        Content:        "<tool-start>", // 统一标识，方便前端处理
        ToolExecutionID: executionID,
        IsToolData:      true,
        Status:         common.FirstIndex,
        ToolName:       tc.Function.Name,
        ToolCallID:     tc.ID,
    }
}

var _ LLMRepository = (*OpenaiCli)(nil)

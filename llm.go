package main

import (
    "context"

    "agent_client/mcp"

    "github.com/sashabaranov/go-openai"
)

type LLMMessage struct {
    Role             string            `json:"role"`
    Name             string            `json:"name,omitempty"`
    Content          string            `json:"content"`
    ReasoningContent string            `json:"reasoning_content,omitempty"`
    Index            int               `json:"index,omitempty"`
    ToolCalls        []openai.ToolCall `json:"tool_calls,omitempty"`
    ToolCallID       string            `json:"tool_call_id,omitempty"`
}

type Usage struct {
    QuestionTokens   int `json:"question_tokens"`
    PromptTokens     int `json:"prompt_tokens"`
    CompletionTokens int `json:"completion_tokens"`
    TotalTokens      int `json:"total_tokens"`
}

type Status int

const (
    FirstIndex  Status = 0
    MiddleIndex Status = 1
    LastIndex   Status = 2

    FilterPointInput  = "input"
    FilterPointOutput = "output"

    Spark4Ultra = "spark4_ultra"
    DeepSeekR1  = "deep_seek_r1"
    DeepSeekV3  = "deep_seek_v3"
    IModel      = "iModel"
    MulRewrite  = "mul_rewrite"
    CheckSearch = "check_search"
    KimiK2      = "kimi_k2"
)

type LLMResponse struct {
    Code             int32
    Msg              string
    FinishFlag       bool
    Role             string // role
    Content          string
    ReasoningContent string
    ToolCalls        []openai.ToolCall
    ToolCallID       string
    MessageID        string // 接入tools时候的message_id
    Status           Status
    SID              string
    Usage            *Usage
}

type LLMRepository interface {
    Chat(ctx context.Context, messages []LLMMessage, temp float64) (*LLMResponse, error)
    ChatStream(ctx context.Context, messages []LLMMessage, temp float64) (chan *LLMResponse, error)
    ChatStreamWithTools(ctx context.Context, messages []LLMMessage, tools []*mcp.Session, localRegistry *LocalToolRegistry,is_tool_show bool) (chan *LLMResponse, error)
    ChatWithPrompt(ctx context.Context, PromptId string, PromptParam map[string]any) (*LLMResponse, error)
    ChatStreamWithPrompt(ctx context.Context, PromptId string, PromptParam map[string]any) (chan *LLMResponse, error)
}

func LLMMessagesToOpenAIChatCompletionMessages(messages []LLMMessage) []openai.ChatCompletionMessage {
    chatMessages := make([]openai.ChatCompletionMessage, 0, len(messages))
    for _, message := range messages {
        chatMessages = append(chatMessages, openai.ChatCompletionMessage{
            Role:             message.Role,
            Content:          message.Content,
            ReasoningContent: message.ReasoningContent,
            ToolCalls:        message.ToolCalls,
            ToolCallID:       message.ToolCallID,
        })
    }
    return chatMessages
}

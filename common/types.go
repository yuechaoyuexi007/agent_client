package common

import (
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

    // 工具并发执行支持
    ToolExecutionID  string // 工具执行批次ID，用于标识同一批并发工具
    ToolName         string // 工具名称，用于区分不同工具的输出
    IsToolData       bool   // 标识是否为工具执行数据
}
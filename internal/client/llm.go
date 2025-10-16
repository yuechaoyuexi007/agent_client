package client

import (
    "context"

    "agent_client/internal/tools"
    "agent_client/pkg/common"
    "agent_client/pkg/mcp"

    "github.com/sashabaranov/go-openai"
)


type LLMRepository interface {
    Chat(ctx context.Context, messages []common.LLMMessage, temp float64) (*common.LLMResponse, error)
    ChatStream(ctx context.Context, messages []common.LLMMessage, temp float64) (chan *common.LLMResponse, error)
    ChatStreamWithTools(ctx context.Context, messages []common.LLMMessage, tools []*mcp.Session, localRegistry *tools.LocalToolRegistry, is_tool_show bool, reasoning bool) (chan *common.LLMResponse, error)
    ChatWithPrompt(ctx context.Context, PromptId string, PromptParam map[string]any) (*common.LLMResponse, error)
    ChatStreamWithPrompt(ctx context.Context, PromptId string, PromptParam map[string]any) (chan *common.LLMResponse, error)
}

func LLMMessagesToOpenAIChatCompletionMessages(messages []common.LLMMessage) []openai.ChatCompletionMessage {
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

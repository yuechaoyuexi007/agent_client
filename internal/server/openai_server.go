package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"agent_client/internal/client"
	"agent_client/internal/logger"
	"agent_client/internal/tools"
	"agent_client/pkg/common"
	"agent_client/pkg/mcp"

	"github.com/google/uuid"
	"github.com/sashabaranov/go-openai"
)

// OpenAICompatibleServer OpenAI兼容的HTTP服务器
type OpenAICompatibleServer struct {
	openaiClient  client.LLMRepository
	mcpSessions   []*mcp.Session
	localRegistry *tools.LocalToolRegistry
	port          string
	modelName     string
	systemPrompt  string
}

// ChatCompletionRequest OpenAI Chat Completion请求格式
type ChatCompletionRequest struct {
	Model            string                         `json:"model"`
	Messages         []openai.ChatCompletionMessage `json:"messages"`
	Tools            []openai.Tool                  `json:"tools,omitempty"`
	ToolChoice       interface{}                    `json:"tool_choice,omitempty"`
	Stream           bool                           `json:"stream,omitempty"`
	MaxTokens        int                            `json:"max_tokens,omitempty"`
	Temperature      float32                        `json:"temperature,omitempty"`
	TopP             float32                        `json:"top_p,omitempty"`
	FrequencyPenalty float32                        `json:"frequency_penalty,omitempty"`
	PresencePenalty  float32                        `json:"presence_penalty,omitempty"`
	Stop             []string                       `json:"stop,omitempty"`
	User             string                         `json:"user,omitempty"`
	IS_TOOL_SHOW     bool                           `json:"is_tool_show,omitempty"`
	Reasoning        bool                           `json:"reasoning,omitempty"` // 是否启用深度思考模型
}

// ChatCompletionResponse OpenAI Chat Completion响应格式
type ChatCompletionResponse struct {
	ID                string                        `json:"id"`
	Object            string                        `json:"object"`
	Created           int64                         `json:"created"`
	Model             string                        `json:"model"`
	Choices           []ChatCompletionChoice        `json:"choices"`
	Usage             ChatCompletionUsage           `json:"usage,omitempty"`
	SystemFingerprint string                        `json:"system_fingerprint,omitempty"`
}

// ChatCompletionChoice 聊天完成选择
type ChatCompletionChoice struct {
	Index        int                           `json:"index"`
	Message      openai.ChatCompletionMessage  `json:"message,omitempty"`
	Delta        openai.ChatCompletionMessage  `json:"delta,omitempty"`
	FinishReason string                        `json:"finish_reason,omitempty"`

	// 工具执行元数据（用于调试和流式数据分离）
	ToolExecutionID string `json:"tool_execution_id,omitempty"`
	ToolCallID      string `json:"tool_call_id,omitempty"`
	ToolName        string `json:"tool_name,omitempty"`
	IsToolData      bool   `json:"is_tool_data,omitempty"`
}

// ChatCompletionUsage 使用情况统计
type ChatCompletionUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Model 模型信息
type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

// ModelsResponse 模型列表响应
type ModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail 错误详情
type ErrorDetail struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code,omitempty"`
}

// NewOpenAICompatibleServer 创建OpenAI兼容服务器
func NewOpenAICompatibleServer(openaiClient client.LLMRepository, mcpSessions []*mcp.Session, localRegistry *tools.LocalToolRegistry, port string, modelName string, systemPrompt string) *OpenAICompatibleServer {
	return &OpenAICompatibleServer{
		openaiClient:  openaiClient,
		mcpSessions:   mcpSessions,
		localRegistry: localRegistry,
		port:          port,
		modelName:     modelName,
		systemPrompt:  systemPrompt,
	}
}

// corsMiddleware 添加CORS头
func (s *OpenAICompatibleServer) corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// modelsHandler 处理 /v1/models 请求
func (s *OpenAICompatibleServer) modelsHandler(w http.ResponseWriter, r *http.Request) {
	requestID := uuid.New().String()
	logger.SystemInfo("获取模型列表请求", map[string]interface{}{
		"method": r.Method,
		"url": r.URL.String(),
		"user_agent": r.Header.Get("User-Agent"),
		"remote_addr": r.RemoteAddr,
		"request_id": requestID,
	})

	if r.Method != "GET" {
		logger.ResponseError(requestID, "模型列表请求方法错误", map[string]interface{}{
			"method": r.Method,
		})
		s.writeErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET method is allowed")
		return
	}

	response := ModelsResponse{
		Object: "list",
		Data: []Model{
			{
				ID:      s.modelName,
				Object:  "model",
				Created: time.Now().Unix(),
				OwnedBy: "local",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.ResponseError(requestID, "模型列表响应编码失败", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	logger.ResponseInfo(requestID, "模型列表响应成功", map[string]interface{}{
		"model_count": len(response.Data),
	})
}

// chatCompletionsHandler 处理 /v1/chat/completions 请求
func (s *OpenAICompatibleServer) chatCompletionsHandler(w http.ResponseWriter, r *http.Request) {
	// 生成请求ID
	requestID := uuid.New().String()

	// 记录请求开始 - 放在系统日志中
	logger.SystemInfo("接收到聊天完成请求", map[string]interface{}{
		"method": r.Method,
		"url": r.URL.String(),
		"user_agent": r.Header.Get("User-Agent"),
		"remote_addr": r.RemoteAddr,
		"request_id": requestID,
	})

	if r.Method != "POST" {
		logger.ResponseError(requestID, "请求方法不允许", map[string]interface{}{
			"method": r.Method,
			"expected": "POST",
		})
		s.writeErrorResponse(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only POST method is allowed")
		return
	}

	var req ChatCompletionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.ResponseError(requestID, "请求JSON解析失败", map[string]interface{}{
			"error": err.Error(),
		})
		s.writeErrorResponse(w, http.StatusBadRequest, "invalid_request_error", "Invalid JSON in request body")
		return
	}

	// 构建原始消息内容用于日志记录
	var originalMessagesForLog []map[string]interface{}
	for i, msg := range req.Messages {
		msgLog := map[string]interface{}{
			"index": i,
			"role": msg.Role,
		}
		// 对于内容长度进行适当限制以避免日志过大
		if len(msg.Content) > 500 {
			msgLog["content"] = msg.Content[:500] + "...[truncated]"
			msgLog["content_length"] = len(msg.Content)
		} else {
			msgLog["content"] = msg.Content
		}
		if msg.Name != "" {
			msgLog["name"] = msg.Name
		}
		if len(msg.ToolCalls) > 0 {
			msgLog["tool_calls_count"] = len(msg.ToolCalls)
		}
		if msg.ToolCallID != "" {
			msgLog["tool_call_id"] = msg.ToolCallID
		}
		originalMessagesForLog = append(originalMessagesForLog, msgLog)
	}

	// 记录请求内容
	logger.RequestInfo(requestID, "请求内容解析成功", map[string]interface{}{
		"model": req.Model,
		"message_count": len(req.Messages),
		"messages": originalMessagesForLog,
		"stream": req.Stream,
		"is_tool_show": req.IS_TOOL_SHOW,
		"reasoning": req.Reasoning,
		"max_tokens": req.MaxTokens,
		"temperature": req.Temperature,
	})

	// 验证必需字段
	if len(req.Messages) == 0 {
		logger.ResponseError(requestID, "消息不能为空", nil)
		s.writeErrorResponse(w, http.StatusBadRequest, "invalid_request_error", "Messages cannot be empty")
		return
	}

	// 转换消息格式
	messages := s.convertToLLMMessages(req.Messages)
	is_tool_show := req.IS_TOOL_SHOW
	reasoning := req.Reasoning

	logger.RequestInfo(requestID, "开始处理聊天请求", map[string]interface{}{
		"converted_message_count": len(messages),
		"tool_show_enabled": is_tool_show,
		"reasoning_enabled": reasoning,
	})

	// 创建上下文（增加超时时间以支持多轮工具调用和长文本生成）
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if req.Stream {
		s.handleStreamingResponse(w, r, ctx, messages, is_tool_show, reasoning, requestID)
	} else {
		s.handleNonStreamingResponse(w, r, ctx, messages, is_tool_show, reasoning, requestID)
	}
}

// convertToLLMMessages 转换消息格式
func (s *OpenAICompatibleServer) convertToLLMMessages(messages []openai.ChatCompletionMessage) []common.LLMMessage {
	var result []common.LLMMessage

	// 如果配置了system prompt且第一条消息不是system角色，自动插入
	if s.systemPrompt != "" && (len(messages) == 0 || messages[0].Role != openai.ChatMessageRoleSystem) {
		result = append(result, common.LLMMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: s.systemPrompt,
		})
	}

	// 转换所有消息
	for _, msg := range messages {
		result = append(result, common.LLMMessage{
			Role:             msg.Role,
			Content:          msg.Content,
			Name:             msg.Name,
			ReasoningContent: msg.ReasoningContent,
			ToolCalls:        msg.ToolCalls,
			ToolCallID:       msg.ToolCallID,
		})
	}

	return result
}

// handleNonStreamingResponse 处理非流式响应
func (s *OpenAICompatibleServer) handleNonStreamingResponse(w http.ResponseWriter, r *http.Request, ctx context.Context, messages []common.LLMMessage, is_tool_show bool, reasoning bool, requestID string) {
	// 调用流式聊天服务
	logger.RequestInfo(requestID, "调用LLM服务开始", nil)
	respChan, err := s.openaiClient.ChatStreamWithTools(ctx, messages, s.mcpSessions, s.localRegistry, is_tool_show, reasoning)
	if err != nil {
		logger.ResponseError(requestID, "LLM服务调用失败", map[string]interface{}{
			"error": err.Error(),
		})
		s.writeErrorResponse(w, http.StatusInternalServerError, "internal_error", "Failed to process request")
		return
	}

	// 收集完整响应
	var fullContent strings.Builder
	var toolCalls []openai.ToolCall
	var finishReason string

	for response := range respChan {
		if response.Code != 0 {
			continue
		}

		if response.FinishFlag {
			finishReason = "stop"
			break
		}

		if response.Content != "" {
			fullContent.WriteString(response.Content)
		}

		if len(response.ToolCalls) > 0 {
			toolCalls = append(toolCalls, response.ToolCalls...)
			finishReason = "tool_calls"
		}
	}

	// 构建响应
	responseMsg := openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleAssistant,
		Content: fullContent.String(),
	}

	if len(toolCalls) > 0 {
		responseMsg.ToolCalls = toolCalls
	}

	response := ChatCompletionResponse{
		ID:      fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano()),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   s.modelName,
		Choices: []ChatCompletionChoice{
			{
				Index:        0,
				Message:      responseMsg,
				FinishReason: finishReason,
			},
		},
		Usage: ChatCompletionUsage{
			PromptTokens:     100, // 简化处理
			CompletionTokens: 50,
			TotalTokens:      150,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.ResponseError(requestID, "响应编码失败", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	// 记录完整的响应内容
	responseContent := fullContent.String()
	var responseContentForLog string
	if len(responseContent) > 1000 {
		responseContentForLog = responseContent[:1000] + "...[truncated]"
	} else {
		responseContentForLog = responseContent
	}

	logger.ResponseInfo(requestID, "非流式响应发送成功", map[string]interface{}{
		"content_length": len(responseContent),
		"content": responseContentForLog,
		"full_content_length": len(responseContent),
		"tool_calls_count": len(toolCalls),
		"finish_reason": finishReason,
	})
}

// handleStreamingResponse 处理流式响应
func (s *OpenAICompatibleServer) handleStreamingResponse(w http.ResponseWriter, r *http.Request, ctx context.Context, messages []common.LLMMessage, is_tool_show bool, reasoning bool, requestID string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		logger.ResponseError(requestID, "流式响应不支持", nil)
		s.writeErrorResponse(w, http.StatusInternalServerError, "internal_error", "Streaming not supported")
		return
	}

	// 调用流式聊天服务
	logger.RequestInfo(requestID, "开始流式响应处理", nil)
	respChan, err := s.openaiClient.ChatStreamWithTools(ctx, messages, s.mcpSessions, s.localRegistry, is_tool_show, reasoning)
	if err != nil {
		logger.ResponseError(requestID, "流式LLM服务调用失败", map[string]interface{}{
			"error": err.Error(),
		})
		s.writeErrorResponse(w, http.StatusInternalServerError, "internal_error", "Failed to process request")
		return
	}

	// 流式发送响应
	var streamContent strings.Builder
	var streamToolCalls []openai.ToolCall
	var finalFinishReason string

	for response := range respChan {
		if response.Code != 0 {
			continue
		}

		var delta openai.ChatCompletionMessage
		var finishReason string

		if response.FinishFlag {
			finishReason = "stop"
			finalFinishReason = finishReason
		} else if response.Content != "" {
			delta.Content = response.Content
			delta.Role = response.Role
			// 累积流式内容
			streamContent.WriteString(response.Content)
		} else if response.ReasoningContent != "" {
			delta.ReasoningContent = response.ReasoningContent
			delta.Role = response.Role
			streamContent.WriteString(response.ReasoningContent)
		}else if len(response.ToolCalls) > 0 {
			delta.ToolCalls = response.ToolCalls
			finishReason = "tool_calls"
			finalFinishReason = finishReason
			// 累积工具调用 processToolStream函数存在工具调用的时候，在工具申明结束之后会走到这里
			fmt.Printf("调试用，走到这里了，工具调用：%v\n", response.ToolCalls)
			streamToolCalls = append(streamToolCalls, response.ToolCalls...)
		}

		chunk := ChatCompletionResponse{
			ID:      fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano()),
			Object:  "chat.completion.chunk",
			Created: time.Now().Unix(),
			Model:   s.modelName,
			Choices: []ChatCompletionChoice{
				{
					Index:        0,
					Delta:        delta,
					FinishReason: finishReason,
					// 添加工具执行元数据，用于客户端识别和分离流式数据
					ToolExecutionID: response.ToolExecutionID,
					ToolCallID:      response.ToolCallID,
					ToolName:        response.ToolName,
					IsToolData:      response.IsToolData,
				},
			},
		}

		data, _ := json.Marshal(chunk)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()

		if response.FinishFlag {
			fmt.Fprintf(w, "data: [DONE]\n\n")
			flusher.Flush()

			// 记录完整的流式响应内容
			streamResponseContent := streamContent.String()
			var streamResponseContentForLog string
			if len(streamResponseContent) > 1000 {
				streamResponseContentForLog = streamResponseContent[:1000] + "...[truncated]"
			} else {
				streamResponseContentForLog = streamResponseContent
			}

			logger.ResponseInfo(requestID, "流式响应完成", map[string]interface{}{
				"content_length": len(streamResponseContent),
				"content": streamResponseContentForLog,
				"full_content_length": len(streamResponseContent),
				"tool_calls_count": len(streamToolCalls),
				"finish_reason": finalFinishReason,
			})
			break
		}
	}
}

// writeErrorResponse 写入错误响应
func (s *OpenAICompatibleServer) writeErrorResponse(w http.ResponseWriter, statusCode int, errorType, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResp := ErrorResponse{
		Error: ErrorDetail{
			Message: message,
			Type:    errorType,
		},
	}
	json.NewEncoder(w).Encode(errorResp)
}

// healthHandler 健康检查
func (s *OpenAICompatibleServer) healthHandler(w http.ResponseWriter, r *http.Request) {
	requestID := uuid.New().String()
	logger.SystemInfo("健康检查请求", map[string]interface{}{
		"method": r.Method,
		"url": r.URL.String(),
		"user_agent": r.Header.Get("User-Agent"),
		"remote_addr": r.RemoteAddr,
		"request_id": requestID,
	})
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
		"model":  s.modelName,
		"tools": map[string]interface{}{
			"local_tools":  len(s.localRegistry.ListTools()),
			"mcp_sessions": len(s.mcpSessions),
		},
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.ResponseError(requestID, "健康检查响应编码失败", map[string]interface{}{
			"error": err.Error(),
		})
		return
	}

	logger.ResponseInfo(requestID, "健康检查响应成功", nil)
}

// Start 启动OpenAI兼容服务器
func (s *OpenAICompatibleServer) Start() error {
	// 设置路由
	http.HandleFunc("/v1/models", s.corsMiddleware(s.modelsHandler))
	http.HandleFunc("/v1/chat/completions", s.corsMiddleware(s.chatCompletionsHandler))
	http.HandleFunc("/health", s.corsMiddleware(s.healthHandler))

	// 根路径提供API文档
	http.HandleFunc("/", s.corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html>
<html>
<head>
    <title>OpenAI Compatible API Server</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .endpoint { margin: 20px 0; padding: 15px; border: 1px solid #ddd; border-radius: 5px; }
        .method { color: #fff; padding: 3px 8px; border-radius: 3px; font-weight: bold; }
        .post { background-color: #5cb85c; }
        .get { background-color: #5bc0de; }
        pre { background-color: #f5f5f5; padding: 10px; border-radius: 3px; overflow-x: auto; }
    </style>
</head>
<body>
    <h1>🤖 OpenAI Compatible API Server</h1>
    <p>这是一个OpenAI兼容的AI智能代理HTTP服务，支持工具调用和流式响应。</p>

    <div class="endpoint">
        <h3><span class="method get">GET</span> /v1/models</h3>
        <p>获取可用模型列表</p>
        <h4>响应格式：</h4>
        <pre>{
  "object": "list",
  "data": [
    {
      "id": "` + s.modelName + `",
      "object": "model",
      "created": 1640995200,
      "owned_by": "local"
    }
  ]
}</pre>
    </div>

    <div class="endpoint">
        <h3><span class="method post">POST</span> /v1/chat/completions</h3>
        <p>创建聊天完成，完全兼容OpenAI API格式</p>
        <h4>请求格式：</h4>
        <pre>{
  "model": "` + s.modelName + `",
  "messages": [
    {
      "role": "user",
      "content": "生成一个随机数"
    }
  ],
  "stream": false
}</pre>
        <h4>流式请求：</h4>
        <pre>{
  "model": "` + s.modelName + `",
  "messages": [
    {
      "role": "user",
      "content": "你好"
    }
  ],
  "stream": true
}</pre>
    </div>

    <div class="endpoint">
        <h3><span class="method get">GET</span> /health</h3>
        <p>检查服务健康状态</p>
    </div>

    <h3>🔧 工具支持</h3>
    <p>本服务支持以下工具：</p>
    <ul>
        <li><strong>本地工具</strong>: ` + strconv.Itoa(len(s.localRegistry.ListTools())) + ` 个（随机数生成、时间戳、字符串处理、数学计算）</li>
        <li><strong>MCP工具</strong>: ` + strconv.Itoa(len(s.mcpSessions)) + ` 个会话</li>
    </ul>

    <h3>📚 使用示例</h3>
    <h4>curl命令：</h4>
    <pre>curl -X POST http://localhost` + s.port + `/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "` + s.modelName + `",
    "messages": [
      {"role": "user", "content": "生成一个1到100的随机数"}
    ]
  }'</pre>

    <h4>Python (openai库)：</h4>
    <pre>import openai

client = openai.OpenAI(
    base_url="http://localhost` + s.port + `/v1",
    api_key="dummy"  # 任意值
)

response = client.chat.completions.create(
    model="` + s.modelName + `",
    messages=[
        {"role": "user", "content": "生成一个随机数"}
    ]
)
print(response.choices[0].message.content)</pre>
</body>
</html>`))
	}))

	logger.SystemInfo("OpenAI兼容API服务器启动", map[string]interface{}{
		"port": s.port,
		"model": s.modelName,
		"base_url": fmt.Sprintf("http://localhost%s/v1", s.port),
		"api_docs": fmt.Sprintf("http://localhost%s", s.port),
		"models_endpoint": fmt.Sprintf("http://localhost%s/v1/models", s.port),
		"chat_endpoint": fmt.Sprintf("http://localhost%s/v1/chat/completions", s.port),
	})

	return http.ListenAndServe(s.port, nil)
}
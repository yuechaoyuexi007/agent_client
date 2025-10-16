package mcp

import (
    "bufio"
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "os"
    "os/exec"
    "strings"
    "sync"
    "time"
    "github.com/google/uuid"
    "agent_client/pkg/common"
)

// MCPTransport 传输类型
type MCPTransport string

const (
    TransportStdio      MCPTransport = "stdio"
    TransportWebSocket  MCPTransport = "websocket"
    TransportSSE        MCPTransport = "sse"
    TransportHTTPStream MCPTransport = "http-stream"
    TransportHTTP       MCPTransport = "http"
)

// LoggingMessageParams 日志消息参数
type LoggingMessageParams struct {
    Level   string      `json:"level"`
    Logger  string      `json:"logger,omitempty"`
    Data    interface{} `json:"data,omitempty"`
    Message string      `json:"message"`
}

// MCPServerConfig MCP服务器配置
type MCPServerConfig struct {
    Name          string            `json:"name"`
    Command       string            `json:"command"`
    Args          []string          `json:"args,omitempty"`
    Env           map[string]string `json:"env,omitempty"`
    Transport     string            `json:"transport"`
    Enabled       bool              `json:"enabled"`
    ProgressTools []string          `json:"progress_tools,omitempty"`
    Timeout       struct {
        Seconds int64 `json:"seconds"`
    } `json:"timeout"`
    
    // HTTP Stream specific fields
    URL     string            `json:"url,omitempty"`
    Headers map[string]string `json:"headers,omitempty"`
}

// Session 表示一个MCP会话
type Session struct {
    mu        sync.RWMutex
    config    *MCPServerConfig
    ctx       context.Context
    cancel    context.CancelFunc
    Chan      chan *LoggingMessageParams
    connected bool
    sessionID string  // 新增：保存会话ID

    // HTTP Stream specific fields
    httpClient *http.Client
    stream     io.ReadCloser

    // Stdio specific fields
    cmd    *exec.Cmd
    stdin  io.WriteCloser
    stdout io.ReadCloser
    stderr io.ReadCloser
}

func (s *Session) LoggingHandler(ctx context.Context, params *LoggingMessageParams) {
    s.Chan <- params
}

// Tool MCP工具定义
type Tool struct {
    Name        string      `json:"name"`
    Description string      `json:"description"`
    InputSchema interface{} `json:"inputSchema"`
}

// Resource MCP资源定义
type Resource struct {
    URI         string `json:"uri"`
    Name        string `json:"name"`
    Description string `json:"description,omitempty"`
    MimeType    string `json:"mimeType,omitempty"`
}

// Prompt MCP提示词定义
type Prompt struct {
    Name        string      `json:"name"`
    Description string      `json:"description"`
    Arguments   interface{} `json:"arguments,omitempty"`
}

// ToolResult 工具调用结果
type ToolResult struct {
    Content     []interface{} `json:"content"`
    IsError     bool          `json:"isError,omitempty"`
    ProgressToken string      `json:"progressToken,omitempty"`
}

// ResourceContent 资源内容
type ResourceContent struct {
    URI      string `json:"uri"`
    MimeType string `json:"mimeType,omitempty"`
    Text     string `json:"text,omitempty"`
    Blob     []byte `json:"blob,omitempty"`
}

// PromptMessage 提示词消息
type PromptMessage struct {
    Role    string      `json:"role"`
    Content interface{} `json:"content"`
}

// MCPRepo MCP仓库接口，管理多个MCP服务器连接
type MCPRepo interface {
    GetSession(serverName string) (*Session, error)
    ListSessions() map[string]*Session
    CloseAll() error
}

// MCPManager 实现MCPRepo接口
type MCPManager struct {
    mu       sync.RWMutex
    sessions map[string]*Session
}

// NewMCPManager 创建新的MCP管理器
func NewMCPManager(configs []*MCPServerConfig) MCPRepo {
    m := &MCPManager{
        sessions: make(map[string]*Session),
    }
    
    if configs == nil {
        return m
    }

    m.mu.Lock()
    defer m.mu.Unlock()

    ctx := context.Background()
    // 为每个服务器配置创建会话
    for _, serverConfig := range configs {
        if !serverConfig.Enabled {
            continue
        }

        session, err := m.createSession(ctx, serverConfig)
        if err != nil {
            continue
        }

        m.sessions[serverConfig.Name] = session

        // 异步连接
        if err := session.Connect(ctx); err != nil {
            fmt.Printf("Failed to connect to MCP server %s: %v\n", serverConfig.Name, err)
            continue
        }
        fmt.Printf("Connected to MCP server %s\n", serverConfig.Name)
    }

    fmt.Printf("MCP initialized with %d servers\n", len(m.sessions))
    return m
}

// GetSession 获取指定名称的会话
func (m *MCPManager) GetSession(serverName string) (*Session, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()

    session, exists := m.sessions[serverName]
    if !exists {
        return nil, fmt.Errorf("MCP server %s not found", serverName)
    }

    return session, nil
}

// ListSessions 列出所有会话
func (m *MCPManager) ListSessions() map[string]*Session {
    m.mu.RLock()
    defer m.mu.RUnlock()

    sessions := make(map[string]*Session)
    for name, session := range m.sessions {
        sessions[name] = session
    }

    return sessions
}

// CloseAll 关闭所有会话
func (m *MCPManager) CloseAll() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    for name, session := range m.sessions {
        if err := session.Close(); err != nil {
            fmt.Printf("Failed to close session %s: %v\n", name, err)
        }
    }

    m.sessions = make(map[string]*Session)
    return nil
}

// createSession 创建新的MCP会话
func (m *MCPManager) createSession(ctx context.Context, config *MCPServerConfig) (*Session, error) {
    sessionCtx, cancel := context.WithCancel(ctx)
    session := &Session{
        config:    config,
        ctx:       sessionCtx,
        cancel:    cancel,
        Chan:      make(chan *LoggingMessageParams, 1024),
        connected: false,
    }
    return session, nil
}

// Connect 连接到MCP服务器
func (s *Session) Connect(ctx context.Context) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if s.connected {
        return nil
    }

    // 根据传输类型创建连接
    switch MCPTransport(s.config.Transport) {
    case TransportStdio:
        return s.connectStdio(ctx)
    case TransportHTTPStream:
        return s.connectHTTPStream(ctx)
    case TransportSSE:
        return s.connectSSE(ctx)
    case TransportHTTP:
        return s.connectHTTP(ctx)
    case TransportWebSocket:
        return fmt.Errorf("websocket transport not yet supported")
    default:
        return fmt.Errorf("unsupported transport type: %s", s.config.Transport)
    }
}

// connectHTTPStream 连接HTTP流
func (s *Session) connectHTTPStream(ctx context.Context) error {
    if s.config.URL == "" {
        return fmt.Errorf("URL is required for HTTP stream transport")
    }
    
    // 创建HTTP客户端
    s.httpClient = &http.Client{
        Timeout: time.Duration(s.config.Timeout.Seconds) * time.Second,
    }
    
    // 创建请求
    req, err := http.NewRequestWithContext(ctx, "GET", s.config.URL, nil)
    if err != nil {
        return fmt.Errorf("failed to create HTTP request: %w", err)
    }
    
    // 设置请求头
    req.Header.Set("Accept", "application/json, text/event-stream")
    req.Header.Set("Cache-Control", "no-cache")
    req.Header.Set("Connection", "keep-alive")
    
    // 添加自定义头部
    for key, value := range s.config.Headers {
        req.Header.Set(key, value)
    }
    
    // 发送请求
    resp, err := s.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("failed to connect to HTTP stream: %w", err)
    }
    
    if resp.StatusCode != http.StatusOK {
        resp.Body.Close()
        return fmt.Errorf("HTTP stream returned status %d", resp.StatusCode)
    }
    
    s.stream = resp.Body
    s.connected = true
    
    // 启动消息读取协程
    go s.readHTTPStream()
    
    return nil
}

// readHTTPStream 读取HTTP流消息
func (s *Session) readHTTPStream() {
    defer func() {
        if s.stream != nil {
            s.stream.Close()
        }
    }()
    
    scanner := bufio.NewScanner(s.stream)
    for scanner.Scan() {
        line := scanner.Text()
        
        // 跳过空行和注释行
        if line == "" || line[0] == ':' {
            continue
        }
        
        // 处理SSE格式消息
        if len(line) > 5 && line[:5] == "data:" {
            data := line[5:]
            if len(data) > 0 && data[0] == ' ' {
                data = data[1:] // 移除空格
            }
            
            // 解析JSON消息
            var logMsg LoggingMessageParams
            if err := json.Unmarshal([]byte(data), &logMsg); err == nil {
                select {
                case s.Chan <- &logMsg:
                case <-s.ctx.Done():
                    return
                }
            }
        }
    }
}

// Close 关闭会话
func (s *Session) Close() error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if !s.connected {
        return nil
    }

    s.cancel()
    s.connected = false
    
    // 关闭HTTP流
    if s.stream != nil {
        s.stream.Close()
        s.stream = nil
    }
    
    // 关闭stdio
    if s.stdin != nil {
        s.stdin.Close()
        s.stdin = nil
    }
    if s.stdout != nil {
        s.stdout.Close()
        s.stdout = nil
    }
    if s.stderr != nil {
        s.stderr.Close()
        s.stderr = nil
    }
    if s.cmd != nil {
        s.cmd.Process.Kill()
        s.cmd.Wait()
        s.cmd = nil
    }
    
    return nil
}

// connectStdio 连接stdio传输
func (s *Session) connectStdio(ctx context.Context) error {
    if s.config.Command == "" {
        return fmt.Errorf("command is required for stdio transport")
    }
    
    // 创建命令
    var cmd *exec.Cmd
    if len(s.config.Args) > 0 {
        cmd = exec.CommandContext(ctx, s.config.Command, s.config.Args...)
    } else {
        cmd = exec.CommandContext(ctx, s.config.Command)
    }
    
    // 设置环境变量
    cmd.Env = os.Environ()
    for key, value := range s.config.Env {
        cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
    }
    
    // 获取管道
    stdin, err := cmd.StdinPipe()
    if err != nil {
        return fmt.Errorf("failed to create stdin pipe: %w", err)
    }
    
    stdout, err := cmd.StdoutPipe()
    if err != nil {
        stdin.Close()
        return fmt.Errorf("failed to create stdout pipe: %w", err)
    }
    
    stderr, err := cmd.StderrPipe()
    if err != nil {
        stdin.Close()
        stdout.Close()
        return fmt.Errorf("failed to create stderr pipe: %w", err)
    }
    
    // 启动命令
    if err := cmd.Start(); err != nil {
        stdin.Close()
        stdout.Close()
        stderr.Close()
        return fmt.Errorf("failed to start command: %w", err)
    }
    
    s.cmd = cmd
    s.stdin = stdin
    s.stdout = stdout
    s.stderr = stderr
    s.connected = true
    
    // 启动读取协程
    go s.readStdout()
    go s.readStderr()
    
    return nil
}

// connectSSE 连接SSE传输
func (s *Session) connectSSE(ctx context.Context) error {
    if s.config.URL == "" {
        return fmt.Errorf("URL is required for SSE transport")
    }
    
    // 创建HTTP客户端
    s.httpClient = &http.Client{
        Timeout: time.Duration(s.config.Timeout.Seconds) * time.Second,
    }
    
    // 创建请求
    req, err := http.NewRequestWithContext(ctx, "GET", s.config.URL, nil)
    if err != nil {
        return fmt.Errorf("failed to create SSE request: %w", err)
    }
    
    // 设置SSE请求头
    req.Header.Set("Accept", "application/json, text/event-stream")
    req.Header.Set("Cache-Control", "no-cache")
    req.Header.Set("Connection", "keep-alive")
    
    // 添加自定义头部
    for key, value := range s.config.Headers {
        req.Header.Set(key, value)
    }
    
    // 发送请求
    resp, err := s.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("failed to connect to SSE: %w", err)
    }
    
    if resp.StatusCode != http.StatusOK {
        resp.Body.Close()
        return fmt.Errorf("SSE returned status %d", resp.StatusCode)
    }
    
    s.stream = resp.Body
    s.connected = true
    
    // 启动SSE消息读取协程
    go s.readSSE()
    
    return nil
}

// connectHTTP 连接HTTP传输（无持久连接）
func (s *Session) connectHTTP(ctx context.Context) error {
    if s.config.URL == "" {
        return fmt.Errorf("URL is required for HTTP transport")
    }

    // 创建HTTP客户端
    s.httpClient = &http.Client{
        Timeout: time.Duration(s.config.Timeout.Seconds) * time.Second,
    }

    // 发送初始化请求以建立会话
    err := s.initializeSession(ctx)
    if err != nil {
        return fmt.Errorf("failed to initialize MCP session: %w", err)
    }

    s.connected = true
    return nil
}

// initializeSession 初始化MCP会话
func (s *Session) initializeSession(ctx context.Context) error {
    // 构建初始化请求
    reqData := map[string]interface{}{
        "jsonrpc": "2.0",
        "id":      fmt.Sprintf("init_%d", time.Now().UnixNano()),
        "method":  "initialize",
        "params": map[string]interface{}{
            "protocolVersion": "2024-11-05",
            "capabilities": map[string]interface{}{
                "roots": map[string]interface{}{
                    "listChanged": true,
                },
                "sampling": map[string]interface{}{},
            },
            "clientInfo": map[string]interface{}{
                "name":    "agent_client",
                "version": "1.0.0",
            },
        },
    }

    jsonData, err := json.Marshal(reqData)
    if err != nil {
        return fmt.Errorf("failed to marshal initialize request: %w", err)
    }

    // 创建POST请求
    req, err := http.NewRequestWithContext(ctx, "POST", s.config.URL, bytes.NewBuffer(jsonData))
    if err != nil {
        return fmt.Errorf("failed to create initialize request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json, text/event-stream")
    for key, value := range s.config.Headers {
        req.Header.Set(key, value)
    }

    // 发送请求
    resp, err := s.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("failed to send initialize request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("initialize request failed with status %d", resp.StatusCode)
    }

    // 从响应头获取会话ID
    sessionID := resp.Header.Get("Mcp-Session-Id")
    if sessionID != "" {
        s.sessionID = sessionID
    }

    // 读取响应体（可选，用于验证初始化是否成功）
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return fmt.Errorf("failed to read initialize response: %w", err)
    }

    // 解析SSE格式响应
    responseText := string(body)
    var responseData string

    // 按行分割并查找data:行
    lines := strings.Split(responseText, "\n")
    for _, line := range lines {
        line = strings.TrimSpace(line)
        if len(line) > 5 && line[:5] == "data:" {
            responseData = line[5:]
            if len(responseData) > 0 && responseData[0] == ' ' {
                responseData = responseData[1:] // 移除空格
            }
            break
        }
    }

    if responseData == "" {
        return fmt.Errorf("no data found in initialize response")
    }

    // 解析JSON响应
    var jsonResp map[string]interface{}
    if err := json.Unmarshal([]byte(responseData), &jsonResp); err != nil {
        return fmt.Errorf("failed to parse initialize response: %w", err)
    }

    // 检查是否有错误
    if errData, exists := jsonResp["error"]; exists {
        return fmt.Errorf("initialize failed: %v", errData)
    }

    return nil
}

// readStdout 读取stdout消息
func (s *Session) readStdout() {
    defer func() {
        if s.stdout != nil {
            s.stdout.Close()
        }
    }()
    
    if s.stdout == nil {
        return
    }
    
    scanner := bufio.NewScanner(s.stdout)
    for scanner.Scan() {
        line := scanner.Text()
        
        // 尝试解析JSON-RPC消息
        var message map[string]interface{}
        if err := json.Unmarshal([]byte(line), &message); err == nil {
            // 处理日志消息
            if method, ok := message["method"].(string); ok && method == "notifications/message" {
                if params, ok := message["params"].(map[string]interface{}); ok {
                    logMsg := &LoggingMessageParams{
                        Level:   getStringFromMap(params, "level"),
                        Logger:  getStringFromMap(params, "logger"),
                        Message: getStringFromMap(params, "message"),
                        Data:    params["data"],
                    }
                    select {
                    case s.Chan <- logMsg:
                    case <-s.ctx.Done():
                        return
                    }
                }
            }
        }
    }
}

// readStderr 读取stderr消息
func (s *Session) readStderr() {
    defer func() {
        if s.stderr != nil {
            s.stderr.Close()
        }
    }()
    
    if s.stderr == nil {
        return
    }
    
    scanner := bufio.NewScanner(s.stderr)
    for scanner.Scan() {
        line := scanner.Text()
        // 将stderr作为错误日志处理
        logMsg := &LoggingMessageParams{
            Level:   "error",
            Logger:  "stderr",
            Message: line,
        }
        select {
        case s.Chan <- logMsg:
        case <-s.ctx.Done():
            return
        }
    }
}

// readSSE 读取SSE消息
func (s *Session) readSSE() {
    defer func() {
        if s.stream != nil {
            s.stream.Close()
        }
    }()
    
    scanner := bufio.NewScanner(s.stream)
    for scanner.Scan() {
        line := scanner.Text()
        
        // 跳过空行和注释行
        if line == "" || (len(line) > 0 && line[0] == ':') {
            continue
        }
        
        // 处理SSE格式消息
        if len(line) > 5 && line[:5] == "data:" {
            data := line[5:]
            if len(data) > 0 && data[0] == ' ' {
                data = data[1:] // 移除空格
            }
            
            // 解析JSON消息
            var message map[string]interface{}
            if err := json.Unmarshal([]byte(data), &message); err == nil {
                // 处理不同类型的消息
                if method, ok := message["method"].(string); ok && method == "notifications/message" {
                    if params, ok := message["params"].(map[string]interface{}); ok {
                        logMsg := &LoggingMessageParams{
                            Level:   getStringFromMap(params, "level"),
                            Logger:  getStringFromMap(params, "logger"),
                            Message: getStringFromMap(params, "message"),
                            Data:    params["data"],
                        }
                        select {
                        case s.Chan <- logMsg:
                        case <-s.ctx.Done():
                            return
                        }
                    }
                }
            }
        }
    }
}

// getStringFromMap 从map中安全获取字符串值
func getStringFromMap(m map[string]interface{}, key string) string {
    if val, ok := m[key].(string); ok {
        return val
    }
    return ""
}

// IsConnected 检查是否已连接
func (s *Session) IsConnected() bool {
    s.mu.RLock()
    defer s.mu.RUnlock()
    return s.connected
}

// ListTools 获取可用工具列表
func (s *Session) ListTools(ctx context.Context) ([]Tool, error) {
    s.mu.RLock()
    if !s.connected {
        s.mu.RUnlock()
        return nil, fmt.Errorf("session not connected")
    }
    transport := MCPTransport(s.config.Transport)
    s.mu.RUnlock()

    // 根据传输类型处理工具列表请求
    switch transport {
    case TransportHTTPStream, TransportSSE, TransportHTTP:
        return s.listToolsHTTP(ctx)
    case TransportStdio:
        return s.listToolsStdio(ctx)
    default:
        // 返回空的工具列表作为占位符实现
        return []Tool{}, nil
    }
}

// listToolsHTTP 通过HTTP请求获取工具列表
func (s *Session) listToolsHTTP(ctx context.Context) ([]Tool, error) {
    // 构建JSON-RPC请求
    reqData := map[string]interface{}{
        "jsonrpc": "2.0",
        "id":      fmt.Sprintf("list_tools_%d", time.Now().UnixNano()),
        "method":  "tools/list",
        "params":  map[string]interface{}{},
    }

    jsonData, err := json.Marshal(reqData)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }

    // 创建POST请求
    req, err := http.NewRequestWithContext(ctx, "POST", s.config.URL, bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json, text/event-stream")
    for key, value := range s.config.Headers {
        req.Header.Set(key, value)
    }

    // 添加会话ID到请求头
    if s.sessionID != "" {
        req.Header.Set("Mcp-Session-Id", s.sessionID)
    }

    // 发送请求
    resp, err := s.httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("failed to send request: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("HTTP request failed with status %d", resp.StatusCode)
    }
    
    // 读取响应体
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read response body: %w", err)
    }
    
    // 解析SSE格式响应
    responseText := string(body)
    var responseData string
    
    // 按行分割并查找data:行
    lines := strings.Split(responseText, "\n")
    for _, line := range lines {
        line = strings.TrimSpace(line)
        if len(line) > 5 && line[:5] == "data:" {
            responseData = line[5:]
            if len(responseData) > 0 && responseData[0] == ' ' {
                responseData = responseData[1:] // 移除空格
            }
            break
        }
    }
    
    if responseData == "" {
        return nil, fmt.Errorf("no valid JSON data found in SSE response")
    }
    
    // 解析JSON响应
    var respData struct {
        Result struct {
            Tools []Tool `json:"tools"`
        } `json:"result"`
        Error *struct {
            Code    int    `json:"code"`
            Message string `json:"message"`
        } `json:"error,omitempty"`
    }
    
    if err := json.Unmarshal([]byte(responseData), &respData); err != nil {
        return nil, fmt.Errorf("failed to decode JSON response: %w", err)
    }
    
    if respData.Error != nil {
        return nil, fmt.Errorf("MCP error: %s", respData.Error.Message)
    }
    
    return respData.Result.Tools, nil
}

// listToolsStdio 通过stdio请求获取工具列表
func (s *Session) listToolsStdio(ctx context.Context) ([]Tool, error) {
    // 构建JSON-RPC请求
    reqData := map[string]interface{}{
        "jsonrpc": "2.0",
        "id":      fmt.Sprintf("list_tools_%d", time.Now().UnixNano()),
        "method":  "tools/list",
        "params":  map[string]interface{}{},
    }
    
    jsonData, err := json.Marshal(reqData)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }
    
    // 发送请求到stdin
    _, err = s.stdin.Write(append(jsonData, '\n'))
    if err != nil {
        return nil, fmt.Errorf("failed to write to stdin: %w", err)
    }
    
    // 简化实现：返回空列表（在实际应用中需要从stdout读取响应）
    return []Tool{}, nil
}

type CallToolParam struct {
    HasProgress bool  `json:"has_progress"`
    Timeout     int64 `json:"timeout"`
}

// CallTool 调用工具
func (s *Session) CallTool(ctx context.Context, name string, arguments map[string]interface{}, resp chan *common.LLMResponse) (*ToolResult, *CallToolParam, error) {
    s.mu.RLock()
    if !s.connected {
        s.mu.RUnlock()
        return nil, nil, fmt.Errorf("session not connected")
    }
    transport := MCPTransport(s.config.Transport)
    s.mu.RUnlock()

    var result *ToolResult
    var err error
    
    // 根据传输类型处理工具调用
    switch transport {
    case TransportHTTPStream, TransportSSE, TransportHTTP:
        result, err = s.callToolHTTP(ctx, name, arguments, resp)
    default:
        // 其他传输类型的简化实现
        result = &ToolResult{
            Content: []interface{}{fmt.Sprintf("Tool %s called with arguments: %v", name, arguments)},
            IsError: false,
        }
    }
    
    if err != nil {
        return nil, nil, err
    }
    
    programToolMap := make(map[string]bool)
    for _, tool := range s.config.ProgressTools {
        programToolMap[tool] = true
    }
    
    return result, &CallToolParam{
        HasProgress: programToolMap[name],
        Timeout:     s.config.Timeout.Seconds,
    }, nil
}

// callToolHTTP 通过HTTP调用工具
func (s *Session) callToolHTTP(ctx context.Context, name string, arguments map[string]interface{}, respO chan *common.LLMResponse) (*ToolResult, error) {
    // 构建请求数据
    reqData := map[string]interface{}{
        "jsonrpc": "2.0",
        "id":      fmt.Sprintf("call_%d", time.Now().UnixNano()),
        "method":  "tools/call",
        "params": map[string]interface{}{
            "name":      name,
            "arguments": arguments,
        },
    }
    
    jsonData, err := json.Marshal(reqData)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }
    
    // 创建POST请求
    req, err := http.NewRequestWithContext(ctx, "POST", s.config.URL, bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }
    
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json, text/event-stream")
    for key, value := range s.config.Headers {
        req.Header.Set(key, value)
    }

    // 添加会话ID到请求头
    if s.sessionID != "" {
        req.Header.Set("Mcp-Session-Id", s.sessionID)
    }

    // 记录请求开始时间
    requestStart := time.Now()
    fmt.Printf("[TIMING] 🚀 发送HTTP请求开始: %s\n", requestStart.Format("15:04:05.000"))

    // 发送请求
    resp, err := s.httpClient.Do(req)
    respReceived := time.Now()

    if err != nil {
        return nil, fmt.Errorf("failed to send request: %w", err)
    }
    defer resp.Body.Close()

    // 记录响应返回时间
    fmt.Printf("[TIMING] ⚡ HTTP响应返回: %s (耗时: %v)\n",
        respReceived.Format("15:04:05.000"),
        respReceived.Sub(requestStart))

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("HTTP request failed with status %d", resp.StatusCode)
    }

    fmt.Printf("[DEBUG] HTTP状态码: %d\n", resp.StatusCode)
    fmt.Printf("[DEBUG] 响应头: %+v\n", resp.Header)
    fmt.Printf("[TIMING] 🔄 开始流式接收SSE消息: %s\n", time.Now().Format("15:04:05.000"))

    // 使用bufio.Scanner流式读取SSE响应
    scanner := bufio.NewScanner(resp.Body)
    var finalResult string

    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())

        // 空行表示事件结束
        if line == "" {
            continue
        }

        // 处理event行
        if strings.HasPrefix(line, "event:") {
            eventType := strings.TrimSpace(line[6:])
            fmt.Printf("[SSE] 事件类型: %s\n", eventType)
            continue
        }

        // 处理id行
        if strings.HasPrefix(line, "id:") {
            eventId := strings.TrimSpace(line[3:])
            fmt.Printf("[SSE] 事件ID: %s\n", eventId)
            continue
        }

        // 处理data行
        if strings.HasPrefix(line, "data:") {
            dataContent := line[5:]
            if len(dataContent) > 0 && dataContent[0] == ' ' {
                dataContent = dataContent[1:] // 移除空格
            }

            fmt.Printf("[TIMING] 📥 [%s] SSE数据: %s\n", time.Now().Format("15:04:05.000"), dataContent)

            // 尝试解析为JSON来判断事件类型
            var eventData map[string]interface{}
            if err := json.Unmarshal([]byte(dataContent), &eventData); err != nil {
                fmt.Printf("[DEBUG] JSON解析失败: %v\n", err)
                continue
            }

            // 检查是否是进度通知
            if method, ok := eventData["method"].(string); ok && method == "notifications/message" {
                if params, ok := eventData["params"].(map[string]interface{}); ok {
                    if data, ok := params["data"].(string); ok {
                        // 发送进度消息到respO通道
                        respO <- &common.LLMResponse{
                            Code:             0,
                            FinishFlag:       false,
                            Role:             "assistant",
                            MessageID:        uuid.New().String(),
                            Content:          data,
                            Status:           common.MiddleIndex,
                        }
                        // fmt.Printf("[TIMING] 🔄 [%s] 进度更新: %s\n", time.Now().Format("15:04:05.000"), data)
                    }
                }
                continue
            }

            // 检查是否是工具调用结果
            if _, hasResult := eventData["result"]; hasResult {
                if _, hasId := eventData["id"]; hasId {
                    // fmt.Printf("[TIMING] ✅ [%s] 工具结果: 收到最终结果\n", time.Now().Format("15:04:05.000"))
                    finalResult = dataContent
                    break
                }
            }
        }
    }
    
    if err := scanner.Err(); err != nil {
        return nil, fmt.Errorf("error reading SSE stream: %w", err)
    }

    if finalResult == "" {
        return nil, fmt.Errorf("no tool result found in SSE stream")
    }

    fmt.Printf("[TIMING] 🎯 [%s] 流式接收完成，总耗时: %v\n",
        time.Now().Format("15:04:05.000"),
        time.Since(requestStart))

    responseData := finalResult
    
    // 解析响应
    var respData struct {
        Result struct {
            Content   []interface{} `json:"content"`
            IsError   bool          `json:"isError,omitempty"`
            ProgressToken string    `json:"progressToken,omitempty"`
        } `json:"result"`
        Error *struct {
            Code    int    `json:"code"`
            Message string `json:"message"`
        } `json:"error,omitempty"`
    }

    // 添加调试信息
    fmt.Printf("[DEBUG] 最终提取的数据: %s\n", responseData)

    if err := json.Unmarshal([]byte(responseData), &respData); err != nil {
        return nil, fmt.Errorf("failed to decode JSON response: %w", err)
    }

    // 添加调试信息
    fmt.Printf("[DEBUG] 解析结果 - Content: %+v, IsError: %v\n", respData.Result.Content, respData.Result.IsError)
    
    if respData.Error != nil {
        return &ToolResult{
            Content: []interface{}{respData.Error.Message},
            IsError: true,
        }, nil
    }
    
    return &ToolResult{
        Content:       respData.Result.Content,
        IsError:       respData.Result.IsError,
        ProgressToken: respData.Result.ProgressToken,
    }, nil
}

// ListResources 获取资源列表
func (s *Session) ListResources(ctx context.Context) ([]Resource, error) {
    s.mu.RLock()
    if !s.connected {
        s.mu.RUnlock()
        return nil, fmt.Errorf("session not connected")
    }
    s.mu.RUnlock()

    // 返回空的资源列表作为占位符实现
    return []Resource{}, nil
}

// ReadResource 读取资源
func (s *Session) ReadResource(ctx context.Context, uri string) (*ResourceContent, error) {
    s.mu.RLock()
    if !s.connected {
        s.mu.RUnlock()
        return nil, fmt.Errorf("session not connected")
    }
    s.mu.RUnlock()

    // 返回占位符资源内容
    return &ResourceContent{
        URI:      uri,
        MimeType: "text/plain",
        Text:     fmt.Sprintf("Resource content for URI: %s", uri),
    }, nil
}

// ListPrompts 获取提示词列表
func (s *Session) ListPrompts(ctx context.Context) ([]Prompt, error) {
    s.mu.RLock()
    if !s.connected {
        s.mu.RUnlock()
        return nil, fmt.Errorf("session not connected")
    }
    s.mu.RUnlock()

    // 返回空的提示词列表作为占位符实现
    return []Prompt{}, nil
}

// GetPrompt 获取提示词
func (s *Session) GetPrompt(ctx context.Context, name string, arguments map[string]string) ([]PromptMessage, error) {
    s.mu.RLock()
    if !s.connected {
        s.mu.RUnlock()
        return nil, fmt.Errorf("session not connected")
    }
    s.mu.RUnlock()

    // 返回占位符提示词消息
    return []PromptMessage{
        {
            Role:    "user",
            Content: fmt.Sprintf("Prompt %s with arguments: %v", name, arguments),
        },
    }, nil
}

// GetServerName 获取服务器名称
func (s *Session) GetServerName() string {
    return s.config.Name
}

// GetConfig 获取配置
func (s *Session) GetConfig() *MCPServerConfig {
    return s.config
}

# 项目开发演进文档

本文档记录了 AI 智能代理服务器的完整开发历程、核心设计和技术实现细节。

---

## 📚 目录

1. [项目概述](#项目概述)
2. [核心系统实现](#核心系统实现)
3. [功能特性详解](#功能特性详解)
4. [架构演进历史](#架构演进历史)
5. [项目当前状态](#项目当前状态)

---

## 项目概述

### 整体架构设计

这是一个**AI智能代理服务器**，提供OpenAI兼容的HTTP API接口，让LLM能够调用外部工具来完成复杂任务。采用**六层分层架构**：

```
┌─────────────────────────────────────────────────────────────┐
│                         客户端层                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │ Web UI   │  │ CLI工具  │  │ Python SDK│  │ cURL     │   │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘   │
│       │             │              │              │          │
│       └─────────────┴──────────────┴──────────────┘          │
│                         │                                     │
└─────────────────────────┼─────────────────────────────────────┘
                          │ HTTP/HTTPS
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                      API 网关层                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         OpenAI Compatible HTTP Server                │  │
│  │  - /v1/chat/completions                             │  │
│  │  - /v1/models                                        │  │
│  │  - /health                                           │  │
│  └────────────────┬────────────────┬────────────────────┘  │
└───────────────────┼────────────────┼────────────────────────┘
                    │                │
        ┌───────────┘                └───────────┐
        ▼                                        ▼
┌──────────────────┐                  ┌──────────────────┐
│   请求ID生成      │                  │   系统提示词      │
│   (UUID)         │                  │   注入模块        │
└──────────────────┘                  └──────────────────┘
        │                                        │
        └───────────────┬────────────────────────┘
                        ▼
┌─────────────────────────────────────────────────────────────┐
│                      核心处理层                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              LLM Client (OpenAI)                     │  │
│  │  - ChatStreamWithTools                               │  │
│  │  - 工具调用协调                                       │  │
│  │  - 流式响应处理                                       │  │
│  └────────┬────────────────┬────────────────────────────┘  │
│           │                │                                │
│  ┌────────▼──────┐  ┌──────▼──────┐                       │
│  │  工具收集器    │  │  轮次控制   │                       │
│  │  (Collector)  │  │  (60轮)     │                       │
│  └───────────────┘  └─────────────┘                       │
└─────────────────────────────────────────────────────────────┘
                        │
        ┌───────────────┼───────────────┐
        ▼               ▼               ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│  本地工具层   │ │  MCP工具层   │ │  并发执行器  │
│              │ │              │ │              │
│ ┌──────────┐ │ │ ┌──────────┐ │ │ ┌──────────┐ │
│ │基础工具  │ │ │ │HTTP MCP  │ │ │ │SafeGo    │ │
│ │(5个)     │ │ │ │WebSocket │ │ │ │WaitGroup │ │
│ ├──────────┤ │ │ │stdio     │ │ │ │独立通道  │ │
│ │智能文本  │ │ │ │SSE       │ │ │ └──────────┘ │
│ │(4个)     │ │ │ └──────────┘ │ │              │
│ ├──────────┤ │ │              │ │              │
│ │简历处理  │ │ │              │ │              │
│ │(6个)     │ │ │              │ │              │
│ ├──────────┤ │ │              │ │              │
│ │工具依赖  │ │ │              │ │              │
│ │(3个)     │ │ │              │ │              │
│ └──────────┘ │ └──────────────┘ └──────────────┘
└───────┬──────┘        │                  │
        │               │                  │
        └───────────────┴──────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────────┐
│                      外部服务层                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  DeepSeek    │  │ VoiceCloud   │  │  MCP Servers │     │
│  │  LLM API     │  │  API         │  │              │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────────┐
│                      支撑服务层                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  日志系统     │  │  配置管理     │  │  监控告警     │     │
│  │  (4类日志)   │  │  (YAML+ENV)  │  │  (未来扩展)  │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
```

### 项目目录结构

```
agent_client/
├── main.go                        # 主程序入口
├── internal/                      # 内部代码（外部不可导入）
│   ├── server/                   # HTTP服务器
│   │   └── openai_server.go
│   ├── client/                   # LLM客户端
│   │   ├── client_openai.go
│   │   └── llm.go
│   ├── tools/                    # 本地工具
│   │   └── local_tools.go
│   ├── config/                   # 配置管理
│   │   └── config.go
│   ├── logger/                   # 日志系统
│   │   ├── logger.go
│   │   └── global.go
│   └── utils/                    # 工具函数
│       └── safego.go
├── pkg/                          # 公共包（可重用）
│   ├── common/                   # 通用类型
│   │   └── types.go
│   └── mcp/                      # MCP协议实现
│       ├── session.go
│       └── session_test.go
├── docs/                         # 文档
├── tests/                        # 测试
├── examples/                     # 示例
├── config.yaml                   # 主配置文件
└── CLAUDE.md                     # 项目说明
```


---

## 核心系统实现

### 1. 配置管理系统

**设计理念**: YAML配置文件 + 环境变量覆盖，支持三级优先级  更多细节可以查看 docs/configuration.md

#### 配置文件结构 (config.yaml)

```yaml
server:
  port: "8080"
  host: "0.0.0.0"
  model_name: "agent-local"

openai:
  api_key: "your-openai-api-key"
  base_url: "https://imodel.xfinfr.com/api/v1"
  model: "deepseek-v3-0324"
  max_rounds: 60

mcp:
  servers:
    - name: "test-mcp"
      transport: "http"
      url: "http://172.31.114.60:7004/mcp"
      enabled: true

voicecloud:
  base_url: "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt"
  api_key: "your-voicecloud-api-key"
  timeout: 30

tools:
  enabled_groups:
    - basic      # 基础工具：日期获取、文本润色、文本缩写、文本续写、文本扩写、翻译
    - resume     # 简历处理：评分、建议、优化、面试、生成、全局润色
    - email      # 邮件处理：邮件生成、邮件扩写、邮件缩写、邮件润色
    - document   # 文书写作：文书生成、文书扩写、文书缩写、文书润色
    - writing    # 通用写作：文章写作
    # - test     # 测试工具：工具依赖链测试
    # - all      # 启用所有工具

logger:
  level: "INFO"
  dir: "./logs"
  rotation:
    max_size_mb: 100
    max_age_days: 30
    max_backups: 30
```

#### 环境变量支持

```bash
OPENAI_API_KEY=your-key
VOICECLOUD_API_KEY=your-key
SERVER_PORT=8080
```

#### 配置优先级

**环境变量 > YAML > 默认值**

#### 使用示例

```go
// main.go
cfg, _ := config.LoadConfig("config.yaml")
openaiClient := client.NewOpenaiCli(cfg.OpenAI)
localRegistry := tools.NewLocalToolRegistry(cfg.VoiceCloud, cfg.Tools.EnabledGroups)
```

#### 工具分组配置

**功能说明**: 本地工具按功能分为6个工具组，通过配置灵活控制启用哪些工具

**工具组列表**:
- `basic` (7个): 获取当前日期、文本润色、文本缩写、文本续写、文本扩写、中英文翻译、AI图片生成
- `resume` (7个): 简历综合评分、简历建议、简历优化、简历模拟面试、简历生成、简历全局润色
- `email` (4个): 邮件生成、邮件扩写、邮件缩写、邮件润色
- `document` (4个): 文书生成、文书扩写、文书缩写、文书润色
- `writing` (1个): 文章写作
- `test` (3个): 工具依赖链测试工具
- `all`: 特殊标记，启用所有工具

**实现位置**:
- 配置结构: `internal/config/config.go` - `ToolsConfig`
- 工具注册: `internal/tools/local_tools.go` - 分组注册方法
- 主程序: `main.go` - 传递配置到工具注册表

**注意**: 此配置只影响本地工具，MCP工具由其自身的`enabled`字段控制

#### 动态System Prompt机制

**功能说明**: 根据启用的工具组自动选择对应的AI助手类型，完全配置驱动

**选择策略**:
1. 过滤`basic`（基础工具，总是存在）
2. 如果剩余恰好1个其他分组 → 使用该分组的专用prompt
3. 如果剩余0个或多于1个 → 使用通用prompt
4. 如果对应文件不存在 → 降级到通用prompt

**助手类型映射**:
- `basic + resume` → 简历优化助手 (`prompt/resume_assistant.md`)
- `basic + email` → 邮件助手 (`prompt/email_assistant.md`)
- `basic + document` → 文书助手 (`prompt/document_assistant.md`)
- `basic + writing` → 写作助手 (`prompt/writing_assistant.md`)
- `basic` 或多组合 → 通用助手 (`prompt/general_assistant.md`)

**文件命名规则**: `prompt/{工具组名}_assistant.md`

**实现位置**:
- Prompt加载: `internal/prompt/loader.go`
  - `GetSystemPrompt()` - 根据工具组加载prompt
  - `selectPromptFile()` - 配置驱动的选择逻辑
- Prompt文件: `prompt/`目录下的各类助手prompt
- 主程序: `main.go` - 动态加载并记录日志

**扩展能力**: 添加新助手类型只需创建对应的prompt文件，无需修改代码

---

### 2. 企业级日志系统
 
**核心特性**: 四类日志分离、异步写入、自动轮转、并发安全

#### 四类日志文件

1. **system.log** - 系统启动、HTTP请求接收、服务器事件
2. **request.log** - 请求内容解析、LLM调用、消息转换
3. **response.log** - 响应发送、内容记录、完成状态
4. **tool.log** - 工具调用开始/完成、执行结果、错误信息

#### 并发安全机制

```go
type Logger struct {
    mu        sync.RWMutex          // 读写锁
    entryChan chan *LogEntry        // 异步通道(1000缓冲)
    stopChan  chan struct{}        // 停止信号
    wg        sync.WaitGroup       // 协程等待
    closed    bool                 // 状态标记
}
```

#### 自动轮转配置

- **MaxSize**: 100MB单文件限制
- **MaxAge**: 30天保留期
- **MaxBackups**: 30个备份文件
- **Compress**: 自动压缩

#### 智能内容截断

- 请求消息：超过500字符截断
- 响应内容：超过1000字符截断
- 保留完整长度信息

---

### 3. Main函数执行流程

#### 五个阶段

**阶段1：配置加载**
```go
flag.StringVar(&configPath, "config", "config.yaml", "配置文件")
flag.Parse()
cfg, _ := config.LoadConfig(configPath)
```

**阶段2：日志初始化**
```go
os.MkdirAll(cfg.Logger.Dir, 0755)
logger.InitGlobalLogger(cfg.Logger.Dir, rotationCfg)
defer logger.CloseGlobalLogger()
```

**阶段3：组件初始化**
```go
// OpenAI客户端
openaiClient := client.NewOpenaiCli(cfg.OpenAI)

// MCP会话
for _, mcpCfg := range cfg.MCP.ToMCPServerConfigs() {
    session := mcp.NewSession(mcpCfg)
    session.Initialize(ctx)
    mcpSessions = append(mcpSessions, session)
}

// 本地工具
localRegistry := tools.NewLocalToolRegistry(cfg.VoiceCloud)
```

**阶段4：系统提示词配置**
```go
systemPrompt := `You are editverse Assistant...
# Available Tools: 18 local + MCP
# Guidelines: ...
`
```

**阶段5：服务器启动**
```go
srv := server.NewOpenAICompatibleServer(
    openaiClient, mcpSessions, localRegistry,
    cfg.GetServerAddress(), cfg.Server.ModelName,
    systemPrompt,
)
log.Fatal(srv.Start())
```

---

### 4. 工具调用完整流程

#### 从HTTP请求到工具执行

**阶段1：客户端请求**
```http
POST http://localhost:8080/v1/chat/completions
{
  "model": "agent-local",
  "messages": [{"role": "user", "content": "计算25x4"}],
  "stream": true
}
```

**阶段2：服务器处理**
- convertToLLMMessages - 自动注入系统提示词
- collectAvailableTools - 收集18个本地工具 + MCP工具
- ChatStreamWithTools - 发起第一轮LLM调用

**阶段3：LLM响应工具调用**
```json
{
  "tool_calls": [{
    "function": {
      "name": "math_calculator",
      "arguments": "{\"a\":25,\"b\":4,\"operation\":\"multiply\"}"
    }
  }]
}
```

**阶段4：并发执行工具**
- 生成executionID
- 为每个工具创建独立通道
- 启动流转发器
- 并发执行工具（本地优先，然后MCP）
- 收集结果

**阶段5：第二轮LLM调用**
- 将工具结果添加到对话历史
- 发起第二轮LLM调用
- 流式返回："计算结果是100"

#### 工具优先级

```go
func executeToolCall(...) {
    // 1. 优先检查本地工具
    if localRegistry != nil {
        if tool, exists := localRegistry.GetTool(name); exists {
            return tool.Function(ctx, args, resp)
        }
    }

    // 2. 回退到MCP工具
    for _, session := range mcpSessions {
        return session.CallTool(ctx, name, args, resp)
    }
}
```

---

## 功能特性详解

### 1. 本地工具集成


#### 26个内置工具

**基础工具 (7个)**:
- `get_current_date` - 获取当前日期（支持多种格式）
- `text_polish` - 文本润色（VoiceCloud API）
- `text_summarize` - 文本缩写（VoiceCloud API）
- `text_continue` - 文本续写（VoiceCloud API）
- `text_expand` - 文本扩写（VoiceCloud API）
- `text_translate` - 中英文翻译（VoiceCloud API）
- `image_generate` - AI图片生成（豆包Seedream 4.0模型）
  - 必需参数：`query`（图片描述提示词）
  - 可选参数：`image_url`（参考图片URL，提供时使用图生图模式）
  - 支持文生图和图生图两种模式
  - 返回1024x1024尺寸的图片URL

**简历处理 (7个 - VoiceCloud API)**:
- `resume_score` - 简历综合评分
- `resume_advice` - 简历建议
- `resume_optimize` - 简历优化
- `resume_interview` - 简历模拟面试
- `resume_generate` - 简历生成
- `resume_global_polish` - 简历全局润色

**邮件处理 (4个 - VoiceCloud API)**:
- `email_generate` - 邮件生成（支持用户输入和参考内容）
  - 参数：`user_input`（必需）、`reference_content`（可选，可以是搜索结果或PDF解析内容）
- `email_expand` - 邮件扩写（将选中内容扩写得更详细）
  - 参数：`original_content`（划词内容）、`user_input`（扩写要求）、`full_context`（全文）、`reference_content`（可选）
- `email_summarize` - 邮件缩写（将选中内容缩写得更简洁）
  - 参数：`original_content`（划词内容）、`user_input`（缩写要求）、`full_context`（全文）、`reference_content`（可选）
- `email_polish` - 邮件润色（优化选中内容的表达质量）
  - 参数：`original_content`（划词内容）、`user_input`（润色要求）、`full_context`（全文）、`reference_content`（可选）

**文书写作 (4个 - VoiceCloud API)**:
- `document_generate` - 文书生成（支持用户输入和参考内容）
  - 参数：`user_input`（必需）、`reference_content`（可选，可以是搜索结果或PDF解析内容）
- `document_expand` - 文书扩写（将选中内容扩写得更详细）
  - 参数：`original_content`（划词内容）、`user_input`（扩写要求）、`full_context`（全文）、`reference_content`（可选）
- `document_summarize` - 文书缩写（将选中内容缩写得更简洁）
  - 参数：`original_content`（划词内容）、`user_input`（缩写要求）、`full_context`（全文）、`reference_content`（可选）
- `document_polish` - 文书润色（优化选中内容的表达质量）
  - 参数：`original_content`（划词内容）、`user_input`（润色要求）、`full_context`（全文）、`reference_content`（可选）

**通用写作 (1个 - VoiceCloud API)**:
- `article_write` - 文章写作

**测试工具 (3个 - 依赖链)**:
- `tool_step1_get_user_info` - 获取用户信息
- `tool_step2_process_info` - 处理信息（依赖step1）
- `tool_step3_combine_results` - 合并结果（依赖step1+step2）

#### 工具注册表设计

```go
// internal/tools/local_tools.go
type LocalToolFunc func(
    ctx context.Context,
    arguments map[string]interface{},
    resp chan<- *common.LLMResponse,
) (interface{}, error)

type LocalTool struct {
    Name        string
    Description string
    Parameters  map[string]interface{}  // OpenAI格式
    Function    LocalToolFunc
}

type LocalToolRegistry struct {
    tools            map[string]*LocalTool
    voiceCloudConfig config.VoiceCloudConfig
}
```

---

### 2. 并发工具执行系统


#### 解决的问题

"地狱级难度"问题：多个工具同时调用导致数据交错、死锁、流式输出混乱。

#### 核心架构

```go
// internal/client/client_openai.go
func handleToolCalls(...) {
    // 1. 生成唯一执行ID
    executionID := uuid.New().String()

    // 2. 结果收集通道
    resultsChan := make(chan toolResult, len(toolCalls))

    // 3. 并发执行所有工具
    var wg sync.WaitGroup
    for _, tc := range toolCalls {
        wg.Add(1)
        go func(toolCall openai.ToolCall) {
            defer wg.Done()

            // 每个工具独立通道
            toolResp := make(chan *common.LLMResponse, 100)

            // 启动流转发器
            go forwardToolStream(toolCall.Function.Name, executionID, toolResp, resp)

            // 执行工具
            result, _ := executeToolCall(ctx, toolCall, toolResp)
            close(toolResp)

            // 发送结果
            resultsChan <- toolResult{toolCall, result}
        }(tc)
    }

    wg.Wait()
}
```

#### 数据结构增强

```go
// pkg/common/types.go
type LLMResponse struct {
    Content    string
    // ... 其他字段

    // 并发工具支持
    ToolExecutionID string  // 批次ID
    ToolCallID      string  // 调用ID
    ToolName        string  // 工具名
    IsToolData      bool    // 是否工具数据
}

每个工具的数据一个单独的子通道，转发给主通道，数据属于哪个工具就是通过这些数据结构中的若干个标识来唯一确定一个工具流，以此来保证不错乱！

```

#### 技术亮点

1. **真正并行**: `sync.WaitGroup` + `SafeGo`
2. **通道隔离**: 每个工具独立通道
3. **唯一标识**: executionID + toolCallID
4. **优雅处理**: 超时、失败、取消
5. **向后兼容**: 不影响单工具场景

#### 服务端响应格式扩展

为了支持客户端识别和分离并发工具的流式数据，扩展了 OpenAI 兼容响应格式：

```go
// internal/server/openai_server.go
type ChatCompletionChoice struct {
    Index        int                           `json:"index"`
    Delta        openai.ChatCompletionMessage  `json:"delta,omitempty"`
    FinishReason string                        `json:"finish_reason,omitempty"`

    // 工具执行元数据（用于调试和流式数据分离）
    ToolExecutionID string `json:"tool_execution_id,omitempty"`
    ToolCallID      string `json:"tool_call_id,omitempty"`
    ToolName        string `json:"tool_name,omitempty"`
    IsToolData      bool   `json:"is_tool_data,omitempty"`
}

// 流式响应中传递工具元数据
chunk := ChatCompletionResponse{
    Choices: []ChatCompletionChoice{
        {
            Delta:           delta,
            ToolExecutionID: response.ToolExecutionID,
            ToolCallID:      response.ToolCallID,
            ToolName:        response.ToolName,
            IsToolData:      response.IsToolData,
        },
    },
}
```

**设计要点**：
- **`omitempty` 标签保护**：所有工具元数据字段使用 `omitempty`，普通问答场景下不会出现在响应中
- **字符串零值过滤**：空字符串字段不序列化到 JSON
- **布尔零值过滤**：`IsToolData` 为 false 时不出现在响应中
- **向后兼容**：不影响现有客户端，只为需要的客户端提供额外信息

#### 测试工具

创建了 `tests/test_tool_stream_separation.py` 用于验证并发工具流式数据不会错乱：

**核心功能**：
1. **独立文件记录**：为每个工具创建独立文件 `{工具名}_{ToolCallID}.txt`
2. **流式数据识别**：通过 `tool_call_id`、`tool_name`、`is_tool_data` 字段识别工具输出
3. **完整性验证**：检查每个文件内容是否连贯完整，无其他工具数据混入
4. **详细元数据**：记录开始/结束时间、执行时长、字符数、数据块数
5. **汇总报告**：自动生成 `summary.txt` 统计所有工具的执行情况

**测试结果**：
- ✅ 验证成功：多工具并发执行时流式数据正确分离
- ✅ 每个工具的输出完整且连贯
- ✅ 无数据交错或混乱现象
- ✅ 证明并发架构设计正确

---

### 3. 系统提示词和流式优化


#### 自动注入机制

```go
// internal/server/openai_server.go
func convertToLLMMessages(messages []Message, systemPrompt string) []LLMMessage {
    hasSystem := len(messages) > 0 && messages[0].Role == "system"

    if !hasSystem {
        // 自动注入系统提示词
        llmMessages = append([]LLMMessage{{
            Role:    "system",
            Content: systemPrompt,
        }}, llmMessages...)
    }
    return llmMessages
}
```

#### 流式输出优化

**解决的问题**:
- 移除工具结果冗余输出
- 移除流式前缀
- 实现纯文本连续输出

**效果对比**:
- **优化前**: `"内容: 今天""内容: 天气""内容: 很好"`
- **优化后**: `"今天天气很好"`（连续流式）

**新增特性（2025年10月）**：

1. **明确的角色标识机制**
   - 所有流式数据都包含`role`字段，明确标识数据来源
   - **模型生成内容**: `role: "assistant"`
     - 来自LLM的直接响应
     - 包括普通对话和reasoning内容
   - **工具执行输出**: `role: "tool"`
     - 来自本地工具或MCP工具的执行结果
     - 包括流式进度和最终结果
   - **实现位置**:
     - `internal/client/client_openai.go:528,542` - 模型响应标识
     - `internal/client/client_openai.go:759,771` - 工具结果标识
     - `internal/tools/local_tools.go:708` - 本地工具流式输出标识

2. **工具生命周期标识**
   - 每个工具调用都有明确的开始和结束标记
   - **`<tool-start>`**: 工具开始执行
     - 发送时机：工具执行前（`client_openai.go:328`）
     - 包含信息：`ToolCallID`、`ToolName`、`ToolExecutionID`
     - 角色标识：`role: "tool"`
   - **`<tool-end>`**: 工具执行结束
     - 发送时机：工具执行完成后（成功或失败）
     - 包含信息：执行状态码（`Code: 0`成功，`Code: 1`失败）
     - 角色标识：`role: "tool"`
     - 实现位置：
       - 本地工具：`client_openai.go:672-679`（成功）、`659-666`（失败）
       - MCP工具：`client_openai.go:742-749`
   - **并发场景支持**：
     - 多个工具并发时，每个工具独立发送自己的`<tool-start>`和`<tool-end>`
     - 通过`ToolCallID`唯一标识，客户端可准确匹配工具的生命周期

3. **客户端应用场景**
   - **进度追踪**: 通过`<tool-start>`和`<tool-end>`实现工具执行进度条
   - **状态更新**: 根据`Code`字段显示成功/失败状态
   - **差异化展示**: 根据`role`字段对模型内容和工具输出采用不同UI样式
   - **并发可视化**: 在UI中同时展示多个工具的执行状态

---

### 4. MCP工具流式支持

**传输类型**: HTTP、WebSocket、SSE、Stdio

#### 流式数据解析

```go
// pkg/mcp/session.go
func (s *Session) callToolHTTP(...) {
    // SSE流式解析
    scanner := bufio.NewScanner(resp.Body)
    for scanner.Scan() {
        if strings.HasPrefix(line, "data:") {
            var event map[string]interface{}
            json.Unmarshal([]byte(data), &event)

            // 检查进度通知
            if event["method"] == "notifications/message" {
                // 实时发送进度
                resp <- &common.LLMResponse{
                    Content: data,
                    Status:  common.MiddleIndex,
                }
            }
        }
    }
}
```

#### 技术特点

- **实时流式**: SSE格式实时数据
- **多协议**: HTTP/WS/SSE/Stdio全覆盖
- **会话管理**: 有状态工具调用
- **透明接口**: 与本地工具统一

---

### 5. 深度思考模型支持

**功能说明**: 通过请求参数控制是否在首轮对话中使用深度思考模型，优化复杂推理场景

#### 请求参数

```json
{
  "model": "agent-local",
  "messages": [...],
  "reasoning": true,  // 布尔型，默认false
  "stream": true
}
```

#### 实现机制

```go
// internal/client/client_openai.go
func (q *OpenaiCli) ChatStreamWithTools(
    ctx context.Context,
    messages []common.LLMMessage,
    tools []*mcp.Session,
    localRegistry *tools.LocalToolRegistry,
    is_tool_show bool,
    reasoning bool,  // 新增参数
) (chan *common.LLMResponse, error) {
    // 工具调用循环
    for round := int32(0); round < q.round; round++ {
        // 根据轮次和reasoning参数选择模型
        selectedModel := q.model
        if round == 0 && reasoning {
            selectedModel = "deepseek-r1-pub"  // 第一轮使用深度思考模型
        }

        // 创建流式请求
        stream, err := q.client.CreateChatCompletionStream(ctx,
            openai.ChatCompletionRequest{
                Model: selectedModel,
                // ...
            })
        // ...
    }
}
```

#### 模型切换策略

1. **第一轮对话** (`round == 0`):
   - 当 `reasoning=true` 时，使用 `deepseek-r1-pub` 深度思考模型
   - 当 `reasoning=false` 时，使用配置的默认模型（如 `deepseek-v3-0324`）

2. **后续轮次** (`round > 0`):
   - 无论 `reasoning` 值如何，统一使用配置的默认模型
   - 保证后续工具调用和对话的响应速度

#### 适用场景

- 复杂数学计算
- 逻辑推理问题
- 需要深度分析的场景
- 多步骤问题拆解

#### 技术特点

- **零配置**: 无需修改配置文件，仅通过请求参数控制
- **灵活切换**: 每个请求独立决定是否启用深度思考
- **性能优化**: 仅首轮使用深度思考模型，后续轮次快速响应
- **向后兼容**: `reasoning` 默认为 `false`，不影响现有请求

#### 实现位置

- 请求结构: `internal/server/openai_server.go` - `ChatCompletionRequest`
- 参数传递: `internal/server/openai_server.go` - `chatCompletionsHandler`
- 接口定义: `internal/client/llm.go` - `LLMRepository`
- 模型选择: `internal/client/client_openai.go` - `ChatStreamWithTools`

---

### 6. 类型系统重构
 
**解决的问题**: main包和mcp包之间的循环依赖

#### 解决方案

创建通用类型包 `pkg/common/types.go`:

```go
package common

type LLMMessage struct {
    Role       string
    Content    string
    ToolCalls  []map[string]interface{}
    ToolCallID string
}

type LLMResponse struct {
    Content         string
    Code            int
    FinishFlag      bool
    Role            string
    Status          Status

    // 工具并发支持
    ToolExecutionID string
    ToolCallID      string
    ToolName        string
    IsToolData      bool
}

type Status int
const (
    FirstIndex  Status = 0  // 首包
    MiddleIndex Status = 1  // 中间包
    LastIndex   Status = 2  // 尾包
)
```

---

## 架构演进历史

### 2024年初：基础MCP演示客户端

- 实现MCP协议客户端
- 支持stdio传输
- 命令行交互

### 2024年中：本地工具集成

- 添加5个基础工具
- 实现本地工具注册表
- 统一本地/MCP工具管理
- 集成VoiceCloud API（4个文本工具）

### 2025年初：OpenAI兼容HTTP服务器

- 完整的OpenAI兼容API
- 系统提示词自动注入（200行）
- 流式输出优化
- 支持`/v1/chat/completions`、`/v1/models`、`/health`端点

### 2025年9月：重大架构升级

#### 配置系统重构 (9月29日)

**背景**: 硬编码配置难以管理

**实现**:
- YAML + 环境变量
- 三级优先级
- 自动生成、验证

**重构对比**:
```go
// 修改前
openaiConf := openai.DefaultConfig("sk-hardcoded...")

// 修改后
cfg, _ := config.LoadConfig("config.yaml")
openaiClient := client.NewOpenaiCli(cfg.OpenAI)
```

#### 企业级日志系统 (9月)

- 四类日志分离
- 异步写入（1000缓冲）
- 自动轮转（100MB/30天/30备份）
- 智能截断

#### 简历处理工具 (9月)

基于VoiceCloud API，添加6个简历处理工具。

#### 工具依赖链 (9月)

实现3个测试工具展示依赖关系：
- step1 → step2（依赖user_id）
- step1+step2 → step3（合并结果）

#### 并发工具执行 (9月)

**背景**: "地狱级难度"的并发问题

**解决**:
- 独立通道隔离
- 真正并行执行
- 唯一标识系统（executionID + toolCallID）

#### 类型系统重构 (9月)

**背景**: 循环依赖问题

**解决**:
- 创建`pkg/common`包
- 统一流式传输接口

#### 项目结构重构 (9月29日)

**重构前**: 扁平化，`.go`文件混合在根目录

**重构后**: 分层架构
```
agent_client/
├── main.go
├── internal/    # 内部代码
│   ├── server/
│   ├── client/
│   ├── tools/
│   ├── config/
│   └── logger/
└── pkg/         # 公共包
    ├── common/
    └── mcp/
```

#### 并发能力验证 (9月29日)

**测试结果**:
- 单请求单工具：✅ 无延迟
- 单请求多工具：✅ 真正并行
- 多请求并发：✅ 完全隔离
- 压力测试：✅ 100并发正常

**结论**: 企业级并发能力

#### 邮件工具完善 (10月)

**背景**: 邮件助手工具需要支持更丰富的编辑场景，包括内容扩写、缩写和润色

**实现内容**:
1. **工具数量扩展**: 从2个扩展到4个
   - 保留：`email_generate`（邮件生成）
   - 新增：`email_expand`（邮件扩写）
   - 新增：`email_summarize`（邮件缩写）
   - 新增：`email_polish`（邮件润色）

2. **参数结构优化**:
   - `email_generate`:
     - `user_input`（用户输入，必需）
     - `reference_content`（参考信息，可选）
   - `email_expand/summarize/polish`:
     - `original_content`（划词内容，必需）
     - `user_input`（用户要求，必需）
     - `full_context`（全文内容，必需）
     - `reference_content`（参考信息，可选）

3. **API集成**: 基于VoiceCloud API的4个专用prompt
   - 邮件生成: `1978751460996456449`
   - 邮件扩写: `1978751736499314689`
   - 邮件缩写: `1978752202230636546`
   - 邮件润色: `1978752497941651458`

4. **场景支持**:
   - 支持划词选择场景（扩写/缩写/润色）
   - 支持参考信息注入（搜索结果、PDF解析内容）
   - 支持全文上下文理解

**实现位置**:
- 工具定义: `internal/tools/local_tools.go:425-538`
- 工具实现: `internal/tools/local_tools.go:1421-1637`

**技术特点**:
- 流式输出支持
- 统一的参数验证
- 完整的错误处理
- 与现有工具架构无缝集成

#### 文书工具扩展 (10月)

**背景**: 增加文书写作场景支持，为办公场景提供专业的文书处理能力

**实现内容**:
1. **新增工具组**: 新建`document`工具组，包含4个工具
   - `document_generate`（文书生成）
   - `document_expand`（文书扩写）
   - `document_summarize`（文书缩写）
   - `document_polish`（文书润色）

2. **参数结构**（与邮件工具一致）:
   - `document_generate`:
     - `user_input`（用户输入，必需）
     - `reference_content`（参考信息，可选）
   - `document_expand/summarize/polish`:
     - `original_content`（划词内容，必需）
     - `user_input`（用户要求，必需）
     - `full_context`（全文内容，必需）
     - `reference_content`（参考信息，可选）

3. **API集成**: 基于VoiceCloud API的4个专用prompt
   - 文书生成: `1978746258855731202`
   - 文书扩写: `1978746738637971457`
   - 文书缩写: `1978747188229611522`
   - 文书润色: `1978747411492413441`

4. **场景支持**:
   - 办公文书：通知、公告、报告等
   - 支持划词选择场景（扩写/缩写/润色）
   - 支持参考信息注入（搜索结果、PDF解析内容）
   - 支持全文上下文理解

**实现位置**:
- 工具定义: `internal/tools/local_tools.go:567-680`
- 工具实现: `internal/tools/local_tools.go:1792-2010`

**技术特点**:
- 与邮件工具保持一致的接口设计
- 流式输出支持
- 统一的参数验证
- 完整的错误处理
- 工具总数从22个增加到26个

**配置支持**:
- 新增助手类型：`basic + document` → 文书助手 (`prompt/document_assistant.md`)
- 配置示例：`enabled_groups: [basic, document]`
- Prompt文件：专门针对公文、办公文书、正式文件等场景
  - 支持官方文档（通知、报告、决定、意见、通报）
  - 支持商务文书（方案、合同、总结、申请、函）
  - 支持行政文书（会议纪要、备忘录、说明、规章制度）
  - 强调正式语言、标准格式、专业表达

---

## 项目当前状态

### 核心组件（2025年10月）

1. **OpenAI兼容HTTP服务器** （可配置端口，默认8080）
2. **26个本地工具** （7基础 + 7简历 + 4邮件 + 4文书 + 1写作 + 3测试）
3. **MCP外部工具** （HTTP/WS/SSE/Stdio）
4. **并发工具执行系统** ⭐
5. **通用类型包架构**
6. **流式参数传输**
7. **智能系统提示词** （动态选择）
8. **配置管理系统** （YAML + 环境变量）⭐
9. **企业级日志系统** （四类分离）⭐
10. **深度思考模型支持** （reasoning参数控制首轮模型）⭐

### 技术突破

- ✅ 解决并发工具"地狱级难度"问题
- ✅ 实现真正并行工具执行
- ✅ 完善流式数据传输链路
- ✅ 零冗余用户体验
- ✅ 企业级配置和日志管理

### 配置文件

- `config.yaml` - 主配置
- `.env.example` - 环境变量模板
- 支持 `--config` 参数
- 优先级：**环境变量 > YAML > 默认值**

### 文档体系

- `architecture.md` - 架构设计（含时序图）
- `configuration.md` - 配置指南
- `tool_dependencies_example.md` - 工具依赖示例
- `process.md` - 演进历史（本文档）
- `CLAUDE.md` - 快速上手

### 工具生态

**本地工具 (26个)**:
- **基础 (7)**: 日期获取、文本润色、文本缩写、文本续写、文本扩写、中英文翻译、AI图片生成
- **简历 (7)**: 评分、建议、优化、面试、生成、全局润色
- **邮件 (4)**: 邮件生成、邮件扩写、邮件缩写、邮件润色
- **文书 (4)**: 文书生成、文书扩写、文书缩写、文书润色
- **写作 (1)**: 文章写作
- **测试 (3)**: step1/2/3依赖链

**外部工具**:
- MCP服务器（可配置多个）
- 支持HTTP/WebSocket/SSE/Stdio

### 待实现功能

1. **配置热重载** - 运行时更新配置
2. **工具执行监控** - 性能指标追踪
3. **分布式部署** - 多实例负载均衡
4. **智能工具选择** - 上下文相关推荐
5. **Prompt模板系统** - 支持变量替换和模板继承

---

## 总结

这个项目已从简单的演示客户端发展为**企业级AI代理服务平台**，具备生产环境所需的核心能力：

- ✅ 完整的OpenAI兼容API
- ✅ 混合工具生态（本地 + MCP）
- ✅ 企业级并发能力
- ✅ 完善的配置和日志管理
- ✅ 优秀的开发者体验

这不仅是一个聊天机器人，而是展示了如何构建**企业级AI代理服务**的完整解决方案：工具编排、API兼容性、流式优化、并发处理和用户体验设计。

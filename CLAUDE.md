# CLAUDE.md

本文件为Claude Code (claude.ai/code) 在此代码库中工作时提供指导。

## 项目概述

这是一个基于Go的AI智能代理服务器，提供OpenAI兼容的HTTP API接口，集成了模型上下文协议(MCP)和本地工具支持。该应用程序实现了一个完整的AI代理服务，支持流式聊天、工具调用和智能文本处理功能。

### 项目结构

```
agent_client/
├── main.go                        # 主程序入口
├── internal/                      # 内部代码，按功能分类
│   ├── server/                   # 服务器相关
│   │   └── openai_server.go      # OpenAI兼容HTTP服务器
│   ├── client/                   # 客户端相关
│   │   ├── client_openai.go      # OpenAI客户端实现
│   │   └── llm.go                # LLM接口定义
│   ├── tools/                    # 工具相关
│   │   └── local_tools.go        # 本地工具注册表
│   └── utils/                    # 工具函数
│       └── safego.go             # 安全goroutine工具
├── pkg/                          # 公共包，可重用
│   ├── common/                   # 通用类型
│   │   └── types.go
│   └── mcp/                      # MCP功能包
│       ├── session.go
│       └── session_test.go
├── docs/                         # 文档
├── tests/                        # 测试
├── prompt/                       # Prompt版本管理
└── CLAUDE.md                     # 项目说明文档
```

### 核心架构

- **主应用程序** (`main.go`): 配置系统提示词并启动OpenAI兼容HTTP服务器
- **OpenAI兼容服务器** (`internal/server/openai_server.go`): 实现完整的OpenAI API兼容接口，支持流式响应
- **LLM客户端** (`internal/client/client_openai.go`): 处理与远程LLM API的通信，包括流式聊天和工具调用
- **本地工具注册表** (`internal/tools/local_tools.go`): 管理内置工具和第三方API工具调用
- **LLM接口** (`internal/client/llm.go`): 定义LLM交互的通用接口和数据结构
- **通用类型包** (`pkg/common/`): 存放共享的数据类型定义，避免循环依赖
- **MCP包** (`pkg/mcp/`): 包含MCP(模型上下文协议)会话管理和工具调用功能

### 核心组件

**企业级日志系统**:
- `internal/logger/logger.go:59`中的`Logger`结构体实现企业级日志管理
- **四类日志文件分离**：system.log（系统事件）、request.log（请求处理）、response.log（响应内容）、tool.log（工具调用）
- **并发安全设计**：使用`sync.RWMutex`和异步通道机制（`entryChan`），支持高并发写入而不阻塞主流程
- **自动日志轮转**：按文件大小（100MB）、保留时间（30天）、备份数量（30个）进行轮转 `logger.go:42-57`
- **全局单例管理**：通过`global.go:14-21`实现全局日志实例，支持便捷方法调用
- **结构化日志**：支持结构化数据记录和UUID请求ID链路追踪 `openai_server.go:173`
- **智能内容截断**：长内容自动截断（500/1000字符）并标记，避免日志文件过大
- **响应内容记录**：完整记录模型回复的累计文本内容，支持流式和非流式响应追踪
- **集成位置**：HTTP服务器（请求接收/响应发送）、工具调用（本地工具+MCP工具）、系统事件记录

**LLM集成**:
- `internal/client/client_openai.go:17`中的`OpenaiCli`结构体处理所有OpenAI API交互
- 支持流式聊天、工具调用和基于提示的对话
- `internal/client/client_openai.go:203`的`ChatStreamWithTools`函数协调工具调用工作流程

**MCP集成**:
- `pkg/mcp/session.go`中的`Session`结构体管理与MCP服务器的连接
- 支持多种传输类型：stdio、websocket、SSE、HTTP stream和HTTP
- `MCPManager`处理多个MCP服务器配置和会话
- `CallTool`函数支持流式数据传输，通过`chan *common.LLMResponse`实时返回工具执行过程
- HTTP传输类型的MCP工具支持Server-Sent Events流式响应

**通用类型系统**:
- `pkg/common/types.go`中定义了所有共享的数据类型
- 核心类型：`LLMMessage`、`LLMResponse`、`Usage`、`Status`等
- 避免了main包和mcp包之间的循环依赖问题
- 支持跨包的流式数据传输（`chan *common.LLMResponse`）

**本地工具集成**:
- `internal/tools/local_tools.go`中的`LocalToolRegistry`管理本地工具注册表
- 内置15个本地工具：
  - 基础工具：随机数生成、时间戳获取、字符串处理、数学计算、乘法计算
  - 智能文本处理工具：文本润色、文本缩写、文本续写、文本扩写
  - 简历处理工具：简历综合评分、简历建议、简历润色、简历模拟面试、简历生成、简历全局润色
- 智能文本工具集成VoiceCloud API，支持实时流式输出
- 本地工具与MCP工具统一管理，模型可自由选择调用

**工具调用工作流程**:
1. HTTP请求到达OpenAI兼容服务器，自动注入系统提示词
2. 从连接的MCP会话和本地注册表收集可用工具
3. 将工具转换为OpenAI格式并发送给远程LLM
4. 处理流式响应并提取工具调用请求
5. **并发执行工具调用**：使用独立通道系统避免数据交错
   - 为每批并发工具生成唯一的`ToolExecutionID`
   - 每个工具分配独立的响应通道（`chan *common.LLMResponse`）
   - 通过`SafeGo`启动独立goroutine实现真正的并行执行
   - `forwardToolStream`转发工具流并添加标识信息，支持详细调试日志
   - **注意**：大部分本地工具不产生流式数据，依赖最终结果收集
6. 优先检查本地工具，然后通过MCP会话执行工具调用
7. 工具执行过程中实时流式输出内容给客户端，支持多工具并发流式传输
8. 工具结果添加到对话历史，继续下一轮处理

**系统提示词功能**:
- 自动在用户消息前注入详细的系统提示词(`main.go:49-251`)
- 定义AI助手的行为规范、工具使用策略和输出格式
- 优化工具输出处理，避免冗余描述，直接展示结果

**流式输出优化**:
- 工具调用参数实时流式返回：工具名称和参数增量都通过`chan *common.LLMResponse`流式传输
- **并发工具流式处理**：支持多个工具同时执行并流式输出，互不干扰
  - 每个工具使用独立的响应通道避免数据交错
  - `LLMResponse`结构体增强了`ToolExecutionID`、`ToolCallID`、`ToolName`、`IsToolData`字段用于流识别
  - 通过`executionID`+`toolCallID`组合实现工具调用的唯一标识，支持同名工具的多次并发调用
- 本地工具执行过程中的内容实时流式传输给客户端（如VoiceCloud API流式响应）
- MCP工具通过Server-Sent Events支持流式进度通知和结果返回
- 服务端和客户端均显示自然的纯文本，支持`is_tool_show`参数控制工具调用信息显示
- 避免工具执行完成后的冗余结果输出

## 开发命令

### 构建和运行
```bash
# 构建应用程序
go build -o agent_client .

# 直接运行服务器（默认端口:8080）
go run .

# 使用10秒超时运行
timeout 10s go run .

# 启动后可以访问：
# http://localhost:8080/health - 健康检查
# http://localhost:8080/v1/models - 模型列表
# http://localhost:8080/v1/chat/completions - 聊天完成API
```

### 测试
```bash
# 专门运行MCP包测试
go test ./pkg/mcp

# API功能测试
python tests/test_openai_api.py

# 并发日志系统测试
python tests/test_concurrent_logging.py

# curl命令测试示例可参考 docs/openai_curl_examples.md
```

### 依赖管理
```bash
# 下载依赖
go mod download

# 整理依赖
go mod tidy

# 验证依赖
go mod verify
```

## 环境配置

### Go环境安装
```bash
# 下载并安装Go 1.21.5
cd /tmp
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz

# 永久配置环境变量
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

### 项目配置

**LLM API配置** (`internal/client/client_openai.go:24-28`):
```go
openaiConf := openai.DefaultConfig("你的API密钥")
openaiConf.BaseURL = "https://imodel.xfinfr.com/api/v1"
model: "k2"
round: 60  // 最大工具调用轮次
```

**HTTP服务器配置** (`main.go:254`):
```go
server := NewOpenAICompatibleServer(openaiClient, mcpSessions, localRegistry, ":8080", "agent-local", systemPrompt)
```
- 端口: `:8080`
- 模型名: `agent-local`
- 系统提示词: `systemPrompt`

**VoiceCloud API配置** (`internal/tools/local_tools.go:529-531`):
```go
const (
    VoiceCloudAPIBaseURL = "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt"
    VoiceCloudAPIKey     = "sk-EPFuMQ1rJpAV5GjlEI3LwQFncA5cmC3V"
)
```

**MCP服务器配置** (`main.go:17-29`):
```go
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
```

**配置项说明**：
- 传输类型（stdio、websocket、SSE、HTTP stream、HTTP）
- 连接详情（URL、命令、参数）
- 超时设置
- 环境变量
- Headers（用于基于HTTP的传输）

## 重要说明

### API服务特性
- OpenAI兼容HTTP服务器运行在端口8080，提供完整的OpenAI API接口
- 支持流式和非流式聊天完成接口，完全兼容OpenAI Python SDK
- 自动注入详细系统提示词，优化AI助手行为和工具使用策略
- 支持工具调用的实时流式输出，包括工具参数和执行过程的完整流式传输
- **企业级并发能力**：基于Go原生并发机制，支持高并发请求处理，无数据交错和响应延迟问题
- **完整日志追踪**：每个请求生成UUID进行全链路追踪，记录请求内容、响应内容、工具调用详情

### 工具集成特性
- 同时支持MCP外部工具和本地内置工具
- 15个内置工具，包括10个智能处理工具（4个文本处理+6个简历处理，集成VoiceCloud API）
- **并发工具执行**：多个工具可以同时执行而不会产生数据交错或死锁问题
  - 每个工具分配独立的响应通道（`chan *common.LLMResponse`）
  - 通过`SafeGo`实现真正的goroutine并行执行，而非串行等待
  - 通过`ToolExecutionID`、`ToolName`、`IsToolData`字段进行流识别和合并
  - **当前限制**：简单本地工具（如数学计算）不产生流式数据，客户端看不到中间结果
- 工具执行过程中支持实时流式输出，提供自然的用户体验
- 通过common包实现跨包类型共享，支持完整的流式工具调用链路

### 架构优化
- **通用类型系统**：通过`pkg/common`包避免循环依赖，实现清晰的包架构
- **流式数据传输**：统一使用`chan *common.LLMResponse`进行跨包流式数据传输
- **并发工具执行架构**：完全解决了"地狱级难度"的并发工具调用唯一标识问题
  - `internal/client/client_openai.go:278-349`中的并发执行器使用`sync.WaitGroup`协调多工具执行
  - 通过`SafeGo`实现真正的goroutine并行：for循环立即启动所有工具的goroutine
  - `forwardToolStream`方法处理单工具流转发，通过`executionID`+`toolCallID`实现唯一标识，添加详细调试日志
  - **通道关闭机制**：`toolResp`通道在工具执行完成后立即关闭，`forwardToolStream`随即退出
    - 简单工具（数学计算）：1-5毫秒内完成，转发器快速退出，无数据转发
    - 复杂工具（VoiceCloud API）：2-10秒执行，期间持续转发流式数据
  - **架构设计**：双通道模式 - `toolResp`负责流式过程，`resultsChan`负责最终结果
  - **唯一标识机制**：通过`executionID`+`toolCallID`完美解决同名工具多次调用的流式识别问题
- **工具调用优化**：支持`is_tool_show`参数控制工具调用过程的可见性
- **企业级并发安全**：完全的请求隔离、流式响应隔离、无状态共享，确保高并发场景下的数据安全

### 配置要求
- 需要在`internal/client/client_openai.go:24`处配置有效的LLM API密钥
- 工具调用最大轮次限制为60次迭代
- 项目要求Go 1.21+版本

### 开发注意事项
- IMPORTANT：当需要执行脚本或者命令来验证修复时，不要执行，直接告诅该怎么做
- IMPORTANT：修改记录到文档时需遵循：
    1. 使用中文记录文档
    2. 功能和作用简洁记录在CLAUDE.md的合适位置
    3. 详细修改记录在process.md的合适位置 
    4. 要去除过时的，不符合当前项目的文档部分
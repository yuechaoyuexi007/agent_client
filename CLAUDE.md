# CLAUDE.md

本文件为Claude Code (claude.ai/code) 在此代码库中工作时提供指导。

## 项目概述

这是一个基于Go的智能代理客户端，集成了OpenAI兼容的LLM API和模型上下文协议(MCP)服务器。该应用程序演示了如何构建一个能够通过MCP调用外部工具的AI代理，同时支持来自语言模型的流式响应。

### 核心架构

- **主应用程序** (`main.go`): 演示LLM聊天与MCP工具调用的集成
- **OpenAI客户端** (`client_openai.go`): 处理与OpenAI兼容API的通信，包括支持工具的流式聊天
- **LLM接口** (`llm.go`): 定义LLM交互的通用接口和数据结构
- **MCP包** (`mcp/`): 包含MCP(模型上下文协议)会话管理和工具调用功能
- **SafeGo工具** (`safego.go`): 提供带上下文处理的安全goroutine执行

### 核心组件

**LLM集成**:
- `client_openai.go:17`中的`OpenaiCli`结构体处理所有OpenAI API交互
- 支持流式聊天、工具调用和基于提示的对话
- `client_openai.go:203`的`ChatStreamWithTools`函数协调工具调用工作流程

**MCP集成**:
- `mcp/session.go`中的`Session`结构体管理与MCP服务器的连接
- 支持多种传输类型：stdio、websocket、SSE、HTTP stream和HTTP
- `MCPManager`处理多个MCP服务器配置和会话

**本地工具集成**:
- `local_tools.go`中的`LocalToolRegistry`管理本地工具注册表
- 内置4个本地工具：随机数生成、时间戳获取、字符串处理、数学计算
- 本地工具与MCP工具统一管理，模型可自由选择调用

**工具调用工作流程**:
1. 从连接的MCP会话和本地注册表收集可用工具 (`client_openai.go:311`)
2. 将工具转换为OpenAI格式 (`client_openai.go:352`)
3. 处理流式响应并提取工具调用 (`client_openai.go:371`)
4. 优先检查本地工具，然后通过MCP会话执行工具调用 (`client_openai.go:478`)
5. 使用工具结果继续对话

## 开发命令

### 构建和运行
```bash
# 构建应用程序
go build -o agent_client .

# 直接运行应用程序
go run .

# 使用10秒超时运行
timeout 10s go run .
```

### 测试
```bash
# 运行所有测试
go test ./...

# 运行详细输出的测试
go test -v ./...

# 专门运行MCP包测试
go test ./mcp

# 运行特定函数的测试
go test -run TestMCPManager_EmptyConfig ./mcp
```
1. 需要注意，curl命令的测试脚本要写到curl_tests.md中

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

**API配置** (`client_openai.go:24-28`):
```go
openaiConf := openai.DefaultConfig("你的API密钥")
openaiConf.BaseURL = "https://imodel.xfinfr.com/api/v1"
model: "k2"
round: 60  // 最大工具调用轮次
```

**MCP服务器配置** (`main.go:21-34`):
```go
mcpConfigs := []*mcp.MCPServerConfig{
    {
        Name:      "kuaida-mcp",
        Transport: "http",
        URL:       "https://29ae290d8de1e234.kuaida.xunfei.cn/mcp",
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

- OpenAI客户端配置为使用自定义基础URL (`https://imodel.xfinfr.com/api/v1`)
- 需要在`client_openai.go:24`处配置有效的API密钥
- 工具调用最大轮次限制为60次迭代 (`client_openai.go:29`)
- 应用程序在示例代码中演示了中文和英文交互
- 项目要求Go 1.21+版本（原始配置为1.24，已调整为1.21兼容）
- IMPORTANT：当需要执行脚本或者命令来验证修复的时候，你不要执行，直接告诉我该怎么做，实际的动作由我来执行！
- IMPORTANT：当我让你把修改记录到文档的时候，你需要遵循如下两点：
    1. 要使用中文记录文档
    2. 修改后的功能和作用 简洁的记录在 CLAUDE.md的合适位置
    3. 比较详细 的修改，包括设计的文件，实现的功能，改动的关键点记录在process.md的合适位置 
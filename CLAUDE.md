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
- 内置多个本地工具，按功能分为6个工具组：
  - **basic组**（7个）：获取当前日期、文本润色、文本缩写、文本续写、文本扩写、中英文翻译、AI图片生成
  - **resume组**（7个）：简历综合评分、简历建议、简历优化、简历模拟面试、简历生成、简历全局润色
  - **email组**（4个）：邮件生成、邮件扩写、邮件缩写、邮件润色
  - **document组**（4个）：文书生成、文书扩写、文书缩写、文书润色
  - **writing组**（1个）：文章写作
  - **test组**（3个）：工具依赖链测试工具（tool_step1_get_user_info、tool_step2_process_info、tool_step3_combine_results）
- **AI图片生成工具**（`image_generate`）：
  - 基于豆包Seedream 4.0模型，支持文生图和图生图两种模式
  - 必需参数：`query`（图片描述提示词）
  - 可选参数：`image_url`（参考图片URL，提供时使用图生图模式）
  - 返回生成的图片URL，图片尺寸为1024x1024
- **工具分组配置**：通过`config.yaml`中的`tools.enabled_groups`配置启用的工具组
  - 支持分组：`basic`、`resume`、`email`、`document`、`writing`、`test`、`all`（启用所有工具）
  - 可以组合多个分组，例如：`[basic, resume, email, document]`
  - 只影响本地工具注册，MCP工具仍由其自身的`enabled`字段控制
- **动态System Prompt**：根据工具组配置自动选择对应的助手类型（配置驱动，可扩展）
  - **选择策略**：
    1. 过滤掉`basic`（基础工具，总是存在）
    2. 如果剩余恰好1个其他分组 → 使用该分组的prompt文件
    3. 如果剩余0个或多于1个 → 使用通用prompt
    4. 如果对应文件不存在 → 降级到通用prompt
  - **文件命名规则**：`prompt/{group_name}_assistant.md`
  - **现有助手类型**：
    - `basic + resume` → 简历优化助手 (`resume_assistant.md`)
    - `basic + email` → 邮件助手 (`email_assistant.md`)
    - `basic + document` → 文书助手 (`document_assistant.md`)
    - `basic + writing` → 写作助手 (`writing_assistant.md`)
    - `basic` 或多个分组组合 → 通用助手 (`general_assistant.md`)
  - **扩展新助手**：只需创建 `prompt/{新分组名}_assistant.md` 文件，无需修改代码
- 智能工具集成VoiceCloud API，支持实时流式输出
- 本地工具与MCP工具统一管理，模型可自由选择调用

**工具调用工作流程**:
1. HTTP请求到达OpenAI兼容服务器，根据工具组配置动态加载对应的系统提示词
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
- **明确的角色标识**：所有流式数据都包含明确的`role`字段
  - 模型生成的内容：`role: "assistant"`
  - 工具执行的输出：`role: "tool"`
  - 便于客户端区分数据来源并进行差异化展示
- **工具生命周期标识**：每个工具调用包含开始和结束标记
  - `<tool-start>`：工具开始执行，包含`ToolCallID`和`ToolName`标识
  - `<tool-end>`：工具执行结束，包含执行结果状态码（`Code: 0`成功，`Code: 1`失败）
  - 客户端可据此实现工具执行进度追踪和UI状态更新
- **并发工具流式处理**：支持多个工具同时执行并流式输出，互不干扰
  - 每个工具使用独立的响应通道避免数据交错
  - `LLMResponse`结构体增强了`ToolExecutionID`、`ToolCallID`、`ToolName`、`IsToolData`字段用于流识别
  - 通过`executionID`+`toolCallID`组合实现工具调用的唯一标识，支持同名工具的多次并发调用
  - **服务端响应格式扩展**：`ChatCompletionChoice`结构体包含工具元数据字段（`tool_execution_id`、`tool_call_id`、`tool_name`、`is_tool_data`），客户端可通过这些字段识别和分离不同工具的流式数据
  - 所有工具元数据字段使用`omitempty`标签，不会影响普通问答场景的响应格式
- 本地工具执行过程中的内容实时流式传输给客户端（如VoiceCloud API流式响应）
- MCP工具通过Server-Sent Events支持流式进度通知和结果返回
- 服务端和客户端均显示自然的纯文本，支持`is_tool_show`参数控制工具调用信息显示
- 避免工具执行完成后的冗余结果输出

## 开发命令

### 构建和运行

#### 本地运行
```bash
# 构建应用程序
go build -o agent_client .

# 使用默认配置文件运行（config.yaml）
./agent_client

# 使用自定义配置文件运行
./agent_client --config /path/to/your/config.yaml

# 使用环境变量覆盖配置
OPENAI_API_KEY=your-key VOICECLOUD_API_KEY=your-key ./agent_client

# 查看帮助信息
./agent_client --help

# 开发模式运行（使用go run）
go run . --config config.yaml

# 启动后可以访问：
# http://localhost:8080/health - 健康检查（端口可在配置中修改）
# http://localhost:8080/v1/models - 模型列表
# http://localhost:8080/v1/chat/completions - 聊天完成API
```

#### Docker部署

**方式1：使用配置文件（推荐，与本地运行一致）**
```bash
# 1. 准备配置文件（确保config.yaml已配置好API密钥）
vim config.yaml

# 2. 使用Docker Compose部署
docker-compose up -d

# 3. 查看容器日志
docker-compose logs -f

# 4. 停止服务
docker-compose down
```

**方式2：使用环境变量（适合生产环境）**
```bash
# 1. 修改docker-compose.yml，取消注释environment部分

# 2. 创建.env文件
cat > .env <<EOF
OPENAI_API_KEY=your-openai-key
VOICECLOUD_API_KEY=your-voicecloud-key
EOF

# 3. 启动服务
docker-compose up -d
```

**使用Docker直接运行**
```bash
# 构建镜像
docker build -t agent-client:latest .

# 使用配置文件方式
docker run -d --name agent-client -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/prompt:/app/prompt:ro \
  agent-client:latest

# 或使用环境变量方式
docker run -d --name agent-client -p 8080:8080 \
  -e OPENAI_API_KEY=your-key \
  -e VOICECLOUD_API_KEY=your-key \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/prompt:/app/prompt:ro \
  agent-client:latest
```

**说明**：
- 默认使用配置文件方式，与本地运行保持一致
- 环境变量可以覆盖配置文件中的值（优先级更高）
- 详细的Docker部署文档参考：📖 **[docs/docker_deployment.md](docs/docker_deployment.md)**

### 测试
```bash
# 专门运行MCP包测试
go test ./pkg/mcp

# API功能测试
python tests/test_openai_api.py

# 并发工具执行测试
python tests/test_concurrent_tools.py

# 并发工具流式数据分离测试（验证流数据不会错乱）
python tests/test_tool_stream_separation.py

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

## API 文档

### 流式接口文档

详细的流式聊天接口文档，包括协议规范、数据格式、解析方法和异常处理：

📖 **[流式接口完整文档](docs/streaming_api.md)**

**主要内容**：
- 接口协议和请求格式
- Server-Sent Events (SSE) 流式响应详解
- 工具调用流程（包括并发工具处理）
- 工具元数据字段说明（`tool_call_id`、`tool_name`、`is_tool_data` 等）
- Python/JavaScript/cURL 客户端示例
- 异常处理和注意事项
- 完整的生产级客户端代码

**适用场景**：
- 集成此 API 到你的应用
- 开发自定义客户端
- 理解工具调用机制
- 处理并发工具执行
- 调试流式数据问题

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

项目采用**YAML配置文件 + 环境变量覆盖**的配置管理方案，支持灵活的部署和开发环境配置。

#### 配置文件结构

**主配置文件** (`config.yaml`):
```yaml
server:
  port: "8080"
  host: "0.0.0.0"
  model_name: "agent-local"

openai:
  api_key: "your-openai-api-key"  # 或使用环境变量 OPENAI_API_KEY
  base_url: "https://imodel.xfinfr.com/api/v1"
  model: "deepseek-v3-0324"
  max_rounds: 60

mcp:
  servers:
    - name: "test-mcp"
      transport: "http"
      url: "http://172.31.114.60:7004/mcp"
      enabled: true
      timeout:
        seconds: 30

voicecloud:
  base_url: "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt"
  api_key: "your-voicecloud-api-key"  # 或使用环境变量 VOICECLOUD_API_KEY
  timeout: 30

tools:
  enabled_groups:
    - basic      # 基础工具：日期获取、文本润色、文本缩写、文本续写、文本扩写、翻译
    - resume     # 简历处理：评分、建议、优化、面试、生成、全局润色
    - email      # 邮件处理：邮件生成、邮件优化
    - writing    # 通用写作：文章写作
    - test       # 测试工具：工具依赖链测试
    # - all      # 启用所有工具组（如果配置all，则忽略其他分组）

logger:
  level: "INFO"
  dir: "./logs"
  rotation:
    max_size_mb: 100
    max_age_days: 30
    max_backups: 30
    compress: true

system:
  version: "1.0.0"
  environment: "development"
```

#### 环境变量配置

**支持的环境变量** (`.env.example`):
```bash
# OpenAI配置
OPENAI_API_KEY=your-openai-api-key-here
OPENAI_BASE_URL=https://imodel.xfinfr.com/api/v1
OPENAI_MODEL=deepseek-v3-0324
OPENAI_MAX_ROUNDS=60

# VoiceCloud配置
VOICECLOUD_API_KEY=your-voicecloud-api-key-here
VOICECLOUD_BASE_URL=https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt

# 服务器配置
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
SERVER_MODEL_NAME=agent-local

# 日志配置
LOG_LEVEL=INFO
LOG_DIR=./logs

# 系统配置
ENVIRONMENT=development
VERSION=1.0.0
```

#### 配置优先级

1. **环境变量** (最高优先级)
2. **YAML配置文件**
3. **默认值** (最低优先级)

#### 配置管理特性

- **自动创建**: 首次运行时自动创建默认配置文件
- **配置验证**: 启动时验证必需配置项
- **敏感信息保护**: 支持环境变量覆盖敏感配置
- **命令行指定**: 支持 `--config` 参数指定配置文件路径
- **配置摘要**: 启动时打印配置摘要(隐藏敏感信息)

**旧的硬编码配置方式已被完全替换，现在所有配置都通过配置系统管理。**
```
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
- **深度思考模型支持**：通过`reasoning`参数（布尔型，默认false）控制是否启用深度思考模型
  - 当`reasoning=true`时，第一轮对话使用deepseek-r1深度思考模型
  - 后续轮次自动切换回正常配置的模型，优化响应速度
  - 适用于需要复杂推理的场景，如数学计算、逻辑推理等
- **企业级并发能力**：基于Go原生并发机制，支持高并发请求处理，无数据交错和响应延迟问题
- **完整日志追踪**：每个请求生成UUID进行全链路追踪，记录请求内容、响应内容、工具调用详情

### 工具集成特性
- 同时支持MCP外部工具和本地内置工具
- 26个内置工具，按功能分为6个分组：
  - **basic组**（7个）：日期获取、文本润色、文本缩写、文本续写、文本扩写、中英文翻译、AI图片生成
  - **resume组**（7个）：简历评分、简历建议、简历优化、简历面试、简历生成、简历全局润色
  - **email组**（4个）：邮件生成、邮件扩写、邮件缩写、邮件润色
  - **document组**（4个）：文书生成、文书扩写、文书缩写、文书润色
  - **writing组**（1个）：文章写作
  - **test组**（3个）：工具依赖链测试
- 所有智能工具集成VoiceCloud API，支持实时流式输出
- **并发工具执行**：多个工具可以同时执行而不会产生数据交错或死锁问题
  - 每个工具分配独立的响应通道（`chan *common.LLMResponse`）
  - 通过`SafeGo`实现真正的goroutine并行执行，而非串行等待
  - 通过`ToolExecutionID`、`ToolName`、`IsToolData`字段进行流识别和合并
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
- **必须配置有效的API密钥**: 通过配置文件或环境变量设置OpenAI和VoiceCloud API密钥
- **配置文件管理**: 首次运行会自动创建`config.yaml`，请根据实际情况修改
- **环境变量优先**: 生产环境建议使用环境变量覆盖敏感配置
- **工具调用限制**: 最大轮次60次迭代（可配置）
- **系统要求**:
  - 本地运行：Go 1.21+版本
  - Docker部署：Docker 20.10+、Docker Compose 2.0+（可选）

### Docker部署特性
- **国内网络优化**: 配置阿里云Go代理（`GOPROXY=https://mirrors.aliyun.com/goproxy/`），解决依赖下载超时问题
- **权限自动适配**: 容器使用运行环境的实际用户（`user: "${UID:-1000}:${GID:-1000}"`），避免权限冲突
- **多阶段构建**: 最终镜像大小约30-50MB，优化部署效率
- **配置文件优先**: 默认使用`config.yaml`配置，与本地运行保持一致
- **灵活挂载**: 支持配置文件、日志目录、prompt文件的卷挂载
- **健康检查**: 内置健康检查机制，自动监控服务状态

### 开发注意事项
- IMPORTANT：当需要执行脚本或者命令来验证修复时，不要执行，直接告诅该怎么做
- IMPORTANT：修改记录到文档时需遵循：
    1. 使用中文记录文档
    2. 功能和作用简洁记录在CLAUDE.md的合适位置 要去除过时的，不符合当前项目的文档部分，如果是修改了文档中某部分，注意删除旧的 保留新的
    3. 详细修改记录在docs/process.md的合适位置 不需要标注修改时间 要去除过时的，不符合当前项目的文档部分 如果是修改了文档中某部分，注意删除旧的 保留新的
    4. 如果 配置相关的东西发生了变化，除了更新上面两个文档，记得还要记录到docs/configuration.md文档中,可以相对详细些 不需要标注修改时间 要去除过时的，不符合当前项目的文档部分 如果是修改了文档中某部分，注意删除旧的 保留新的
    5. 当整体架构发生变化时，修改docs/architecture.md文档，架构未发生变化是，不用动。如有修改，不需要标注修改时间 要去除过时的，不符合当前项目的文档部分 如果是修改了文档中某部分，注意删除旧的 保留新的
    6. IMPORTANT：发生的修改一定要在 文档中正确的位置，而不是简单的添加到文档末尾，不然的话就会乱掉。例如：（1）新功能则直接在香瓜的呢章节出增加 （2）若是修改或者修复则在原有的功能处修改，你可以根据需要选择删除原有的东西或者保留变化方便ai或者人类阅读！
    7. 当我让你提交代码的时候，你需要提交当前所有的变化，不要抠抠搜搜只提交几个文件；并且，提交信息，要在能描述此次变化的基础上，尽量简洁精准。

# 配置管理指南

本文档详细介绍agent_client项目的配置管理系统。

## 配置系统概述

项目采用**YAML配置文件 + 环境变量覆盖**的多层配置管理方案，支持：

- 📁 **YAML配置文件**: 主要配置存储
- 🌍 **环境变量覆盖**: 生产环境和敏感信息管理
- 🚀 **自动配置生成**: 首次运行自动创建默认配置
- ✅ **配置验证**: 启动时验证必需配置项
- 🔧 **命令行参数**: 灵活指定配置文件路径

## 快速开始

### 1. 首次运行
```bash
# 直接运行，会自动创建config.yaml
./agent_client
```

### 2. 配置API密钥
编辑生成的`config.yaml`文件，或设置环境变量：

**方式一：编辑配置文件**
```yaml
openai:
  api_key: "your-actual-openai-api-key"

voicecloud:
  api_key: "your-actual-voicecloud-api-key"
```

**方式二：使用环境变量**
```bash
export OPENAI_API_KEY="your-actual-openai-api-key"
export VOICECLOUD_API_KEY="your-actual-voicecloud-api-key"
./agent_client
```

### 3. 启动服务
```bash
./agent_client
# 或指定配置文件
./agent_client --config /path/to/config.yaml
```

## 完整配置参考

### config.yaml 结构

```yaml
# HTTP服务器配置
server:
  port: "8080"           # 服务器端口
  host: "0.0.0.0"        # 服务器主机地址
  model_name: "agent-local"  # 对外暴露的模型名称

# OpenAI客户端配置
openai:
  api_key: "your-openai-api-key"    # API密钥 (必填)
  base_url: "https://imodel.xfinfr.com/api/v1"  # API基础URL
  model: "deepseek-v3-0324"         # 使用的模型名称
  max_rounds: 60                    # 最大工具调用轮次

# MCP服务器配置
mcp:
  servers:
    - name: "test-mcp"              # MCP服务器名称
      transport: "http"             # 传输协议 (http/websocket/stdio)
      url: "http://172.31.114.60:7004/mcp"  # 服务器URL
      headers:                      # HTTP头信息
        Accept: "application/json, text/event-stream"
      enabled: true                 # 是否启用
      timeout:
        seconds: 30                 # 超时时间(秒)

# VoiceCloud API配置
voicecloud:
  base_url: "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt"
  api_key: "your-voicecloud-api-key"  # API密钥 (必填)
  timeout: 30                       # 超时时间(秒)

# 本地工具配置
tools:
  enabled_groups:                   # 启用的工具组列表
    - basic                         # 基础工具：日期、文本处理、翻译
    - resume                        # 简历处理工具
    - email                         # 邮件处理工具
    - writing                       # 通用写作工具
    # - test                        # 测试工具
    # - all                         # 启用所有工具

# 日志系统配置
logger:
  level: "INFO"                     # 日志级别 (DEBUG/INFO/WARN/ERROR)
  dir: "./logs"                     # 日志目录
  rotation:
    max_size_mb: 100                # 单文件最大大小(MB)
    max_age_days: 30                # 保留天数
    max_backups: 30                 # 最大备份数量
    compress: true                  # 是否压缩旧文件

# 系统配置
system:
  version: "1.0.0"                  # 系统版本
  environment: "development"        # 运行环境
```

## 环境变量配置

### 支持的环境变量

| 环境变量 | 对应配置 | 说明 |
|---------|---------|------|
| `OPENAI_API_KEY` | `openai.api_key` | OpenAI API密钥 |
| `OPENAI_BASE_URL` | `openai.base_url` | OpenAI API基础URL |
| `OPENAI_MODEL` | `openai.model` | OpenAI模型名称 |
| `OPENAI_MAX_ROUNDS` | `openai.max_rounds` | 最大工具调用轮次 |
| `VOICECLOUD_API_KEY` | `voicecloud.api_key` | VoiceCloud API密钥 |
| `VOICECLOUD_BASE_URL` | `voicecloud.base_url` | VoiceCloud API基础URL |
| `SERVER_PORT` | `server.port` | 服务器端口 |
| `SERVER_HOST` | `server.host` | 服务器主机 |
| `SERVER_MODEL_NAME` | `server.model_name` | 对外模型名称 |
| `LOG_LEVEL` | `logger.level` | 日志级别 |
| `LOG_DIR` | `logger.dir` | 日志目录 |
| `ENVIRONMENT` | `system.environment` | 运行环境 |
| `VERSION` | `system.version` | 系统版本 |

### 环境变量文件

创建`.env`文件（从`.env.example`复制）：

```bash
# 复制示例文件
cp .env.example .env

# 编辑配置
vim .env
```

`.env`文件示例：
```bash
OPENAI_API_KEY=sk-your-actual-openai-key
VOICECLOUD_API_KEY=sk-your-actual-voicecloud-key
LOG_LEVEL=DEBUG
ENVIRONMENT=production
```

## 配置优先级

配置值的优先级从高到低：

1. **环境变量** (最高优先级)
2. **YAML配置文件**
3. **默认值** (最低优先级)

例如，如果同时设置了：
- `config.yaml`中的`openai.api_key: "file-key"`
- 环境变量`OPENAI_API_KEY="env-key"`

最终使用的是环境变量的值：`env-key`

## 部署场景配置

### 开发环境
```bash
# 使用配置文件，调试模式
export LOG_LEVEL=DEBUG
./agent_client --config config.yaml
```

### 测试环境
```bash
# 使用环境变量覆盖关键配置
export ENVIRONMENT=testing
export OPENAI_API_KEY="test-key"
export SERVER_PORT=8081
./agent_client
```

### 生产环境
```bash
# 所有敏感信息通过环境变量
export ENVIRONMENT=production
export OPENAI_API_KEY="prod-key"
export VOICECLOUD_API_KEY="prod-key"
export LOG_LEVEL=INFO
export SERVER_HOST=0.0.0.0
export SERVER_PORT=8080
./agent_client --config /etc/agent_client/config.yaml
```

### Docker部署

详细的Docker部署指南请参考：📖 **[Docker部署完整文档](docker_deployment.md)**

Docker部署支持两种配置方式，可以根据需求灵活选择：

#### 方式1：使用配置文件（推荐，默认方式）

**优势**：与本地运行保持一致，配置统一管理

**1. 准备配置文件**
```bash
# 确保config.yaml已配置好
vim config.yaml
```

**2. 启动服务**
```bash
# 使用Docker Compose
docker-compose up -d

# 查看日志
docker-compose logs -f
```

**docker-compose.yml 默认配置**：
```yaml
version: '3.8'
services:
  agent-client:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    volumes:
      # 配置文件（必需）
      - ./config.yaml:/app/config.yaml:ro
      # 日志持久化
      - ./logs:/app/logs
      # prompt文件
      - ./prompt:/app/prompt:ro
```

#### 方式2：使用环境变量覆盖

**优势**：保护敏感信息，适合生产环境

**1. 创建环境变量文件**
```bash
cat > .env <<EOF
OPENAI_API_KEY=your-openai-api-key
VOICECLOUD_API_KEY=your-voicecloud-api-key
EOF
```

**2. 修改docker-compose.yml**

取消注释 `environment` 部分：
```yaml
services:
  agent-client:
    # ...
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - VOICECLOUD_API_KEY=${VOICECLOUD_API_KEY}
```

**3. 启动服务**
```bash
docker-compose up -d
```

#### 混合方式（生产环境推荐）

结合两种方式的优点：非敏感配置使用配置文件，敏感信息使用环境变量

```yaml
services:
  agent-client:
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - ./logs:/app/logs
    environment:
      # 只覆盖敏感信息
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - VOICECLOUD_API_KEY=${VOICECLOUD_API_KEY}
      - ENVIRONMENT=production
```

#### 使用Docker直接部署

**使用配置文件方式**
```bash
docker build -t agent-client:latest .
docker run -d --name agent-client -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/prompt:/app/prompt:ro \
  agent-client:latest
```

**使用环境变量方式**
```bash
docker run -d --name agent-client -p 8080:8080 \
  -e OPENAI_API_KEY=your-key \
  -e VOICECLOUD_API_KEY=your-key \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/prompt:/app/prompt:ro \
  agent-client:latest
```

#### Docker配置特点

- **多阶段构建**：优化镜像大小（约30-50MB）
- **非root用户**：容器以非root用户运行，增强安全性
- **健康检查**：自动检测容器健康状态
- **卷挂载**：日志和配置文件持久化
- **资源限制**：可配置CPU和内存限制
- **时区设置**：默认使用Asia/Shanghai时区
- **灵活配置**：支持配置文件、环境变量和混合方式

### Kubernetes部署
```yaml
# k8s ConfigMap
apiVersion: v1
kind: ConfigMap
metadata:
  name: agent-client-config
data:
  config.yaml: |
    server:
      port: "8080"
      host: "0.0.0.0"
    # ... 其他配置

---
# k8s Secret
apiVersion: v1
kind: Secret
metadata:
  name: agent-client-secrets
type: Opaque
data:
  openai-api-key: <base64-encoded-key>
  voicecloud-api-key: <base64-encoded-key>

---
# k8s Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: agent-client
spec:
  template:
    spec:
      containers:
      - name: agent-client
        image: agent-client:latest
        env:
        - name: OPENAI_API_KEY
          valueFrom:
            secretKeyRef:
              name: agent-client-secrets
              key: openai-api-key
        - name: VOICECLOUD_API_KEY
          valueFrom:
            secretKeyRef:
              name: agent-client-secrets
              key: voicecloud-api-key
        - name: ENVIRONMENT
          value: "production"
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
      volumes:
      - name: config
        configMap:
          name: agent-client-config
```

## 配置验证

系统启动时会自动验证配置的有效性：

### 必需配置检查
- ✅ OpenAI API密钥不能为空或默认值
- ✅ VoiceCloud API密钥不能为空或默认值
- ✅ 服务器端口配置
- ✅ 日志目录配置

### 配置错误处理
如果配置验证失败，系统会：
1. 打印具体的错误信息
2. 提供修复建议
3. 安全退出，不启动服务

### 配置摘要显示
启动时会显示配置摘要（隐藏敏感信息）：
```
📋 配置摘要:
  🌐 服务器: :8080 (模型: agent-local)
  🤖 OpenAI: https://imodel.xfinfr.com/api/v1 (模型: deepseek-v3-0324)
  🗣️  VoiceCloud: https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt
  📁 日志: ./logs (级别: INFO)
  🔧 MCP服务器: 1个已启用
  🌍 环境: development (版本: 1.0.0)
```

## 故障排除

### 常见问题

1. **API密钥错误**
   ```
   错误：请设置正确的OpenAI API密钥 (通过配置文件或环境变量 OPENAI_API_KEY)
   ```
   解决：设置正确的API密钥

2. **配置文件格式错误**
   ```
   错误：解析YAML配置文件失败
   ```
   解决：检查YAML格式，确保缩进正确

3. **端口占用**
   ```
   错误：bind: address already in use
   ```
   解决：修改端口配置或停止占用端口的进程

### 调试技巧

1. **启用调试日志**
   ```bash
   export LOG_LEVEL=DEBUG
   ./agent_client
   ```

2. **验证配置**
   ```bash
   # 查看配置摘要但不启动服务
   ./agent_client --help
   ```

3. **检查环境变量**
   ```bash
   env | grep -E "(OPENAI|VOICECLOUD|SERVER|LOG)"
   ```

## 最佳实践

### 安全性
- ✅ 生产环境使用环境变量存储API密钥
- ✅ 不要将包含真实密钥的配置文件提交到版本控制
- ✅ 使用`.gitignore`忽略敏感配置文件
- ✅ 定期轮换API密钥

### 可维护性
- ✅ 使用配置文件管理非敏感配置
- ✅ 为不同环境创建不同的配置文件
- ✅ 文档化所有配置项的作用
- ✅ 定期审查和更新配置

### 部署建议
- ✅ 使用配置管理工具（如Kubernetes ConfigMap/Secret）
- ✅ 实施配置变更的审查流程
- ✅ 监控配置相关的错误和警告
- ✅ 备份重要的配置文件

## 工具组配置详解

### tools.enabled_groups 配置

本地工具按功能分为多个工具组，可通过配置灵活控制启用哪些工具：

```yaml
tools:
  enabled_groups:
    - basic      # 基础工具组（6个工具）
    - resume     # 简历处理工具组（7个工具）
    - email      # 邮件处理工具组（2个工具）
    - writing    # 通用写作工具组（1个工具）
    - test       # 测试工具组（3个工具）
    # - all      # 特殊标记：启用所有工具
```

### 工具组说明

| 工具组 | 工具数量 | 包含工具 | 适用场景 |
|--------|---------|---------|----------|
| **basic** | 6个 | 日期获取、文本润色、文本缩写、文本续写、文本扩写、中英文翻译 | 基础功能和文本处理 |
| **resume** | 7个 | 简历评分、建议、优化、面试、生成、全局润色 | 简历优化和求职辅助 |
| **email** | 2个 | 邮件生成、邮件优化 | 邮件写作和优化 |
| **writing** | 1个 | 文章写作 | 通用文章创作 |
| **test** | 3个 | 工具依赖链测试工具 | 开发测试场景 |
| **all** | 全部 | 所有工具 | 通用场景 |

### 动态System Prompt机制

系统会根据启用的工具组自动选择对应的AI助手类型：

#### 选择策略

1. **过滤basic**：basic工具在所有场景都存在，不影响助手类型选择
2. **单一业务组**：如果过滤basic后剩余恰好1个工具组 → 使用该工具组的专用助手
3. **多个业务组**：如果剩余0个或多于1个工具组 → 使用通用助手
4. **文件不存在**：如果对应prompt文件不存在 → 降级到通用助手

#### 助手类型映射

| 配置组合 | 选择的助手 | Prompt文件 |
|----------|-----------|-----------|
| `basic + resume` | 简历优化助手 | `prompt/resume_assistant.md` |
| `basic + email` | 邮件助手 | `prompt/email_assistant.md` |
| `basic + writing` | 写作助手 | `prompt/writing_assistant.md` |
| `basic` | 通用助手 | `prompt/general_assistant.md` |
| `basic + resume + email` | 通用助手 | `prompt/general_assistant.md` |
| `all` | 通用助手 | `prompt/general_assistant.md` |
| 空配置 | 通用助手 | `prompt/general_assistant.md` |

#### Prompt文件命名规则

系统采用**配置驱动**的设计，添加新工具组无需修改代码：

```
prompt/{工具组名}_assistant.md
```

**示例**：
- `resume` 工具组 → `prompt/resume_assistant.md`
- `email` 工具组 → `prompt/email_assistant.md`
- `writing` 工具组 → `prompt/writing_assistant.md`
- `code` 工具组 → `prompt/code_assistant.md`（自定义扩展）

### 配置示例

#### 场景1：简历优化服务
```yaml
tools:
  enabled_groups:
    - basic
    - resume
```
**效果**：启用基础工具和简历工具，使用简历优化助手prompt

#### 场景2：邮件助手服务
```yaml
tools:
  enabled_groups:
    - basic
    - email
```
**效果**：启用基础工具和邮件工具，使用邮件助手prompt

#### 场景3：写作助手服务
```yaml
tools:
  enabled_groups:
    - basic
    - writing
```
**效果**：启用基础工具和写作工具，使用写作助手prompt

#### 场景4：通用AI助手
```yaml
tools:
  enabled_groups:
    - basic
    - resume
    - email
    - writing
```
**效果**：启用所有业务工具，使用通用助手prompt

#### 场景5：最小化配置
```yaml
tools:
  enabled_groups:
    - basic
```
**效果**：只启用基础工具，使用通用助手prompt

### 扩展新工具组

添加新的工具组只需三步：

1. **在代码中注册工具**（`internal/tools/local_tools.go`）：
```go
if r.isGroupEnabled("newgroup") {
    r.registerNewGroupTools()
}
```

2. **创建对应的Prompt文件**（`prompt/newgroup_assistant.md`）：
```markdown
You are a NewGroup Assistant...
```

3. **在配置中启用**：
```yaml
tools:
  enabled_groups:
    - basic
    - newgroup
```

**无需修改prompt选择逻辑代码！**

### 注意事项

1. **basic工具组**：建议始终保留，提供基础功能支持
2. **MCP工具独立**：本配置只影响本地工具，MCP工具由其自身的`enabled`字段控制
3. **prompt文件必须存在**：如果对应的prompt文件不存在，会自动降级到通用助手
4. **启动日志确认**：启动时会记录选择的prompt类型：
   ```
   系统提示词加载完成 {"prompt_file": "text_assistant.md", "prompt_type": "文本处理助手"}
   ```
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
```dockerfile
# Dockerfile示例
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o agent_client .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/agent_client .
COPY --from=builder /app/config.yaml .

# 环境变量配置
ENV ENVIRONMENT=production
ENV LOG_LEVEL=INFO
ENV SERVER_HOST=0.0.0.0
ENV SERVER_PORT=8080

EXPOSE 8080
CMD ["./agent_client"]
```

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
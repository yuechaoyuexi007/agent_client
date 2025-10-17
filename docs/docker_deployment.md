# Docker部署指南

本文档介绍如何使用Docker和Docker Compose部署agent_client服务。

## 前置要求

- Docker 20.10+
- Docker Compose 2.0+（可选，推荐使用）

## 主要特性

✅ **国内网络优化** - 配置阿里云Go代理，解决依赖下载超时问题
✅ **权限自动适配** - 容器动态使用运行环境用户，避免权限冲突
✅ **配置文件优先** - 默认使用 `config.yaml`，与本地运行保持一致
✅ **多阶段构建** - 最终镜像仅 30-50MB，快速部署
✅ **健康检查** - 自动监控服务状态，支持自动重启
✅ **灵活配置** - 支持配置文件和环境变量两种方式

## 快速开始

### 方法一：使用Docker Compose（推荐）

#### 配置方式1：使用配置文件（推荐，与本地运行保持一致）

1. **准备配置文件**

确保项目根目录下有 `config.yaml` 文件：

```bash
# 如果没有配置文件，先在本地运行一次自动生成
./agent_client

# 编辑配置文件，填入你的API密钥
vim config.yaml
```

在 `config.yaml` 中配置：
```yaml
openai:
  api_key: "your-openai-api-key"
  base_url: "https://imodel.xfinfr.com/api/v1"
  model: "deepseek-v3-0324"

voicecloud:
  api_key: "your-voicecloud-api-key"
  base_url: "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt"

# ... 其他配置
```

2. **启动服务**

```bash
# 构建并启动容器
docker-compose up -d

# 查看日志
docker-compose logs -f

# 查看服务状态
docker-compose ps
```

#### 配置方式2：使用环境变量（适合生产环境）

如果你希望使用环境变量覆盖配置文件中的敏感信息：

1. **创建环境变量文件**

```bash
# 创建.env文件
cat > .env <<EOF
OPENAI_API_KEY=your-openai-api-key-here
VOICECLOUD_API_KEY=your-voicecloud-api-key-here
EOF
```

2. **修改docker-compose.yml**

取消注释 `environment` 部分：
```yaml
services:
  agent-client:
    # ...
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - VOICECLOUD_API_KEY=${VOICECLOUD_API_KEY}
```

3. **启动服务**

```bash
docker-compose up -d
```

#### 通用操作

**验证服务**

```bash
# 健康检查
curl http://localhost:8080/health

# 模型列表
curl http://localhost:8080/v1/models
```

**停止服务**

```bash
# 停止容器
docker-compose stop

# 停止并删除容器
docker-compose down

# 停止并删除容器和卷
docker-compose down -v
```

### 方法二：直接使用Docker

1. **构建镜像**

```bash
docker build -t agent-client:latest .
```

2. **运行容器**

#### 使用配置文件方式（推荐）

```bash
docker run -d \
  --name agent-client \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/prompt:/app/prompt:ro \
  agent-client:latest
```

#### 使用环境变量方式

```bash
docker run -d \
  --name agent-client \
  -p 8080:8080 \
  -e OPENAI_API_KEY=your-openai-api-key \
  -e VOICECLOUD_API_KEY=your-voicecloud-api-key \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/prompt:/app/prompt:ro \
  agent-client:latest
```

**说明**：环境变量会覆盖配置文件中的对应值，适合在生产环境中保护敏感信息。

3. **查看日志**

```bash
docker logs -f agent-client
```

4. **停止容器**

```bash
docker stop agent-client
docker rm agent-client
```

## 配置说明

项目支持两种配置方式，可以根据实际需求选择或组合使用。

### 配置方式对比

| 配置方式 | 优点 | 缺点 | 适用场景 |
|---------|------|------|---------|
| **配置文件** | ✅ 与本地运行一致<br>✅ 配置集中管理<br>✅ 易于维护和版本控制 | ⚠️ 敏感信息存储在文件中 | 开发环境、测试环境 |
| **环境变量** | ✅ 保护敏感信息<br>✅ 适合CI/CD<br>✅ 容器化最佳实践 | ⚠️ 配置分散 | 生产环境、敏感信息管理 |
| **混合方式** | ✅ 结合两者优点<br>✅ 灵活性最高 | - | 推荐方式 |

### 方式1：配置文件（推荐，默认方式）

**优势**：与本地运行保持一致，配置统一管理

**配置步骤**：
1. 确保 `config.yaml` 包含所有必需配置
2. 使用卷挂载将配置文件映射到容器

```yaml
volumes:
  - ./config.yaml:/app/config.yaml:ro  # 只读挂载
  - ./logs:/app/logs                    # 日志持久化
  - ./prompt:/app/prompt:ro             # prompt文件
```

**示例 config.yaml**：
```yaml
openai:
  api_key: "your-openai-api-key"
  base_url: "https://imodel.xfinfr.com/api/v1"
  model: "deepseek-v3-0324"
  max_rounds: 60

voicecloud:
  api_key: "your-voicecloud-api-key"
  base_url: "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt"
  timeout: 30

server:
  port: "8080"
  host: "0.0.0.0"
  model_name: "agent-local"

logger:
  level: "INFO"
  dir: "/app/logs"

tools:
  enabled_groups:
    - basic
    - resume
    - email
    - writing
```

### 方式2：环境变量覆盖

**优势**：保护敏感信息，适合生产环境

**配置步骤**：
1. 保留基础配置在 `config.yaml` 中
2. 使用环境变量覆盖敏感配置项

```yaml
environment:
  # 只覆盖敏感信息
  - OPENAI_API_KEY=${OPENAI_API_KEY}
  - VOICECLOUD_API_KEY=${VOICECLOUD_API_KEY}

  # 可选：覆盖其他配置
  - LOG_LEVEL=INFO
  - ENVIRONMENT=production
```

### 方式3：混合方式（生产环境推荐）

结合配置文件和环境变量的优点：

```yaml
services:
  agent-client:
    volumes:
      # 非敏感配置使用配置文件
      - ./config.yaml:/app/config.yaml:ro
      - ./logs:/app/logs
      - ./prompt:/app/prompt:ro
    environment:
      # 敏感信息使用环境变量
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - VOICECLOUD_API_KEY=${VOICECLOUD_API_KEY}
      - ENVIRONMENT=production
```

### 端口映射

默认映射8080端口，可以修改为其他端口：

```yaml
ports:
  - "9000:8080"  # 主机9000端口映射到容器8080端口
```

### 资源限制

在`docker-compose.yml`中配置资源限制：

```yaml
deploy:
  resources:
    limits:
      cpus: '2'        # 最多使用2个CPU核心
      memory: 1G       # 最多使用1GB内存
    reservations:
      cpus: '0.5'      # 保留0.5个CPU核心
      memory: 256M     # 保留256MB内存
```

## 高级用法

### 构建优化

多阶段构建已经优化了镜像大小，构建产物约30-50MB。

查看镜像大小：
```bash
docker images agent-client
```

### 日志管理

日志文件存储在`./logs`目录，通过卷挂载实现持久化：

```bash
# 查看日志
ls -lh logs/

# 实时查看系统日志
tail -f logs/system.log

# 实时查看请求日志
tail -f logs/request.log
```

### 健康检查

容器内置健康检查，每30秒检查一次：

```bash
# 查看容器健康状态
docker inspect --format='{{.State.Health.Status}}' agent-client

# 查看健康检查日志
docker inspect --format='{{range .State.Health.Log}}{{.Output}}{{end}}' agent-client
```

### 多环境部署

创建不同环境的配置文件：

```bash
# 开发环境
docker-compose -f docker-compose.yml -f docker-compose.dev.yml up -d

# 生产环境
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

### 网络配置

如果需要与其他服务通信，可以加入已有网络：

```yaml
networks:
  default:
    external:
      name: my-existing-network
```

## 故障排查

### 查看容器状态

```bash
# 查看运行中的容器
docker ps

# 查看所有容器（包括停止的）
docker ps -a

# 查看容器详细信息
docker inspect agent-client
```

### 进入容器调试

```bash
# 进入容器shell
docker exec -it agent-client sh

# 查看进程
docker exec agent-client ps aux

# 查看配置
docker exec agent-client cat /app/config.yaml
```

### 常见问题

**1. Go模块下载超时（构建失败）**

**问题现象**：
```
dial tcp 142.250.217.81:443: i/o timeout
go: github.com/xxx/xxx: Get "https://proxy.golang.org/...": i/o timeout
```

**原因**：国内网络访问 `proxy.golang.org` 超时

**解决方案**：Dockerfile 已配置国内Go代理
```dockerfile
ENV GOPROXY=https://mirrors.aliyun.com/goproxy/,direct
```

其他可用代理：
- 七牛云：`https://goproxy.cn`
- 腾讯云：`https://mirrors.tencent.com/go/`

**2. 容器不断重启（权限问题）**

**问题现象**：
```bash
$ docker ps
STATUS: Restarting (1) 8 seconds ago

$ docker logs agent-client
初始化日志系统失败: open logs/system.log: permission denied
```

**原因**：容器用户无法写入宿主机的 logs 目录

**解决方案**：
项目已配置动态用户运行，自动适配当前环境：
```yaml
# docker-compose.yml
user: "${UID:-1000}:${GID:-1000}"
```

如果仍有权限问题，手动修复：
```bash
# 方式1：修改目录权限（推荐）
chmod -R 777 logs/

# 方式2：修改目录所有者
sudo chown -R $(id -u):$(id -g) logs/

# 方式3：以root用户运行（不推荐）
# 在docker-compose.yml中注释掉 user 配置
```

**3. 容器启动失败**

检查日志：
```bash
docker logs agent-client
```

常见原因：
- API密钥未配置或无效
- 端口已被占用
- 配置文件格式错误
- prompt 目录不存在

**4. 无法访问服务**

检查端口映射：
```bash
docker port agent-client
netstat -tulpn | grep 8080
```

检查防火墙：
```bash
# 临时开放端口（如果需要）
sudo firewall-cmd --add-port=8080/tcp
```

**5. 内存不足**

调整资源限制：
```yaml
deploy:
  resources:
    limits:
      memory: 2G  # 增加到2GB
```

**6. 配置文件找不到**

确保在项目根目录运行：
```bash
cd /data/agent_client
pwd  # 确认路径正确
docker compose up -d
```

**7. Docker Compose版本警告**

如果看到 `version is obsolete` 警告，这是正常的：
```
WARN[0000] /data/agent_client/docker-compose.yml: `version` is obsolete
```

Docker Compose V2 不再需要 version 字段，项目已移除此字段。

## 生产环境最佳实践

1. **使用环境变量管理敏感信息**
   - 不要将API密钥写入配置文件
   - 使用Docker secrets或环境变量

2. **配置日志轮转**
   - 宿主机配置logrotate管理日志文件
   - 或使用日志收集系统（如ELK、Loki）

3. **监控和告警**
   - 配置Prometheus监控容器资源使用
   - 设置健康检查失败告警

4. **数据备份**
   - 定期备份日志和配置文件
   - 使用卷管理数据持久化

5. **安全加固**
   - 不要以root用户运行（已配置）
   - 定期更新基础镜像
   - 扫描镜像漏洞

6. **高可用部署**
   - 使用容器编排工具（如Kubernetes）
   - 配置多副本和负载均衡
   - 实现自动重启和故障转移

## 更新和维护

### 更新镜像

```bash
# 拉取最新代码
git pull

# 重新构建镜像
docker-compose build

# 重启服务
docker-compose up -d
```

### 清理资源

```bash
# 清理停止的容器
docker container prune

# 清理未使用的镜像
docker image prune

# 清理所有未使用的资源
docker system prune -a
```

## 参考资料

- [Docker官方文档](https://docs.docker.com/)
- [Docker Compose文档](https://docs.docker.com/compose/)
- [项目配置文档](./configuration.md)

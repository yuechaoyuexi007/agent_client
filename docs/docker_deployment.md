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
docker compose up -d

# 查看日志
docker compose logs -f

# 查看服务状态
docker compose ps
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

2. **修改docker compose.yml**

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
docker compose up -d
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
docker compose stop

# 停止并删除容器
docker compose down

# 停止并删除容器和卷
docker compose down -v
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

在`docker compose.yml`中配置资源限制：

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
docker compose -f docker compose.yml -f docker compose.dev.yml up -d

# 生产环境
docker compose -f docker compose.yml -f docker compose.prod.yml up -d
```

### 网络配置

如果需要与其他服务通信，可以加入已有网络：

```yaml
networks:
  default:
    external:
      name: my-existing-network
```

## 镜像迁移部署（宝宝巴士级教程）

这个章节专门为新手准备，教你如何把已经构建好的Docker镜像从一台机器部署到另一台机器。

### 📝 场景说明

假设你有两台机器：
- **机器A（开发机）**：已经构建好了 `agent-client:latest` 镜像
- **机器B（生产服务器）**：需要部署这个镜像

你想把机器A的镜像搬到机器B上运行。

### ✅ 前置检查

在开始之前，先确认两台机器的环境：

**机器A（开发机）- 确认镜像存在**
```bash
# 查看已有的镜像
docker images | grep agent-client

# 输出示例：
# agent-client   latest   abc123def456   2 hours ago   45.2MB
```

**机器B（生产服务器）- 确认Docker已安装**
```bash
# 检查Docker版本
docker --version

# 输出示例：
# Docker version 20.10.21, build baeda1f

# 如果没有安装Docker，先安装（CentOS示例）
sudo yum install -y docker-ce docker-ce-cli containerd.io
sudo systemctl start docker
sudo systemctl enable docker
```

### 🎯 步骤一：在机器A导出镜像

在机器A（开发机）上，把镜像保存成一个文件：

```bash
# 1. 查看镜像完整信息
docker images agent-client:latest

# 2. 导出镜像为tar文件（这一步需要等待，镜像越大越慢）
docker save -o agent-client.tar agent-client:latest

# 3. 查看导出的文件
ls -lh agent-client.tar

# 输出示例：
# -rw------- 1 user user 43M Oct 20 10:30 agent-client.tar

# 4. （可选）压缩镜像文件，节省传输时间
gzip agent-client.tar

# 压缩后文件名变为：agent-client.tar.gz
ls -lh agent-client.tar.gz

# 输出示例：
# -rw------- 1 user user 15M Oct 20 10:31 agent-client.tar.gz
```

**解释**：
- `docker save`：把镜像保存成tar归档文件
- `-o agent-client.tar`：指定输出文件名
- `gzip`：压缩文件，可以减少70%左右的大小，加快传输

### 🚀 步骤二：传输镜像到机器B

现在把 `agent-client.tar.gz` 从机器A传到机器B，有三种方法：

#### 方法1：使用scp（最常用）

在**机器A**上执行：

```bash
# 假设机器B的IP是 192.168.1.100，用户名是 root
scp agent-client.tar.gz root@192.168.1.100:/root/

# 会提示输入机器B的密码，输入后开始传输
# 输出示例：
# agent-client.tar.gz     100%   15MB  5.0MB/s   00:03
```

#### 方法2：使用U盘或网盘（离线方式）

如果两台机器网络不通：

```bash
# 1. 把文件复制到U盘
cp agent-client.tar.gz /media/usb/

# 2. 把U盘插到机器B上
# 3. 在机器B上复制文件
cp /media/usb/agent-client.tar.gz /root/
```

#### 方法3：使用Docker Hub或私有仓库（推荐生产环境）

```bash
# 在机器A上推送到仓库
docker tag agent-client:latest your-registry.com/agent-client:latest
docker push your-registry.com/agent-client:latest

# 在机器B上拉取
docker pull your-registry.com/agent-client:latest
```

**本教程继续使用方法1（scp传输）**

### 📦 步骤三：在机器B导入镜像

现在切换到**机器B（生产服务器）**操作：

```bash
# 1. 确认文件已传输到机器B
ls -lh /root/agent-client.tar.gz

# 输出示例：
# -rw------- 1 root root 15M Oct 20 10:35 agent-client.tar.gz

# 2. 解压镜像文件（如果你压缩了的话）
gunzip agent-client.tar.gz

# 解压后变回：agent-client.tar
ls -lh agent-client.tar

# 3. 导入镜像到Docker（这一步需要等待）
docker load -i agent-client.tar

# 输出示例：
# Loaded image: agent-client:latest

# 4. 验证镜像已导入
docker images | grep agent-client

# 输出示例：
# agent-client   latest   abc123def456   2 hours ago   45.2MB

# 5. （可选）删除tar文件，节省空间
rm -f agent-client.tar
```

**解释**：
- `gunzip`：解压gzip文件
- `docker load -i`：从tar文件导入镜像到Docker
- `-i agent-client.tar`：指定输入文件

### 📁 步骤四：准备运行环境

在**机器B**上准备项目运行需要的文件和目录：

```bash
# 1. 创建项目目录
mkdir -p /app/agent_client
cd /app/agent_client

# 2. 创建必需的目录
mkdir -p logs
mkdir -p prompt

# 3. 创建配置文件
cat > config.yaml <<EOF
server:
  port: "8080"
  host: "0.0.0.0"
  model_name: "agent-local"

openai:
  api_key: "your-openai-api-key"        # 改成你的真实密钥
  base_url: "https://imodel.xfinfr.com/api/v1"
  model: "deepseek-v3-0324"
  max_rounds: 60

voicecloud:
  api_key: "your-voicecloud-api-key"    # 改成你的真实密钥
  base_url: "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt"
  timeout: 30

tools:
  enabled_groups:
    - basic
    - resume
    - email
    - document
    - writing

logger:
  level: "INFO"
  dir: "./logs"
EOF

# 4. 验证配置文件创建成功
cat config.yaml

# 5. 从机器A复制prompt文件（重要！）
# 方式1：如果机器A和机器B网络互通
scp -r user@机器A的IP:/data/agent_client/prompt/* /app/agent_client/prompt/

# 方式2：如果无法直接传输，手动创建关键prompt文件
# 创建通用助手prompt（最基础的，必须有）
cat > prompt/general_assistant.md <<'EOF'
You are a helpful AI assistant...
（这里应该包含完整的prompt内容）
EOF

# 6. 验证目录结构
tree /app/agent_client

# 输出示例：
# /app/agent_client/
# ├── config.yaml
# ├── logs/
# └── prompt/
#     ├── general_assistant.md
#     ├── email_assistant.md
#     ├── document_assistant.md
#     └── ...
```

**重要提示**：
- `config.yaml` 必须配置正确的API密钥
- `prompt/` 目录必须包含至少一个 `general_assistant.md` 文件
- `logs/` 目录需要有写入权限

### 🚢 步骤五：启动容器

所有准备工作完成，现在启动容器：

```bash
# 确保在项目目录下
cd /app/agent_client

# 启动容器（使用详细参数，便于理解）
docker run -d \
  --name agent-client \
  --restart unless-stopped \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/prompt:/app/prompt:ro \
  agent-client:latest

# 输出示例（容器ID）：
# 3f8a9b2c1d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d9e0f1
```

**参数详解**：
- `-d`：后台运行（detached模式）
- `--name agent-client`：给容器起个名字，方便管理
- `--restart unless-stopped`：容器退出后自动重启（除非手动停止）
- `-p 8080:8080`：端口映射，宿主机8080 → 容器8080
- `-v $(pwd)/config.yaml:/app/config.yaml:ro`：挂载配置文件（只读）
- `-v $(pwd)/logs:/app/logs`：挂载日志目录（可读写）
- `-v $(pwd)/prompt:/app/prompt:ro`：挂载prompt目录（只读）
- `agent-client:latest`：使用的镜像名称

### ✅ 步骤六：验证服务

容器启动后，验证服务是否正常运行：

```bash
# 1. 查看容器状态（应该是 Up）
docker ps | grep agent-client

# 输出示例：
# 3f8a9b2c1d5e   agent-client:latest   "./agent_client"   10 seconds ago   Up 8 seconds   0.0.0.0:8080->8080/tcp   agent-client

# 2. 查看容器启动日志（检查是否有错误）
docker logs agent-client

# 输出示例（正常情况）：
# 2025/10/20 10:40:00 [INFO] 配置加载成功
# 2025/10/20 10:40:00 [INFO] 日志系统初始化成功
# 2025/10/20 10:40:00 [INFO] 本地工具注册完成：26个工具
# 2025/10/20 10:40:00 [INFO] HTTP服务器启动在 0.0.0.0:8080

# 3. 健康检查
curl http://localhost:8080/health

# 输出示例：
# {"status":"ok","timestamp":"2025-10-20T10:40:30Z"}

# 4. 查看可用模型
curl http://localhost:8080/v1/models

# 输出示例：
# {"data":[{"id":"agent-local","object":"model","created":1697788800,"owned_by":"iflytek"}]}

# 5. 测试聊天功能（简单测试）
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [{"role": "user", "content": "你好"}],
    "stream": false
  }'

# 输出示例：
# {"choices":[{"message":{"role":"assistant","content":"你好！我是AI助手..."},...}]}
```

**如果看到上面的输出，恭喜！部署成功！** 🎉

### 🎊 步骤七：设置开机自启动（可选）

让服务在服务器重启后自动启动：

```bash
# 方法已经设置了：启动容器时使用了 --restart unless-stopped
# 验证重启策略
docker inspect agent-client | grep -A 3 RestartPolicy

# 输出示例：
# "RestartPolicy": {
#     "Name": "unless-stopped",
#     "MaximumRetryCount": 0
# },

# 确保Docker服务开机自启
sudo systemctl enable docker
```

### 🛠️ 常用管理命令

部署完成后，这些命令会经常用到：

```bash
# 查看容器状态
docker ps -a | grep agent-client

# 查看实时日志
docker logs -f agent-client

# 重启容器
docker restart agent-client

# 停止容器
docker stop agent-client

# 启动容器
docker start agent-client

# 删除容器（会丢失数据，谨慎！）
docker rm -f agent-client

# 进入容器调试
docker exec -it agent-client sh
```

### ❌ 常见问题解决

#### 问题1：容器启动失败，一直重启

**排查步骤**：

```bash
# 查看容器日志
docker logs agent-client

# 常见错误及解决方法：
# 错误1: "open /app/config.yaml: no such file or directory"
# 原因：配置文件不存在
# 解决：检查 config.yaml 是否在当前目录，路径是否正确

# 错误2: "permission denied"
# 原因：日志目录没有写入权限
# 解决：chmod 777 logs/

# 错误3: "API key is required"
# 原因：配置文件中API密钥未填写
# 解决：编辑 config.yaml，填入正确的API密钥
```

#### 问题2：端口被占用

```bash
# 检查端口占用
netstat -tulpn | grep 8080

# 或使用
lsof -i :8080

# 解决方法1：停止占用端口的程序
# 解决方法2：使用其他端口
docker run ... -p 9000:8080 ...  # 使用9000端口
```

#### 问题3：无法访问服务

```bash
# 检查防火墙
sudo firewall-cmd --list-ports

# 开放端口
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload

# 检查容器网络
docker inspect agent-client | grep IPAddress
```

#### 问题4：prompt文件缺失

```bash
# 容器日志显示：prompt file not found

# 解决：从机器A复制完整的prompt目录
# 或者手动创建所需的prompt文件
ls -la prompt/

# 至少需要 general_assistant.md
```

### 📋 完整命令清单（复制粘贴版）

如果你想快速部署，直接复制下面的命令块（记得修改配置）：

```bash
# === 机器B上的完整部署流程 ===

# 1. 创建目录结构
mkdir -p /app/agent_client/{logs,prompt}
cd /app/agent_client

# 2. 导入镜像（假设agent-client.tar已传输到当前目录）
docker load -i agent-client.tar

# 3. 创建配置文件（请修改API密钥！）
cat > config.yaml <<EOF
server:
  port: "8080"
  host: "0.0.0.0"
  model_name: "agent-local"

openai:
  api_key: "修改为你的真实密钥"
  base_url: "https://imodel.xfinfr.com/api/v1"
  model: "deepseek-v3-0324"
  max_rounds: 60

voicecloud:
  api_key: "修改为你的真实密钥"
  base_url: "https://ossptest.voicecloud.cn/imodel-api/api/v2/prompt"
  timeout: 30

tools:
  enabled_groups:
    - basic
    - resume
    - email
    - document
    - writing

logger:
  level: "INFO"
  dir: "./logs"
EOF

# 4. 设置日志目录权限
chmod 777 logs/

# 5. 启动容器
docker run -d \
  --name agent-client \
  --restart unless-stopped \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -v $(pwd)/prompt:/app/prompt:ro \
  agent-client:latest

# 6. 验证服务
sleep 3
docker ps | grep agent-client
curl http://localhost:8080/health

# 7. 查看日志（Ctrl+C 退出）
docker logs -f agent-client
```

### 🎓 总结

你已经学会了：
- ✅ 如何导出Docker镜像
- ✅ 如何传输镜像到另一台机器
- ✅ 如何导入并运行镜像
- ✅ 如何配置和验证服务
- ✅ 如何排查常见问题

**关键要点**：
1. **镜像迁移**：机器A用 `docker save`，机器B用 `docker load`
2. **配置准备**：必须有 `config.yaml`、`logs/`、`prompt/` 三样东西
3. **验证步骤**：启动后务必检查日志和健康接口
4. **权限问题**：logs 目录要有写入权限（`chmod 777`）

如果遇到问题，先查看 `docker logs agent-client` 日志！

---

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
# docker compose.yml
user: "${UID:-1000}:${GID:-1000}"
```

如果仍有权限问题，手动修复：
```bash
# 方式1：修改目录权限（推荐）
chmod -R 777 logs/

# 方式2：修改目录所有者
sudo chown -R $(id -u):$(id -g) logs/

# 方式3：以root用户运行（不推荐）
# 在docker compose.yml中注释掉 user 配置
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
WARN[0000] /data/agent_client/docker compose.yml: `version` is obsolete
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
docker compose build

# 重启服务
docker compose up -d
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

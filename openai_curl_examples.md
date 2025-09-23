# OpenAI兼容API测试命令

## 启动服务
```bash
go run .
```

## 基础API测试

### 1. 获取模型列表
```bash
curl http://localhost:8080/v1/models
```

### 2. 健康检查
```bash
curl http://localhost:8080/health
```

### 3. 查看API文档
```bash
curl http://localhost:8080/
```

## 聊天完成API测试

### 4. 非流式聊天完成
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {"role": "user", "content": "你好"}
    ]
  }'
```

### 5. 流式聊天完成
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {"role": "user", "content": "你好"}
    ],
    "stream": true
  }'
```

### 6. 测试本地工具 - 随机数生成
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {"role": "user", "content": "生成一个1到100之间的随机数"}
    ]
  }'
```

### 7. 测试本地工具 - 数学计算
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {"role": "user", "content": "计算25乘以4"}
    ]
  }'
```

### 8. 测试本地工具 - 字符串处理
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {"role": "user", "content": "把'Hello World'转换为大写"}
    ]
  }'
```

### 9. 测试本地工具 - 时间戳
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {"role": "user", "content": "获取当前时间戳"}
    ]
  }'
```

### 10. 测试System Prompt自动插入
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {"role": "user", "content": "你是谁？你有什么能力？"}
    ]
  }'
```

### 11. 多轮对话示例
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {"role": "user", "content": "生成一个随机数"},
      {"role": "assistant", "content": "我为您生成了随机数42"},
      {"role": "user", "content": "把这个数字乘以2"}
    ]
  }'
```

## Python OpenAI库使用示例

### 安装依赖
```bash
pip install openai
```

### 基础使用
```python
import openai

# 设置客户端
client = openai.OpenAI(
    base_url="http://localhost:8080/v1",
    api_key="dummy"  # 任意值
)

# 获取模型列表
models = client.models.list()
print(f"可用模型: {[model.id for model in models.data]}")

# 聊天完成
response = client.chat.completions.create(
    model="agent-local",
    messages=[
        {"role": "user", "content": "生成一个随机数"}
    ]
)
print(response.choices[0].message.content)

# 流式聊天
stream = client.chat.completions.create(
    model="agent-local",
    messages=[
        {"role": "user", "content": "你好"}
    ],
    stream=True
)

for chunk in stream:
    if chunk.choices[0].delta.content is not None:
        print(chunk.choices[0].delta.content, end="")
```

### 工具调用示例
```python
# 本服务会自动处理工具调用，无需显式定义tools
response = client.chat.completions.create(
    model="agent-local",
    messages=[
        {"role": "user", "content": "计算123加456"}
    ]
)
print(response.choices[0].message.content)
```

## 错误测试

### 12. 无效模型名称
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "invalid-model",
    "messages": [
      {"role": "user", "content": "test"}
    ]
  }'
```

### 13. 空消息列表
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": []
  }'
```

### 14. 无效JSON
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d 'invalid json'
```

### 15. 不支持的HTTP方法
```bash
curl -X DELETE http://localhost:8080/v1/chat/completions
```

## 性能测试

### 16. 并发请求测试
```bash
# 使用 gnu parallel (如果可用)
seq 10 | parallel -j5 curl -s -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model": "agent-local", "messages": [{"role": "user", "content": "test {}"}]}'
```

## 期望响应格式

### 模型列表响应
```json
{
  "object": "list",
  "data": [
    {
      "id": "agent-local",
      "object": "model",
      "created": 1640995200,
      "owned_by": "local"
    }
  ]
}
```

### 聊天完成响应
```json
{
  "id": "chatcmpl-123",
  "object": "chat.completion",
  "created": 1640995200,
  "model": "agent-local",
  "choices": [
    {
      "index": 0,
      "message": {
        "role": "assistant",
        "content": "AI的回复内容"
      },
      "finish_reason": "stop"
    }
  ],
  "usage": {
    "prompt_tokens": 100,
    "completion_tokens": 50,
    "total_tokens": 150
  }
}
```

### 流式响应格式
```
data: {"id":"chatcmpl-123","object":"chat.completion.chunk",...}

data: {"id":"chatcmpl-123","object":"chat.completion.chunk",...}

data: [DONE]
```

### 错误响应
```json
{
  "error": {
    "message": "错误描述",
    "type": "invalid_request_error"
  }
}
```

## 一键测试
```bash
# Python测试脚本
python test_openai_api.py
```
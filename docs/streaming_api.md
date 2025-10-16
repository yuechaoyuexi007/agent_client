# 流式接口文档

本文档详细描述 AI 智能代理服务器的流式聊天接口，包括协议规范、数据格式、解析方法和异常处理。

---

## 📋 目录

1. [接口概述](#接口概述)
2. [请求格式](#请求格式)
3. [流式响应协议](#流式响应协议)
4. [响应数据结构](#响应数据结构)
5. [工具调用流程](#工具调用流程)
6. [客户端解析指南](#客户端解析指南)
7. [注意事项](#注意事项)
8. [异常处理](#异常处理)
9. [完整示例](#完整示例)

---

## 接口概述

### 基本信息

- **接口路径**: `/v1/chat/completions`
- **请求方法**: `POST`
- **Content-Type**: `application/json`
- **响应格式**: `text/event-stream` (Server-Sent Events)
- **OpenAI 兼容**: 完全兼容 OpenAI Chat Completion API

### 特性支持

- ✅ 流式文本输出
- ✅ 工具调用（本地工具 + MCP 工具）
- ✅ 并发工具执行
- ✅ 工具流式输出
- ✅ 工具元数据标识（用于并发工具数据分离）

---

## 请求格式

### 基本请求结构

```json
{
  "model": "agent-local",
  "messages": [
    {
      "role": "user",
      "content": "你的问题或请求"
    }
  ],
  "stream": true,
  "is_tool_show": true,
  "reasoning": false
}
```

### 请求参数说明

| 参数 | 类型 | 必需 | 说明 |
|------|------|------|------|
| `model` | string | 是 | 模型名称，固定值 "agent-local" |
| `messages` | array | 是 | 对话消息列表，支持多轮对话 |
| `stream` | boolean | 是 | **必须为 true** 以启用流式响应 |
| `is_tool_show` | boolean | 否 | 是否显示工具调用过程信息，默认 false |
| `reasoning` | boolean | 否 | 是否启用深度思考模型（第一轮使用deepseek-r1-pub），默认 false |
| `temperature` | float | 否 | 采样温度 (0-2)，默认由后端 LLM 决定 |
| `max_tokens` | integer | 否 | 最大生成 token 数 |

### 消息格式

```json
{
  "role": "user",      // 角色: user | assistant | system
  "content": "文本内容"
}
```

---

## 流式响应协议

### Server-Sent Events (SSE) 格式

服务端使用 SSE 协议推送流式数据，每条消息格式为：

```
data: {JSON 数据}\n\n
```

### 响应头

```
Content-Type: text/event-stream
Cache-Control: no-cache
Connection: keep-alive
```

### 数据流结构

1. **流式数据块**: 持续推送 `data: {...}` 消息
2. **结束标记**: 最后推送 `data: [DONE]`

### 示例数据流

```
data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1234567890,"model":"agent-local","choices":[{"index":0,"delta":{"role":"assistant","content":"你好"},"finish_reason":null}]}

data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1234567890,"model":"agent-local","choices":[{"index":0,"delta":{"content":"！"},"finish_reason":null}]}

data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1234567890,"model":"agent-local","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}

data: [DONE]
```

---

## 响应数据结构

### 基本响应对象

```json
{
  "id": "chatcmpl-1234567890123456",
  "object": "chat.completion.chunk",
  "created": 1234567890,
  "model": "agent-local",
  "choices": [
    {
      "index": 0,
      "delta": {
        "role": "assistant",
        "content": "流式文本内容"
      },
      "finish_reason": null
    }
  ]
}
```

### 字段说明

#### 顶层字段

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string | 响应唯一标识符 |
| `object` | string | 固定值 "chat.completion.chunk" |
| `created` | integer | Unix 时间戳 |
| `model` | string | 模型名称 |
| `choices` | array | 响应选项数组，通常只有一个元素 |

#### Choice 对象

| 字段 | 类型 | 说明 |
|------|------|------|
| `index` | integer | 选项索引，通常为 0 |
| `delta` | object | 增量内容对象 |
| `finish_reason` | string\|null | 结束原因: `null`(继续) \| `"stop"`(正常结束) \| `"tool_calls"`(工具调用,不用管) |

#### Delta 对象

| 字段 | 类型 | 说明 |
|------|------|------|
| `role` | string | 数据来源角色标识：<br>- `"assistant"`: 模型生成的内容（包括普通对话和reasoning）<br>- `"tool"`: 工具执行的输出（流式进度或结果） |
| `content` | string | 增量文本内容，可能包含特殊标识：<br>- `<tool-start>`: 工具开始执行<br>- `<tool-end>`: 工具执行结束 |
| `tool_calls` | array | 工具调用信息（仅在模型返回完整的工具调用列表后会返回给服务端，但是实际上不用） |

#### 工具元数据字段（扩展,在Choice对象下，仅在发生工具调用的情况下存在）

**用途**: 在并发工具执行场景下，用于识别和分离不同工具的流式数据。

| 字段 | 类型 | 说明 |
|------|------|------|
| `tool_execution_id` | string | 工具执行批次 ID，同一批并发工具共享 |
| `tool_call_id` | string | 工具调用唯一 ID，每个工具实例独有 |
| `tool_name` | string | 工具名称 |
| `is_tool_data` | boolean | 标识该 chunk 是否为工具执行数据 |

**重要说明**:
- 这些字段使用 `omitempty` 标签，**仅在工具执行时出现**
- 普通问答场景下不会包含这些字段
- 客户端可选择性使用这些字段，向后兼容

---

## 工具调用流程

### 1. 工具调用声明阶段

模型决定调用工具时，根据 is_tool_show 参数的不同，响应格式也不同：

#### 当is_tool_show=true 时（显示工具调用过程）

工具信息通过 delta.content 流式传递，格式化为易读文本：
```json
// Chunk 1: 工具名称
{
  "choices": [{
    "delta": {
      "content": "🔧 调用工具: text_polish\n"
    },
    "finish_reason": null,
    "tool_call_id": "call_111",
  }]
}

// Chunk 2-N: 工具参数（可能分多个 chunk）
{
  "choices": [{
    "delta": {
      "content": "{\"input\":"
    },
    "finish_reason": null,
    "tool_call_id": "call_111",
  }]
}

{
  "choices": [{
    "delta": {
      "content": " \"今天天气很好\"}"
    },
    "tool_call_id": "call_111",
    "finish_reason": null
  }]
}

// 最后一个 chunk: 完整工具调用信息 这个目前没有解析，没啥用，只是还没删
{
  "choices": [{
    "delta": {
      "tool_calls": [
        {
          "index": 0,
          "id": "call_abc123",
          "type": "function",
          "function": {
            "name": "text_polish",
            "arguments": "{\"input\": \"今天天气很好\"}"
          }
        }
      ]
    },
    "finish_reason": "tool_calls"
  }]
}
```

**特点**：
- 工具名称和参数先通过 content 字段流式展示（用户友好）
- 最后发送完整的 tool_calls 数组（供程序处理,其实没用上，但是还没删）

#### 当is_tool_show=false 时（不显示工具调用过程）
直接发送完整的工具调用信息（没用上），不经过 content 流式传递：
```json
{
  "choices": [{
    "delta": {
      "tool_calls": [
        {
          "index": 0,
          "id": "call_abc123",
          "type": "function",
          "function": {
            "name": "text_polish",
            "arguments": "{\"input\": \"今天天气很好\"}"
          }
        }
      ]
    },
    "finish_reason": "tool_calls"
  }]
}
```
**特点**：
- 仅发送 tool_calls，不产生额外的 content 流
- 适合不需要向用户展示工具调用过程的场景

### 2. 工具执行阶段

工具执行包含三个阶段，每个阶段都有明确的标识：

#### 阶段1：工具开始执行

```json
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "<tool-start>"
    },
    "finish_reason": null,
    "tool_call_id": "call_abc123",
    "tool_name": "text_polish",
    "tool_execution_id": "exec-uuid-123",
    "is_tool_data": true
  }]
}
```

#### 阶段2：工具流式输出

```json
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "工具执行的流式输出内容"
    },
    "finish_reason": null,
    "tool_call_id": "call_abc123",
    "tool_name": "text_polish",
    "tool_execution_id": "exec-uuid-123",
    "is_tool_data": true
  }]
}
```

#### 阶段3：工具执行结束

```json
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "<tool-end>"
    },
    "finish_reason": null,
    "tool_call_id": "call_abc123",
    "tool_name": "text_polish",
    "tool_execution_id": "exec-uuid-123",
    "is_tool_data": true
  }]
}
```

**注意**：
- `<tool-end>` 的 chunk 还包含状态码信息（顶层字段，不在choices内）：
  - `code: 0` 表示工具执行成功
  - `code: 1` 表示工具执行失败

**关键点**:
- `role: "tool"` 明确标识这是工具相关数据（区别于模型的 `role: "assistant"`）
- `is_tool_data: true` 标识这是工具执行产生的数据
- `tool_call_id` 用于关联到具体的工具调用
- `<tool-start>` 和 `<tool-end>` 标记工具的生命周期
- 工具输出通过 `delta.content` 字段流式传输

### 3. 并发工具执行

当多个工具同时执行时，每个工具独立发送生命周期标识和输出：

```json
// 工具 1 开始
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "<tool-start>"
    },
    "tool_execution_id": "exec-123",
    "tool_call_id": "call_abc",
    "tool_name": "text_polish",
    "is_tool_data": true
  }]
}

// 工具 2 开始（可能同时或稍后）
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "<tool-start>"
    },
    "tool_execution_id": "exec-123",
    "tool_call_id": "call_def",
    "tool_name": "text_expand",
    "is_tool_data": true
  }]
}

// 工具 1 的流式输出
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "工具1的输出"
    },
    "tool_execution_id": "exec-123",
    "tool_call_id": "call_abc",
    "tool_name": "text_polish",
    "is_tool_data": true
  }]
}

// 工具 2 的流式输出（交错出现）
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "工具2的输出"
    },
    "tool_execution_id": "exec-123",
    "tool_call_id": "call_def",
    "tool_name": "text_expand",
    "is_tool_data": true
  }]
}

// 工具 1 结束
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "<tool-end>"
    },
    "tool_execution_id": "exec-123",
    "tool_call_id": "call_abc",
    "tool_name": "text_polish",
    "is_tool_data": true
  }]
}

// 工具 2 结束
{
  "choices": [{
    "delta": {
      "role": "tool",
      "content": "<tool-end>"
    },
    "tool_execution_id": "exec-123",
    "tool_call_id": "call_def",
    "tool_name": "text_expand",
    "is_tool_data": true
  }]
}
```

**识别策略**:
- 相同 `tool_execution_id` = 同一批并发工具
- 不同 `tool_call_id` = 不同的工具实例
- 通过 `tool_call_id` 唯一标识并分离数据流
- 每个工具的 `<tool-start>` 和 `<tool-end>` 配对，中间是该工具的输出
- 客户端可以为每个 `tool_call_id` 创建独立的UI组件或进度条

### 4. 最终响应阶段
工具执行完成后，模型生成最终回复(这个部分现在是人工中止，就拿最终工具的返回作为最终结果)：
```json
{
  "choices": [{
    "delta": {
      "content": "根据工具结果生成的最终回复"
    },
    "finish_reason": null
  }]
}
```

## 客户端解析指南

### Python 示例

#### 基本流式接收

```python
import requests
import json

response = requests.post(
    "http://localhost:8080/v1/chat/completions",
    json={
        "model": "agent-local",
        "messages": [{"role": "user", "content": "你好"}],
        "stream": True
    },
    stream=True  # 重要：启用流式接收
)

for line in response.iter_lines():
    if not line:
        continue

    # 解码行
    line_str = line.decode('utf-8')

    # 检查是否为数据行
    if not line_str.startswith('data: '):
        continue

    # 提取 JSON 数据
    data = line_str[6:]  # 移除 "data: " 前缀

    # 检查结束标记
    if data == '[DONE]':
        print("\n流式响应结束")
        break

    # 解析 JSON
    try:
        chunk = json.loads(data)

        # 提取内容
        if 'choices' in chunk and len(chunk['choices']) > 0:
            choice = chunk['choices'][0]

            # 获取增量内容
            if 'delta' in choice and 'content' in choice['delta']:
                content = choice['delta']['content']
                print(content, end='', flush=True)

    except json.JSONDecodeError as e:
        print(f"JSON 解析错误: {e}")
```

#### 处理工具调用

```python
current_tools = {}  # tool_call_id -> tool_name

for line in response.iter_lines():
    if not line:
        continue

    line_str = line.decode('utf-8')
    if not line_str.startswith('data: '):
        continue

    data = line_str[6:]
    if data == '[DONE]':
        break

    try:
        chunk = json.loads(data)
        choice = chunk['choices'][0]

        # 处理内容（可能是普通文本、工具调用过程信息或工具执行输出）
        if 'delta' in choice and 'content' in choice['delta']:
            content = choice['delta']['content']

            # 检查是否为工具执行输出
            is_tool_data = choice.get('is_tool_data', False)
            tool_call_id = choice.get('tool_call_id', '')
            tool_name = choice.get('tool_name', '')

            if is_tool_data and tool_call_id:
                # 工具执行输出（带工具元数据）
                print(f"[{tool_name}] {content}", end='', flush=True)
            else:
                # 普通文本或工具调用过程信息（is_tool_show=true 时）
                # 例如："🔧 调用工具: xxx\n" 或工具参数字符串
                print(content, end='', flush=True)

        # 处理完整的工具调用信息（最后发送）
        if 'delta' in choice and 'tool_calls' in choice['delta']:
            for tool_call in choice['delta']['tool_calls']:
                tool_id = tool_call.get('id')
                tool_name = tool_call.get('function', {}).get('name')
                arguments = tool_call.get('function', {}).get('arguments', '')

                # 记录工具信息
                if tool_name and tool_id:
                    current_tools[tool_id] = {
                        'name': tool_name,
                        'arguments': arguments  # 这里是完整的参数
                    }
                    print(f"\n[工具调用确认] {tool_name} (ID: {tool_id})")
                    print(f"  参数: {arguments}")

        # 检查完成原因
        if choice.get('finish_reason'):
            reason = choice['finish_reason']
            if reason == 'tool_calls':
                print("\n[开始执行工具...]")
            elif reason == 'stop':
                print("\n[响应完成]")

    except json.JSONDecodeError as e:
        print(f"JSON 解析错误: {e}")
```

**说明**：
- 当 `is_tool_show=true` 时，会先收到工具名称和参数的 `content` 流，然后收到完整的 `tool_calls`
- 当 `is_tool_show=false` 时，只会收到完整的 `tool_calls`
- `tool_calls` 中的 `arguments` 已经是完整的 JSON 字符串，无需累积

#### 并发工具数据分离

```python
tool_outputs = {}  # tool_call_id -> list of content chunks

for line in response.iter_lines():
    # ... 省略前面的解析代码 ...

    chunk = json.loads(data)
    choice = chunk['choices'][0]

    # 提取工具元数据
    tool_call_id = choice.get('tool_call_id', '')
    tool_name = choice.get('tool_name', '')
    is_tool_data = choice.get('is_tool_data', False)

    # 处理工具输出
    if 'delta' in choice and 'content' in choice['delta']:
        content = choice['delta']['content']

        if is_tool_data and tool_call_id:
            # 按 tool_call_id 分组存储
            if tool_call_id not in tool_outputs:
                tool_outputs[tool_call_id] = {
                    'name': tool_name,
                    'chunks': []
                }
            tool_outputs[tool_call_id]['chunks'].append(content)

# 最后合并每个工具的输出
for tool_id, data in tool_outputs.items():
    full_output = ''.join(data['chunks'])
    print(f"\n工具 {data['name']} 的完整输出:")
    print(full_output)
```


### cURL 示例

```bash
curl -N -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [{"role": "user", "content": "你好"}],
    "stream": true
  }'
```

**注意**: `-N` 参数禁用缓冲，确保实时输出。

---

## 注意事项

### 1. 流式接收配置

**必须启用流式模式**:
- HTTP 客户端必须设置 `stream=True` 或类似选项
- 不要等待完整响应再处理，应逐行/逐块处理

**Python**:
```python
response = requests.post(url, json=data, stream=True)  # stream=True 必需
```


### 2. 数据解析顺序

流式数据到达顺序：
1. 第一个 chunk: `delta.role = "assistant"`
2. 后续 chunk: `delta.content` 持续流式传输
3. 工具调用 chunk: `delta.content` 可能分多次
4. 工具执行 chunk: `delta.content` + 工具元数据
5. 最终 chunk: `finish_reason = stop`
6. 结束标记: `data: [DONE]` 结束整个流

### 3. `is_tool_show` 参数的影响

**重要**：`is_tool_show` 参数会显著影响工具调用信息的传递方式：

**当 `is_tool_show=true` 时**：
- 工具名称通过 `delta.content` 传递格式化字符串：`"🔧 调用工具: xxx\n"`
- 工具参数通过 `delta.content` 流式传递（JSON 字符串，可能分多个 chunk）
- 最后发送完整的 `delta.tool_calls` 数组（包含所有工具调用信息）
- 用户可以实时看到工具调用过程

**当 `is_tool_show=false` 时**：
- 不产生工具名称和参数的 `content` 流
- 直接发送 `delta.tool_calls` 数组
- 用户看不到工具调用过程，仅看到最终结果

**客户端解析策略**：
```python
# 处理 content（可能是普通文本、工具名称或工具参数）
if 'delta' in choice and 'content' in choice['delta']:
    content = choice['delta']['content']
    # 根据 is_tool_data 判断是否为工具执行输出
    if choice.get('is_tool_data'):
        # 工具执行输出
        pass
    else:
        # 普通文本或工具调用过程信息（当 is_tool_show=true）
        print(content, end='', flush=True)

# 处理 tool_calls（完整工具调用信息）
if 'delta' in choice and 'tool_calls' in choice['delta']:
    # 这是完整的工具调用信息，用于后续处理
    pass
```

### 4. 工具参数的完整性

**重要说明**：工具参数的处理取决于其传递方式：

#### `delta.tool_calls` 中的参数（供程序使用,但是现在没用它）
当收到 `delta.tool_calls` 时，其中的 `arguments` **已经是完整的 JSON 字符串**，可直接解析使用：

```python
# 正确做法
if 'delta' in choice and 'tool_calls' in choice['delta']:
    for tool_call in choice['delta']['tool_calls']:
        arguments = tool_call['function']['arguments']  # 完整参数
        args_dict = json.loads(arguments)  # 直接解析
```

#### `delta.content` 中的参数流（仅用于展示，传递给服务端）
当 `is_tool_show=true` 时，工具参数会通过 `content` 字段流式传递（用于向用户展示），这些参数**可能分多个 chunk**：

```python
# 仅用于展示，不用于程序处理
if 'delta' in choice and 'content' in choice['delta']:
    content = choice['delta']['content']
    if not choice.get('is_tool_data'):  # 不是工具执行输出
        # 可能是工具参数流（当 is_tool_show=true）
        # 直接输出展示即可，无需累积
        print(content, end='', flush=True)
```

**最佳实践**：
- 用于程序处理：使用 `delta.tool_calls` 中的完整参数
- 用于用户展示：直接输出 `delta.content` 中的流式内容

### 5. 并发工具处理

多个工具同时执行时：
- 工具输出可能**交错到达**
- 必须通过 `tool_call_id` 分组
- 相同 `tool_call_id` 的 chunk 属于同一工具

### 6. 异常和边界情况

#### 空行处理
SSE 规范中，空行用于分隔消息，应跳过：
```python
if not line or not line.strip():
    continue
```

#### 非数据行
某些 SSE 实现可能发送注释行（`:comment`），应过滤：
```python
if not line.startswith('data: '):
    continue
```


### 7. 超时设置

流式响应可能持续较长时间（特别是工具执行），建议设置合理的超时：

```python
response = requests.post(
    url,
    json=data,
    stream=True,
    timeout=(5, 300)  # (连接超时, 读取超时)秒
)
```

### 8. 字符编码

始终使用 UTF-8 解码：
```python
line_str = line.decode('utf-8')
```

### 9. 工具元数据的可选性

工具元数据字段（`tool_execution_id` 等）是**可选**的：
- 仅在需要区分并发工具时使用
- 简单场景可忽略这些字段
- 确保向后兼容性

---

## 异常处理



### 5. 工具执行失败

**标识**: 服务端会在 `delta.content` 中返回错误信息

**处理方式**:
```python
if 'error' in chunk or 'Error' in content:
    print(f"工具执行错误: {content}")
    # 记录错误，但继续处理后续响应
```


---

## 完整示例

### Python 完整客户端

```python
#!/usr/bin/env python3
"""
完整的流式聊天客户端示例
支持工具调用、并发工具处理、错误处理
"""

import requests
import json
from typing import Dict, List

class StreamingChatClient:
    def __init__(self, base_url="http://localhost:8080"):
        self.base_url = base_url
        self.endpoint = f"{base_url}/v1/chat/completions"

    def chat(self, message: str, show_tools: bool = True):
        """
        发送流式聊天请求

        Args:
            message: 用户消息
            show_tools: 是否显示工具调用过程
        """
        payload = {
            "model": "agent-local",
            "messages": [{"role": "user", "content": message}],
            "stream": True,
            "is_tool_show": show_tools
        }

        try:
            response = requests.post(
                self.endpoint,
                json=payload,
                stream=True,
                timeout=(5, 300)  # 连接超时5秒，读取超时300秒
            )

            # 检查 HTTP 状态
            if response.status_code != 200:
                self._handle_error(response)
                return

            # 处理流式响应
            self._process_stream(response)

        except requests.exceptions.Timeout:
            print("\n❌ 请求超时")
        except requests.exceptions.ConnectionError as e:
            print(f"\n❌ 连接错误: {e}")
        except Exception as e:
            print(f"\n❌ 未知错误: {e}")

    def _handle_error(self, response):
        """处理错误响应"""
        try:
            error = response.json()
            message = error.get('error', {}).get('message', '未知错误')
            print(f"❌ API 错误: {message}")
        except:
            print(f"❌ HTTP 错误: {response.status_code}")

    def _process_stream(self, response):
        """处理流式响应"""
        # 状态跟踪
        current_tools = {}  # tool_call_id -> tool_name
        tool_arguments = {}  # tool_call_id -> accumulated arguments
        tool_outputs = {}  # tool_call_id -> list of content chunks

        print("🤖 助手: ", end='', flush=True)

        try:
            for line in response.iter_lines():
                if not line:
                    continue

                # 解码
                try:
                    line_str = line.decode('utf-8')
                except UnicodeDecodeError:
                    continue

                # 检查数据行
                if not line_str.startswith('data: '):
                    continue

                # 提取数据
                data = line_str[6:]

                # 检查结束标记
                if data == '[DONE]':
                    break

                # 解析 JSON
                try:
                    chunk = json.loads(data)
                except json.JSONDecodeError as e:
                    print(f"\n⚠️  JSON 解析错误: {e}")
                    continue

                # 处理 chunk
                self._process_chunk(
                    chunk,
                    current_tools,
                    tool_arguments,
                    tool_outputs
                )

        except requests.exceptions.ChunkedEncodingError:
            print("\n⚠️  连接中断")

        print("\n")  # 换行

        # 显示工具输出汇总（可选）
        if tool_outputs:
            print("\n📊 工具执行汇总:")
            for tool_id, data in tool_outputs.items():
                output = ''.join(data['chunks'])
                print(f"  [{data['name']}] {len(output)} 字符")

    def _process_chunk(
        self,
        chunk: dict,
        current_tools: Dict[str, str],
        tool_arguments: Dict[str, str],
        tool_outputs: Dict[str, dict]
    ):
        """处理单个 chunk"""
        if 'choices' not in chunk or len(chunk['choices']) == 0:
            return

        choice = chunk['choices'][0]

        # 提取工具元数据
        tool_call_id = choice.get('tool_call_id', '')
        tool_name = choice.get('tool_name', '')
        is_tool_data = choice.get('is_tool_data', False)

        # 处理工具调用声明,这个部分是工具声明结束之后才会接到这个chunk，这个解析没啥用
        if 'delta' in choice and 'tool_calls' in choice['delta']:
            self._process_tool_calls(
                choice['delta']['tool_calls'],
                current_tools,
                tool_arguments
            )

        # 处理内容输出
        if 'delta' in choice and 'content' in choice['delta']:
            content = choice['delta']['content']

            # 区分工具输出和普通输出
            if is_tool_data and tool_call_id:
                # 工具输出
                if tool_call_id not in tool_outputs:
                    tool_outputs[tool_call_id] = {
                        'name': tool_name,
                        'chunks': []
                    }
                tool_outputs[tool_call_id]['chunks'].append(content)
                print(f"[{tool_name}:{content}]", end='', flush=True)
            else:
                # 普通输出
                print(content, end='', flush=True)

        # 处理完成原因
        if choice.get('finish_reason'):
            reason = choice['finish_reason']
            if reason == 'tool_calls':
                print("\n⚙️  [工具调用]", end='', flush=True)

    def _process_tool_calls(
        self,
        tool_calls: List[dict],
        current_tools: Dict[str, str],
        tool_arguments: Dict[str, str]
    ):
        """处理工具调用"""
        for tool_call in tool_calls:
            tool_id = tool_call.get('id')
            tool_name = tool_call.get('function', {}).get('name')
            arguments = tool_call.get('function', {}).get('arguments', '')

            # 记录新工具
            if tool_name and tool_id:
                if tool_id not in current_tools:
                    current_tools[tool_id] = tool_name
                    tool_arguments[tool_id] = ''
                    print(f"\n🔧 调用工具: {tool_name}", end='', flush=True)

            # 累积参数
            if arguments and tool_id:
                tool_arguments[tool_id] += arguments

# 使用示例
if __name__ == "__main__":
    client = StreamingChatClient()

    # 简单问答
    # client.chat("你好，请介绍一下你自己")

    # 工具调用
    # client.chat("请帮我续写这段文字：今天天气很好")

    # # 并发工具调用
    client.chat("请同时帮我：1. 续写'今天很开心' 2. 扩写'人工智能'")
```

---

## 总结

### 关键要点

1. **流式协议**: 使用 Server-Sent Events (SSE)，数据格式为 `data: {JSON}\n\n`
2. **必须启用流式**: 客户端必须设置 `stream=True` 并逐行/逐块处理
3. **工具参数累积**: 工具参数可能分多个 chunk 传输，需要累积
4. **并发工具分离**: 使用 `tool_call_id` 唯一标识和分离并发工具的输出
5. **错误处理**: 妥善处理 JSON 解析错误、连接中断、超时等异常
6. **工具元数据**: 可选字段，仅在需要时使用，不影响向后兼容

### 最佳实践

- ✅ 使用异常处理包裹流式接收代码
- ✅ 设置合理的超时时间
- ✅ 累积工具参数而非单次读取
- ✅ 通过 `tool_call_id` 分组并发工具输出
- ✅ 处理空行、非数据行等边界情况
- ✅ 使用 UTF-8 解码所有数据
- ✅ 检查 `finish_reason` 判断响应状态

---

## 附录

### 常见问题

**Q: 为什么接收不到流式数据？**
- 确保请求中 `"stream": true`
- 确保客户端启用流式模式（如 `stream=True`）
- 检查是否使用了代理或缓冲中间件

**Q: 工具参数不完整怎么办？**
- 工具参数可能分多个 chunk，必须累积后再解析
- 在 `finish_reason == "tool_calls"` 时再完整解析参数

**Q: 如何区分并发工具的输出？**
- 检查 `is_tool_data` 字段判断是否为工具输出
- 使用 `tool_call_id` 分组不同工具的输出
- 相同 `tool_call_id` 的 chunk 属于同一工具

**Q: 连接经常中断怎么办？**
- 检查网络连接
- 增加超时时间
- 实现重试机制
- 检查服务端日志

**Q: 工具元数据字段有时存在有时不存在？**
- 这是正常的，这些字段使用 `omitempty` 标签
- 仅在工具执行时出现
- 客户端应使用 `.get()` 方法安全获取

### 参考链接

- OpenAI API 文档: https://platform.openai.com/docs/api-reference/chat
- Server-Sent Events 规范: https://html.spec.whatwg.org/multipage/server-sent-events.html
- 项目源码: `internal/server/openai_server.go`

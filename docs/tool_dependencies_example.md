# 工具依赖链示例

本文档展示了三个相互依赖的工具，用于演示工具间的数据流转。

## 工具概述

### 工具一：`tool_step1_get_user_info`
**功能**: 获取用户基础信息，作为后续工具的输入

**参数**:
- `name` (string, 必需): 用户姓名
- `age` (integer, 必需): 用户年龄

**返回**:
```json
{
  "user_id": "USER_张三_25_123",
  "name": "张三",
  "age": 25,
  "timestamp": 1234567890
}
```

**关键输出**: `user_id` - 用于后续工具

---

### 工具二：`tool_step2_process_info`
**功能**: 处理用户信息，生成个性化问候语

**依赖**: 需要工具一的 `user_id`

**参数**:
- `user_id` (string, 必需): 从 `tool_step1_get_user_info` 获取的用户ID
- `greeting_style` (string, 可选): 问候风格
  - `formal`: 正式风格
  - `casual`: 随意风格
  - `friendly`: 友好风格（默认）

**返回**:
```json
{
  "user_id": "USER_张三_25_123",
  "greeting": "你好呀，USER_张三_25_123 朋友！",
  "greeting_style": "friendly",
  "processed_at": 1234567890
}
```

**关键输出**: `greeting` - 用于工具三

---

### 工具三：`tool_step3_combine_results`
**功能**: 组合前面两个工具的结果，生成完整的用户报告

**依赖**: 需要工具一的 `user_id` 和工具二的 `greeting`

**参数**:
- `user_id` (string, 必需): 从 `tool_step1_get_user_info` 获取的用户ID
- `greeting` (string, 必需): 从 `tool_step2_process_info` 获取的问候语
- `include_timestamp` (boolean, 可选): 是否包含时间戳，默认为 true

**返回**:
```json
{
  "user_id": "USER_张三_25_123",
  "greeting": "你好呀，USER_张三_25_123 朋友！",
  "full_report": "===== 用户报告 =====\n用户ID: USER_张三_25_123\n问候语: 你好呀，USER_张三_25_123 朋友！\n生成时间: 2025-09-29 17:30:00\n===================\n此报告综合了用户基础信息和个性化问候语",
  "include_timestamp": true,
  "generated_at": 1234567890
}
```

---

## 依赖关系图

```
用户输入: name, age
    ↓
[工具一: tool_step1_get_user_info]
    ↓
输出: user_id, name, age, timestamp
    ↓
    ├─→ [工具二: tool_step2_process_info]
    │       参数: user_id, greeting_style
    │       输出: greeting
    │       ↓
    └───→ [工具三: tool_step3_combine_results]
            参数: user_id (来自工具一), greeting (来自工具二)
            输出: full_report
```

## 使用示例

### 示例1: 完整的工具链调用

**用户请求**:
```
我是张三，25岁，帮我生成一个友好风格的用户报告
```

**AI执行流程**:
1. 调用 `tool_step1_get_user_info`
   ```json
   {
     "name": "张三",
     "age": 25
   }
   ```
   得到: `user_id = "USER_张三_25_123"`

2. 调用 `tool_step2_process_info`
   ```json
   {
     "user_id": "USER_张三_25_123",
     "greeting_style": "friendly"
   }
   ```
   得到: `greeting = "你好呀，USER_张三_25_123 朋友！"`

3. 调用 `tool_step3_combine_results`
   ```json
   {
     "user_id": "USER_张三_25_123",
     "greeting": "你好呀，USER_张三_25_123 朋友！",
     "include_timestamp": true
   }
   ```
   得到完整报告

**最终输出**:
```
===== 用户报告 =====
用户ID: USER_张三_25_123
问候语: 你好呀，USER_张三_25_123 朋友！
生成时间: 2025-09-29 17:30:00
===================
此报告综合了用户基础信息和个性化问候语
```

---

### 示例2: 正式风格

**用户请求**:
```
我叫李四，30岁，生成正式风格的报告
```

**执行结果**:
```
===== 用户报告 =====
用户ID: USER_李四_30_456
问候语: 尊敬的用户 USER_李四_30_456，您好！
生成时间: 2025-09-29 17:31:00
===================
此报告综合了用户基础信息和个性化问候语
```

---

### 示例3: 随意风格

**用户请求**:
```
王五，28岁，随意风格
```

**执行结果**:
```
===== 用户报告 =====
用户ID: USER_王五_28_789
问候语: 嗨 USER_王五_28_789！
生成时间: 2025-09-29 17:32:00
===================
此报告综合了用户基础信息和个性化问候语
```

---

## 测试方法

### 使用测试脚本
```bash
# 确保服务器运行
./agent_client

# 在另一个终端运行测试
python tests/test_tool_dependencies.py
```

### 使用curl测试
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {
        "role": "user",
        "content": "我是张三，25岁，帮我生成友好风格的用户报告"
      }
    ],
    "stream": true,
    "is_tool_show": true
  }'
```

### 使用Python测试
```python
from openai import OpenAI

client = OpenAI(
    base_url="http://localhost:8080/v1",
    api_key="dummy-key"
)

response = client.chat.completions.create(
    model="agent-local",
    messages=[
        {
            "role": "user",
            "content": "我是张三，25岁，帮我生成友好风格的用户报告"
        }
    ],
    stream=True
)

for chunk in response:
    if chunk.choices[0].delta.content:
        print(chunk.choices[0].delta.content, end='', flush=True)
```

---

## 技术要点

### 1. 工具间数据传递
- 工具一生成 `user_id`
- 工具二接收 `user_id`，生成 `greeting`
- 工具三接收 `user_id` 和 `greeting`，生成最终报告

### 2. AI的智能调度
- AI会自动理解工具间的依赖关系
- 按正确的顺序调用工具
- 传递正确的参数

### 3. 参数验证
- 每个工具都会验证必需参数
- 类型检查确保数据正确性
- 提供清晰的错误信息

### 4. 扩展性
这个模式可以扩展到更复杂的场景：
- 多个工具依赖同一个基础工具
- 工具链可以有多个分支
- 支持条件性工具调用

---

## 实现位置

工具定义和实现在 `internal/tools/local_tools.go`:
- 工具注册: 第420-489行
- 工具一实现: 第1342-1374行
- 工具二实现: 第1377-1418行
- 工具三实现: 第1421-1472行

---

## 注意事项

1. **user_id 的唯一性**: 基于姓名、年龄和时间戳生成，确保每次调用都是唯一的
2. **工具调用顺序**: AI会智能判断并按正确顺序调用
3. **错误处理**: 如果任何一个工具失败，整个链路会中断
4. **性能考虑**: 三个工具是串行执行的，总耗时是累加的

---

## 扩展建议

可以基于这个示例创建更复杂的工具依赖链：

1. **订单处理流程**
   - 工具1: 创建订单
   - 工具2: 计算价格（依赖订单ID）
   - 工具3: 处理支付（依赖订单ID和价格）
   - 工具4: 发送确认（依赖支付结果）

2. **数据分析流程**
   - 工具1: 获取数据
   - 工具2: 数据清洗（依赖原始数据）
   - 工具3: 数据分析（依赖清洗后的数据）
   - 工具4: 生成报告（依赖分析结果）

3. **多分支依赖**
   - 工具1: 基础数据
   - 工具2a: 分析路径A（依赖工具1）
   - 工具2b: 分析路径B（依赖工具1）
   - 工具3: 合并结果（依赖工具2a和2b）
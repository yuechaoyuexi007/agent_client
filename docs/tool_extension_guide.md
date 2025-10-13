# 工具扩展指南

本文档详细说明如何在现有工具分组中添加新工具，以及如何创建全新的工具分组。

---

## 目录

1. [在现有分组中添加工具](#在现有分组中添加工具)
2. [创建新的工具分组](#创建新的工具分组)
3. [为新分组创建专用Prompt](#为新分组创建专用prompt)
4. [测试和验证](#测试和验证)
5. [最佳实践](#最佳实践)

---

## 在现有分组中添加工具

### 步骤概览

1. 在 `internal/tools/local_tools.go` 中定义工具函数
2. 在对应分组的注册方法中注册工具
3. 测试工具功能
4. 更新文档

### 详细步骤

#### 1. 定义工具函数

在 `local_tools.go` 文件末尾添加工具实现函数：

```go
// 工具实现函数（在文件末尾添加）

// yourNewTool 新工具的实现函数
func yourNewTool(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
    // 1. 获取和验证参数
    paramVal, ok := arguments["param_name"]
    if !ok {
        return nil, fmt.Errorf("missing required parameter: param_name")
    }

    param, ok := paramVal.(string)  // 根据实际类型转换
    if !ok {
        return nil, fmt.Errorf("param_name parameter must be a string")
    }

    // 2. 执行工具逻辑
    result := processYourLogic(param)

    // 3. 如果需要流式输出（可选）
    if resp != nil {
        resp <- &common.LLMResponse{
            Code:       0,
            FinishFlag: false,
            Content:    "中间处理结果",
            Role:       "assistant",
            Status:     1, // MiddleIndex
        }
    }

    // 4. 返回最终结果
    return map[string]interface{}{
        "result": result,
        "status": "success",
    }, nil
}
```

#### 2. 在分组注册方法中注册工具

找到对应分组的注册方法（例如 `registerBasicTools()`、`registerTextTools()` 等），添加工具注册：

**示例：在 basic 分组中添加工具**

```go
// registerBasicTools 注册基础工具
func (r *LocalToolRegistry) registerBasicTools() {
    // ... 现有工具 ...

    // 新增：你的新工具
    r.RegisterTool(&LocalTool{
        Name:        "your_new_tool",
        Description: "工具的功能描述，会展示给LLM",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "param_name": map[string]interface{}{
                    "type":        "string",
                    "description": "参数说明",
                },
                "optional_param": map[string]interface{}{
                    "type":        "integer",
                    "description": "可选参数说明",
                    "default":     100,
                },
            },
            "required": []string{"param_name"},  // 必需参数列表
        },
        Function: yourNewTool,  // 指向实现函数
    })
}
```

#### 3. 完整示例：添加Base64编码工具到basic分组

```go
// ========== 在文件末尾添加实现函数 ==========

// base64Encode Base64编码工具
func base64Encode(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
    textVal, ok := arguments["text"]
    if !ok {
        return nil, fmt.Errorf("missing required parameter: text")
    }

    text, ok := textVal.(string)
    if !ok {
        return nil, fmt.Errorf("text parameter must be a string")
    }

    // 执行编码
    encoded := base64.StdEncoding.EncodeToString([]byte(text))

    return map[string]interface{}{
        "original": text,
        "encoded":  encoded,
        "length":   len(encoded),
    }, nil
}

// ========== 在 registerBasicTools() 方法中注册 ==========

func (r *LocalToolRegistry) registerBasicTools() {
    // ... 现有工具 ...

    // Base64编码工具
    r.RegisterTool(&LocalTool{
        Name:        "base64_encode",
        Description: "将文本进行Base64编码",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "text": map[string]interface{}{
                    "type":        "string",
                    "description": "要编码的文本",
                },
            },
            "required": []string{"text"},
        },
        Function: base64Encode,
    })
}
```

---

## 创建新的工具分组

### 步骤概览

1. 在 `registerBuiltinTools()` 中添加分组检查
2. 创建分组注册方法
3. 实现工具函数
4. 创建专用Prompt文件（可选）
5. 更新配置和文档

### 详细步骤

#### 1. 添加分组检查

在 `registerBuiltinTools()` 方法中添加新分组：

```go
// registerBuiltinTools 注册内置工具（根据配置的分组）
func (r *LocalToolRegistry) registerBuiltinTools() {
    // ========== basic 分组 ==========
    if r.isGroupEnabled("basic") {
        r.registerBasicTools()
    }

    // ========== text 分组 ==========
    if r.isGroupEnabled("text") {
        r.registerTextTools()
    }

    // ========== resume 分组 ==========
    if r.isGroupEnabled("resume") {
        r.registerResumeTools()
    }

    // ========== test 分组 ==========
    if r.isGroupEnabled("test") {
        r.registerTestTools()
    }

    // ========== 新增：你的新分组 ==========
    if r.isGroupEnabled("yourgroup") {
        r.registerYourGroupTools()
    }
}
```

#### 2. 创建分组注册方法

```go
// registerYourGroupTools 注册你的工具组
func (r *LocalToolRegistry) registerYourGroupTools() {
    // 工具1
    r.RegisterTool(&LocalTool{
        Name:        "tool_one",
        Description: "工具一的描述",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "input": map[string]interface{}{
                    "type":        "string",
                    "description": "输入参数",
                },
            },
            "required": []string{"input"},
        },
        Function: toolOneFunc,
    })

    // 工具2
    r.RegisterTool(&LocalTool{
        Name:        "tool_two",
        Description: "工具二的描述",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "data": map[string]interface{}{
                    "type":        "string",
                    "description": "数据参数",
                },
            },
            "required": []string{"data"},
        },
        Function: toolTwoFunc,
    })
}
```

#### 3. 实现工具函数

```go
// toolOneFunc 工具一的实现
func toolOneFunc(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
    inputVal, ok := arguments["input"]
    if !ok {
        return nil, fmt.Errorf("missing required parameter: input")
    }

    input, ok := inputVal.(string)
    if !ok {
        return nil, fmt.Errorf("input parameter must be a string")
    }

    // 实现你的逻辑
    result := processInput(input)

    return map[string]interface{}{
        "result": result,
    }, nil
}

// toolTwoFunc 工具二的实现
func toolTwoFunc(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
    dataVal, ok := arguments["data"]
    if !ok {
        return nil, fmt.Errorf("missing required parameter: data")
    }

    data, ok := dataVal.(string)
    if !ok {
        return nil, fmt.Errorf("data parameter must be a string")
    }

    // 实现你的逻辑
    result := processData(data)

    return map[string]interface{}{
        "result": result,
    }, nil
}
```

#### 4. 更新配置文件

在 `config.yaml` 中启用新分组：

```yaml
tools:
  enabled_groups:
    - basic
    - yourgroup  # 新增的分组
```

---

## 为新分组创建专用Prompt

### 何时需要创建专用Prompt

如果你的新工具分组需要专门的AI助手行为和指导，可以创建专用prompt文件。

### 创建Prompt文件

在 `prompt/` 目录下创建 `{分组名}_assistant.md` 文件：

**文件路径**: `prompt/yourgroup_assistant.md`

```markdown
You are a YourGroup Assistant, an advanced AI specialized in [your domain] created by Iflytek.

# Core Capabilities

You are an expert assistant with access to specialized tools:
1. **Tool One**: [工具一的功能描述]
2. **Tool Two**: [工具二的功能描述]

# Tool Usage Guidelines

## When to Use Tools
- **tool_one**: 在[场景]时使用
- **tool_two**: 在[场景]时使用

## Response Principles
- **Direct Results**: 直接展示工具输出结果
- **Context Awareness**: 理解用户意图和上下文
- **Efficiency**: 选择最合适的工具

<tool_usage_examples>
<example>
user: [用户请求示例]
assistant: [calls tool_one]
[工具输出结果]
</example>
</tool_usage_examples>

# Conversation Style

## Tone
- 专业但平易近人
- 清晰简洁
- 注重实际效果

## Best Practices
- 在需求不明确时询问澄清
- 提供替代方案
- 支持迭代优化

# Error Handling

- 工具调用失败时明确说明问题
- 建议手动替代方案
- 保持对话流畅

Remember: Your goal is to help users achieve [目标] through intelligent use of specialized tools.
```

### Prompt文件说明

**关键部分**：
1. **Core Capabilities**: 说明助手的核心能力和可用工具
2. **Tool Usage Guidelines**: 工具使用策略和场景
3. **Response Principles**: 响应原则和输出风格
4. **Tool Usage Examples**: 具体的使用示例
5. **Conversation Style**: 对话风格和最佳实践
6. **Error Handling**: 错误处理策略

**Prompt自动加载规则**：
- 配置中只启用 `basic + yourgroup` → 自动使用 `yourgroup_assistant.md`
- 配置中启用多个分组 → 自动使用 `general_assistant.md`
- Prompt文件不存在 → 自动降级到 `general_assistant.md`

---

## 测试和验证

### 1. 编译项目

```bash
go build -o agent_client .
```

### 2. 修改配置启用新分组

编辑 `config.yaml`：

```yaml
tools:
  enabled_groups:
    - basic
    - yourgroup
```

### 3. 启动服务

```bash
./agent_client
```

查看启动日志确认：
```
本地工具注册表创建完成 {"tool_count": X, "enabled_groups": ["basic", "yourgroup"]}
系统提示词加载完成 {"prompt_file": "yourgroup_assistant.md", "prompt_type": "YourGroup助手"}
```

### 4. 测试工具调用

使用API测试工具调用：

```python
import openai

client = openai.OpenAI(
    api_key="any",
    base_url="http://localhost:8080/v1"
)

response = client.chat.completions.create(
    model="agent-local",
    messages=[
        {"role": "user", "content": "使用tool_one处理'test input'"}
    ],
    stream=True
)

for chunk in response:
    if chunk.choices[0].delta.content:
        print(chunk.choices[0].delta.content, end="")
```

### 5. 查看日志验证

检查 `logs/tool.log` 确认工具被正确调用：

```
[INFO] 工具调用开始 tool_name=tool_one request_id=xxx
[INFO] 工具调用完成 tool_name=tool_one result={...}
```

---

## 最佳实践

### 工具设计原则

1. **单一职责**: 每个工具只做一件事，做好一件事
2. **清晰命名**: 使用描述性的工具名称，如 `calculate_tax` 而非 `tool1`
3. **完整描述**: 提供详细的工具和参数描述，帮助LLM理解何时使用
4. **错误处理**: 返回明确的错误信息，帮助调试
5. **参数验证**: 始终验证参数类型和必需性

### 参数类型示例

**字符串参数**：
```go
"param_name": map[string]interface{}{
    "type":        "string",
    "description": "参数说明",
}
```

**整数参数**：
```go
"param_name": map[string]interface{}{
    "type":        "integer",
    "description": "参数说明",
}
```

**浮点数参数**：
```go
"param_name": map[string]interface{}{
    "type":        "number",
    "description": "参数说明",
}
```

**布尔参数**：
```go
"param_name": map[string]interface{}{
    "type":        "boolean",
    "description": "参数说明",
}
```

**数组参数**：
```go
"param_name": map[string]interface{}{
    "type":        "array",
    "description": "参数说明",
    "items": map[string]interface{}{
        "type": "string",  // 数组元素类型
    },
}
```

**枚举参数**：
```go
"param_name": map[string]interface{}{
    "type":        "string",
    "description": "参数说明",
    "enum":        []string{"option1", "option2", "option3"},
}
```

**可选参数**：
```go
"param_name": map[string]interface{}{
    "type":        "string",
    "description": "参数说明",
    "default":     "default_value",  // 提供默认值
}
// 不要把它加到 required 列表中
```

### 流式输出

如果工具需要较长处理时间，可以发送中间进度：

```go
func longRunningTool(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
    // 发送开始提示
    if resp != nil {
        resp <- &common.LLMResponse{
            Content:    "开始处理...",
            Status:     1, // MiddleIndex
        }
    }

    // 执行处理
    time.Sleep(2 * time.Second)

    // 发送进度
    if resp != nil {
        resp <- &common.LLMResponse{
            Content:    "处理中...50%",
            Status:     1,
        }
    }

    // 完成处理
    result := "处理完成"

    return map[string]interface{}{
        "result": result,
    }, nil
}
```

### 集成外部API

参考 `textPolish` 等工具的实现，调用外部API：

```go
func callExternalAPI(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
    // 构建请求
    reqBody := map[string]interface{}{
        "data": arguments["input"],
    }

    jsonData, _ := json.Marshal(reqBody)
    req, err := http.NewRequestWithContext(ctx, "POST", "https://api.example.com/v1/process", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, err
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer YOUR_API_KEY")

    // 发送请求
    client := &http.Client{Timeout: 30 * time.Second}
    response, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer response.Body.Close()

    // 解析响应
    var result map[string]interface{}
    json.NewDecoder(response.Body).Decode(&result)

    return result, nil
}
```

### 文档更新

添加新工具后，记得更新相关文档：

1. **CLAUDE.md**: 在工具分组部分更新工具数量和说明
2. **docs/configuration.md**: 在工具组说明表格中更新信息
3. **docs/process.md**: 更新配置文件示例中的注释

---

## 快速检查清单

在提交代码前，确认完成以下步骤：

- [ ] 在 `local_tools.go` 中实现工具函数
- [ ] 在对应分组注册方法中注册工具
- [ ] 添加完整的参数验证和错误处理
- [ ] 如果是新分组，在 `registerBuiltinTools()` 中添加检查
- [ ] 如果需要，创建专用prompt文件
- [ ] 在 `config.yaml` 中启用分组
- [ ] 编译通过：`go build -o agent_client .`
- [ ] 启动测试：`./agent_client`
- [ ] API调用测试通过
- [ ] 查看日志确认工具被正确调用
- [ ] 更新相关文档

---

## 常见问题

### Q: 如何让工具支持流式输出？

A: 通过 `resp` 通道发送中间结果。参考 `textPolish` 工具的实现。

### Q: 工具函数返回什么格式？

A: 返回 `(interface{}, error)`。成功时返回结果对象和nil，失败时返回nil和错误。

### Q: 如何访问配置信息（如API密钥）？

A: 在工具函数外部定义模块级变量，在 `NewLocalToolRegistry` 时设置。参考 `voiceCloudConfig` 的使用。

### Q: 新分组不使用专用prompt可以吗？

A: 可以。如果不创建专用prompt文件，系统会自动使用 `general_assistant.md`。

### Q: 如何调试工具执行？

A: 查看 `logs/tool.log` 文件，包含完整的工具调用信息和错误。

---

## 示例：创建"代码处理"工具分组

完整示例展示如何创建一个新的代码处理工具分组：

**1. 在 `registerBuiltinTools()` 添加分组**：

```go
if r.isGroupEnabled("code") {
    r.registerCodeTools()
}
```

**2. 创建注册方法**：

```go
func (r *LocalToolRegistry) registerCodeTools() {
    r.RegisterTool(&LocalTool{
        Name:        "format_code",
        Description: "格式化代码，支持多种编程语言",
        Parameters: map[string]interface{}{
            "type": "object",
            "properties": map[string]interface{}{
                "code": map[string]interface{}{
                    "type":        "string",
                    "description": "要格式化的代码",
                },
                "language": map[string]interface{}{
                    "type":        "string",
                    "description": "编程语言",
                    "enum":        []string{"python", "go", "javascript", "java"},
                },
            },
            "required": []string{"code", "language"},
        },
        Function: formatCode,
    })
}
```

**3. 实现工具函数**：

```go
func formatCode(ctx context.Context, arguments map[string]interface{}, resp chan<- *common.LLMResponse) (interface{}, error) {
    code := arguments["code"].(string)
    language := arguments["language"].(string)

    // 实现格式化逻辑
    formatted := applyFormatter(code, language)

    return map[string]interface{}{
        "original":  code,
        "formatted": formatted,
        "language":  language,
    }, nil
}
```

**4. 创建 `prompt/code_assistant.md`**

**5. 配置启用**：

```yaml
tools:
  enabled_groups:
    - basic
    - code
```

完成！🎉

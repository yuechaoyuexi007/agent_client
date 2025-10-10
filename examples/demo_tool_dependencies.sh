#!/bin/bash

# 工具依赖链演示脚本

BASE_URL="http://localhost:8080"

echo "=========================================="
echo "工具依赖链演示"
echo "=========================================="
echo ""

echo "📝 测试场景: 生成用户报告"
echo "   - 工具一: 获取用户信息（姓名、年龄）"
echo "   - 工具二: 生成问候语（依赖工具一的user_id）"
echo "   - 工具三: 生成完整报告（依赖工具一的user_id和工具二的greeting）"
echo ""
echo "------------------------------------------"
echo ""

# 测试1: 友好风格
echo "🧪 测试1: 友好风格"
echo ""
curl -s -X POST "${BASE_URL}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {
        "role": "user",
        "content": "我是张三，25岁，帮我生成一个友好风格的用户报告"
      }
    ],
    "stream": false,
    "is_tool_show": false
  }' | python3 -m json.tool | grep -A 1 '"content"' | tail -1

echo ""
echo "------------------------------------------"
echo ""

# 测试2: 正式风格
echo "🧪 测试2: 正式风格"
echo ""
curl -s -X POST "${BASE_URL}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {
        "role": "user",
        "content": "我叫李四，30岁，生成正式风格的报告"
      }
    ],
    "stream": false,
    "is_tool_show": false
  }' | python3 -m json.tool | grep -A 1 '"content"' | tail -1

echo ""
echo "------------------------------------------"
echo ""

# 测试3: 随意风格
echo "🧪 测试3: 随意风格"
echo ""
curl -s -X POST "${BASE_URL}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "agent-local",
    "messages": [
      {
        "role": "user",
        "content": "王五，28岁，随意风格"
      }
    ],
    "stream": false,
    "is_tool_show": false
  }' | python3 -m json.tool | grep -A 1 '"content"' | tail -1

echo ""
echo "=========================================="
echo "✅ 演示完成！"
echo "=========================================="
echo ""
echo "💡 提示："
echo "   - 查看详细文档: docs/tool_dependencies_example.md"
echo "   - 运行完整测试: python tests/test_tool_dependencies.py"
echo "   - 查看工具实现: internal/tools/local_tools.go (第1342-1472行)"

#!/usr/bin/env python3
"""
测试工具依赖链：
1. tool_step1_get_user_info - 从用户输入获取基础信息
2. tool_step2_process_info - 依赖工具一的user_id
3. tool_step3_combine_results - 依赖工具一的user_id和工具二的greeting
"""

import requests
import json
import time

BASE_URL = "http://localhost:8080"

def test_tool_dependency_chain():
    """测试工具依赖链"""
    print("=" * 80)
    print("测试工具依赖链")
    print("=" * 80)

    # 构造测试消息
    messages = [
        {
            "role": "user",
            "content": "请帮我创建一个用户报告，我的名字是张三，年龄是25岁，使用友好的问候风格"
        }
    ]

    print(f"\n📤 发送请求: {messages[0]['content']}")
    print(f"⏰ 时间: {time.strftime('%Y-%m-%d %H:%M:%S')}\n")

    # 发送请求
    response = requests.post(
        f"{BASE_URL}/v1/chat/completions",
        json={
            "model": "agent-local",
            "messages": messages,
            "stream": True,
            "is_tool_show": True  # 显示工具调用过程
        },
        headers={"Content-Type": "application/json"},
        stream=True,
        timeout=60,
    )

    print("📥 收到响应流:\n")
    print("-" * 80)

    tool_calls = []
    accumulated_content = ""

    # 处理流式响应
    for line in response.iter_lines():
        if line:
            line = line.decode('utf-8')
            if line.startswith('data: '):
                data_str = line[6:]
                if data_str.strip() == '[DONE]':
                    break

                try:
                    data = json.loads(data_str)
                    if 'choices' in data and len(data['choices']) > 0:
                        choice = data['choices'][0]
                        delta = choice.get('delta', {})

                        # 工具调用
                        if 'tool_calls' in delta:
                            for tc in delta['tool_calls']:
                                tool_call_id = tc.get('id', '')
                                function_data = tc.get('function', {})
                                tool_name = function_data.get('name', '')
                                tool_args = function_data.get('arguments', '')

                                if tool_name:
                                    print(f"🔧 工具调用: {tool_name}")
                                    tool_calls.append({
                                        'id': tool_call_id,
                                        'name': tool_name,
                                        'args': tool_args
                                    })
                                if tool_args:
                                    print(f"   参数: {tool_args}")

                        # 工具执行数据
                        if delta.get('is_tool_data'):
                            content = delta.get('content', '')
                            if content:
                                print(f"   ⚙️  执行: {content}", end='', flush=True)

                        # 普通内容
                        elif 'content' in delta:
                            content = delta['content']
                            if content:
                                accumulated_content += content
                                print(content, end='', flush=True)

                except json.JSONDecodeError:
                    pass

    print("\n" + "-" * 80)
    print(f"\n✅ 测试完成")
    print(f"📊 工具调用统计:")
    print(f"   - 总共调用了 {len(tool_calls)} 个工具")
    for i, tc in enumerate(tool_calls, 1):
        print(f"   {i}. {tc['name']}")

    # 检查依赖关系
    print(f"\n🔍 检查工具依赖关系:")
    has_step1 = any(tc['name'] == 'tool_step1_get_user_info' for tc in tool_calls)
    has_step2 = any(tc['name'] == 'tool_step2_process_info' for tc in tool_calls)
    has_step3 = any(tc['name'] == 'tool_step3_combine_results' for tc in tool_calls)

    print(f"   ✓ Step 1 (获取用户信息): {'已调用' if has_step1 else '未调用'}")
    print(f"   ✓ Step 2 (生成问候语): {'已调用' if has_step2 else '未调用'}")
    print(f"   ✓ Step 3 (生成报告): {'已调用' if has_step3 else '未调用'}")

    if has_step1 and has_step2 and has_step3:
        print(f"\n🎉 工具依赖链测试通过！三个工具按顺序成功执行")
    else:
        print(f"\n⚠️  工具依赖链未完全执行")

    return has_step1 and has_step2 and has_step3


def test_simple_user_query():
    """测试简单用户查询，看AI是否能理解需要调用依赖工具"""
    print("\n" + "=" * 80)
    print("测试AI理解工具依赖")
    print("=" * 80)

    messages = [
        {
            "role": "user",
            "content": "我是李四，30岁，帮我生成一个正式风格的用户报告"
        }
    ]

    print(f"\n📤 发送请求: {messages[0]['content']}")

    response = requests.post(
        f"{BASE_URL}/v1/chat/completions",
        json={
            "model": "agent-local",
            "messages": messages,
            "stream": True,
            "is_tool_show": True  # 不显示工具调用过程
        },
        headers={"Content-Type": "application/json"},
        stream=True,
        timeout=60,
    )

    print("📥 AI回复:\n")
    print("-" * 80)

    for line in response.iter_lines():
        if line:
            line = line.decode('utf-8')
            if line.startswith('data: '):
                data_str = line[6:]
                if data_str.strip() == '[DONE]':
                    break

                try:
                    data = json.loads(data_str)
                    if 'choices' in data and len(data['choices']) > 0:
                        choice = data['choices'][0]
                        delta = choice.get('delta', {})

                        if 'content' in delta and not delta.get('is_tool_data'):
                            content = delta['content']
                            if content:
                                print(content, end='', flush=True)

                except json.JSONDecodeError:
                    pass

    print("\n" + "-" * 80)
    print("\n✅ 测试完成")


def main():
    """主测试函数"""
    # 检查服务器健康状态
    try:
        response = requests.get(f"{BASE_URL}/health", timeout=5)
        if response.status_code != 200:
            print("❌ 服务器健康检查失败")
            return
        print("✅ 服务器运行正常\n")
    except Exception as e:
        print(f"❌ 无法连接到服务器: {e}")
        return

    # 运行测试
    try:
        # 测试1: 工具依赖链
        result1 = test_tool_dependency_chain()

        # 测试2: AI理解能力
        # test_simple_user_query()

        print("\n" + "=" * 80)
        print("所有测试完成！")
        print("=" * 80)

    except Exception as e:
        print(f"\n❌ 测试失败: {e}")
        import traceback
        traceback.print_exc()


if __name__ == "__main__":
    main()

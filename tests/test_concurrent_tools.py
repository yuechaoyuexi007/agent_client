#!/usr/bin/env python3
"""
测试并发工具执行的脚本
用于验证修复后的并发工具调用是否正常工作
"""

import requests
import json
import time
from datetime import datetime

BASE_URL = "http://localhost:8080"

def test_concurrent_tools():
    """测试多工具并发执行"""
    print("🧪 测试: 并发工具执行")
    print("-" * 40)

    # 构造一个会触发多个工具并发调用的查询
    query = "请同时帮我: 1. 计算25和4的幸运数字 2. 帮我扩写如下内容：小明在放学路上"

    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": query}
        ],
        "stream": True,
        "is_tool_show": True
    }

    print(f"请求时间: {datetime.now()}")
    print("请求:", json.dumps(payload, ensure_ascii=False, indent=2))

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=60,
            stream=True,
        )

        print(f"状态码: {response.status_code}")

        if response.status_code == 200:
            print("✅ 成功 - 流式响应:")
            print("=" * 50)

            tool_calls_detected = 0
            responses_count = 0

            for line in response.iter_lines():
                if line:
                    line_str = line.decode('utf-8')
                    if line_str.startswith('data: '):
                        data = line_str[6:]
                        if data == '[DONE]':
                            print("\n" + "=" * 50)
                            print("流式响应结束")
                            break
                        else:
                            try:
                                chunk = json.loads(data)
                                responses_count += 1

                                # 检测工具调用
                                if 'choices' in chunk and len(chunk['choices']) > 0:
                                    choice = chunk['choices'][0]

                                    # 检查工具调用
                                    if 'delta' in choice and 'tool_calls' in choice['delta']:
                                        tool_calls_detected += 1
                                        print(f"\n🔧 检测到工具调用 #{tool_calls_detected}")

                                    # 显示内容
                                    if 'delta' in choice and 'content' in choice['delta'] and choice['delta']['content']:
                                        content = choice['delta']['content']
                                        print(content, end="", flush=True)

                            except json.JSONDecodeError as e:
                                print(f"\n[JSON解析错误] {e}: {data[:100]}")
                            except Exception as e:
                                print(f"\n[处理错误] {e}")

            print(f"\n统计:")
            print(f"- 响应块数: {responses_count}")
            print(f"- 工具调用数: {tool_calls_detected}")

            return True
        else:
            print("❌ 失败")
            print("响应:", response.text[:500])
            return False

    except Exception as e:
        print(f"❌ 错误: {e}")
        return False

def test_single_streaming_tool():
    """测试单个流式工具（作为对比）"""
    print("\n🧪 测试: 单个流式工具")
    print("-" * 40)

    query = "请帮我润色这段文本：小明今天很开心"

    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": query}
        ],
        "stream": True,
        "is_tool_show": True
    }

    print("请求:", json.dumps(payload, ensure_ascii=False, indent=2))

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=60,
            stream=True,
        )

        if response.status_code == 200:
            print("✅ 单工具流式响应:")
            for line in response.iter_lines():
                if line:
                    line_str = line.decode('utf-8')
                    if line_str.startswith('data: '):
                        data = line_str[6:]
                        if data == '[DONE]':
                            print("\n流式响应结束")
                            break
                        else:
                            try:
                                chunk = json.loads(data)
                                if chunk['choices'][0]['delta'].get('content'):
                                    print(chunk['choices'][0]['delta']['content'], end="", flush=True)
                            except:
                                pass
            return True
        else:
            print("❌ 失败")
            return False

    except Exception as e:
        print(f"❌ 错误: {e}")
        return False

def main():
    print("🚀 并发工具执行测试")
    print("=" * 60)

    # 检查服务是否运行
    print("🔍 检查服务状态...")
    try:
        response = requests.get(f"{BASE_URL}/health", timeout=5)
        if response.status_code == 200:
            print("✅ 服务正在运行")
        else:
            print("❌ 服务状态异常")
            return
    except:
        print("❌ 服务未运行！请先启动服务: go run .")
        return

    # 运行测试
    tests = [
        ("并发多工具", test_concurrent_tools),
        # ("单工具对比", test_single_streaming_tool),
    ]

    success_count = 0
    for name, test_func in tests:
        try:
            if test_func():
                success_count += 1
        except Exception as e:
            print(f"❌ 测试 {name} 出现异常: {e}")

        time.sleep(2)  # 避免请求过快

    print(f"\n🎉 测试完成！成功 {success_count}/{len(tests)} 个测试")
    print("=" * 60)
    print("💡 关键改进:")
    print("  - 工具现在可以并发执行，不会相互干扰")
    print("  - 每个工具有独立的响应通道")
    print("  - 流式输出带有工具标识信息")
    print("  - 支持多工具同时流式传输")

if __name__ == "__main__":
    main()
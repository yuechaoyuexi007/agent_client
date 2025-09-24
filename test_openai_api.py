#!/usr/bin/env python3
"""
OpenAI兼容API测试脚本
使用方法: python test_openai_api.py
"""

import requests
import json
import time

BASE_URL = "http://localhost:8080"

def test_models_endpoint():
    """测试模型列表端点"""
    print("🧪 测试: 获取模型列表")
    print("-" * 40)

    try:
        response = requests.get(f"{BASE_URL}/v1/models", timeout=10)
        print(f"状态码: {response.status_code}")

        if response.status_code == 200:
            result = response.json()
            print("✅ 成功")
            print("响应:", json.dumps(result, ensure_ascii=False, indent=2))
            return True
        else:
            print("❌ 失败")
            print("响应:", response.text[:200])
            return False
    except Exception as e:
        print(f"❌ 错误: {e}")
        return False

def test_chat_completion(stream=False):
    """测试聊天完成端点"""
    mode = "流式" if stream else "非流式"
    print(f"\n🧪 测试: {mode}聊天完成")
    print("-" * 40)
    query = "生成一个1到100之间的随机数"
    query1 = "你是谁？你有什么能力？"
    query2 = "帮我扩写如下文本：小明在放学的路上遇到了小红。"
    query3 = "翻译如下文本为英文：今天天气很好，我们去公园玩吧！"
    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content":query2}
        ],
        "stream": stream
    }

    print("请求:", json.dumps(payload, ensure_ascii=False, indent=2))

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=30,
            stream=stream
        )

        print(f"状态码: {response.status_code}")

        if response.status_code == 200:
            print("✅ 成功")

            if stream:
                print("流式响应:")
                for line in response.iter_lines():
                    if line:
                        line_str = line.decode('utf-8')
                        if line_str.startswith('data: '):
                            data = line_str[6:]
                            if data == '[DONE]':
                                print("流式响应结束")
                                break
                            else:
                                try:
                                    chunk = json.loads(data)
                                    if chunk['choices'][0]['delta'].get('content'):
                                        print(chunk['choices'][0]['delta']['content'], end="",flush=True)
                                except:
                                    pass
            else:
                result = response.json()
                print("响应:", json.dumps(result, ensure_ascii=False, indent=2))
            return True
        else:
            print("❌ 失败")
            print("响应:", response.text[:200])
            return False
    except Exception as e:
        print(f"❌ 错误: {e}")
        return False

def test_tool_calling():
    """测试工具调用"""
    print("\n🧪 测试: 工具调用")
    print("-" * 40)

    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": "计算25乘以4"}
        ],
        "stream": False
    }

    print("请求:", json.dumps(payload, ensure_ascii=False, indent=2))

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=30
        )

        print(f"状态码: {response.status_code}")

        if response.status_code == 200:
            result = response.json()
            print("✅ 成功")
            print("响应:", json.dumps(result, ensure_ascii=False, indent=2))

            # 检查是否有工具调用
            if 'choices' in result and len(result['choices']) > 0:
                choice = result['choices'][0]
                if 'message' in choice and 'tool_calls' in choice['message']:
                    print("🔧 检测到工具调用")
                    return True
            return True
        else:
            print("❌ 失败")
            print("响应:", response.text[:200])
            return False
    except Exception as e:
        print(f"❌ 错误: {e}")
        return False

def test_openai_python_client():
    """测试使用openai Python库"""
    print("\n🧪 测试: OpenAI Python客户端兼容性")
    print("-" * 40)

    try:
        import openai

        # 创建客户端
        client = openai.OpenAI(
            base_url=f"{BASE_URL}/v1",
            api_key="dummy"  # 任意值，因为我们的服务不验证API key
        )

        # 测试模型列表
        print("获取模型列表...")
        models = client.models.list()
        print(f"✅ 模型数量: {len(models.data)}")
        for model in models.data:
            print(f"  - {model.id}")

        # 测试聊天完成
        print("\n发送聊天请求...")
        response = client.chat.completions.create(
            model="agent-local",
            messages=[
                {"role": "user", "content": "把'hello world'转换为大写"}
            ]
        )

        print("✅ 聊天响应成功")
        print(f"回复: {response.choices[0].message.content}")

        # 测试System Prompt效果
        print("\n测试System Prompt自动插入...")
        response = client.chat.completions.create(
            model="agent-local",
            messages=[
                {"role": "user", "content": "你是谁？你有什么能力？"}
            ]
        )
        print("✅ System Prompt测试:")
        print(f"回复: {response.choices[0].message.content}")

        # 测试流式响应
        print("\n测试流式响应...")
        stream = client.chat.completions.create(
            model="agent-local",
            messages=[
                {"role": "user", "content": "你好"}
            ],
            stream=True
        )

        print("✅ 流式响应:")
        for chunk in stream:
            if chunk.choices[0].delta.content is not None:
                print(chunk.choices[0].delta.content, end="")
        print()

        return True

    except ImportError:
        print("❌ 未安装openai库，跳过此测试")
        print("安装命令: pip install openai")
        return False
    except Exception as e:
        print(f"❌ OpenAI客户端测试失败: {e}")
        return False

def main():
    print("🚀 开始测试 OpenAI兼容API")
    print("=" * 50)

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
        # ("模型列表", test_models_endpoint),
        # ("非流式聊天", lambda: test_chat_completion(stream=False)),
        ("流式聊天", lambda: test_chat_completion(stream=True)),
        # ("工具调用", test_tool_calling),
        # ("OpenAI客户端", test_openai_python_client),
    ]

    success_count = 0
    for name, test_func in tests:
        try:
            if test_func():
                success_count += 1
        except Exception as e:
            print(f"❌ 测试 {name} 出现异常: {e}")

        time.sleep(1)  # 避免请求过快

    print(f"\n🎉 测试完成！成功 {success_count}/{len(tests)} 个测试")
    print("=" * 50)
    print("💡 提示:")
    print(f"  - Base URL: {BASE_URL}/v1")
    print(f"  - 模型名称: agent-local")
    print(f"  - 支持流式和非流式响应")
    print(f"  - 支持工具调用")
    print(f"  - 完全兼容OpenAI API格式")

if __name__ == "__main__":
    main()
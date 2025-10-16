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
    client.chat("请同时帮我：1. 续写'小明很开心'，全文如下：'今天一出门就遇到小红了，小明很开心' 2. 扩写'人工智能'")
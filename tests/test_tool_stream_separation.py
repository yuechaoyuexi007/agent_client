#!/usr/bin/env python3
"""
测试并发工具流式输出分离
将每个工具的流式输出记录到独立文件，验证数据是否错乱
"""

import requests
import json
import time
import os
from datetime import datetime
from pathlib import Path

BASE_URL = "http://localhost:8080"

class ToolStreamRecorder:
    """工具流数据记录器 - 将每个工具的输出记录到独立文件"""

    def __init__(self, output_dir):
        self.output_dir = Path(output_dir)
        self.output_dir.mkdir(parents=True, exist_ok=True)
        self.tool_files = {}  # toolCallID -> file handle
        self.tool_buffers = {}  # toolCallID -> list of content
        self.tool_names = {}  # toolCallID -> toolName
        self.start_times = {}  # toolCallID -> start time

    def start_tool(self, tool_call_id, tool_name):
        """开始记录一个新工具"""
        if tool_call_id not in self.tool_files:
            filename = self.output_dir / f"{tool_name}_{tool_call_id}.txt"
            file_handle = open(filename, 'w', encoding='utf-8')

            # 写入头部信息
            start_time = datetime.now()
            self.start_times[tool_call_id] = start_time
            file_handle.write(f"=== 工具: {tool_name} ===\n")
            file_handle.write(f"=== ToolCallID: {tool_call_id} ===\n")
            file_handle.write(f"=== 开始时间: {start_time.strftime('%Y-%m-%d %H:%M:%S.%f')[:-3]} ===\n\n")
            file_handle.flush()

            self.tool_files[tool_call_id] = file_handle
            self.tool_buffers[tool_call_id] = []
            self.tool_names[tool_call_id] = tool_name

            print(f"📝 创建文件: {filename.name}")

    def record_data(self, tool_call_id, content, data_type="content"):
        """记录工具数据"""
        if tool_call_id in self.tool_files:
            file_handle = self.tool_files[tool_call_id]
            buffer = self.tool_buffers[tool_call_id]

            # 添加数据类型标记（用于调试）
            if data_type == "arguments":
                marked_content = f"[参数流] {content}"
            elif data_type == "tool_output":
                marked_content = f" {content}"
            else:
                marked_content = content

            file_handle.write(marked_content)
            file_handle.flush()
            buffer.append(content)

    def close_tool(self, tool_call_id):
        """关闭工具记录"""
        if tool_call_id in self.tool_files:
            file_handle = self.tool_files[tool_call_id]
            buffer = self.tool_buffers[tool_call_id]

            # 计算执行时间
            start_time = self.start_times.get(tool_call_id)
            if start_time:
                duration = (datetime.now() - start_time).total_seconds()
                duration_str = f"{duration:.3f}秒"
            else:
                duration_str = "未知"

            # 写入尾部信息
            file_handle.write(f"\n\n=== 结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S.%f')[:-3]} ===\n")
            file_handle.write(f"=== 执行时长: {duration_str} ===\n")
            file_handle.write(f"=== 总字符数: {sum(len(s) for s in buffer)} ===\n")
            file_handle.write(f"=== 数据块数: {len(buffer)} ===\n")

            file_handle.close()
            print(f"✅ 关闭文件: {self.tool_names[tool_call_id]}_{tool_call_id}.txt (耗时: {duration_str})")
            del self.tool_files[tool_call_id]

    def close_all(self):
        """关闭所有文件"""
        for tool_call_id in list(self.tool_files.keys()):
            self.close_tool(tool_call_id)

        # 生成汇总报告
        self._generate_summary()

    def _generate_summary(self):
        """生成测试汇总报告"""
        summary_file = self.output_dir / "summary.txt"
        with open(summary_file, 'w', encoding='utf-8') as f:
            f.write("=== 并发工具流测试汇总 ===\n")
            f.write(f"测试时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"输出目录: {self.output_dir}\n")
            f.write(f"检测到的工具数: {len(self.tool_names)}\n\n")

            f.write("工具列表:\n")
            for tool_call_id, tool_name in self.tool_names.items():
                buffer = self.tool_buffers.get(tool_call_id, [])
                total_chars = sum(len(s) for s in buffer)
                f.write(f"  - {tool_name} (ID: {tool_call_id})\n")
                f.write(f"    字符数: {total_chars}, 数据块数: {len(buffer)}\n")

            f.write("\n生成的文件:\n")
            for file in sorted(self.output_dir.glob("*.txt")):
                if file.name != "summary.txt":
                    size = file.stat().st_size
                    f.write(f"  - {file.name} ({size} 字节)\n")

            f.write("\n💡 验证说明:\n")
            f.write("  1. 检查每个文件的内容是否连贯完整\n")
            f.write("  2. 确认没有不同工具的内容混杂在同一文件中\n")
            f.write("  3. 如果发现内容错乱，说明流式数据存在并发问题\n")

        print(f"\n📊 汇总报告: {summary_file}")


def test_concurrent_tool_stream():
    """测试并发工具流式输出分离"""
    print("=" * 60)
    print("🧪 并发工具流式输出分离测试")
    print("=" * 60)

    # 创建输出目录
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    output_dir = Path("./test/tool_stream_output") / timestamp
    print(f"📁 输出目录: {output_dir}\n")

    # 创建记录器
    recorder = ToolStreamRecorder(output_dir)

    # 构造会触发多个工具并发调用的请求
    query = "同事帮我完成如下任务：1. 帮我续写这段话：'小明在回家的路上遇到了小红' 2. 帮我扩写一段话：'人工智能将彻底改变人类的生活方式'。"
    # query = "一个月有多少天"
    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": query}
        ],
        "stream": True,
        "is_tool_show": True
    }

    print("📤 发送请求...")
    print(f"查询: {query}\n")

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=300,
            stream=True,
        )

        print(f"状态码: {response.status_code}\n")

        if response.status_code != 200:
            print(f"❌ 请求失败: {response.text[:500]}")
            return False

        print("📥 开始接收流式响应...\n")
        print("-" * 60)

        tool_count = 0
        current_tools = {}  # toolCallID -> toolName
        chunk_count = 0

        for line in response.iter_lines():
            if not line:
                continue

            line_str = line.decode('utf-8')
            if not line_str.startswith('data: '):
                continue

            data = line_str[6:]
            if data == '[DONE]':
                print("\n" + "-" * 60)
                print("✅ 流式响应结束")
                break

            try:
                chunk = json.loads(data)
                chunk_count += 1

                if 'choices' not in chunk or len(chunk['choices']) == 0:
                    continue

                choice = chunk['choices'][0]

                # 检查是否包含工具元数据（服务端通过扩展字段传递）
                tool_execution_id = choice.get('tool_execution_id', '')
                tool_call_id = choice.get('tool_call_id', '')
                tool_name = choice.get('tool_name', '')
                is_tool_data = choice.get('is_tool_data', False)

                # 处理工具调用声明（参数流）
                if 'delta' in choice and 'tool_calls' in choice['delta']:
                    for tool_call in choice['delta']['tool_calls']:
                        tc_id = tool_call.get('id', '')
                        tc_name = tool_call.get('function', {}).get('name', '')
                        arguments = tool_call.get('function', {}).get('arguments', '')

                        # 记录新工具
                        if tc_name and tc_id:
                            if tc_id not in current_tools:
                                current_tools[tc_id] = tc_name
                                tool_count += 1
                                recorder.start_tool(tc_id, tc_name)
                                print(f"🔧 [工具 #{tool_count}] {tc_name} (ID: {tc_id})")

                        # 记录参数流
                        if arguments and tc_id:
                            if tc_id not in current_tools:
                                current_tools[tc_id] = tc_name or "unknown"
                                recorder.start_tool(tc_id, tc_name or "unknown")
                            recorder.record_data(tc_id, arguments, "arguments")
                            print(f"   └─ 参数流: {len(arguments)} 字节 (ID: {tc_id})")

                # 处理内容输出
                if 'delta' in choice and 'content' in choice['delta']:
                    content = choice['delta']['content']
                    if content:
                        # 如果有工具元数据，使用元数据关联
                        if is_tool_data and tool_call_id and tool_name:
                            if tool_call_id not in current_tools:
                                current_tools[tool_call_id] = tool_name
                                recorder.start_tool(tool_call_id, tool_name)
                            recorder.record_data(tool_call_id, content, "tool_output")
                            print(f"   └─ 工具输出流: {len(content)} 字节 (工具: {tool_name}, ID: {tool_call_id})")
                        # 否则尝试关联到最近的工具（兼容模式）
                        elif current_tools:
                            last_tool_id = list(current_tools.keys())[-1]
                            recorder.record_data(last_tool_id, content, "tool_output")
                            print(f"   └─ 输出流: {len(content)} 字节 (推测ID: {last_tool_id})")

                # 检查是否有工具完成
                if 'finish_reason' in choice and choice['finish_reason']:
                    # 关闭所有工具记录
                    for tool_id in list(current_tools.keys()):
                        recorder.close_tool(tool_id)
                    current_tools.clear()

            except json.JSONDecodeError as e:
                print(f"⚠️  JSON解析错误: {e}")
            except Exception as e:
                print(f"⚠️  处理错误: {e}")

        # 关闭所有记录器
        recorder.close_all()

        # 输出统计信息
        print("\n" + "=" * 60)
        print("📊 测试统计")
        print("=" * 60)
        print(f"检测到的工具数: {tool_count}")
        print(f"响应数据块数: {chunk_count}")
        print(f"输出目录: {output_dir}")

        # 列出生成的文件
        files = sorted(output_dir.glob("*.txt"))
        if files:
            print(f"\n生成的文件 ({len(files)} 个):")
            for file in files:
                size = file.stat().st_size
                print(f"  - {file.name:40s} ({size:6d} 字节)")

        print("\n" + "=" * 60)
        print("💡 验证建议:")
        print("=" * 60)
        print("1. 打开各个文件，检查内容是否连贯完整")
        print("2. 确认没有不同工具的内容混在同一文件中")
        print("3. 检查时间戳，确认工具是否并发执行")
        print("4. 查看 summary.txt 获取整体概览")
        print("=" * 60)

        return True

    except Exception as e:
        print(f"❌ 测试失败: {e}")
        recorder.close_all()
        return False


def main():
    print("\n🚀 并发工具流式输出分离测试")
    print("=" * 60)

    # 检查服务是否运行
    print("🔍 检查服务状态...")
    try:
        response = requests.get(f"{BASE_URL}/health", timeout=5)
        if response.status_code == 200:
            print("✅ 服务正在运行\n")
        else:
            print("❌ 服务状态异常")
            return
    except:
        print("❌ 服务未运行！请先启动服务: ./agent_client")
        return

    # 运行测试
    success = test_concurrent_tool_stream()

    if success:
        print("\n🎉 测试完成！")
    else:
        print("\n❌ 测试失败！")


if __name__ == "__main__":
    main()

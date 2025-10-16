#!/usr/bin/env python3
"""
各字段解析测试 - 验证新增功能的所有字段
包括：
1. 深度思考功能（reasoning参数和ReasoningContent字段）
2. 角色标识功能（role字段：assistant vs tool）
3. 工具生命周期标识（<tool-start>和<tool-end>）
4. 工具元数据字段（tool_call_id, tool_name, tool_execution_id, is_tool_data）
"""

import requests
import json
from datetime import datetime
from pathlib import Path


BASE_URL = "http://localhost:8080"


class FieldParser:
    """字段解析器 - 解析并记录所有新增字段"""

    def __init__(self, output_dir):
        self.output_dir = Path(output_dir)
        self.output_dir.mkdir(parents=True, exist_ok=True)
        self.current_test = None
        self.file_handle = None

        # 统计数据
        self.stats = {
            'reasoning_chunks': 0,
            'assistant_messages': 0,
            'tool_messages': 0,
            'tool_starts': 0,
            'tool_ends': 0,
            'tool_calls': 0,
            'reasoning_total_chars': 0,
        }

        # 工具执行记录
        self.tool_executions = {}  # tool_call_id -> {name, start_time, end_time, has_output}

    def start_test(self, test_name):
        """开始一个新测试"""
        self.current_test = test_name
        filename = self.output_dir / f"{test_name}_解析结果.txt"
        self.file_handle = open(filename, 'w', encoding='utf-8')

        self.file_handle.write("=" * 80 + "\n")
        self.file_handle.write(f"测试: {test_name}\n")
        self.file_handle.write(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
        self.file_handle.write("=" * 80 + "\n\n")

        print(f"\n{'=' * 80}")
        print(f"🧪 开始测试: {test_name}")
        print(f"{'=' * 80}\n")

    def end_test(self):
        """结束当前测试"""
        if self.file_handle:
            self.file_handle.write("\n" + "=" * 80 + "\n")
            self.file_handle.write(f"结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            self.file_handle.write("=" * 80 + "\n")
            self.file_handle.close()
            self.file_handle = None

        print(f"\n{'=' * 80}")
        print(f"✅ 测试完成: {self.current_test}")
        print(f"{'=' * 80}\n")

    def log(self, message, to_console=True):
        """记录消息到文件和控制台"""
        if self.file_handle:
            self.file_handle.write(message + "\n")
            self.file_handle.flush()
        if to_console:
            print(message)

    def parse_reasoning_content(self, chunk, choice):
        """解析深度思考内容（ReasoningContent字段）"""
        if 'delta' not in choice:
            return

        delta = choice['delta']
        print("asjdhakfjd:", delta.keys())
        # 解析ReasoningContent字段
        if 'reasoning_content' in delta:
            reasoning_content = delta['reasoning_content']
            if reasoning_content:
                self.stats['reasoning_chunks'] += 1
                self.stats['reasoning_total_chars'] += len(reasoning_content)

                self.log(f"\n{'─' * 80}")
                self.log(f"🧠 [深度思考内容 #{self.stats['reasoning_chunks']}]")
                self.log(f"{'─' * 80}")
                self.log(f"长度: {len(reasoning_content)} 字符")
                self.log(f"内容: {reasoning_content[:200]}{'...' if len(reasoning_content) > 200 else ''}")
                self.log(f"{'─' * 80}\n")

    def parse_role_field(self, chunk, choice):
        """解析角色字段（role: assistant vs tool）"""
        if 'delta' not in choice:
            return

        delta = choice['delta']

        # 解析role字段
        if 'role' in delta:
            role = delta['role']
            content = delta.get('content', '')

            if role == 'assistant':
                self.stats['assistant_messages'] += 1
                if content and not content.startswith('<tool-'):
                    self.log(f"\n💬 [助手消息 #{self.stats['assistant_messages']}]")
                    self.log(f"角色: {role}")
                    self.log(f"内容: {content[:100]}{'...' if len(content) > 100 else ''}")

            elif role == 'tool':
                self.stats['tool_messages'] += 1
                self.log(f"\n🔧 [工具消息 #{self.stats['tool_messages']}]")
                self.log(f"角色: {role}")
                if content:
                    self.log(f"内容: {content[:100]}{'...' if len(content) > 100 else ''}")

    def parse_tool_lifecycle(self, chunk, choice):
        """解析工具生命周期标识（<tool-start>和<tool-end>）"""
        if 'delta' not in choice:
            return

        delta = choice['delta']
        content = delta.get('content', '')

        # 获取工具元数据
        tool_call_id = choice.get('tool_call_id', '')
        tool_name = choice.get('tool_name', '')
        tool_execution_id = choice.get('tool_execution_id', '')
        is_tool_data = choice.get('is_tool_data', False)

        # 解析<tool-start>
        if content == '<tool-start>':
            self.stats['tool_starts'] += 1

            # 记录工具开始执行
            if tool_call_id:
                self.tool_executions[tool_call_id] = {
                    'name': tool_name,
                    'start_time': datetime.now(),
                    'end_time': None,
                    'has_output': False,
                    'execution_id': tool_execution_id,
                }

            self.log(f"\n{'🟢' * 40}")
            self.log(f"🟢 [工具开始执行 #{self.stats['tool_starts']}]")
            self.log(f"{'🟢' * 40}")
            self.log(f"标识内容: {content}")
            self.log(f"工具名称: {tool_name}")
            self.log(f"ToolCallID: {tool_call_id}")
            self.log(f"ToolExecutionID: {tool_execution_id}")
            self.log(f"IsToolData: {is_tool_data}")
            self.log(f"角色: {delta.get('role', 'N/A')}")
            self.log(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S.%f')[:-3]}")
            self.log(f"{'🟢' * 40}\n")

        # 解析<tool-end>
        elif content == '<tool-end>':
            self.stats['tool_ends'] += 1

            # 更新工具结束时间
            if tool_call_id and tool_call_id in self.tool_executions:
                self.tool_executions[tool_call_id]['end_time'] = datetime.now()
                start_time = self.tool_executions[tool_call_id]['start_time']
                duration = (datetime.now() - start_time).total_seconds()
            else:
                duration = None

            # 获取状态码（从chunk的code字段）
            status_code = chunk.get('code', 0)
            status_text = "成功" if status_code == 0 else "失败"

            self.log(f"\n{'🔴' * 40}")
            self.log(f"🔴 [工具执行结束 #{self.stats['tool_ends']}]")
            self.log(f"{'🔴' * 40}")
            self.log(f"标识内容: {content}")
            self.log(f"工具名称: {tool_name}")
            self.log(f"ToolCallID: {tool_call_id}")
            self.log(f"ToolExecutionID: {tool_execution_id}")
            self.log(f"IsToolData: {is_tool_data}")
            self.log(f"状态码: Code={status_code} ({status_text})")
            self.log(f"角色: {delta.get('role', 'N/A')}")
            if duration is not None:
                self.log(f"执行时长: {duration:.3f} 秒")
            self.log(f"结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S.%f')[:-3]}")
            self.log(f"{'🔴' * 40}\n")

        # 解析工具执行过程中的流式输出
        elif is_tool_data and content and tool_call_id:
            if tool_call_id in self.tool_executions:
                self.tool_executions[tool_call_id]['has_output'] = True

            self.log(f"\n📊 [工具流式输出]")
            self.log(f"工具名称: {tool_name}")
            self.log(f"ToolCallID: {tool_call_id}")
            self.log(f"ToolExecutionID: {tool_execution_id}")
            self.log(f"IsToolData: {is_tool_data}")
            self.log(f"角色: {delta.get('role', 'N/A')}")
            self.log(f"内容长度: {len(content)} 字符")
            self.log(f"内容: {content[:200]}{'...' if len(content) > 200 else ''}\n")

    def parse_tool_calls(self, chunk, choice):
        """解析工具调用声明（tool_calls）"""
        if 'delta' not in choice:
            return

        delta = choice['delta']

        # 解析工具调用
        if 'tool_calls' in delta:
            for tool_call in delta['tool_calls']:
                tc_id = tool_call.get('id', '')
                tc_name = tool_call.get('function', {}).get('name', '')
                arguments = tool_call.get('function', {}).get('arguments', '')

                if tc_name:
                    self.stats['tool_calls'] += 1
                    self.log(f"\n{'🛠️ ' * 40}")
                    self.log(f"🛠️  [工具调用声明 #{self.stats['tool_calls']}]")
                    self.log(f"{'🛠️ ' * 40}")
                    self.log(f"工具名称: {tc_name}")
                    self.log(f"ToolCallID: {tc_id}")
                    self.log(f"{'🛠️ ' * 40}\n")

                if arguments:
                    self.log(f"📝 [工具参数流]")
                    self.log(f"ToolCallID: {tc_id}")
                    self.log(f"参数长度: {len(arguments)} 字节")
                    self.log(f"参数内容: {arguments[:200]}{'...' if len(arguments) > 200 else ''}\n")

    def generate_summary(self):
        """生成测试汇总报告"""
        summary_file = self.output_dir / "汇总报告.txt"
        with open(summary_file, 'w', encoding='utf-8') as f:
            f.write("=" * 80 + "\n")
            f.write("各字段解析测试汇总报告\n")
            f.write("=" * 80 + "\n")
            f.write(f"测试时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"输出目录: {self.output_dir}\n\n")

            f.write("=" * 80 + "\n")
            f.write("一、深度思考功能字段统计\n")
            f.write("=" * 80 + "\n")
            f.write(f"ReasoningContent数据块数: {self.stats['reasoning_chunks']}\n")
            f.write(f"深度思考内容总字符数: {self.stats['reasoning_total_chars']}\n\n")

            f.write("=" * 80 + "\n")
            f.write("二、角色标识字段统计\n")
            f.write("=" * 80 + "\n")
            f.write(f"助手消息数 (role='assistant'): {self.stats['assistant_messages']}\n")
            f.write(f"工具消息数 (role='tool'): {self.stats['tool_messages']}\n\n")

            f.write("=" * 80 + "\n")
            f.write("三、工具生命周期标识统计\n")
            f.write("=" * 80 + "\n")
            f.write(f"<tool-start> 标识数: {self.stats['tool_starts']}\n")
            f.write(f"<tool-end> 标识数: {self.stats['tool_ends']}\n")
            f.write(f"工具调用声明数: {self.stats['tool_calls']}\n\n")

            f.write("=" * 80 + "\n")
            f.write("四、工具执行详情\n")
            f.write("=" * 80 + "\n")
            for idx, (tool_call_id, info) in enumerate(self.tool_executions.items(), 1):
                f.write(f"\n工具 #{idx}:\n")
                f.write(f"  名称: {info['name']}\n")
                f.write(f"  ToolCallID: {tool_call_id}\n")
                f.write(f"  ExecutionID: {info['execution_id']}\n")
                f.write(f"  开始时间: {info['start_time'].strftime('%Y-%m-%d %H:%M:%S.%f')[:-3]}\n")
                if info['end_time']:
                    duration = (info['end_time'] - info['start_time']).total_seconds()
                    f.write(f"  结束时间: {info['end_time'].strftime('%Y-%m-%d %H:%M:%S.%f')[:-3]}\n")
                    f.write(f"  执行时长: {duration:.3f} 秒\n")
                f.write(f"  有流式输出: {'是' if info['has_output'] else '否'}\n")

            f.write("\n" + "=" * 80 + "\n")
            f.write("五、验证结果\n")
            f.write("=" * 80 + "\n")

            # 验证逻辑
            issues = []
            if self.stats['reasoning_chunks'] == 0:
                issues.append("⚠️  未检测到ReasoningContent字段（如果启用了reasoning参数，应该有深度思考内容）")

            if self.stats['tool_starts'] != self.stats['tool_ends']:
                issues.append(f"⚠️  工具开始标识数({self.stats['tool_starts']})与结束标识数({self.stats['tool_ends']})不匹配")

            if self.stats['assistant_messages'] == 0 and self.stats['tool_messages'] == 0:
                issues.append("⚠️  未检测到任何role字段")

            if issues:
                f.write("发现的问题:\n")
                for issue in issues:
                    f.write(f"  {issue}\n")
            else:
                f.write("✅ 所有字段解析正常\n")
                f.write("✅ 工具生命周期标识完整\n")
                f.write("✅ 角色标识字段存在\n")

            f.write("\n" + "=" * 80 + "\n")

        print(f"\n📊 汇总报告已生成: {summary_file}")
        print(f"📁 详细日志目录: {self.output_dir}")


def test_reasoning_feature(parser):
    """测试1: 深度思考功能（reasoning参数）"""
    parser.start_test("深度思考功能")

    query = "请分析一下量子计算对未来科技发展的影响"
    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": query}
        ],
        "stream": True,
        "reasoning": True,  # 启用深度思考
    }

    parser.log(f"📤 发送请求: {query}")
    parser.log(f"🧠 启用深度思考: reasoning=true\n")

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=180,
            stream=True,
        )

        if response.status_code != 200:
            parser.log(f"❌ 请求失败: {response.text[:500]}")
            return False

        parser.log("📥 开始接收流式响应...\n")

        for line in response.iter_lines():
            if not line:
                continue

            line_str = line.decode('utf-8')
            if not line_str.startswith('data: '):
                continue

            data = line_str[6:]
            if data == '[DONE]':
                parser.log("\n✅ 流式响应结束\n")
                break

            try:
                chunk = json.loads(data)

                if 'choices' not in chunk or len(chunk['choices']) == 0:
                    continue

                choice = chunk['choices'][0]

                # 解析ReasoningContent字段
                parser.parse_reasoning_content(chunk, choice)

                # 解析其他字段
                parser.parse_role_field(chunk, choice)

            except json.JSONDecodeError as e:
                parser.log(f"⚠️  JSON解析错误: {e}")
            except Exception as e:
                parser.log(f"⚠️  处理错误: {e}")

        parser.end_test()
        return True

    except Exception as e:
        parser.log(f"❌ 测试失败: {e}")
        parser.end_test()
        return False


def test_tool_features(parser):
    """测试2: 工具相关功能（role字段、生命周期标识、元数据字段）"""
    parser.start_test("工具相关功能")

    query = "请帮我润色这段话：今天天气很好，我很开心"
    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": query}
        ],
        "stream": True,
        "is_tool_show": True,
    }

    parser.log(f"📤 发送请求: {query}\n")

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=180,
            stream=True,
        )

        if response.status_code != 200:
            parser.log(f"❌ 请求失败: {response.text[:500]}")
            return False

        parser.log("📥 开始接收流式响应...\n")

        for line in response.iter_lines():
            if not line:
                continue

            line_str = line.decode('utf-8')
            if not line_str.startswith('data: '):
                continue

            data = line_str[6:]
            if data == '[DONE]':
                parser.log("\n✅ 流式响应结束\n")
                break

            try:
                chunk = json.loads(data)

                if 'choices' not in chunk or len(chunk['choices']) == 0:
                    continue

                choice = chunk['choices'][0]

                # 解析工具调用声明
                parser.parse_tool_calls(chunk, choice)

                # 解析role字段
                parser.parse_role_field(chunk, choice)

                # 解析工具生命周期标识
                parser.parse_tool_lifecycle(chunk, choice)

            except json.JSONDecodeError as e:
                parser.log(f"⚠️  JSON解析错误: {e}")
            except Exception as e:
                parser.log(f"⚠️  处理错误: {e}")

        parser.end_test()
        return True

    except Exception as e:
        parser.log(f"❌ 测试失败: {e}")
        parser.end_test()
        return False


def test_concurrent_tools(parser):
    """测试3: 并发工具执行（验证元数据字段在并发场景下的唯一标识能力）"""
    parser.start_test("并发工具执行")

    query = "请同时帮我完成：1. 润色这段话：'人工智能是未来' 2. 续写这段话：'在一个宁静的午后'"
    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": query}
        ],
        "stream": True,
        "is_tool_show": True,
    }

    parser.log(f"📤 发送请求: {query}\n")

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=180,
            stream=True,
        )

        if response.status_code != 200:
            parser.log(f"❌ 请求失败: {response.text[:500]}")
            return False

        parser.log("📥 开始接收流式响应...\n")

        for line in response.iter_lines():
            if not line:
                continue

            line_str = line.decode('utf-8')
            if not line_str.startswith('data: '):
                continue

            data = line_str[6:]
            if data == '[DONE]':
                parser.log("\n✅ 流式响应结束\n")
                break

            try:
                chunk = json.loads(data)

                if 'choices' not in chunk or len(chunk['choices']) == 0:
                    continue

                choice = chunk['choices'][0]

                # 解析所有字段
                parser.parse_tool_calls(chunk, choice)
                parser.parse_role_field(chunk, choice)
                parser.parse_tool_lifecycle(chunk, choice)

            except json.JSONDecodeError as e:
                parser.log(f"⚠️  JSON解析错误: {e}")
            except Exception as e:
                parser.log(f"⚠️  处理错误: {e}")

        parser.end_test()
        return True

    except Exception as e:
        parser.log(f"❌ 测试失败: {e}")
        parser.end_test()
        return False


def main():
    print("\n" + "=" * 80)
    print("🚀 各字段解析测试 - 验证所有新增功能")
    print("=" * 80)

    # 检查服务是否运行
    print("\n🔍 检查服务状态...")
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

    # 创建输出目录
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    output_dir = Path("./field_parsing_output") / timestamp
    print(f"📁 输出目录: {output_dir}\n")

    # 创建解析器
    parser = FieldParser(output_dir)

    # 运行测试
    results = []

    # print("\n" + "=" * 80)
    # print("第一部分: 深度思考功能测试")
    # print("=" * 80)
    # results.append(("深度思考功能", test_reasoning_feature(parser)))

    # print("\n" + "=" * 80)
    # print("第二部分: 工具相关功能测试")
    # print("=" * 80)
    # results.append(("工具相关功能", test_tool_features(parser)))

    print("\n" + "=" * 80)
    print("第三部分: 并发工具执行测试")
    print("=" * 80)
    results.append(("并发工具执行", test_concurrent_tools(parser)))

    # 生成汇总报告
    parser.generate_summary()

    # 输出测试结果
    print("\n" + "=" * 80)
    print("📊 测试结果汇总")
    print("=" * 80)
    for test_name, success in results:
        status = "✅ 通过" if success else "❌ 失败"
        print(f"{test_name}: {status}")

    print("\n" + "=" * 80)
    print("📈 字段统计")
    print("=" * 80)
    print(f"ReasoningContent数据块: {parser.stats['reasoning_chunks']}")
    print(f"深度思考总字符数: {parser.stats['reasoning_total_chars']}")
    print(f"助手消息数 (role='assistant'): {parser.stats['assistant_messages']}")
    print(f"工具消息数 (role='tool'): {parser.stats['tool_messages']}")
    print(f"<tool-start> 标识数: {parser.stats['tool_starts']}")
    print(f"<tool-end> 标识数: {parser.stats['tool_ends']}")
    print(f"工具调用声明数: {parser.stats['tool_calls']}")
    print(f"工具执行记录数: {len(parser.tool_executions)}")

    print("\n" + "=" * 80)
    print("💡 查看详细结果")
    print("=" * 80)
    print(f"汇总报告: {output_dir}/汇总报告.txt")
    print(f"深度思考测试: {output_dir}/深度思考功能_解析结果.txt")
    print(f"工具功能测试: {output_dir}/工具相关功能_解析结果.txt")
    print(f"并发测试: {output_dir}/并发工具执行_解析结果.txt")

    print("\n" + "=" * 80)
    if all(success for _, success in results):
        print("🎉 所有测试通过！")
    else:
        print("⚠️  部分测试失败，请查看详细日志")
    print("=" * 80 + "\n")


if __name__ == "__main__":
    main()

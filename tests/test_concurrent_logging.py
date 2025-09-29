#!/usr/bin/env python3
"""
并发日志系统测试脚本
测试多个并发请求下日志系统的稳定性和正确性
"""

import asyncio
import aiohttp
import json
import time
import threading
from concurrent.futures import ThreadPoolExecutor, as_completed
import requests

BASE_URL = "http://localhost:8080"

# 测试用的不同查询
TEST_QUERIES = [
    "生成一个1到100之间的随机数",
    "你是谁？你有什么能力？",
    "帮我计算5乘以8",
    "获取当前时间戳",
    "帮我扩写：今天天气很好",
    "翻译：Hello World",
    "帮我计算3和7的幸运数字",
    "字符串转大写：hello world",
    "获取当前日期和时间",
    "生成一个随机字符串"
]

def make_sync_request(query_id, query, stream=False):
    """同步请求函数"""
    start_time = time.time()

    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": query}
        ],
        "stream": stream,
        "is_tool_show": True
    }

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=30,
            stream=stream
        )

        end_time = time.time()
        duration = end_time - start_time

        if response.status_code == 200:
            if stream:
                # 处理流式响应
                content_chunks = []
                for line in response.iter_lines():
                    if line:
                        line_str = line.decode('utf-8')
                        if line_str.startswith('data: '):
                            data = line_str[6:]
                            if data == '[DONE]':
                                break
                            try:
                                chunk = json.loads(data)
                                if 'choices' in chunk and len(chunk['choices']) > 0:
                                    delta = chunk['choices'][0].get('delta', {})
                                    if 'content' in delta and delta['content']:
                                        content_chunks.append(delta['content'])
                            except:
                                pass

                result_content = ''.join(content_chunks)
                return {
                    "query_id": query_id,
                    "status": "success",
                    "duration": duration,
                    "response_length": len(result_content),
                    "stream": stream,
                    "query": query[:50] + "..." if len(query) > 50 else query
                }
            else:
                # 处理非流式响应
                result = response.json()
                content = result.get('choices', [{}])[0].get('message', {}).get('content', '')
                return {
                    "query_id": query_id,
                    "status": "success",
                    "duration": duration,
                    "response_length": len(content),
                    "stream": stream,
                    "query": query[:50] + "..." if len(query) > 50 else query
                }
        else:
            return {
                "query_id": query_id,
                "status": "error",
                "duration": duration,
                "error": f"HTTP {response.status_code}",
                "stream": stream,
                "query": query[:50] + "..." if len(query) > 50 else query
            }

    except Exception as e:
        end_time = time.time()
        duration = end_time - start_time
        return {
            "query_id": query_id,
            "status": "error",
            "duration": duration,
            "error": str(e),
            "stream": stream,
            "query": query[:50] + "..." if len(query) > 50 else query
        }

async def make_async_request(session, query_id, query, stream=True):
    """异步请求函数"""
    start_time = time.time()

    payload = {
        "model": "agent-local",
        "messages": [
            {"role": "user", "content": query}
        ],
        "stream": stream,
        "is_tool_show": True
    }

    try:
        async with session.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=aiohttp.ClientTimeout(total=30)
        ) as response:
            end_time = time.time()
            duration = end_time - start_time

            if response.status == 200:
                if stream:
                    # 处理流式响应
                    content_chunks = []
                    async for line in response.content:
                        line_str = line.decode('utf-8').strip()
                        if line_str.startswith('data: '):
                            data = line_str[6:]
                            if data == '[DONE]':
                                break
                            try:
                                chunk = json.loads(data)
                                if 'choices' in chunk and len(chunk['choices']) > 0:
                                    delta = chunk['choices'][0].get('delta', {})
                                    if 'content' in delta and delta['content']:
                                        content_chunks.append(delta['content'])
                            except:
                                pass

                    result_content = ''.join(content_chunks)
                    return {
                        "query_id": query_id,
                        "status": "success",
                        "duration": duration,
                        "response_length": len(result_content),
                        "stream": stream,
                        "query": query[:50] + "..." if len(query) > 50 else query
                    }
                else:
                    # 处理非流式响应
                    result = await response.json()
                    content = result.get('choices', [{}])[0].get('message', {}).get('content', '')
                    return {
                        "query_id": query_id,
                        "status": "success",
                        "duration": duration,
                        "response_length": len(content),
                        "stream": stream,
                        "query": query[:50] + "..." if len(query) > 50 else query
                    }
            else:
                return {
                    "query_id": query_id,
                    "status": "error",
                    "duration": duration,
                    "error": f"HTTP {response.status}",
                    "stream": stream,
                    "query": query[:50] + "..." if len(query) > 50 else query
                }

    except Exception as e:
        end_time = time.time()
        duration = end_time - start_time
        return {
            "query_id": query_id,
            "status": "error",
            "duration": duration,
            "error": str(e),
            "stream": stream,
            "query": query[:50] + "..." if len(query) > 50 else query
        }

def test_concurrent_sync(num_requests=20, num_threads=5):
    """测试同步并发请求"""
    print(f"\n🧪 测试同步并发请求 - {num_requests}个请求，{num_threads}个线程")
    print("-" * 60)

    start_time = time.time()
    results = []

    with ThreadPoolExecutor(max_workers=num_threads) as executor:
        # 提交任务
        futures = []
        for i in range(num_requests):
            query = TEST_QUERIES[i % len(TEST_QUERIES)]
            stream = i % 3 == 0  # 每3个请求中有1个是流式的
            future = executor.submit(make_sync_request, i, query, stream)
            futures.append(future)

        # 收集结果
        for future in as_completed(futures):
            result = future.result()
            results.append(result)
            status_symbol = "✅" if result["status"] == "success" else "❌"
            stream_type = "流式" if result["stream"] else "非流式"
            print(f"{status_symbol} 请求{result['query_id']:2d} ({stream_type}) - {result['duration']:.2f}s - {result['query']}")

    end_time = time.time()
    total_duration = end_time - start_time

    # 统计结果
    success_count = len([r for r in results if r["status"] == "success"])
    error_count = len([r for r in results if r["status"] == "error"])
    avg_duration = sum(r["duration"] for r in results) / len(results)

    print(f"\n📊 同步并发测试结果:")
    print(f"   总请求数: {num_requests}")
    print(f"   成功数: {success_count}")
    print(f"   失败数: {error_count}")
    print(f"   成功率: {success_count/num_requests*100:.1f}%")
    print(f"   总耗时: {total_duration:.2f}s")
    print(f"   平均请求耗时: {avg_duration:.2f}s")
    print(f"   QPS: {num_requests/total_duration:.1f}")

    return results

async def test_concurrent_async(num_requests=20):
    """测试异步并发请求"""
    print(f"\n🧪 测试异步并发请求 - {num_requests}个请求")
    print("-" * 60)

    start_time = time.time()
    results = []

    async with aiohttp.ClientSession() as session:
        # 创建任务
        tasks = []
        for i in range(num_requests):
            query = TEST_QUERIES[i % len(TEST_QUERIES)]
            # stream = i % 3 == 0  # 每3个请求中有1个是流式的
            stream = True  # 异步测试全部使用流式
            task = make_async_request(session, i, query, stream)
            tasks.append(task)

        # 并发执行
        results = await asyncio.gather(*tasks, return_exceptions=True)

        # 处理异常结果
        processed_results = []
        for i, result in enumerate(results):
            if isinstance(result, Exception):
                processed_results.append({
                    "query_id": i,
                    "status": "error",
                    "duration": 0,
                    "error": str(result),
                    "stream": i % 3 == 0,
                    "query": TEST_QUERIES[i % len(TEST_QUERIES)][:50] + "..."
                })
            else:
                processed_results.append(result)

            result_to_show = processed_results[-1]
            status_symbol = "✅" if result_to_show["status"] == "success" else "❌"
            stream_type = "流式" if result_to_show["stream"] else "非流式"
            print(f"{status_symbol} 请求{result_to_show['query_id']:2d} ({stream_type}) - {result_to_show['duration']:.2f}s - {result_to_show['query']}")

    end_time = time.time()
    total_duration = end_time - start_time

    # 统计结果
    success_count = len([r for r in processed_results if r["status"] == "success"])
    error_count = len([r for r in processed_results if r["status"] == "error"])
    avg_duration = sum(r["duration"] for r in processed_results if r["duration"] > 0) / max(success_count, 1)

    print(f"\n📊 异步并发测试结果:")
    print(f"   总请求数: {num_requests}")
    print(f"   成功数: {success_count}")
    print(f"   失败数: {error_count}")
    print(f"   成功率: {success_count/num_requests*100:.1f}%")
    print(f"   总耗时: {total_duration:.2f}s")
    print(f"   平均请求耗时: {avg_duration:.2f}s")
    print(f"   QPS: {num_requests/total_duration:.1f}")

    return processed_results

def test_mixed_concurrent():
    """测试混合并发 - 同时发起同步和异步请求"""
    print(f"\n🧪 测试混合并发请求")
    print("-" * 60)

    start_time = time.time()

    # 启动异步测试
    async def async_part():
        return await test_concurrent_async(15)

    # 启动同步测试
    def sync_part():
        return test_concurrent_sync(15, 3)

    # 并发执行
    sync_thread = threading.Thread(target=sync_part)
    sync_thread.start()

    async_results = asyncio.run(async_part())
    sync_thread.join()

    end_time = time.time()
    total_duration = end_time - start_time

    print(f"\n📊 混合并发测试完成:")
    print(f"   总耗时: {total_duration:.2f}s")
    print(f"   总请求数: 30 (15异步 + 15同步)")

def check_server_health():
    """检查服务器健康状态"""
    try:
        response = requests.get(f"{BASE_URL}/health", timeout=5)
        if response.status_code == 200:
            print("✅ 服务器运行正常")
            return True
        else:
            print(f"❌ 服务器状态异常 - HTTP {response.status_code}")
            return False
    except Exception as e:
        print(f"❌ 服务器连接失败: {e}")
        return False

def main():
    print("🚀 并发日志系统测试")
    print("=" * 80)

    # 检查服务器状态
    if not check_server_health():
        print("\n请先启动服务器: go run .")
        return

    print(f"\n📋 测试计划:")
    print(f"   1. 同步并发测试 (20请求, 5线程)")
    print(f"   2. 异步并发测试 (20请求)")
    print(f"   3. 混合并发测试 (30请求)")
    print(f"   4. 测试查询类型: {len(TEST_QUERIES)}种")

    # 执行测试
    try:
        # # 1. 同步并发测试
        # sync_results = test_concurrent_sync(20, 5)
        # time.sleep(2)  # 间隔时间

        # 2. 异步并发测试
        async_results = asyncio.run(test_concurrent_async(20))
        time.sleep(2)  # 间隔时间

        # # 3. 混合并发测试
        # test_mixed_concurrent()

        print(f"\n🎉 所有并发测试完成！")
        print(f"📁 请检查日志文件:")
        print(f"   - logs/system.log   (系统日志)")
        print(f"   - logs/request.log  (请求日志)")
        print(f"   - logs/response.log (响应日志)")
        print(f"   - logs/tool.log     (工具调用日志)")

    except KeyboardInterrupt:
        print(f"\n⏹️  测试被用户中断")
    except Exception as e:
        print(f"\n❌ 测试过程中发生错误: {e}")

if __name__ == "__main__":
    main()
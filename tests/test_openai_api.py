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
    query1 = "你是谁？你有那些工具可以使用？"
    query2 = "帮我扩写如下文本：小明在放学的路上遇到了小红。"
    query3 = "翻译如下文本为英文：今天天气很好，我们去公园玩吧！"
    query4 = '针对选中内容出面试题;JD是岗位介绍：1、负责团队的测试质量、测试效率提升；2、负责AI算法测试、C++SDK开发和测试；3、负责测试工具开发。\n岗位要求：1、重点院校本科及以上学历、计算机、数学、自动化、统计学、模式识别等相关专业优先；2、熟悉C++、掌握Python/Perl等一门以上脚本语言，熟悉基础算法和数据结构；3、具备一定的模式识别、自然语言处理、语音信号处理等理论知识；4、思路清晰，思维敏捷，拥有快速的学习能力，善于与他人沟通协作，有强烈的上进心和求知欲。此岗位为科大讯飞集团统一招聘岗位，人员通过简历筛选、笔试、初试、复试、终审等环节后录用;选中的简历内容如下："- 调研并推动 DSPy（自动化 prompt 优化框架）在「多轮改写」大模型评估任务中的应用；  \n- 参与客户沟通、数据分析及报告撰写"；完整的简历是：""# 马国睿\n\n- **手机 / 微信**: 157-7699-6574  \n- **邮箱**: 1733309172@qq.com  \n- **年龄**: 25 岁  \n- **身份**: 应届生  \n- **求职方向**: 大模型\n\n---\n\n## 教育经历\n\n| 学校 | 学位 | 专业 | 时间 |\n|---|---|---|---|\n| 哈尔滨工业大学（深圳） | 硕士 | 计算机科学 | — |\n| 吉林大学 | 本科 | 软件工程 | — |\n\n---\n\n## 实习经历\n\n### 北京智谱华章科技有限公司 – 招商银行合作项目  \n*2024.05 – 2024.08*\n\n#### 一期：智能客服场景\n\n- **总结生成**  \n  - **背景**：基于用户提问与召回片段，持续优化 prompt，使模型能利用已有片段生成更准确的答案。  \n  - **工作内容**：  \n    - 设计双层 prompt（评估 + 生成）；  \n    - 针对客户标注的 bad case 持续迭代；  \n    - 针对不同模型做 prompt 适应性调整；  \n    - 达到客户认同标准并形成报告，用户标注准确率 **≥ 85%**。\n\n- **多轮改写**  \n  - **背景**：基于多轮对话上下文，用大模型补全用户完整 Query，提升知识库匹配准确率。  \n  - **工作内容**：  \n    - 数据生产：基于原始数据生成训练集并做数据增强；  \n    - prompt 优化：优化后指标提升 **2 个点**；  \n    - 对 glm4-9b / glm4-32b 全参微调；  \n    - 用 3 个版本模型在不同 temperature 下推理，得到最优解，用户标注准确率 **≥ 90%**，超越 Qwen2-7B-API。\n\n#### 二期：金融问答系统\n\n- **背景**：基于大量公司年报，实现可回答多种类别问题的问答系统。  \n- **工作内容**：  \n  - 参与系统整体方案设计，输出流程图与文档；  \n  - 梳理问答系统问题类型（数据查询、计算、分析），形成针对性 RAG 与 NL2SQL 完整解决方案；  \n  - 完成 PDF 解析、问题分类（数据处理 / 微调 / 标注）、关键词提取（prompt）、SQL 标注。\n\n#### 其他工作\n\n- 调研并推动 DSPy（自动化 prompt 优化框架）在「多轮改写」大模型评估任务中的应用；  \n- 参与客户沟通、数据分析及报告撰写。\n\n---\n\n## 项目经历\n\n### 区块链系统仿真研究及平台建设  \n*2022.11 – 2023.06*\n\n- **简介**：面向区块链安全分析的仿真平台，高度还原真实运行环境，为安全技术验证提供支持（国家重点研发计划专项课题）。  \n- **职责**：  \n  - 项目开发：负责部分前后端开发及测试；  \n  - 算法设计：参与仿真平台核心算法设计。\n\n---\n\n## 荣誉奖励\n\n- **奖学金**：本科单项奖学金、研究生二等奖学金  \n- **竞赛**：  \n  - 全国大学生数学建模大赛 **省级二等奖**  \n  - 全国大学生创新创业大赛 **省级优秀结题**  \n- **成果**：  \n  - EI 会议论文 1 篇  \n  - 软件著作权 1 项  \n  - 在投专利 1 项  \n  - 在投论文 1 篇（联邦学习 / 区块链方向）  \n- **证书**：CET-6\n\n---\n\n## 其他\n\n- **性格**：积极主动、乐于沟通、团队协作、人际关系良好  \n- **爱好**：篮球（院赛冠军/亚军）、乒乓球（中心男子单打冠军）、户外运动、摄影。'
    query5 = '帮我计算3和7的幸运数字'
    query6 = "你有哪些工具可以使用？"
    query7 = '针对选中内容进行简历优化修改;JD是岗位介绍：1、负责团队的测试质量、测试效率提升；2、负责AI算法测试、C++SDK开发和测试；3、负责测试工具开发。\n岗位要求：1、重点院校本科及以上学历、计算机、数学、自动化、统计学、模式识别等相关专业优先；2、熟悉C++、掌握Python/Perl等一门以上脚本语言，熟悉基础算法和数据结构；3、具备一定的模式识别、自然语言处理、语音信号处理等理论知识；4、思路清晰，思维敏捷，拥有快速的学习能力，善于与他人沟通协作，有强烈的上进心和求知欲。此岗位为科大讯飞集团统一招聘岗位，人员通过简历筛选、笔试、初试、复试、终审等环节后录用;\n选中的待优化的简历内容如下："- 调研并推动 DSPy（自动化 prompt 优化框架）在「多轮改写」大模型评估任务中的应用；  \n- 参与客户沟通、数据分析及报告撰写"；完整的简历是：""# 马国睿\n\n- **手机 / 微信**: 157-7699-6574  \n- **邮箱**: 1733309172@qq.com  \n- **年龄**: 25 岁  \n- **身份**: 应届生  \n- **求职方向**: 大模型\n\n---\n\n## 教育经历\n\n| 学校 | 学位 | 专业 | 时间 |\n|---|---|---|---|\n| 哈尔滨工业大学（深圳） | 硕士 | 计算机科学 | — |\n| 吉林大学 | 本科 | 软件工程 | — |\n\n---\n\n## 实习经历\n\n### 北京智谱华章科技有限公司 – 招商银行合作项目  \n*2024.05 – 2024.08*\n\n#### 一期：智能客服场景\n\n- **总结生成**  \n  - **背景**：基于用户提问与召回片段，持续优化 prompt，使模型能利用已有片段生成更准确的答案。  \n  - **工作内容**：  \n    - 设计双层 prompt（评估 + 生成）；  \n    - 针对客户标注的 bad case 持续迭代；  \n    - 针对不同模型做 prompt 适应性调整；  \n    - 达到客户认同标准并形成报告，用户标注准确率 **≥ 85%**。\n\n- **多轮改写**  \n  - **背景**：基于多轮对话上下文，用大模型补全用户完整 Query，提升知识库匹配准确率。  \n  - **工作内容**：  \n    - 数据生产：基于原始数据生成训练集并做数据增强；  \n    - prompt 优化：优化后指标提升 **2 个点**；  \n    - 对 glm4-9b / glm4-32b 全参微调；  \n    - 用 3 个版本模型在不同 temperature 下推理，得到最优解，用户标注准确率 **≥ 90%**，超越 Qwen2-7B-API。\n\n#### 二期：金融问答系统\n\n- **背景**：基于大量公司年报，实现可回答多种类别问题的问答系统。  \n- **工作内容**：  \n  - 参与系统整体方案设计，输出流程图与文档；  \n  - 梳理问答系统问题类型（数据查询、计算、分析），形成针对性 RAG 与 NL2SQL 完整解决方案；  \n  - 完成 PDF 解析、问题分类（数据处理 / 微调 / 标注）、关键词提取（prompt）、SQL 标注。\n\n#### 其他工作\n\n- 调研并推动 DSPy（自动化 prompt 优化框架）在「多轮改写」大模型评估任务中的应用；  \n- 参与客户沟通、数据分析及报告撰写。\n\n---\n\n## 项目经历\n\n### 区块链系统仿真研究及平台建设  \n*2022.11 – 2023.06*\n\n- **简介**：面向区块链安全分析的仿真平台，高度还原真实运行环境，为安全技术验证提供支持（国家重点研发计划专项课题）。  \n- **职责**：  \n  - 项目开发：负责部分前后端开发及测试；  \n  - 算法设计：参与仿真平台核心算法设计。\n\n---\n\n## 荣誉奖励\n\n- **奖学金**：本科单项奖学金、研究生二等奖学金  \n- **竞赛**：  \n  - 全国大学生数学建模大赛 **省级二等奖**  \n  - 全国大学生创新创业大赛 **省级优秀结题**  \n- **成果**：  \n  - EI 会议论文 1 篇  \n  - 软件著作权 1 项  \n  - 在投专利 1 项  \n  - 在投论文 1 篇（联邦学习 / 区块链方向）  \n- **证书**：CET-6\n\n---\n\n## 其他\n\n- **性格**：积极主动、乐于沟通、团队协作、人际关系良好  \n- **爱好**：篮球（院赛冠军/亚军）、乒乓球（中心男子单打冠军）、户外运动、摄影。'
    query8 = "帮我生成一张小狗和小猫玩耍的图片"
    query9 = "帮我写一封向领导请假的邮件"
    payload = {
        "model": "deepseek-v3-0324-dsgb",
        "messages": [
            {"role": "user", "content":query9}
        ],
        "stream": stream,
        "is_tool_show":True,
        # "reasoning": True
    }

    print("请求:", json.dumps(payload, ensure_ascii=False, indent=2))

    try:
        response = requests.post(
            f"{BASE_URL}/v1/chat/completions",
            json=payload,
            timeout=30,
            stream=stream,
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
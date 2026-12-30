---
title: "LangChain 多 Agent 架构里，主管需要哪些工具？"
sidebarTitle: "多 Agent 工具分工"
description: "一笔退货申请要查订单和政策。沿两条分支看看，谁需要知道订单号？"
mode: "wide"
---

[让 Agent 改图](#让-agent-修改这张图) · [下载工程](/assets/field-notes/langchain-multi-agent.isotopo.json) · [放大 SVG](/assets/field-notes/langchain-multi-agent.svg) · [下载练习包](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip)

[![主管把订单交给 Orders 查询送达日期，把商品类别交给 Returns 查询退货期限](/assets/field-notes/langchain-multi-agent.png)](/assets/field-notes/langchain-multi-agent.svg)

[在浏览器里把两个分支改名为 Delivery 和 Policy FAQ](https://nexusfox88.github.io/iso-topology/?example=team)。用 **Show original** 对照连线，回到修改稿后点 **Editable project**，可在 Studio 接着改。

“41 号订单是普通商品，5 月 10 日还能退吗？” 主管需要知道送达时间和退货期限。让订单助手查日期，让政策助手查期限。查政策时，连订单号都可以省掉。

## 哪些工具交给主管？

图里的箭头表示谁能调用谁。结果沿原路返回。这个例子先查日期，再查期限，两条分支按顺序执行。

| 调用方 | 能调用的工具 | 传入 | 返回 |
| --- | --- | --- | --- |
| 主管 | `orders` | 41 | 2026 年 5 月 1 日 |
| 订单助手 | `lookup_order` | 41 | 2026 年 5 月 1 日 |
| 主管 | `returns` | standard | 14 天 |
| 政策助手 | `read_policy` | standard | 14 天 |

[社区里有人问](https://forum.langchain.com/t/supervisor-agent-issue-with-making-the-subagent-tools-aware/1272)，主管怎么知道子 Agent 有哪些能力？看看交给主管的工具描述。“处理订单”很难指导选择，改成“根据订单号查询送达日期”，输入和返回值就都清楚了。

这里采用 [LangChain 的子 Agent 模式](https://docs.langchain.com/oss/python/langchain/multi-agent/subagents)。主管只拿到两层包装函数的入口。发给子 Agent 的上下文由包装函数决定。打开 `supervisor/trace.py`，你能看到调用政策助手时只传了商品类别。

## 试一次越级调用

下载练习包并解压，在包含 `requirements.txt` 的目录运行下面的命令。

使用 Python 3.11 和 POSIX 终端。安装依赖需要联网，练习用固定的模型消息驱动真实的 LangChain 工具调用，数据在本地生成，无需模型密钥。

```bash
python3.11 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
python -m supervisor.trace
```

送达次日开始计时，5 月 10 日是第 9 天，还在 14 天内。示例只判断期限，无法实际退款。

第二次测试故意让主管直接调用 `lookup_order`。`replay.py` 在绑定工具时拦下了它。这个测试能检查工具清单，线上数据库权限仍需单独验证。

如果顾客追问包装破损，谁来接下一句？主管继续回答时，可以把检查破损的工具交给合适的助手。要让退货助手接管对话，就要画出[改变下一轮接收者的状态更新](https://docs.langchain.com/oss/python/langchain/multi-agent/handoffs)。也可以[看看一个 Agent 怎么调用多个 SQL 工具](/zh/examples/langchain-sql-agent)。

## 让 Agent 修改这张图

在空目录里把下面这段话交给能运行终端命令的编程助手。

```text
如果没有 isotopo，用 npm install -g @nexusfox88/iso-topology@latest 安装。
下载以下工程并保留原件。
https://iso-topology.beauty/assets/field-notes/langchain-multi-agent.isotopo.json
在 edit.isotopo.json 副本中把 Orders 改名为 Delivery，把 Returns 改名为 Policy FAQ。保留原 ID、布局、配色和全部 5 条连线。
运行 isotopo design edit.isotopo.json out
运行 isotopo review langchain-multi-agent.isotopo.json out/project.isotopo.json
检查标签和箭头，给我看 SVG 和工程。
```

自己微调时，下载工程，在下载目录运行 `isotopo studio langchain-multi-agent.isotopo.json`。保存前检查所有 5 条连线是否仍指向原来的节点。

[LangChain 应用总览](/zh/examples/langchain-agent-architecture) · [工具循环和检查点](/zh/examples/langchain-agent-loop) · [Studio 使用指南](/zh/guides/studio)

## 对照实际调用次序

沿任务交接顺序检查工具输入和返回对象。一次完整的调用可以按下面的记录还原。

```text
Supervisor → Orders
Orders → Order DB
Supervisor → Returns
Returns → Policy
9 days since delivery / 14 days allowed. Within window.
Rejected direct call in fixture: Tool outside this role: lookup_order
```

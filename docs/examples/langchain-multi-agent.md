---
title: "Which tools should a LangChain supervisor see?"
sidebarTitle: "Multi-agent supervisor"
description: "One return request, two specialists. Trace who can read the order and who only needs the product category."
mode: "wide"
---

[Edit with your agent](#edit-the-diagram-with-your-agent) · [Project](/assets/field-notes/langchain-multi-agent.isotopo.json) · [SVG](/assets/field-notes/langchain-multi-agent.svg) · [Exercises](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip)

[![The customer talks to a supervisor. One branch leads through Orders to the order database. A separate branch leads through Returns to policy.](/assets/field-notes/langchain-multi-agent.png)](/assets/field-notes/langchain-multi-agent.svg)

[Rename the two specialists in your browser](https://nexusfox88.github.io/iso-topology/?example=team). Compare the arrows with **Show original**, then return to the edit and download the **Editable project** for Studio.

“Can I return standard order 41 on May 10, 2026?”

The support agent needs a delivery date and a return window. Give it two calls, `orders(order_id)` and `returns(category)`. Orders looks up the delivery. Returns can read the policy without seeing the order number.

## Read the arrows as calls

Each branch shows who can call whom. Results come back along the same path. The two branches run in sequence in this example. Their position on the page says nothing about concurrency.

| Caller | Tool it receives | Argument | Result |
| --- | --- | --- | --- |
| Supervisor | `orders` | 41 | May 1, 2026 |
| Orders | `lookup_order` | 41 | May 1, 2026 |
| Supervisor | `returns` | standard | 14 days |
| Returns | `read_policy` | standard | 14 days |

The fixture counts from the day after delivery. May 10 is day nine. The customer is inside the window. An actual refund may need further checks. This flow has no tool that can issue one.

## How does the supervisor know which specialist to call?

A [LangChain forum discussion](https://forum.langchain.com/t/supervisor-agent-issue-with-making-the-subagent-tools-aware/1272) asks how the supervisor can learn what its specialists can do. Look first at the descriptions registered on the **two edges leaving the supervisor**. “Handles orders” leaves a lot to guess. “Find the delivery date of an order by number” tells the caller what it gets back and which input to send.

In the [subagents pattern](https://docs.langchain.com/oss/python/langchain/multi-agent/subagents), each specialist can sit behind a tool. Here the supervisor sees the two wrapper descriptions. The inner tools are bound separately. The specialist only sees the short question and argument its wrapper supplies. Check the wrapper before assuming the full conversation stays private.

## Test a call that should fail

Unpack the [exercises](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/labs/field-notes-v1.zip). From the folder containing `requirements.txt`, use Python 3.11 in a POSIX shell. The tools run locally with synthetic data and scripted model replies.

```bash
python3.11 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
python -m supervisor.trace
```

```text
Supervisor → Orders
Orders → Order DB
Supervisor → Returns
Returns → Policy
9 days since delivery / 14 days allowed. Within window.
Rejected direct call in fixture: Tool outside this role: lookup_order
```

The last line comes from a second test. A scripted model in `replay.py` tries to call `lookup_order` directly. Our test checks tool names during binding and rejects that script. LangChain runs the nested calls in the first test. The answers are scripted and Python verifies the dates.

This test only checks what the application binds. To verify database access, test the credentials and access controls of the deployed services separately.

## Who takes the next message?

Suppose the customer says, “The box was damaged.” If the supervisor receives that message, leave the customer arrow where it is. Add a damage assessment tool to the role that handles it.

If the returns specialist should take over subsequent messages, draw the state change that routes the next turn. The [LangChain handoffs guide](https://docs.langchain.com/oss/python/langchain/multi-agent/handoffs) illustrates how a tool can change the active step or agent. A transfer can happen within a single agent as well.

Open a copy of the diagram and trace that second message with a teammate. If you disagree about who answers, you have found the next decision to document. The [larger LangChain architecture](/examples/langchain-agent-architecture) shows where retrieval, model providers and tracing fit.

For a single agent with several tools, [follow the SQL query](/examples/langchain-sql-agent). See [how a checkpoint preserves a conversation](/examples/langchain-agent-loop).

## Edit the diagram with your agent

Paste this into a coding agent that can run commands in an empty folder.

```text
If isotopo is missing, run npm install -g @nexusfox88/iso-topology@latest.
Download this project and keep the original.
https://iso-topology.beauty/assets/field-notes/langchain-multi-agent.isotopo.json
Edit a copy named edit.isotopo.json. Rename Orders to Delivery and Returns to Policy FAQ.
Keep IDs, placement, colors and all 5 connections.
Run isotopo design edit.isotopo.json out
Run isotopo review langchain-multi-agent.isotopo.json out/project.isotopo.json
Inspect the labels and arrows. Show me the SVG and the saved project.
```

Prefer to move things yourself? [Install the CLI](/getting-started/01-install) and run `isotopo studio langchain-multi-agent.isotopo.json` from your download folder. Check that the 5 arrows still connect the same nodes after the rename.

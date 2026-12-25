"""Offline model fixture. Calls and responses are deterministic, tools really run."""

import os

for flag in (
    "LANGSMITH_TRACING",
    "LANGCHAIN_TRACING",
    "LANGCHAIN_TRACING_V2",
    "LANGSMITH_TRACING_V2",
):
    os.environ[flag] = "false"

from langchain.agents import create_agent
from langchain.tools import tool
from langchain_core.language_models.fake_chat_models import FakeMessagesListChatModel
from langchain_core.messages import AIMessage, ToolMessage


class Script(FakeMessagesListChatModel):
    def bind_tools(self, tools, **kwargs):
        available = {t.name for t in tools}
        for msg in self.responses:
            for call in msg.tool_calls:
                if call["name"] not in available:
                    raise ValueError(f"Tool outside this role: {call['name']}")
        return self


def run(prompt, tools, calls, final):
    replies = [
        AIMessage(
            content="", tool_calls=[{"name": name, "args": args, "id": f"call_{i}"}]
        )
        for i, (name, args) in enumerate(calls)
    ]
    replies.append(AIMessage(content=final))
    agent = create_agent(Script(responses=replies), tools=tools)
    msgs = agent.invoke({"messages": [{"role": "user", "content": prompt}]})["messages"]
    results = [m for m in msgs if isinstance(m, ToolMessage)]
    if [m.name for m in results] != [name for name, _ in calls] or any(
        m.status == "error" for m in results
    ):
        raise RuntimeError(results)
    return [m.content for m in results], msgs[-1].content

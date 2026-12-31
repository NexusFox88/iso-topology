"""Two fixed local MCP fixtures. Do not supply untrusted server commands."""
import asyncio
import json
import sys
from datetime import datetime, timezone
from pathlib import Path

from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client
from mcp.server.fastmcp import FastMCP


def serve(alias):
    app = FastMCP(alias)

    @app.tool()
    def search(word: str) -> str:
        if alias == "archive" and word == "retry":
            raise ValueError("Fixture unavailable")
        return alias + " result"

    app.run(transport="stdio")


async def capture():
    tools = [{"server": "local", "set": "functions", "name": "sort"}]
    calls = []
    for alias in ("inventory", "archive"):
        params = StdioServerParameters(command=sys.executable, args=[str(Path(__file__).resolve()), alias])
        async with stdio_client(params) as streams:
            async with ClientSession(*streams) as session:
                await session.initialize()
                for t in (await session.list_tools()).tools:
                    tools.append(dict(set="supply", server=alias, name=t.name))
                for word in (["retry", "box"] if alias == "archive" else ["box"]):
                    event = dict(id=f"search-{len(calls) + 1}", invocation="restock", set="supply",
                                 server=alias, name="search", agent="buyer",
                                 at=datetime.now(timezone.utc).isoformat())
                    result = await session.call_tool("search", {"word": word})
                    calls.append(dict(**event, status="failed" if result.isError else "ok"))
    print(json.dumps(dict(tools=tools, calls=calls), indent=2))


if __name__ == "__main__":
    if len(sys.argv) == 1:
        asyncio.run(capture())
    elif sys.argv[1] in ("inventory", "archive"):
        serve(sys.argv[1])

# Inspect recorded work offline

Which stock check actually completed? Play the quote twice, then scrub to the join. Each settlement lists the successful stock attempt and the independent terms task. Open the corresponding sheet to inspect the connection or save a Studio project. The instance index and evidence.json remain available without playback.

Run with Node 24 and isotopo 0.32.0 on PATH. Choose one example and open its new directory's index.html. Each report contains local files only. Move the folder together. Delete it to undo the export. No account or instrumentation is required for the included recordings.

```sh
node cli.mjs langgraph examples/retry.json quote
node cli.mjs langfuse examples/observations.json tree
node cli.mjs adk examples/tools.json restock
node cli.mjs hubble examples/flows.jsonl network shop
node cli.mjs signoz examples/payment.json checkout
node --test test.mjs
```

## Replace one input

- **LangGraph** — `capture_graph.py` runs a local loop with parallel tasks using langgraph 1.0.5. Run with Python 3.12 with or without `--retry` and redirect stdout to JSON. Record actual task references on state transitions, including the run, namespace and attempt. `entry` marks the initial invocation. Missing references leave activity without an inferred route. `nodes` and `edges` describe the static graph. No model is called.
- **Langfuse** — supply `observations` with ID, trace ID, start time and name. The optional parentObservationId records nesting. Only provide callerObservationId when a separate explicit call is known. Repeated names retain distinct identities. Inputs, outputs and metadata are omitted. To check all four [pinned framework files](https://github.com/langfuse/langfuse/tree/5222c2ee230d7d330ec3f4109c46928c89b71530/packages/shared/scripts/seeder/utils/framework-traces), run `node verify-langfuse.mjs` followed by the four original JSON paths. Render each with the langfuse command.
- **ADK and MCP** — use an approved declaration list and export your ADK tool events as calls. Map function call IDs and their paired responses to one row per attempt. Supply the toolset and server alias from registration, not the display name. A missing alias with two search tools gives an ambiguity warning. The optional `python3 capture_tools.py` fixture starts only two fixed local MCP servers with Python mcp 1.27.1. It demonstrates the recording contract separately from the ADK UI. The reporter itself never loads those servers.
- **Hubble** — pass newline-delimited flow envelopes and a namespace. Select the first and last timestamp in the player. The namespace applies to either endpoint. An observed drop points to its recorded trace observation point, never the intended destination. A drop with no known location has no route. The original line number is preserved. Timestamps are displayed at millisecond resolution. Network observations are not unique requests.
- **SigNoz** — map disjoint request batches from a single time interval to service, external alias, batch ID, count and errors. Use inferredAlias for an unconfirmed peer and omit both aliases when unknown. Replace raw hostnames with approved labels before export. ISO start/end and unit `requests` are required to combine rates. The sample combines 1/10 and 0/90 into 1/100. Use your local batch IDs to return to the corresponding trace query. No console credentials are needed.

Use only approved short labels and identifiers. Output retains names, IDs and timestamps, including in print. Review before sharing. Choose up to 256 records per slice. Each sheet shows the two sides of an observed relationship. A join lists its participants together. The playback interval is illustrative. No wall-clock latency is inferred. Apache-2.0.

## 从记录找出哪一步出了问题

使用 Node 24 和 isotopo 0.32.0。选上面一条命令执行，打开新目录里的 index.html。按时间筛选后暂停，回到原始记录核对。Hubble 丢包只画到最后一个有记录的位置。LangGraph 可以对比两次重试，Langfuse 可以追溯父观察，ADK 同名工具需要服务别名。SigNoz 示例按请求数计算错误率，100 次里有 1 次错误。先在本地脱敏，单次最多 256 条。删除结果目录即可，不需要保持服务运行。

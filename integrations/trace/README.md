# Review a failed request offline

In this checkout trace the payment request times out. A concurrent fulfillment call completes. The cart also tries to contact a cache, but there is no receiver span for it. Use the report to decide which team to contact and which claim needs more instrumentation.

Open the file name menu in local Studio and select **Import Jaeger trace**, or drop the file onto the canvas. Choose one request to download an offline report or edit a sheet on a detached copy. [Follow the checkout walkthrough](../../docs/integrations/jaeger.mdx).

With the current CLI and Node.js 22+, run `isotopo import jaeger example/incident.json --out checkout --aliases example/aliases.json`. For a batch, use `--list` alone, then add `--trace N` to the export command.

To run the adapter directly with Node.js 22+ and `isotopo` on PATH, run the following from this directory. Alternatively set `ISOTOPO` to the executable. The destination must be new.

```sh
node cli.mjs example/incident.json checkout --mode jaeger --aliases example/aliases.json
```

Open `checkout/index.html`. Filter **Errors and timeouts only**. The payment span begins 34 ms after the first hop and runs for 270 ms. The receiver reports a timeout. Clear the filter and choose **Cart → Cache**. The dashed line comes from `peer.service` on the caller. Delivery is unknown. **Replay** steps through start times in order at a reading pace. It skips unknown times. **Enlarge** opens a scrollable view on a small screen.

- The HTML contains the evidence and both views. No service, connection or login is required. Print the evidence table or print a standalone sheet SVG for a meeting.
- Each sheet has up to four directed relationships. Repeated names refer to the same service. A pair with observed and inferred calls gets two rows. The SVGs and Studio projects use the same links.
- `evidence.json` records relative start, duration, exclusive time, error status and source offsets. For `r0.s1.p2` look at `resourceSpans[0].scopeSpans[1].spans[2]`. A missing parent starts a separate root. Its location stays in the issue list.

## Use a trace from Jaeger

Use **Download Trace (OTLP JSON)** if available. In Jaeger 2.23, save **Trace JSON** from the trace view menu. You can also use a raw OTLP JSON export or the response from the [Jaeger v3 query API](https://www.jaegertracing.io/docs/2.23/architecture/apis/). Tested with Jaeger 2.23.0. Legacy v1 UI downloads and streaming responses are unsupported.

```sh
node cli.mjs trace.json direct
node cli.mjs trace.json service-hops --mode jaeger
```

Studio and `isotopo import jaeger` use Jaeger mode by default. To see only parent and child spans across service names, pass `--mode observed` to the CLI. The standalone `node cli.mjs` adapter defaults to `observed` for compatibility.

Jaeger mode also detects instance boundaries, client or producer calls into a server or consumer, and remote targets inferred from client attributes or a synthetic name. Exclusive time subtracts the union of synchronous child intervals clipped to the parent. Consumer work does not block the producer. Invalid intervals are flagged. A recorded error is marked as a timeout if its message mentions a timeout or exceeded deadline.

Services get pseudonyms by default. Use a private JSON object mapping original names to approved unique display names of up to 16 ASCII characters. The report excludes raw trace and span IDs, endpoint names, payloads, attributes and status messages. Stable aliases can still reveal relationships across reports. Check all labels, timing and topology before sharing. Keep the source and alias file private. Input limit 16 MiB, 50,000 spans and 240 directed groups. For multiple requests, use `node cli.mjs input.json --list`, then add `--trace N` to the render command. Entries stay separate even if IDs repeat. Delete the output directory to discard the report. No collector or storage changes are needed.

## Compare with upstream

The implementation follows the [Jaeger service-hop model](https://github.com/jaegertracing/jaeger/tree/8b9e01739dd842350787c7cc7154c0d9b347751a/internal/servicehops) by the Jaeger Authors, Apache-2.0. Run `node conformance.mjs /path/to/fixtures` on the [six corresponding test fixtures](https://github.com/jaegertracing/jaeger-ui/tree/ba9177f137297b8a3352f8192091251a76866dfd/packages/jaeger-ui/src/model/service-hops/synced/fixtures). It checks the supplied link counts, merged graph statistics and both projections. The adapter and example are Apache-2.0.

## 中文上手

从 Studio 的文件菜单选择「导入 Jaeger 追踪」，或将 JSON 拖到画布。多条请求时，先选一条，再下载报告或编辑副本。[查看结账示例](../../docs/zh/integrations/jaeger.mdx)。

准备好 Node.js 22 或更新版本和支持导入的 `isotopo`，在当前目录运行以下命令，再打开 `checkout/index.html`。

```sh
isotopo import jaeger example/incident.json --out checkout --aliases example/aliases.json
```

筛选错误可定位支付超时。取消筛选后选中 Cart 到 Cache 的虚线，它只能证明调用方记录了远端名称。接收方是否收到请求仍未知。时间以第一次调用为零点，回放按记录顺序逐条切换。

Studio 和 `isotopo import jaeger` 默认使用 Jaeger 模式，会检查实例、同服务调用及远端推断。只想看跨服务父子关系时，用 `--mode observed`。直接运行 `node cli.mjs` 时保留原有的 `observed` 默认值，需显式加 `--mode jaeger` 才能得到与 Studio 一致的结果。

原始服务名默认替换为代号。分享前核对显示名、时间和拓扑，保留原始数据及别名文件在本地。接收人只需 HTML 文件。每页 SVG 可以打印，工程可以在 Studio 继续编辑。删除生成目录即可回退。

# Can we remove the tax workflow?

Invoice and Refund both call Tax lookup. Checkout calls Invoice. A search for Tax lookup misses the checkout dependency.

Keep `n8n/` beside `plates/`. Use Node 22+ and `npm install -g @nexusfox88/iso-topology@0.32.0` or set `ISOTOPO` to the executable path. In this folder run

```sh
node cli.mjs examples/before examples/after C review --instance demo --aliases examples/aliases.json
```

Open `review/index.html`. In **After**, two callers still refer to an absent target. Start with Invoice and Refund, then exercise Checkout. The dashed arrows indicate missing targets. The report keeps the node index for each call and marks cycles. Open the SVG for a closer look or reopen a JSON project in Studio.

## Use your own exports

Export the same instance before and after a proposed change. Keep each version in a separate folder. Use full workflow JSON files, a JSON array, or a `data` array. If you already have a dependency tagging template, export the original workflows alongside its output. Tags alone omit the calling nodes. Keep unrelated files outside those folders.

```sh
node cli.mjs monday friday childId new-review --instance staging --previous review
```

Use a local instance alias shared by both snapshots and the literal ID of the child. Replace `review` with the earlier report for that instance or omit `--previous`. Only the same stable call node can inherit a prior position. Keep the same alias file across runs for recognizable labels. The optional JSON map pairs IDs to short publishable names. Export only sanitized fixtures to [the CI example](workflow.yml), with both adapter folders under `adapters/`.

- Only `n8n-nodes-base.executeWorkflow` database references with literal IDs are followed. Disabled nodes remain in evidence and are excluded from the reverse search. Dynamic, inline, missing and placeholder references need manual checks. No node or expression runs. A version mismatch counts as unresolved.
- An absent ID can mean a missing page or a restricted export. Even a complete-looking folder cannot establish safe deletion. Compare both caller lists and review unknowns. Resolve an anonymous parent in the original export by file position.
- Workflow and node IDs are hashed for stable matching. These pseudonyms can be guessed. Keep the report private. No raw workflow names, credentials, expressions or payloads are copied. Aliases are public within the report.
- Limit each snapshot to 16 MiB of JSON, 512 files and 5,000 workflows with fewer than 10,000 references. One report supports up to 256 affected calls per version. The destination must be new. Remove the output and CI job to uninstall. No n8n access is required.

To verify against upstream, download [the benchmark pair](https://github.com/n8n-io/n8n/tree/aab18d2b724f827e82c1c7cdd81e99d7145c2c38/packages/quality/efficiency/scale/benchmark/scenarios/sub-workflow) and the [two Playwright fixtures](https://github.com/n8n-io/n8n/tree/aab18d2b724f827e82c1c7cdd81e99d7145c2c38/packages/quality/testing/playwright/workflows) at that revision.

```sh
node verify.mjs sub-workflow.json sub-workflow-child.json subworkflow-parent-no-wait.json subworkflow-version-parent.json
```

Expect one resolved call in the benchmark and two unresolved placeholders in the UI fixtures. The adapter and its synthetic example are Apache-2.0. External fixtures remain under their original terms.

## 中文快速上手

运行第一段命令后打开 `review/index.html`。税费子流程从导出中消失，但发票和退款仍然调用它，结账流程通过发票间接受影响。按节点下标回到原流程核对。输入同一个实例的前后两个脱敏目录。动态表达式、缺失版本、占位符与缺页需要另查。报告不执行流程，不判断能否安全删除。安装需要 Node 22 和 iso-topology 0.32.0，删除生成目录和可选 CI 步骤即可回退。

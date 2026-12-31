# Review a dependency change

Run these examples with Node 24 and isotopo 0.32.0 on PATH. Each writes a fresh directory. Open index.html and follow a changed dependency to its two full addresses. Review evidence.json before sharing. Addresses, instance keys and module names can be private. Remove generated folders to undo the exports. Apache-2.0.

## Which module will the load balancer depend on?

Use approved, redacted `terraform show -json` plans. This example uses only local terraform_data resources. Run from this directory with Terraform 1.12.2 and Python 3.

```sh
for zone in east west; do
  python3 scenario.py "$zone" "$zone"
  (cd "$zone" && terraform init && terraform plan -out=local.tfplan && terraform show -json local.tfplan >plan.json)
done
node cli.mjs plan east/plan.json west/plan.json change
```

Each plan inventories 60 instances. One reference to the east output is removed and a west reference added. The comparison follows declared resource expressions, explicit depends_on, module inputs and output references. The graph summarizes repeated instances under the declaration. Consult the inventory for individual addresses, unknown and sensitive flags. Keep the plans private. No values are needed in the report. Missing configuration, complex indexed references and unresolved modules limit coverage. Do not use this as proof of connectivity.

## Embed the OpenTofu graph

```sh
node cli.mjs tofu example.dot diagram
# To regenerate example.dot independently
python3 scenario.py original east
(cd original && tofu init && tofu graph >../replay.dot)
node cli.mjs tofu replay.dot second
```

Use dependencies.mmd inside a Mermaid fence or link to the sheets from a README. The example uses OpenTofu 1.13.14 with nested modules, distinct same-name resources and a quoted provider. Arrows point to prerequisites. The parser accepts this specific line-oriented DOT subset and reports the first unsupported line. An exact copy of the input DOT is included.

## Did a new job introduce a dependency?

```sh
npm ci --ignore-scripts
node actions.mjs examples/base examples/next main.yml jobs
node --test test.mjs
```

The lint matrix requires nx-build. Its old dependency on token disappears. The full graph is available in the Mermaid source. Only literal local reuse under .github/workflows is expanded. External uses remain unresolved. Matrix axes are counted without evaluating expressions. An optional fifth argument supplies reviewed run data with run, attempt and jobs. Map each job ID explicitly to its nested path in evidence.json. Rows must match run_id, run_attempt and conclusion. See test.mjs for skipped jobs and reruns.

To run in your own repo, put this folder and plates under integrations/ on the trusted base branch. Copy review.yml into .github/workflows and change ENTRY to an existing workflow basename. The example reads regular blobs from each tree with Git. It never installs packages from the proposed tree. Keep write permissions and secrets disabled. Remove DIAGRAM_SUMMARY to suppress the numeric job summary. Delete the workflow to uninstall.

## 审查资源引用和作业依赖

使用 Node 24 和 isotopo 0.32.0。在发布包的当前目录运行 `node cli.mjs plan examples/east.json examples/west.json change`，打开 `change/index.html`。精简样本由上面的本地 Terraform 工程生成。60 个资源里，负载均衡引用从 east 移到 west。OpenTofu 示例会保留原始 DOT，并生成可嵌入的 Mermaid。运行工作流示例后核对 nx-lint-test 只依赖 nx-build。依赖图不能证明有流量经过。只用脱敏数据，删除新建的目录即可回退。

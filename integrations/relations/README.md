# Where does this foreign key point now?

A payment belongs to one account in one organization. A migration keeps both column names and moves the lookup to an archive. Open the review to see why a diff of column names alone misses this change.

Use Node 22 or later and [iso-topology](https://iso-topology.beauty/) 0.32.0. Install the renderer once with `npm install -g @nexusfox88/iso-topology@0.32.0` or set `ISOTOPO` to its absolute path. Keep `relations/` beside `plates/`. Run these commands inside `relations/` with a new output directory. All conversions work offline.

## Review a Drizzle migration

```sh
node cli.mjs drizzle examples/base.json examples/next.json review
```

Open `review/index.html`. The two solid lines go to `archived`. The dashed lines show the old target `tenants`. The fractions give the order of fields in the composite key. **Table impact** groups all keys that share a direction and target. **Column changes** covers additions and removals even when no foreign key refers to them.

Replace the inputs with two consecutive SQLite v6 or PostgreSQL v7 Drizzle snapshots. The report checks the parent ID and dialect before computing any delta. A gap produces separate inventories. Unknown versions show explicit names only when readable. Missing columns, unresolved targets and ambiguous identifiers fail the conversion. Constraint names, ordered fields and actions are significant. Renames appear as removal plus addition. Column type changes, data correctness and migration safety are outside this check.

To repeat the [OpenStatus example](https://github.com/openstatusHQ/openstatus/tree/fc000ce0880e6a6ff0884cc72df127b1a5424540/packages/db/drizzle/meta), download `0106_snapshot.json` and `0107_snapshot.json`. Use [Midday 0000](https://github.com/midday-ai/midday/blob/51587319f26a0ffaa9dfccab1920373cb65689b7/packages/db/migrations/meta/0000_snapshot.json) as a separate PostgreSQL fixture.

```sh
node conformance.mjs drizzle 0106_snapshot.json 0107_snapshot.json 0000_snapshot.json
node cli.mjs drizzle 0106_snapshot.json 0107_snapshot.json escalation
```

Look for three distinct references from `escalation_run` to `user.id`. The 11 keys collapse to eight table pairs. For pull requests, place the two directories under `adapters/` on the trusted base branch and copy [the workflow](ci/drizzle.yml) into `.github/workflows/`. Adapt the two snapshot paths. It compares one migration at a time. A longer chain needs one run per adjacent pair. Review artifact visibility before enabling this in a public repository.

## Which joins are tested?

```sh
node cli.mjs dbt examples/manifest.json examples/output.json billing
```

`billing/index.html` shows one source feeding orders. A separate test checks `orders.account_id` against `accounts.id`. The file includes a resource index and the test ID. A declared constraint gets its own section only when the manifest supplies a resolvable resource ID and paired columns. Enforcement and test pass status require separate evidence.

For [Jaffle Shop](https://github.com/datnguye/dbterd/tree/4a2247934afdcf452d4afb54a7a5b8713a0d0093/samples/jaffle-shop), put `manifest.json` and `catalog.json` from the same build in `sample/`. Download the [reference JSON](https://github.com/datnguye/dbterd/blob/4a2247934afdcf452d4afb54a7a5b8713a0d0093/tests/integration/expected_outputs/jaffle-shop/output.json) as `expected.json`. Use Python 3.12 in a virtual environment.

```sh
python -m pip install dbterd==1.39.0
mkdir converted
dbterd run --artifacts-dir sample --target json --output converted
node conformance.mjs dbt sample/manifest.json converted/output.json expected.json
node cli.mjs dbt sample/manifest.json converted/output.json joins
```

Expect 17 inputs and three relationship tests. Compare project names and build timestamps when versions disagree. For a [scheduled build](ci/dbt.yml), supply fresh artifacts in `target/` before running dbterd. Serve the whole `joins/` folder with the site and embed the index.

```html
<iframe title="Model inputs and field checks" src="./joins/index.html" width="100%" height="780"></iframe>
```

## Refresh diagrams without a desktop

With Python 3.10+ and SQLite 3.37+, use this [GitLab job](ci/gitlab.yml) or run it locally.

```sh
python3 examples/example.py work
node cli.mjs catalog work/base.json before
node cli.mjs catalog work/next.json after --previous before
node cli.mjs drizzle work/base.json work/next.json changes
python3 -B test_catalog.py
```

To use your own local database, run `python3 capture.py path.sqlite first.json`. After applying a migration yourself, run `python3 capture.py path.sqlite second.json --previous first.json`. This is an operator-declared sequence. It does not independently prove migration history. Only ordinary tables in `main`, column names, key order and actions are queried. The collector opens SQLite read-only, makes synthetic key names and reads no records. Use a staged copy for WAL databases. The Mermaid ER file uses conservative bounds and safe identifiers. See `identifiers.json` for their original names.

For an existing DBeaver diagram, run `python3 inspect_export.py examples/payment.graphml exported.json` or give it `examples/payment.erd`. The included XML fixtures are hand-authored format examples. Compare the table endpoints to `before/evidence.json` before relying on any export.

| Input | Available | Check separately |
| --- | --- | --- |
| [GraphML](https://github.com/dbeaver/dbeaver/blob/e2a2958b128fc60dcb566324fa5a2d00a9b41374/plugins/org.jkiss.dbeaver.ui.editors.erd/src/org/jkiss/dbeaver/ui/editors/erd/export/ERDExportGraphML.java) | Entity labels, displayed attribute strings, xy, drawn edges | Column pairing, enforcement, data freshness |
| DBeaver diagram XML | Table IDs, coordinates and explicit logical field pairs | Physical columns without mapping, datasource state |
| SQLite catalog | Actual declared references at capture time | Original desktop positions and application behavior |

This command never opens a DBeaver workspace or a remote connection. Only UTF-8 XML is accepted. Entities and DTDs are disabled.

## Refresh or remove

Use `--previous old-directory` to keep row slots and the saved JSON source positions for matching relationships. Keep the previous `layout.json` and individual `*.isotopo.json` files together. Each sheet contains up to five links. A table can appear on several rows. Only geometry carries forward. The full resource names and original fields stay in `evidence.json`. Inputs are limited to 16 MiB per file and 256 rows per section. Treat reports as private schema information. Remove the job and output directories to roll back. The original snapshots and models stay unchanged. The adapter code uses Apache-2.0. External examples retain their upstream terms.

## 中文快速上手

用 Node 22 和 iso-topology 0.32.0，保留同级的 `plates/`。运行第一段命令并打开 `review/index.html`。看 `payments` 的复合外键，实线指向新表 `archived`，虚线指向原表 `tenants`。两列的次序由分数标明。Drizzle 只比较相邻的 SQLite v6 或 PostgreSQL v7 快照。断链时分别核对清单。

dbt 示例中，先看订单来自哪个源，再按测试 ID 核对字段关系。两个输入来自同一次构建。SQLite 示例需要 Python 3.10 和 SQLite 3.37 以上，只读采集前后两次结构。DBeaver 导出文件只用于核对画面中的显式信息，GraphML 里的线无法证明字段配对。报告包含实际结构名称，请按权限分发。保留旧目录并使用 `--previous` 可复用位置。删除流水线步骤和生成目录即可退出。

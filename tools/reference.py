#!/usr/bin/env python3
"""Build the bilingual reference from published interfaces. No network or model calls."""
import argparse
import hashlib
import json
import re
import subprocess
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs"
CLI = ROOT / "cmd/isotopo"
LOCK = ROOT / "tools/reference-pairs.json"
FENCE = re.compile(r"^(`{3,})([^\n]*)\n(.*?)^\1[ \t]*$", re.S | re.M)


def help_table(data, zh):
    result = {}
    for line in data.strip().splitlines():
        keys, en, cn = line.split("|")
        for k in keys.split():
            if k in result:
                raise ValueError("duplicate parameter: " + k)
            result[k] = cn if zh else en
    return result


def code(value):
    if isinstance(value, bool):
        value = json.dumps(value)
    return "`" + str(value).replace("|", "\\|") + "`"


def table(header, rows):
    return "\n".join(["| " + header + " |", "|" + "---|" * (header.count("|") + 1)] +
                     ["| " + " | ".join(row) + " |" for row in rows])


def doc(name, zh, title, short, desc, body):
    path = ("zh/" if zh else "") + "reference/" + name
    values = dict(title=title, sidebarTitle=short, description=desc)
    front = "\n".join(k + ": " + json.dumps(v[zh], ensure_ascii=False) for k, v in values.items())
    return path, "---\n" + front + "\n---\n\n" + "\n\n".join(body) + "\n"


def go_functions(zh):
    intro = ("Use these package-level declarations to check argument order and return values. "
             "Import the root module. [Run a complete program](/reference/examples) or [follow the API guide](/reference/api).",
             "下表列出根包公开函数的参数顺序和返回值。先[运行完整程序](/zh/reference/examples)，再按需查阅 [Go 使用指南](/zh/reference/api)。")
    body = [intro[zh]]
    groups = dict(input=("Parse and style", "解析与样式"), design=("Design projects", "设计工程"),
                  render=("Render and interact", "渲染与交互"), edit=("Edit and repair", "编辑与修复"),
                  inspect=("Inspect and validate", "检查与校验"))
    found = set()
    for group, label in groups.items():
        raw = (ROOT / f"api_{group}.go").read_text()
        signatures = re.findall(r"^func ([A-Z]\w*\(.*?\))\s*([^\n{]*)\s*\{", raw, re.M)
        body.append("## " + label[zh])
        rows = []
        for signature, returns in sorted(signatures):
            found.add(signature.split("(")[0])
            rows.append([code(signature), code(returns.strip()) if returns.strip() else "—"])
        body.append(table(("Function and parameters | Returns", "函数与参数 | 返回值")[zh], rows))
    exports = set()
    for path in ROOT.glob("*.go"):
        if not path.name.endswith("_test.go"):
            exports.update(re.findall(r"^func ([A-Z]\w*)\(", path.read_text(), re.M))
    if exports != found:
        raise ValueError(f"Unmapped Go declarations: {exports ^ found}")
    body.extend([("## Types, constants and variables", "## 类型、常量与变量")[zh],
                 ("Use the exported root name from your Go code. The right column identifies its declaration in the engine. "
                  "For example, use `isotopo.DesignOptions` from the root package. Run `go doc github.com/NexusFox88/iso-topology.DesignOptions` to check your installed module.",
                  "调用时使用根包公开的名称，例如 `isotopo.DesignOptions`。右栏标出引擎内部的定义来源。运行 `go doc github.com/NexusFox88/iso-topology.DesignOptions` 核对当前安装的模块。")[zh]])
    aliases = []
    for file in sorted(ROOT.glob("api_*.go")):
        if not file.name.endswith("_test.go"):
            aliases.extend(re.findall(r"^(type|const|var) ([A-Z]\w*) = (\S+)$", file.read_text(), re.M))
    for category, label in [("type", ("Types", "类型")), ("const", ("Constants", "常量")), ("var", ("Variables", "变量"))]:
        declarations = [row for row in aliases if row[0] == category]
        if not declarations:
            continue
        body.append("### " + label[zh])
        body.append(table(("Export | Definition", "公开名称 | 定义")[zh],
                          [[code(kind + " " + key), code(value)] for kind, key, value in sorted(declarations)]))
    return doc("functions", zh, ("Go function signatures", "Go 函数签名"), ("Go functions", "函数签名"),
               ("Look up every exported function in the root Go package.", "按解析、设计、渲染、编辑和校验查找根包公开函数。"), body)


def tool_schemas():
    request = json.dumps(dict(jsonrpc="2.0", id=1, method="tools/list")) + "\n"
    text = subprocess.check_output(["go", "run", "./cmd/isotopo-mcp"], input=request, cwd=ROOT, text=True)
    return {t["name"]: t["inputSchema"] for t in json.loads(text)["result"]["tools"]}


MCP = """
action|Operation to perform|要执行的操作
assembly|Native parametric parts|参数化部件装配声明
asset_file|Saved asset JSON path|已保存的外观 JSON 路径
brief|Design intent for the custom recipe|自定义配方的外观要求
dsl|Inline source text, never a file path|完整图源文本，不能传文件路径
format|Source format, defaults to YAML for DSL input|图源格式，DSL 默认 YAML
name|Asset name|外观资源名
node|Target node ID|目标节点 ID
output_dir|Destination on the server machine|服务端机器上的输出目录
preset|Offline preset ID from list|从列表中选择离线预设 ID
previous|Last accepted layout_state|最近一次已接受的布局状态
previous_project|Original project JSON text for a checked edit, in place of previous|核对增量编辑时传入完整原工程 JSON 文本，替代 previous
requirements|Sealed inventory or original brief with nodes and edges. With previous_project supply the changes only|冻结的清单，或包含 brief 原文、nodes 和 edges 的对象。指定 previous_project 时只提交变更
repair_missing|Restore only missing YAML links with unique evidence in the new revision|仅在新版本中补齐有唯一原文依据的 YAML 连线
recipe|Custom model recipe|自定义建模配方
clone|Group or sibling IDs to copy|要复制的分组或同级部件 ID
component_label|Name for this inserted group|本次插入分组的名称
export_component|ID of the group to export|要导出的分组 ID
insert_component|Previously exported component|之前导出的组件
insert_template|Cloud template for a manually placed YAML scene|手动布局 YAML 场景中的云模板
purpose|Target reading context|目标阅读场景
readable|Arrange automatic isometric parts for reading|按阅读宽度排列自动布局的等距部件
deliver|Check a revision and update current.json on success|核验版本，成功后更新 current.json
review_title|Add a heading to a separate review SVG|另附带标题的评审 SVG
review_summary|Add context under the review heading|在评审标题下补充说明
expected_graph|Independent inventory for delivery|独立核对清单
expected_graph.nodes|Expected nodes with IDs, parent, shape, label and icon|预期节点的 ID、父级、形状、文字和图标
expected_graph.edges|Expected edges with endpoints, label and arrow|预期连线的端点、标签和箭头
reading_views|Include detail SVGs and coverage|附加细节图与覆盖记录
reconnect|Zero-based external edge indexes to copy with clone|复制时重连的外部边序号，从零开始
reflow|Recompose unlocked nodes|重排未锁定节点
width display_width|Display width in pixels|显示宽度，单位为像素
after|Revised project object|修改后的项目对象
before baseline|Original project object|原始项目对象
expect|Approved comparison rules|批准的变更规则
candidate|Proposed network inventory, requires move|候选网络清单，需同时给出迁移操作
failure|One device, cable, rack or domain failure|单一设备、线缆、机架或故障域
inventory|Original inventory as YAML text|原始网络清单 YAML 文本
move|One permitted cable move|单条获准的线缆迁移
trace|Cable ID to follow through panels|要跨配线架追踪的线缆 ID
project|Inline saved project|已保存的项目对象
views|Version 1 audience definitions as YAML|版本 1 的受众视图 YAML
artifact|File to return|要返回的文件
at_ms|Preview time in milliseconds|预览时间点，单位为毫秒
change|Proposed hold edit|拟修改的停顿
motion_sha256|Validated score digest|校验时的时间轴摘要
project_sha256|Validated project digest|校验时的项目摘要
projection|View projection|视图投影方式
scene|Scene identifier|场景 ID
score|Motion source text|动画时间轴文本
category|Service category|服务分类
limit|Page size|每页条数
offset|Number of records to skip|跳过记录数
official|Only verified installed artwork|限已安装且核实的官方图标
provider|Service namespace|服务商命名空间
query|Search by name, abbreviation or alias|按名称、缩写或别名查找
section|Capability subset|要获取的能力范围
template|Template name, omit to list|模板名，省略时列出模板
compose|Enable bounded alignment repair|启用有限的对齐修复
selectors|Node IDs, groups or edge:N|节点 ID、分组或 edge:N
"""


def constraints(s, zh):
    terms = []
    if "enum" in s:
        terms.append(", ".join(code(v if v != "" else '""') for v in s["enum"]))
    for key, symbol in (("minimum", "≥"), ("maximum", "≤"), ("minItems", "items ≥"),
                        ("maxItems", "items ≤"), ("minLength", "length ≥"), ("maxLength", "length ≤"),
                        ("const", "="), ("default", "default")):
        if key in s:
            if zh:
                symbol = symbol.replace("items", "项数").replace("length", "长度").replace("default", "默认")
            terms.append(symbol + " " + code(s[key]))
    return " · ".join(terms)


def kind(s):
    if "$ref" in s:
        return s["$ref"].split("/")[-1]
    if "type" in s:
        if s["type"] == "array":
            return kind(s.get("items", {})) + "[]"
        return str(s["type"])
    if "enum" in s and all(isinstance(v, str) for v in s["enum"]):
        return "string"
    if type(s.get("const")) is int:
        return "integer"
    for keyword in ("oneOf", "anyOf"):
        if keyword in s:
            return " / ".join(map(kind, s[keyword]))
    return "object" if "properties" in s else "any"


def properties(schema, prefix=""):
    for key, item in sorted(schema.get("properties", {}).items()):
        yield prefix + key, item, key in schema.get("required", [])
        yield from properties(item, prefix + key + ".")
    for key, suffix in (("items", "[]"), ("additionalProperties", ".*")):
        if isinstance(schema.get(key), dict):
            yield from properties(schema[key], prefix.rstrip(".") + suffix + ".")
    for key in ("anyOf", "oneOf", "allOf"):
        for i, branch in enumerate(schema.get(key, [])):
            yield from properties(branch, prefix + f"({i+1}).")


def schema_table(schema, zh, labels=None, fields=None):
    rows = []
    for name, item, required in (properties(schema) if fields is None else fields):
        desc = constraints(item, zh)
        if labels is not None:
            desc = " · ".join(filter(None, [labels[name], desc]))
        if fields is not None and item.get("description"):
            text = item["description"]
            gloss = FIELD_TEXT[text] if zh else text
            gloss = gloss.replace("|", r"\|").replace("<", "&lt;").replace(">", "&gt;").replace("\n", " ")
            desc = " · ".join(filter(None, [gloss, desc]))
        rows.append([code(name), code(kind(item)), ("Yes", "是")[zh] if required else ("No", "否")[zh], desc or "—"])
    return table(("Parameter | Type | Required | Meaning and constraints", "参数 | 类型 | 必填 | 用途与约束")[zh], rows)


def mcp(zh, schemas):
    body = [("These rows come from `tools/list`. A nested requirement applies inside its parent. "
             "An action can impose additional conditions. Send objects inline, including the project source. "
             "[See tool results](/agent/MCP) or [try a call](/reference/examples).",
             "字段来自 `tools/list`。子字段只在父对象内判断必填。具体操作还可能要求额外参数。项目应连同源文件内容一起传入。查看[工具返回值](/zh/agent/MCP)或[实际调用](/zh/reference/examples)。")[zh]]
    labels = help_table(MCP.strip() + """
before.format after.format|Source format|图源格式
before.layout_state after.layout_state|Saved layout state|保存时的布局状态
before.source after.source|Full diagram source|完整图源
before.version after.version|Project format version|工程格式版本
previous.display_width|Reading width in pixels|阅读宽度，单位像素
previous.positions|Map of part IDs to layout positions|部件 ID 与布局位置的映射
previous.positions.*.d|Depth|深度
previous.positions.*.h|Height|高度
previous.positions.*.w|Width|宽度
previous.positions.*.locked|Keep placement fixed|锁定位置
previous.positions.*.x previous.positions.*.y previous.positions.*.z|Position along this world axis|对应世界坐标轴上的位置
previous.presentation|Label layout|标签排版
previous.purpose|Audience and layout defaults|阅读用途与默认布局
previous.version|Layout state version|布局状态版本
change.hold_ms|New hold time in milliseconds|新的停顿毫秒数
change.step|Zero-based step index|从零开始的步骤序号
change.track|Track identifier|轨道 ID
move.cable|Cable identifier|线缆 ID
move.from|Original endpoint|原端点
move.to|Proposed endpoint|新端点
expect.connections|Allowed connector changes|允许的连接变更
expect.connections.add|Connections to add|新增连接
expect.connections.remove|Connections to remove|删除连接
expect.connections.add[].from expect.connections.remove[].from|Source ID|起点 ID
expect.connections.add[].to expect.connections.remove[].to|Destination ID|终点 ID
expect.nodes|Allowed node changes|允许的节点变更
expect.nodes.add|New IDs|新增节点 ID
expect.nodes.remove|Removed IDs|删除节点 ID
expect.nodes.labels|Expected labels by ID|按 ID 指定的预期标签
expect.preserve|Unchanged layout requirements|布局保持要求
expect.preserve.positions|Keep existing positions|保留原位置
expect.preserve.routes|Keep existing routes|保留原路线
expect.version|Policy version|规则版本
""", zh)
    for name, schema in sorted(schemas.items()):
        body.extend(["## " + name, schema_table(schema, zh, labels)])
    return doc("mcp-tools", zh, ("MCP tool parameters", "MCP 工具参数"), ("Tool parameters", "工具参数"),
               ("Read the live input contract for each stdio tool.", "逐项查看本地 stdio 服务的工具输入类型、约束与枚举。"), body)


FIELD_TEXT = json.loads((ROOT / "tools/reference-fields.json").read_text())


def fields(zh):
    body = [("A dot steps into an object, `[]` selects each list item and `*` represents a user-defined key. "
             "Required fields apply only within their containing object. A dash means no listed range or enumeration. "
             "Use `isotopo validate` as well as schema validation for cross-field rules.",
             "点号表示对象层级，`[]` 表示列表项，`*` 表示自定义键。必填条件只应用于当前父对象。横线表示没有列出的范围或枚举。跨字段关系还需运行 `isotopo validate`。")[zh]]
    for file, title in (("dsl", ("Diagram", "图源")), ("motion", ("Motion", "动画"))):
        rel = "agent/schema/" + file + ".schema.json"
        schema = json.loads((DOCS / rel).read_text())
        body.extend(["## " + title[zh], "[JSON Schema](/" + rel + ")"])
        if file == "motion":
            steps = schema["$defs"]["track"]
            effects = ", ".join(map(code, steps["if"]["properties"]["effect"]["enum"]))
            body.append((
                f"For {effects}, each step requires `node` and `duration_ms`. Omit `from`, `to` and `speed`. "
                "Other effects require `from` and `to`. Omit `node` and set exactly one of `duration_ms` and `speed`. "
                "The tables list unconditional requirements within each object.",
                f"使用 {effects} 时，每步必填 `node` 和 `duration_ms`，不能传 `from`、`to` 或 `speed`。"
                "其余效果每步必填 `from` 与 `to`，不能传 `node`，`duration_ms` 与 `speed` 必须二选一。表中仅列对象内无条件必填项。")[zh])
        groups = {"": []}
        for row in properties(schema):
            key = row[0].split(".")
            section = key[0] if len(key) > 1 else ""
            if section == "nodes" and len(key) > 2:
                section = "nodes." + key[2].removesuffix("[]")
            if section == "theme" and len(key) > 2:
                section = "theme." + key[1]
            groups.setdefault(section, []).append(row)
        for name, rows in groups.items():
            if name:
                body.append("### " + name)
            body.append(schema_table(schema, zh, fields=rows))
        for name, group in schema.get("$defs", {}).items():
            if list(properties(group)):
                body.extend(["### " + name, schema_table(group, zh, fields=list(properties(group)))])
    return doc("fields", zh, ("Diagram and motion fields", "图源与动画字段"), ("Field index", "字段索引"),
               ("Check the JSON Schema types, required fields and constraints for diagrams and motion scores.",
                "核对图源和动画时间轴的字段、必填条件、取值范围与枚举。"), body)


# Keep each spelling tied to the parser that accepts it. Some names are overloaded.
OPTIONS = """
:main|General|通用
version|Print the installed version.|显示当前版本。
:setup|setup|setup
config PATH|Choose the client configuration file.|指定客户端配置文件。
print|Print the setup without modifying configuration.|打印配置，不写文件。
list|List supported clients.|列出支持的客户端。
:studio_background|studio|studio
blank|Start a new empty diagram.|新建空白图。
background|Leave Studio running after the command exits.|命令退出后保持服务运行。
:flags|render · snapshot · preview · repair|render · snapshot · preview · repair
layout ENGINE|D2 layout, dagre (default) or elk.|D2 布局引擎，默认 dagre，可用 elk。
projection VIEW|Override the canvas projection with iso or top.|用 iso 或 top 覆盖画布投影。
readable|Fill missing label and padding settings for documentation.|补全文档视图需要的标签与内边距设置。
theme NAME|Apply a built-in theme beneath explicit styles.|应用内置主题，保留显式样式。
repair|Enable automatic projection repair (default).|启用默认的投影修复。
no-repair|Skip automatic projection repair.|跳过投影修复。
report|Write report.json alongside rendered output.|在输出目录写入 report.json。
compose|Also align nearby parts during repair.|修复时额外对齐邻近部件。
write|Persist repair results. Omit for a dry run.|写回修复结果，省略时只预览。
:diagnostics|capabilities|capabilities
section KEY|Choose quickstart, full (default), or icons, shapes and themes for a query.|选择 quickstart、full（默认），或用 icons、shapes、themes 查询资源。
query NAMES|Look up up to 48 comma-separated names in the selected catalog.|在所选目录里查询最多 48 个名称，用英文逗号分隔。
:design|design|design
seal-requirements|Freeze the brief and inventory before drawing. For edits, pass the original project with --state.|画图前冻结原文和需求清单。修改已有工程时用 --state 指定原工程。
requirements FILE|With --deliver, compare the drawing to a frozen inventory and save the checks in requirements.json.|配合 --deliver 按冻结清单核对图源，将逐项结果写入 requirements.json。
repair-missing|Add uniquely evidenced links to the checked YAML copy. Requires --requirements. The input stays untouched.|配合 --requirements 只在交付副本中补齐有唯一依据的连线，保留原 YAML。
state FILE|Reuse the layout from layout-state.json or a saved .isotopo.json project.|沿用 layout-state.json 或 .isotopo.json 工程中的布局。
extract-source|Copy the editable source from a project to a new file. Existing files are protected.|从工程提取可编辑源文件，不覆盖已有文件。
purpose MODE|Choose overview, explanation or deployment.|选择 overview、explanation 或 deployment。
width PX|Set the target reading width in pixels.|指定阅读宽度，单位为像素。
readable|Use the reading layout for an automatic isometric scene.|按阅读宽度排列自动布局的等距图。
deliver|Check the saved project and export a local revision.|核验工程并在本地导出一个版本。
review-title TEXT|With --deliver, include a separate review.svg with a heading.|配合 --deliver 另附带标题的 review.svg。
review-summary TEXT|Add context under --review-title.|在 --review-title 下补充说明。
expect-graph FILE|With --deliver, compare with an independent graph JSON file.|与 --deliver 一起使用，核对独立的 JSON 清单。
reading-views|Generate additional reading views.|生成额外阅读视图。
reflow|Recompute layout for this run.|本次重新布局。
clone IDS|Clone the comma-separated node IDs.|复制指定节点，多个 ID 用逗号分隔。
reconnect INDEXES|Redirect selected connections to the clone.|将指定序号的连接转移到副本。
:review|review|review
insert FROM NEW TO|Check an insertion between two draw.io nodes.|检查两个 draw.io 节点间插入的新节点。
json|Write the comparison as JSON.|以 JSON 输出对比结果。
:verify|verify|verify
expect FILE|Read the expected changes from a rules file.|从规则文件读取允许的变更。
json|Write the verdict as JSON.|以 JSON 输出判定结果。
:bundle|bundle|bundle
png|Include raster exports.|同时生成 PNG。
check|Check the exported bundle.|检查导出包。
views FILE|Load named views from YAML.|读取 YAML 中的命名视图。
from ID|Start the selected path here. Pair with --to.|路径起点，配合 --to 使用。
to ID|End the selected path here.|路径终点。
edges INDEXES|Select connectors by comma-separated index instead of a path.|按序号选择连接，多个值用逗号分隔。
note TEXT|Include a note with the selection.|为所选内容附上说明。
:motion|motion|motion
expect FILE|Check motion changes against a policy.|对照规则检查变更动画。
scene ID|Limit the operation to one scene.|只处理指定场景。
projection VIEW|Select iso or top.|选择 iso 或 top 投影。
frames TIMES|Select comma-separated frame times in milliseconds.|指定帧时间，单位毫秒，逗号分隔。
video FORMAT|Export mp4 or gif.|导出 mp4 或 gif。
size WxH|Set the video dimensions in pixels.|设置视频宽高，单位为像素。
fps RATE|Set frames per second.|设置每秒帧数。
cover MS|Pick the cover frame by time.|按毫秒选择封面帧。
background COLOR|Set the video background. Quote #RRGGBB in a shell.|设置视频底色，命令行中用引号包住 #RRGGBB。
captions|Include captions in the export.|导出时包含字幕。
loop|Request looping playback.|请求循环播放。
json|Return machine-readable output.|以 JSON 返回结果。
:appearance|appearance build · apply|appearance build · apply
node ID|Target a node for apply.|指定要应用外观的节点。
preset NAME|Choose a preset from appearance list.|选择 appearance list 中的预设。
assembly FILE|Use a native assembly JSON file.|使用原生装配 JSON。
recipe FILE|Build from a custom recipe.|从自定义配方构建。
brief TEXT|Record intent alongside --recipe.|配合 --recipe 保存设计要求。
asset FILE|Reuse a saved asset JSON file.|复用保存的外观 JSON。
name NAME|Name the asset (up to 256 bytes).|命名外观资源，最多 256 字节。
reset|Restore the ordinary node shape.|还原节点默认形状。
output FILE|Write to a file instead of stdout.|写入文件，默认输出到标准输出。
:cloud|cloud|cloud
provider NAME|Select the provider for search or index.|指定检索或建索引的云厂商。
category NAME|Filter search by category.|按分类检索。
official|Search official services.|检索官方服务。
limit N|Return 1–100 services per search, default 20.|每次返回 1–100 项，默认 20。
offset N|Skip N matches, default 0.|跳过 N 项，默认 0。
version VERSION|Record the indexed pack version.|记录资源包版本。
source ORIGIN|Record the upstream source of the pack.|记录资源包来源。
license TERMS|Record the usage terms for the pack.|记录使用条款。
portable|Request a portable pack when indexing.|建立索引时请求可移植资源包。
template NAME|Insert a named template.|插入指定模板。
label NAME|Set the inserted component label.|指定插入组件的标签。
:import|import jaeger|import jaeger
list|List numbered requests with span and error counts. Use alone.|仅列出请求编号、Span 数和错误数，单独使用。
out DIR|Write the offline report, SVGs and editable sheets to a new directory.|将离线报告、SVG 和可编辑分图写入新目录。
trace N|Select a request in file order, starting at 1. Required for multiple requests.|按文件顺序选择一条请求，编号从 1 开始。多条请求时必填。
aliases FILE|Use approved display names from a private JSON map. The default masks service names.|使用私有 JSON 映射中的显示名。默认用代号替换服务名。
mode NAME|Use jaeger (default) for service hops or observed for cross-service parent and child spans.|默认用 jaeger 识别服务跳转。observed 仅显示跨服务的父子 Span。
:network|network render|network render
focus ID|Focus on one inventory item.|聚焦指定清单项。
failure KIND:ID|Simulate a failure, for example device:sw1.|模拟故障，例如 device:sw1。
move ID FROM TO|Preview moving one cable endpoint.|预览移动线缆端点。
check|Run network checks.|执行网络检查。
:drift|drift|drift
kubernetes FILE|Compare with a Kubernetes manifest.|对照 Kubernetes 清单。
terraform FILE|Compare with Terraform show JSON.|对照 Terraform show JSON。
"""


def options(zh):
    body = [("Start with the [command guide](/reference/cli) for positional inputs and exit codes. "
             "Uppercase words are placeholders. A flag without a value is a switch. "
             "Use `isotopo --help` for usage. Pass appearance options before the input path.",
             "先查阅[命令指南](/zh/reference/cli)中的位置参数和退出码。大写词代表要替换的值，没有值的选项是开关。运行 `isotopo --help` 查看用法。外观选项写在输入路径之前。")[zh]]
    known = set()
    for section in OPTIONS.strip().lstrip(":").split("\n:"):
        header, *lines = section.splitlines()
        parser, en, cn = header.split("|")
        body.append("## " + (cn if zh else en))
        rows = []
        for line in lines:
            flag, en, cn = line.split("|")
            known.add((parser, flag.split()[0]))
            rows.append([code("--" + flag), cn if zh else en])
        body.append(table(("Option | Effect", "选项 | 用途")[zh], rows))
    found = set()
    for f in CLI.glob("*.go"):
        if f.name.endswith("_test.go"):
            continue
        raw = f.read_text()
        flags = re.findall(r'"--([a-z][\w-]*)', raw)
        flags += re.findall(r'\.(?:Bool|String|Int|Float64)(?:Var)?\((?:&\S+, )?"([\w-]+)"', raw)
        found.update((f.stem, k) for k in flags if k != "help")
    # setup forwards these to clients. The onboarding shortcut also accepts studio --blank.
    found -= {("setup", "global"), ("setup", "scope"), ("onboarding", "blank")}
    if known != found:
        raise ValueError(f"CLI options changed: {known ^ found}")
    body.append("## 核对每一跳" if zh else "## Check every hop")
    body.append("先把请求和清单写进 `requirements.yaml`。在画图前冻结它，防止检查时照抄了图里的遗漏。" if zh else
                "Save the request and inventory in `requirements.yaml`. Freeze it before drawing so a missing hop cannot disappear from the checklist.")
    body.append("""```yaml
brief: Scanner → Inbox → Archive
nodes:
  - {id: scan, label: Scanner}
  - {id: inbox, label: Inbox}
  - {id: archive, label: Archive}
edges:
  - {from: scan, to: inbox}
  - {from: inbox, to: archive}
```

```sh
isotopo design --seal-requirements requirements.yaml contract.json
isotopo design --deliver --requirements contract.json --repair-missing scene.yaml drawing
```""")
    body.append("`scene.yaml` 是使用相同节点的图源。`requirements.json` 逐项区分原文可独立识别的关系、清单声明和父工程要求。省略 `--repair-missing` 可只检查。已有工程编辑时，两条命令都加 `--state project.isotopo.json`，清单写本次请求和增量，删除的边放进 `remove`。工程保留摘要与必要的节点、关系和标签，本地清单含原始请求，请按需分享。" if zh else
                "Use the same nodes in `scene.yaml`. The revision’s `requirements.json` distinguishes links independently identified in the brief from inventory assertions and inherited links. Omit `--repair-missing` to check only. For edits, pass `--state project.isotopo.json` to both commands. Supply the new brief and changes only, with deleted edges in `remove`. Projects retain hashes, roles, labels and relationships. The local inventory file contains the original request.")
    return doc("options", zh, ("Command-line options", "命令行选项"), ("CLI options", "CLI 参数表"),
               ("Find a flag by command, including options shared by several commands.", "按命令查找选项、参数格式和默认行为。"), body)



ROUTES = """
:Source and preview|图源与预览
POST privacy|X-Isotopo-Privacy|Same-origin local Studio only. Use `status`, `open`, `enable` or `disable` to check the setting, register the first open or update [usage statistics](/privacy). No project body or ID.|仅限本地 Studio 同源请求。用 `status`、`open`、`enable` 或 `disable` 查看设置、登记首次打开或更改[使用统计](/zh/privacy)。不传工程和标识。
GET ping|—|Check that the server is listening.|检查进程是否可用。
GET source|—|Read the current file and ETag.|读取磁盘文件和 ETag。
POST render|source · ?format, projection|Preview SVG and diagnostics in memory.|在内存中生成 SVG 和诊断结果。
POST save|source · ?format|Write to the bound file. Returns ok, path and bytes or layout_state.|写回当前文件，返回 ok、path 以及 bytes 或 layout_state。
:Editing|编辑
POST fields|source · ?kind, id, ci, uilang|Read localized fields and appearance, or scopes for kind=scopes.|获取本地化字段及外观，kind=scopes 时返回分组。
POST edit|source · ?kind, id, ci, f|Apply URL-encoded JSON field changes in f.|用 f 传递经 URL 编码的 JSON 字段变更。
POST move|source · ?kind, id, ids, ci, dwx, dwy, snap, wp, segment|Move a node, waypoint or segment by world coordinates.|按世界坐标移动节点、途经点或线段。
POST op|source · ?op, kind, id, ci|Apply a structural edit. See the operation table.|执行结构编辑，参数见下表。
GET appearances|—|List built-in node appearances.|列出内置节点外观。
POST appearance|JSON source, appearance, previous|Preview a node appearance with the current layout.|结合当前布局预览节点外观。
:Cloud services and components|云服务与组件
GET services|?q, provider, category, official, offset|Search in pages of 12. Use official=1 for official services.|每页 12 项，用 official=1 筛选官方服务。
GET cloud-templates|—|List templates and IDs.|列出模板及 ID。
POST cloud-templates|source · ?id|Insert a template and return source and ids.|插入模板，返回 source 和 ids。
POST service-audit|source|Check service references in the diagram.|核查图中的服务引用。
POST service-pack|ZIP · ?install|Inspect pack metadata. Only install=1 persists the pack.|检查包元数据。只有 install=1 才会安装。
POST component|JSON source, group, component, label|Extract a group or insert a component with an optional label.|提取分组或插入组件，可指定标签。
:Project files only|仅限工程文件
POST requirements|source, previous, X-Requirements|Check the submitted project against its inventory and preview safe link additions without saving.|按工程清单核对本次图源，预览可安全补齐的连线，不写盘。
POST project-delivery|If-Match|Check and export the saved project to a sibling revision directory.|核验已保存的工程并将版本导出到同级目录。
POST project-copy|JSON project, name|Create a sibling project without rebinding the editor.|在同目录创建副本，编辑器仍指向原工程。
POST review|JSON before, after, expect · ?download|Compare inline projects. Returns result and views. Request download=changes for the change archive.|对比两个内联工程，返回 result 和 views。用 download=changes 获取变更包。
POST bundle|JSON project, views, selection, note, approved|Download the handoff archive for the selected views.|下载所选视图的交付压缩包。
POST motion|JSON project, score, options, add, change, organize, revision, download|Preview scenes, timeline and SVG or download an export.|预览场景、时间轴和 SVG，或下载导出文件。
:Network inventory only|仅限网络清单
POST network|JSON source, focus, failure, move|Open a .network.yaml inventory to request a network drawing packet.|打开 .network.yaml 清单后可请求网络绘图数据。
"""


def http(zh):
    body = [("Run `isotopo serve scene.d2` on a trusted local machine. The default origin is `http://localhost:8731`. "
             "Keep this file editor on loopback. [Try a read-only request](/reference/examples).",
             "在可信的本机运行 `isotopo serve scene.d2`。默认地址为 `http://localhost:8731`。编辑器可以写入文件，请保留本地访问限制。[运行只读示例](/zh/reference/examples)。")[zh],
            ("`?` denotes query parameters. For `source`, send the raw source bytes. Use `format=yaml`, `json` or `d2` and `projection=iso` or `top`. "
             "For JSON send `Content-Type: application/json`. ZIP uploads need `Content-Type: application/zip` and `X-Isotopo-Import: pack`.",
             "`?` 后是查询参数。`source` 表示直接发送图源内容。`format` 可选 `yaml`、`json` 或 `d2`，`projection` 可选 `iso` 或 `top`。JSON 请求设置 `Content-Type: application/json`。上传 ZIP 需同时设置 `Content-Type: application/zip` 和 `X-Isotopo-Import: pack`。")[zh],
            ("With a `.isotopo.json` project, wrap raw source requests in JSON with `source` and `previous` (the prior `layout_state`). "
             "Optional keys are `purpose`, `width` and `reflow`. Keep the same source format. A network inventory uses a separate server with just the network API.",
             "打开 `.isotopo.json` 工程时，所有标为 `source` 的原始图源请求都要改用 JSON，携带 `source` 和 `previous`（上一次的 `layout_state`）。可选 `purpose`、`width`、`reflow`，图源格式须保持不变。网络清单使用独立服务，只提供网络接口。")[zh]]
    routes = set()
    for group in ROUTES.strip().lstrip(":").split("\n:"):
        header, *lines = group.splitlines()
        body.append("## " + header.split("|")[zh])
        rows = []
        for line in lines:
            key, args, en, cn = line.split("|")
            route = key.replace(" ", " /api/")
            routes.add(route)
            rows.append([code(route), code(args) if args != "—" else args, cn if zh else en])
        body.append(table(("Endpoint | Inputs | Result", "接口 | 输入 | 返回与行为")[zh], rows))
    found = set()
    for f in CLI.glob("serve*.go"):
        if not f.name.endswith("_test.go"):
            found.update(re.findall(r'mux.Handle(?:Func)?\("((?:GET|POST) /api/[\w-]+)"', f.read_text()))
    if routes != found:
        raise ValueError(f"Studio routes changed: {routes ^ found}")
    body.extend([("## Operation arguments", "## 编辑操作参数")[zh],
                 ("Use `kind=node` with `id` or `kind=edge` with connector index `ci`. Repeat `part` for multiple parts. "
                  "For segment dragging, supply `ci`, `segment`, `dwx` and `dwy` together and omit `wp` and `ids`.",
                  "节点使用 `kind=node` 和 `id`，连线使用 `kind=edge` 和连接序号 `ci`。多选时重复传入 `part`。拖动线段时同时传入 `ci`、`segment`、`dwx`、`dwy`，省略 `wp` 和 `ids`。")[zh],
                 table(("Value of `op` | Additional query keys", "`op` 的值 | 额外查询参数")[zh], [
                     [code(k), code(v)] for k, v in [
                         ("add, delete, duplicate", "kind, id, ci"), ("add-edge", "from, to, fanchor, tanchor, arrow"),
                         ("reparent", "target"), ("clone", "part, reconnect"), ("scope, arrange", "part, action, label, color, scale"),
                         ("service", "ref, centerX, centerY, parent, view")]]),
                 ("## Reading a response", "## 读取响应")[zh],
                 ("A preview contains `svg`, `issues`, `model`, `routes`, `screenLabels`, `planLabels`, `layout_state` and `report`. "
                  "A successful edit also includes updated source in `yaml`. Inspect it before saving. The `appearance` object accepts `node`, `preset`, `reset`, `fields`, `assembly`, `glb` and `name`.",
                  "预览包含 `svg`、`issues`、`model`、`routes`、`screenLabels`、`planLabels`、`layout_state` 和 `report`。成功编辑后还会返回 `yaml`，检查新图源后再保存。`appearance` 对象可传 `node`、`preset`、`reset`、`fields`、`assembly`、`glb` 和 `name`。")[zh],
                 ("Send the latest `ETag` as `If-Match` on save. A `412` means the file changed. Keep your draft and fetch the new source. "
                  "Read error bodies as text. Use `/` for the editor, `/topology.svg` for the drawing and `/nodes/` for the node gallery.",
                  "保存时将最新的 `ETag` 作为 `If-Match` 发送。遇到 `412` 表示磁盘文件已变化，请保留草稿并重新读取图源。错误正文按文本读取。访问 `/` 打开编辑器，`/topology.svg` 查看图纸，`/nodes/` 浏览节点。")[zh]])
    return doc("http", zh, ("Studio HTTP API", "Studio HTTP 接口"), ("Studio HTTP", "Studio HTTP"),
               ("Inspect a local file, preview edits and save with conflict detection.", "在本地读取文件、预览改动并在保存时检查冲突。"), body)



def examples(zh):
    body = [
        ("Open a new directory with `isotopo` on your PATH. Run the first two sections in order. "
         "The remaining examples are independent. The diagram uses two D2 nodes and one directed connection.",
         "在空目录中打开终端，确认能直接运行 `isotopo`。先按顺序运行前两节，之后可以按需选择接口。示例使用两个 D2 节点和一条有向连接。")[zh],
        ("## Validate and render", "## 校验并出图")[zh],
        r"""```bash
printf 'api -> db\n' > scene.d2
isotopo validate scene.d2
isotopo render --projection top scene.d2 out
```""",
        ("Expect an empty `issues` array. Open `out/topology.svg` to see the connection from api to db. "
         "Use `out/topology.html` to inspect the interactive drawing.",
         "预期 `issues` 为空数组。打开 `out/topology.svg` 检查从 api 指向 db 的连线。打开 `out/topology.html` 查看可交互的图纸。")[zh],
        ("## Save an editable baseline", "## 保存可编辑的基线")[zh],
        """```bash
isotopo design scene.d2 plan
isotopo review plan/project.isotopo.json plan/project.isotopo.json --json
```""",
        ("This compares a project with itself. Check `connections.preserved` equals 1. "
         "After your next edit, replace the second path with the new project to see what changed.",
         "这里将工程与自身比较，`connections.preserved` 应为 1。修改后把第二个路径换成新工程，即可比较前后差异。")[zh],
        ("## Preview over HTTP", "## 通过 HTTP 预览")[zh],
        ("In the same directory, start a local Studio server. Keep this terminal open.",
         "在当前目录启动本地 Studio 服务，保持终端开启。")[zh],
        """```bash
ISOTOPO_PORT=8731 isotopo serve scene.d2
```""",
        ("In another terminal in that directory, send the file with curl. Open `preview.json` and check that `svg` contains the drawing. "
         "This call leaves the file unchanged. Stop the server with Ctrl+C.",
         "在同一目录另开终端，使用 curl 发送文件。打开 `preview.json` 检查 `svg` 字段。此调用保留原文件，完成后按 Ctrl+C 停止服务。")[zh],
        r"""```bash
curl -fsS --data-binary @scene.d2 \
  'http://127.0.0.1:8731/api/render?format=d2&projection=top' > preview.json
```""",
        ("## Call an MCP tool", "## 调用 MCP 工具")[zh],
        ("Put `isotopo-mcp` on PATH. Send one JSON-RPC request on stdin. The response should contain `isError: false`.",
         "将 `isotopo-mcp` 加入 PATH。通过标准输入发送一条 JSON-RPC 请求，预期返回 `isError: false`。")[zh],
        r"""```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"iso_validate","arguments":{"format":"d2","dsl":"api -> db"}}}' | isotopo-mcp
```""",
        ("## Render in Go", "## 用 Go 直接渲染")[zh],
        ("Save this as `main.go` in a fresh directory. The library returns SVG text, diagnostics and an error. Keep diagnostics on stderr to produce a clean file.",
         "在另一个空目录将代码保存为 `main.go`。库会返回 SVG 文本、诊断和错误。诊断写入标准错误，避免混入 SVG 文件。")[zh],
        """```go
package main

import (
    "fmt"
    "os"

    isotopo "github.com/NexusFox88/iso-topology"
)

func main() {
    svg, issues, err := isotopo.RenderSource("d2", []byte("api -> db"))
    for _, issue := range issues {
        fmt.Fprintln(os.Stderr, issue.Path, issue.Message)
    }
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
    fmt.Print(svg)
}
```""",
        """```bash
go mod init example.org/diagram
go get github.com/NexusFox88/iso-topology@latest
go run . > diagram.svg
```""",
        ("Open `diagram.svg`. The module command downloads the latest release. For a checkout, run the example against the local module instead.",
         "打开 `diagram.svg` 查看结果。安装命令会下载最新发行版。在源码仓库内测试时可直接使用本地模块。")[zh],
    ]
    return doc("examples", zh, ("One diagram, four interfaces", "一张图，四种调用方式"), ("Runnable examples", "可运行示例"),
               ("Render a two-node diagram with the CLI, preview it over HTTP, validate it through MCP and embed it with Go.",
                "从命令行生成图纸，通过 HTTP 预览，用 MCP 验证，再把渲染能力嵌入 Go 程序。"), body)



def routes(config):
    menus = {}
    for lang in config["navigation"]["languages"]:
        if lang["language"] not in ("zh", "en"):
            continue
        prefix = "zh/" if lang["language"] == "zh" else ""
        tabs = [t for t in lang["tabs"] if any(
            prefix + "reference" in g["pages"] for g in t.get("groups", []))]
        if len(tabs) != 1:
            raise ValueError("Missing Reference tab for " + lang["language"])
        groups = [g["pages"] for g in tabs[0]["groups"]]
        menus[prefix] = [[p.removeprefix(prefix) for p in group if p.startswith(prefix)] for group in groups]
        if any(len(a) != len(b) for a, b in zip(groups, menus[prefix])):
            raise ValueError("Incorrect locale in Reference")
    if menus[""] != menus["zh/"]:
        raise ValueError("Reference navigation differs by language")
    return [slug for group in menus[""] for slug in group]


def page(slug):
    return DOCS / (slug + (".mdx" if slug in ("reference", "zh/reference") else ".md"))


def table_shapes(text):
    return [(len(t.splitlines()) - 2, t.splitlines()[1].count("|") - 1)
            for t in re.findall(r"(?:^\|[^\n]*\n){2,}", FENCE.sub("", text) + "\n", re.M)]


def blocks(text):
    return [(lang.strip(), body) for _, lang, body in FENCE.findall(text)]


def compare(slug, en, zh):
    if not re.search(r'^title: .*[\u4e00-\u9fff]', zh, re.M):
        raise ValueError(f"{slug}: missing Chinese title")
    if blocks(en) != blocks(zh):
        raise ValueError(f"{slug}: code examples differ")
    if table_shapes(en) != table_shapes(zh):
        raise ValueError(f"{slug}: table sizes differ")
    return {key: hashlib.sha256(value.encode()).hexdigest()
            for key, value in (("en", en), ("zh", zh))}


def check(write=False, reviewed=()):
    nav = routes(json.loads((DOCS / "docs.json").read_text()))
    generated = {}
    schemas = tool_schemas()
    for zh in (False, True):
        for slug, content in [go_functions(zh), fields(zh), mcp(zh, schemas), options(zh), http(zh), examples(zh)]:
            generated[slug] = content
    for slug, expected in generated.items():
        if slug.removeprefix("zh/") not in nav:
            raise ValueError(f"Generated page not in navigation: {slug}")
        if write:
            page(slug).write_text(expected)
        elif not page(slug).exists() or page(slug).read_text() != expected:
            raise ValueError(f"{slug}: regenerate with python3 tools/reference.py --write")
    old = json.loads(LOCK.read_text()) if LOCK.exists() else {}
    current = {}
    for slug in nav:
        hashes = compare(slug, page(slug).read_text(), page("zh/" + slug).read_text())
        if slug in generated:
            continue
        current[slug] = hashes
        if write and slug in old and slug not in reviewed:
            if sum(hashes[k] != old[slug][k] for k in hashes) == 1:
                raise ValueError(f"{slug}: only one locale changed. Update both or review with --reviewed {slug}")
    if write:
        LOCK.write_text(json.dumps(current, indent=2, sort_keys=True) + "\n")
    elif current != old:
        changed = sorted(k for k in set(current) | set(old) if current.get(k) != old.get(k))
        raise ValueError(f"Review translations of {changed} then run python3 tools/reference.py --write")
    print(f"Reference synchronized: {len(nav)} bilingual pages, {len(schemas)} MCP tools.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument("--check", action="store_true", help="Verify source contracts, translations and examples")
    action.add_argument("--write", action="store_true", help="Regenerate both locales and record reviewed page pairs")
    parser.add_argument("--reviewed", action="append", default=[], metavar="SLUG",
                        help="Acknowledge a reviewed single-language editorial change for one route")
    args = parser.parse_args()
    check(args.write, args.reviewed)

---
title: "扩展绘图引擎"
sidebarTitle: "扩展开发"
description: "为形状、布局和字段编辑器添加能力，验证 CLI、Go 和 Studio 的行为一致。"
---

## 新增形状

先定义几何、边界和样式，再登记名称、别名与默认高度。更新能力报告和形状分类，确认 Studio 选择器可以发现该形状。用最小图源分别渲染等距图和平面图。

```sh
go test ./tests/integration -run '^TestGolden/node/<name>$' -update
go test ./tests/integration -run '^TestGolden/node/<name>$' -count=1
scripts/check.sh core
scripts/check.sh wasm
```

检查图形差异后再决定是否接受基准变化。不要用更新基准掩盖已有图形回归。

## 新增组合能力

在数据模型中定义字段与零值语义，同步解析、校验和布局解析器。自动推导的坐标只用于本轮渲染。检查旧项目在未设置新字段时是否保持相同输出。更新生成器和示例后再生成 JSON Schema。

## 在 Studio 中暴露字段

为详情编辑器声明字段类型、默认值和本地化文本。区分继承值与显式值。用包含注释的 YAML 测试编辑和撤销，并核实浏览器能重新打开文件。

## 新布局引擎

在布局选择入口加入新标识，明确支持的格式、失败方式和默认回退。用一组有嵌套、长标签和交叉边的图检查稳定性。

```sh
scripts/check.sh core
scripts/check.sh studio
```

## 验证

```sh
scripts/check.sh core
scripts/check.sh wasm
go run ./tools/gen-docs
go run ./tools/gen-discovery
```

## 实现位置

| 契约|源码|关联功能 |
| --- | --- | --- |
| 形状几何 | `iso25d/shapes.go` | 能力目录和 Studio 图标 |
| 形状选项 | `CapabilityReport()` | `ShapeOptions()` 派生结果 |
| DSL 字段 | `internal/model/dsl.go` | 校验与 JSON Schema |
| 详情编辑 | `internal/editing/field_schema.go` 和 `fields.go` | 有效值、本地化和源文件编辑 |
| 图标 | `iso25d/brand_icons.go` | 图标索引 |
| HTTP | `cmd/isotopo/serve.go` | 浏览器回归 |
| 公共 Go API | 根目录 `api_*.go` | `tests/compat/` 外部调用测试 |

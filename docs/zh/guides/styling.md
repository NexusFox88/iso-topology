---
title: "让读者先看到需要检查的路径"
sidebarTitle: "配色与图标"
description: "用一个报表查询示例练习选色、节点材质和品牌图标，检查缩小时的可读性。"
---

在[只读副本示例](/assets/read-routing/replica.isotopo.json)里，订单写入和主从复制用紫色。要审查的报表读取单独用绿色，标签也说明了两个数据库的角色。

![绿色查询到达副本，紫色路径保持原样](/assets/read-routing/replica.svg)

## 在浅色画布上试一种材质

下载[三节点示例](/assets/first-diagram.yaml)。`theme.palette` 里的 `top`、`left` 和 `right` 控制三个面的颜色。只调浅顶面，保留较暗的侧面，再检查标签与顶面的对比度。

```bash
isotopo render first-diagram.yaml preview
```

打开 `preview/topology.svg` 并缩到目标展示宽度。先读标签，再看图标。相同角色用同一种材质，状态变化用线型和文字补充。需要使用本地 SVG 时，参考[自定义 Logo](/zh/examples/custom-logos)。

[主题字段](/zh/reference/dsl-theme) · [形状和几何](/zh/reference/shapes-geometry) · [图标目录](/zh/agent/ICONS)

## 把局部样式提取为主题

先设置全局调色板，再给重复出现的部件指定命名预设。每次只改一种属性，重新渲染以确认影响范围。

```yaml
theme:
  palette: {top: "#EBEDFF", left: "#8298E1", right: "#B1BFF7"}
  stroke: {color: "#253F7F", width: 1.6}
  text: {family: Source Sans Pro, weight: "600", size: 30, color: "#172951"}
```

在部件上按名称引用预设，保留必要的局部覆盖。

```yaml
theme:
  presets:
    service:
      palette: {top: "#FFFFFF", left: "#DCE4DE", right: "#B8CDC1"}
      stroke: {color: "#52635B", width: 1}
```

[English](/guides/styling)

## 在工程副本中试一试

<a id="edit-databricks"></a>

**Databricks** · [`databricks.isotopo.json`](/assets/plates/databricks.isotopo.json)

加粗 Unity Catalog 的轮廓，区别于计算节点。

<a id="edit-snowflake"></a>

**Snowflake** · [`snowflake.isotopo.json`](/assets/plates/snowflake.isotopo.json)

突出报表客户端依赖的授权视图。

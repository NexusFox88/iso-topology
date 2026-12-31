# Which consumers still receive version one?

Use Node 24 and isotopo 0.32.0 on PATH. With resvg installed add `--png` for print. Each run creates a new directory suitable for a private PR attachment.

```sh
node export.mjs orders.json orders/events/OrderCreated@1.0.0 1 orders-v1 --png
node export.mjs orders.json orders/events/OrderCreated@2.0.0 1 orders-v2
node --test test.mjs
```

Open index.html or use events.mmd in an ADR. Version one connects to four services. Version two connects only to Warehouse. One hop follows incident relationships in either direction while keeping publisher and subscriber arrows. Use 1–8 hops. Remove the output directory to roll back.

The sample extends the [PaymentService example](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/3938fa9/network-events) read through EventCatalog SDK 2.35.0 with a second version. Use only reviewed snapshots. Resolve version ranges and apply your catalog's permissions and export filters **before** constructing this input. The CLI does not have that access. Supply explicit visible services and events by catalog, type, ID and version, then list their approved edges. Remove private relationships even when both endpoints are visible. Only the fields used by the diagram are copied. Missing and hidden endpoints, contacts and cross-catalog references are excluded. Keep this step separate from catalog generation and existing diagram.mdx files. Apache-2.0.

## 谁还在消费旧事件？

用 Node 24 和 isotopo 0.32.0 在当前目录运行上面的两条导出命令。没有 resvg 时去掉 `--png`。打开两个目录里的 index.html，v1 连接四个服务，v2 只连接 Warehouse。把 orders.json 换成自己审核过的快照时，先在宿主侧按权限过滤，再传入确切的目录、类型、ID 和版本。删除结果目录即可撤销。

# Trace a database dependency in Quarkus Dev UI

Which HTTP resource depends on H2? Start in a running application. Choose **Component map** under **iso-topology** in Dev UI. Select **H2** in **Trace back from**. ParcelStore, Dispatch and ParcelApi stay highlighted when you switch to **Isometric**. The arrows point from each class to its dependency.

## Run the sample

Extract the iso-topology-quarkus 0.1.0 archive. Use JDK 21 or later, Maven 3.9, Bash and a current browser on localhost. The first Maven run needs access to Maven Central or a populated local cache. The viewer loads its renderer locally when you first open the page.

```sh
bash install.sh
cd example
mvn -Pcomponent-map io.quarkus:quarkus-maven-plugin:4.0.2:dev
```

Open [Dev UI](http://localhost:8080/q/dev-ui/). For a live edit, use another terminal in `example`.

```sh
curl http://localhost:8080/parcels/QK-104
git apply check-digit.patch
curl http://localhost:8080/parcels/QK-104
```

Once Quarkus picks up the file change, the parcel code ends in `-5`. A CheckDigit bean and one injection appear alongside the original seven components. Repeat the request if the first one precedes the dev-mode scan. Undo with `git apply -R check-digit.patch` and repeat the request.

**Open snapshot** accepts a local architecture model with `nodes` and `edges`. Try `example/shop.json` to follow the two Kafka topics in opposite directions. The Shop example is a hand-authored model of [two messages in the Quarkus prototype](https://github.com/NexusFox88/iso-topology-diagrams-example/tree/main/shop). **Back to app** restores the current CDI graph. **Save project** downloads a diagram with display names and relationship labels. Review these before sharing.

## Use your application

For Quarkus 4.0.2, copy the `component-map` Maven profile from `example/pom.xml` into your application. Enable it only in local dev mode. Restart without `-Pcomponent-map` to disable the viewer. Remove the profile to uninstall it. No application class or configuration file needs changing. To remove the local installation too, remove only version 0.1.0 of the three iso-topology-quarkus artifacts under `io/github/nexusfox88` in your Maven cache.

The page shows resolved application CDI injections including the default H2 DataSource. Framework beans, self references and unresolved targets are excluded. Dependencies are declarations. The page does not observe requests, SQL or live Kafka traffic. Named sources use their qualifier. A snapshot can also declare messages or calls. Limit each map to 40 nodes, 256 relationships and 2 MiB. Duplicate IDs, dangling links and self-loops fail visibly. Read the relationship list for full names.

## Build from the iso-topology repository

```sh
bash integrations/sdk/build-worker.sh
bash integrations/quarkus/package.sh
```

Apache-2.0. The deployment JAR includes dependency notices in `META-INF/sdk`. The extension uses the Dev UI build-time data module and dev connection state in Quarkus 4.0.2. Retest on Quarkus upgrades.

## 中文使用说明

用 JDK 21 以上版本、Maven 3.9 和 Bash，解压后运行上面的三行命令。首次运行需要下载 Maven 依赖，缓存齐备后可离线使用。打开 Dev UI 的 **Component map**，从 **H2** 反查经过 ParcelStore、Dispatch 的 ParcelApi。切换平面和等距视图时，选中关系保持不变。应用补丁后再次请求，观察新增的 CheckDigit 和一条注入关系。

图上展示应用 CDI 注入声明。框架内部对象及无法解析的注入不在图中。**Open snapshot** 可导入 `example/shop.json`，单独查看 Kafka 双向消息。每个快照最多 40 个组件、256 条边和 2 MiB。分享工程前检查组件名与标签。去掉 `-Pcomponent-map` 重启即可关闭，删除对应 Maven profile 即可移除。

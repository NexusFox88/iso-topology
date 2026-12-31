# Inspect two clusters without mixing up checkout

Open the example under a local server and switch the north diagram to the top view. Expand Resources by kind and choose checkout under Deployment. Compare its cluster, namespace and UID with the identically named object in the south diagram. Selection and zoom stay in their own panels.

## Try the standalone example

From the unpacked directory, run `python3 -m http.server 8888 --bind 127.0.0.1` and open http://127.0.0.1:8888. Stop with Ctrl+C. For a browser check, install Playwright for Python and run `python3 check.py . chrome` with Chrome installed. Omit chrome to use Playwright Chromium.

## Add an optional route

Copy route.jsx, demo.mjs and the **built** viewer.mjs into an existing Headlamp plugin that provides React and @kinvolk/headlamp-plugin. Import the route once from the entry point and open /checkout-diagrams. See [route registration](https://headlamp.dev/docs/latest/development/api/plugin/registry/functions/registerroute/). Remove the import and rebuild to uninstall.

This exercise uses synthetic snapshots. It never calls a Kubernetes API or changes an object. For real data, the host must check access before preparing either projection, exclude unauthorized resources from both and discard the old view on a cluster or permission change. The allowed flag controls display only. Only pass trusted local render results. Use a separate viewer per cluster and namespace. Call the returned cleanup function on unmount. The browser test covers the viewer lifecycle, not a running Headlamp cluster or a kro controller.

## Build from source

With Node 24, isotopo 0.32.0 and the repository checkout run

```sh
npm ci --prefix integrations
ISOTOPO_BINARY="$(command -v isotopo)" node integrations/headlamp/build.mjs new-demo
python3 integrations/headlamp/check.py new-demo chrome
```

The route and check script are next to this guide. The build emits the two local modules and index.html. Apache-2.0.

## 同名服务会选错集群吗？

解压后在当前目录运行上面的本地服务器命令，打开 http://127.0.0.1:8888。切换北区视角，展开 Deployment 并选中 checkout，南区的视角和选中状态应保持不变。这个例子用本地快照，接入真实集群前由宿主先完成权限过滤。按 Ctrl+C 关闭示例，集成到插件后可移除路由导入并重新构建。

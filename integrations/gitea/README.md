# Read a diagram on a Gitea repository page

Start with a static export. On a trusted build machine install Node 24, Python 3.12, isotopo 0.32.0 and resvg. Keep the plates folder next to gitea.

```sh
node prepare.mjs example.isomap booking
python3 -B test_preview.py
```

Commit the resulting PNG, README, Studio project and services.isomap together. Open the README in Gitea and follow the project link to edit your own copy. Replace example.isomap with a list of short service names and directed pairs. Use at most 24 names, 64 links and 16 KiB. Only the connections are rendered.

## Optional plain-text preview

On a disposable server copy preview.py to a read-only /opt/diagram directory and merge the [markup section](markup.ini) into app.ini. Use absolute paths for the Python interpreter and timeout on your server. Follow the [Gitea external renderer guide](https://docs.gitea.com/administration/external-renderers/). Limit execution time and memory at the host, deny network and filesystem access to repository data, and keep default sanitization. Restart and open services.isomap. The renderer reads bounded JSON from stdin and returns a list of connections. The chart itself is prebuilt. No renderer is registered for Markdown. If process isolation is unavailable, keep the static path only.

Checked on Gitea 1.24.6 in a local instance. Remove the markup section and restart. Raw JSON and the committed PNG remain readable. The example has no Kroki dependency. Apache-2.0.

## 在 Gitea 里查看服务连接

按上面的命令生成目录，一起提交 README、PNG 和工程。先确认仓库页面在没有插件时也能看图。可选的服务端预览只接收受限的 .isomap 输入，只显示连接清单。仅在有隔离和资源限制的测试实例启用。移除对应配置并重启后，原 JSON 和已提交图片仍可读。

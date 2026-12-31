# Test termination labels in a separate Topology Views checkout

This optional patch targets [netbox-topology-views 91040d0](https://github.com/netbox-community/netbox-topology-views/tree/91040d00535e68ff5d81ba320a96b183aa9ae213), Apache-2.0. It changes the exported XML and adds interface IDs to cable data when termination labels are enabled. It respects the two display switches separately. The edge uses plain text, leaving each tooltip in the original topology alone.

Use a clean copy of that revision outside your active NetBox installation. In this folder set `SRC` to the trusted checkout and run

```sh
git -C "$SRC" apply --check "$PWD/ports.patch"
git -C "$SRC" apply "$PWD/ports.patch"
python3 check.py "$SRC" switches.drawio
git -C "$SRC" apply --reverse "$PWD/ports.patch"
```

Open `switches.drawio` in draw.io. Both devices are named Switch. The connector should show C17 and the two interfaces B08 and eth1. The test runs two source functions with an in-memory icon and simulated terminations. It covers four visibility settings. Use an isolated development site to verify database selection and permissions before enabling the patch. Never point the test at untrusted Python source.

在干净的上游固定版本中应用补丁。测试使用内存图标及模拟端口，分别检查线缆和端口标签的四种组合。用 draw.io 打开生成文件，核对重名设备之间的 C17。最后一条命令撤销补丁。实际站点的权限和数据读取需在隔离环境中另验。

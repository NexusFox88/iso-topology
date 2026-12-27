# Move one cable in Cursor

This is a local Office network exercise. It includes a native iso-topology MCP executable for the platform named on the ZIP. Use Node.js 20 or newer. No npm install, Go build or global Cursor configuration is needed. On Linux, if your archive utility dropped the executable bit, run `chmod +x bin/isotopo-mcp` in the extracted folder.

1. Extract the whole ZIP. From the extracted directory run `node start.mjs`.
2. In Cursor, open only the new **Office-C17** folder. Review `.cursor/mcp.json`. The paths point back to this kit. In the Command Palette, run **Open Customize**, choose **MCPs** and enable **office-c17** for this folder.
3. Choose just `read_ticket` and `preview_ticket` for the exercise. The kit limits its own server only. Disable any other tools you do not want the agent to use. Paste this into the agent chat.

> Use only office-c17. Do not search, read files or run commands. Read the Office ticket. If Build 02 moves from Access A jack 08 to Access B jack 08, preview it. Show the changed ports, the number of unchanged routes and the review and replay links. Leave the original alone.

Open **Office-C17/proposal/review.html** in a browser. Trace the orange cable to Build 02. The label should be **C17 · B08**. Play the move, then check **review.json** for eight preserved connections. No devices should move.

For a second run, use `node start.mjs Office-Retry` and open the new folder. Keep the kit in place while working. Share just the **proposal** directory. The generated Cursor settings contain local file paths.

## 在 Cursor 里换一根线

请选与电脑系统和架构对应的压缩包，完整解压。需要 Node.js 20 或更高版本。包里已附带本机运行的 MCP 程序。Linux 下如果解压工具丢失了执行权限，在解压目录运行 `chmod +x bin/isotopo-mcp`。

1. 在解压目录运行 `node start.mjs`，用 Cursor 单独打开新建的 **Office-C17** 文件夹。
2. 看一下 `.cursor/mcp.json`，确认路径指向刚解压的文件。在命令面板运行 **Open Customize**，选择 **MCPs**，为当前目录启用 **office-c17**。这次练习只需要 `read_ticket` 和 `preview_ticket`。体验包只限制自己的服务，请在客户端关闭不希望 Agent 调用的其他工具。
3. 把下面这段话发给 Agent。

> 只使用 office-c17。不要搜索、读文件或执行命令。先读工单，如果要求把 Build 02 从 Access A 的 08 号口换到 Access B 的 08 号口，就生成预览。告诉我改了哪些端口、有几条路径没动，给我审查页和回放的链接。保留原文件。

打开 **Office-C17/proposal/review.html**，沿橙色线找到 Build 02，核对标签 **C17 · B08**。回放中设备位置应保持不变，**review.json** 里应该有 8 条保留的连接。

再练一次可以运行 `node start.mjs Office-Retry`，打开新目录。使用时保留解压目录。交接给同事只需要分享 **proposal**，Cursor 配置里有本机路径。

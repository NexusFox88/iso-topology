# Where did order FX-42 go?

Run `python3 check.py` from the unpacked exercise. You need Python 3.10+ and
`isotopo` on PATH (tested with 0.25.1). The check runs in a fresh temporary
directory, requires no model account and leaves your working files alone.

1. Open `labels.py`. The operator calls `submit`, which calls `render_label`.
   Look at the order of `label.write_text` and the SQLite INSERT. A file can
   exist even when a database write has failed.
2. Compare `prompt.txt` with `original.yaml`. These are the request and returned
   diagram from the maintainer's Claude Code 2.1.284 / MiniMax-M3 session,
   published December 16, 2026 in commit 7546da2. The maintainer ran the CLI.
   To see that first render, run
   `isotopo design --width 1100 --purpose explanation original.yaml first`.
3. Watch `flow.mp4` with `en.vtt` or `zh.vtt`. The Studio recording uses a
   restyled copy, `start.isotopo.json`. Open a copy in Studio, rename Renderer
   to Label maker, move Operator, and reopen your save. Compare the node IDs
   and arrows with `studio.isotopo.json`.
4. The maintainer's proposed `queued.isotopo.json` inserts a queue between
   Submit and Label maker. The two writes still originate at Label maker.
   The script checks all four projects, the saved position lock and the
   rendered connections. Standalone `queued.yaml` uses an explicit offset to
   reproduce the saved position. Give the project file to the next editor.

The exercise replays archived output. To make a new model run, use your
own Claude Code installation and follow the [guide](https://iso-topology.beauty/guides/claude-code-architecture-diagram).
Compare the two write targets and the directions of the calls when the layout differs.

## 中文复现说明

提前安装 iso-topology 和 Python 3.10 或更新版本。解压后运行 `python3 check.py`。
脚本在临时目录运行运单程序，核对 FX-42 的 SVG 和 SQLite 记录，再重开四个项目。
它使用已公开的会话输出，不会调用模型。想自己尝试时，按[中文教程](https://iso-topology.beauty/zh/guides/claude-code-architecture-diagram)操作。

先看 `labels.py` 里写文件和插入数据库的先后顺序。两条箭头都应从渲染函数出发。
用 Studio 编辑 `start.isotopo.json` 的副本，对照 `studio.isotopo.json` 检查改名和拖动是否保存。
最后看 `queued.isotopo.json`，队列属于改造方案。原有两个写入目标和五个节点的位置应保留。

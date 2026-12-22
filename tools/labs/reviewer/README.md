# iso-topology reviewer kit · v1

Can you tell what changed without trusting a screenshot? Try one task by
hand before opening the reference answer. Keep a clean copy of this folder.

## Replay the supplied files

Install the [native CLI](https://iso-topology.beauty/getting-started/01-install)
on PATH and Python 3.10+. The reference release is [v0.26.0](https://github.com/NexusFox88/iso-topology/releases/tag/v0.26.0).
From the unpacked folder, run:

```sh
isotopo version
python3 check.py
```

On Windows use `py -3 check.py`. The runner checks the archive contents,
reopens the projects in temporary directories and exercises the CLI locally.
It makes no model calls. You can disconnect after installation. Keep the
originals intact and record observations in a copy of `scorecard.csv`.

## Try the tasks independently

1. **AWS**. Open `aws/iso-before.isotopo.json` in Studio or give a copy to an
   agent. Ask it to add a dead-letter queue for SQS Jobs and keep every
   original position. Check the source of the redrive arrow. The supplied
   AWS folder includes the same exercise in two other editors' formats.
2. **Queue**. Start from `queue/before.isotopo.json`. Insert Queue between API
   and Worker without moving any original node or rerouting Client → API.
   Compare your project with the original using `isotopo review`. Now inspect
   each of the three faulty revisions. Which mistakes could you see by eye?
3. **Logos**. Give an agent only `kite/brief.md` and `kite/brand/`, or start
   from a copy of the draft. Follow `kite/README.md` for the Studio edit.
   Move only the edited project to an empty folder. Render it there, offline,
   and check every logo and arrow at the width you plan to publish.

For an agent run, record the model, tool versions, input, retries and any
manual fixes. Save the actual project and export, including failed attempts.
For a local replay, mark the agent column as N/A. Use your own criteria for
readability. Leave skipped tasks blank.

[English walkthrough](https://iso-topology.beauty/evaluation) ·
[中文操作步骤](https://iso-topology.beauty/zh/evaluation) ·
[Expected observations and limits](LIMITATIONS.md)

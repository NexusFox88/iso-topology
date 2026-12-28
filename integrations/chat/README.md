# Preview a file without sending a message

This is an offline prototype for an explicit Slack file action and a Discord
`/diagram` command. Run it with the [notebook wheel](../notebook/), Chromium
and a trusted local CLI. From the repository root, use a new output folder.

```sh
export ISOTOPO_BINARY="$PWD/isotopo"
python integrations/chat/demo.py previews
```

The two PNGs are local results. The JSON files contain synthetic inputs and
the outcomes of negative tests. No app is registered. No messages, files or
tokens are sent.

| Boundary | Slack exercise | Discord exercise |
| --- | --- | --- |
| Trigger | Normalized file action, callback `iso_preview` | One attachment option on `diagram` |
| Authority | Workspace, channel, user and file | Guild, channel, member and attachment |
| Access | One local grant, up to 60 seconds and 2 MiB | Same limits |
| Result | PNG addressed to the requester only | PNG addressed to the requester only |
| Not requested | Conversation history, message posting, file URLs | Message contents, background listeners, link unfurling |

The local host supplies both the action and the matching grant. Never create a
grant from untrusted event fields. A live adapter would still need authenticated
events, a current authorization check and a private delivery path. Do not
expose the simulator as a webhook. The prototype has no delivery endpoint.

"""Replay synthetic events in a local directory. No credentials are needed."""

import json
import sys
from dataclasses import replace
from pathlib import Path

from preview import Grant, Sandbox, parse_invocation

out = Path(sys.argv[1])
out.mkdir()
data = Path("docs/assets/office-network/office-network.isotopo.json").read_bytes()
events = {
    "slack": {
        "type": "shortcut_file_preview",
        "callback_id": "iso_preview",
        "user_id": "U1",
        "team_id": "T1",
        "channel_id": "C1",
        "file_id": "F1",
    },
    "discord": {
        "type": 2,
        "data": {
            "name": "diagram",
            "options": [{"type": 11, "name": "project", "value": "222"}],
        },
        "guild_id": "123",
        "channel_id": "333",
        "member": {"user": {"id": "111"}},
    },
}
now = 1
host = Sandbox(lambda: now)
log = []


def deny(name, fn):
    try:
        fn()
    except (ValueError, PermissionError):
        log.append(name)
        return
    raise AssertionError(name + " allowed")


for platform, event in events.items():
    scope = parse_invocation(platform, event)
    grant = Grant(scope, data, now + 20)

    def run(platform=platform, event=event):
        return host.invoke(platform, event)

    deny("no access", run)
    deny(
        "oversized",
        lambda grant=grant: host.grant(replace(grant, attachment=b"0" * 2097153)),
    )
    for field in ("workspace", "channel", "user", "file", "platform"):
        host.grant(replace(grant, scope=replace(scope, **{field: "other"})))
        deny("different " + field, run)
    host.grant(grant)
    deny(
        "message",
        lambda platform=platform: host.invoke(
            platform, {"type": "message", "url": "https://example.invalid/"}
        ),
    )
    now += 20
    deny("expired", run)
    host.grant(replace(grant, expires=now + 20))
    preview = run()
    assert preview.private and preview.recipient == scope
    assert preview.body.startswith(b"\x89PNG") and b"isotopo.json" not in preview.body
    (out / (platform + ".png")).write_bytes(preview.body)
    deny("consumed", run)
    (out / (platform + ".json")).write_text(
        json.dumps(
            {
                "input": event,
                "denied": log,
                "visibility": "requester only",
                "result": preview.filename,
            },
            indent=2,
        )
    )
    print(
        platform,
        "local PNG",
        len(preview.body),
        "bytes",
        len(log),
        "denials, one authorized invocation",
    )
    log.clear()

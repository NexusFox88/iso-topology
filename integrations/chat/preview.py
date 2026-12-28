"""Offline Slack and Discord interaction adapters. Deliberately no network client."""

from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path
from tempfile import TemporaryDirectory

from iso_topology_notebook import render


@dataclass(frozen=True)
class Scope:
    platform: str
    workspace: str
    channel: str
    user: str
    file: str


@dataclass(frozen=True)
class Grant:
    scope: Scope
    attachment: bytes
    expires: int


@dataclass(frozen=True)
class Preview:
    recipient: Scope
    private: bool
    filename: str
    body: bytes


def _identifier(value):
    if (
        not isinstance(value, str)
        or not value.isascii()
        or not value.isalnum()
        or not 1 <= len(value) <= 64
    ):
        raise PermissionError("Missing or malformed ID.")
    return value


def parse_invocation(platform, event):
    if (
        platform == "slack"
        and event.get("type") == "shortcut_file_preview"
        and event.get("callback_id") == "iso_preview"
    ):
        return Scope(
            platform,
            *map(
                _identifier,
                (
                    event.get("team_id"),
                    event.get("channel_id"),
                    event.get("user_id"),
                    event.get("file_id"),
                ),
            ),
        )
    if (
        platform == "discord"
        and event.get("type") == 2
        and event.get("data", {}).get("name") == "diagram"
    ):
        options = event["data"].get("options", [])
        if (
            len(options) == 1
            and options[0].get("type") == 11
            and options[0].get("name") == "project"
        ):
            return Scope(
                platform,
                *map(
                    _identifier,
                    (
                        event.get("guild_id"),
                        event.get("channel_id"),
                        event.get("member", {}).get("user", {}).get("id"),
                        options[0].get("value"),
                    ),
                ),
            )
    raise PermissionError("An explicit file action is required.")


class Sandbox:
    """A short-lived grant is supplied by the host, never by the event payload."""

    def __init__(self, clock: Callable[[], int]):
        self._grants = {}
        self._clock = clock

    def _prune(self):
        now = self._clock()
        self._grants = {k: v for k, v in self._grants.items() if v.expires > now}

    def grant(self, grant: Grant):
        self._prune()
        if len(self._grants) >= 16:
            raise PermissionError("Too many outstanding previews.")
        if (
            not isinstance(grant.attachment, bytes)
            or not 0 < len(grant.attachment) <= 2097152
        ):
            raise ValueError("Use an attachment up to 2 MiB.")
        if not self._clock() < grant.expires <= self._clock() + 60:
            raise PermissionError("Use a short-lived grant.")
        self._grants[grant.scope] = grant

    def invoke(self, platform, event, projection="iso"):
        self._prune()
        scope = parse_invocation(platform, event)
        grant = self._grants.pop(scope, None)
        if grant is None or self._clock() >= grant.expires:
            raise PermissionError("No matching active grant.")
        if projection not in ("top", "iso"):
            raise ValueError("Unknown view.")
        with TemporaryDirectory() as tmp:
            path = Path(tmp) / "attachment.isotopo.json"
            path.write_bytes(grant.attachment)
            image = render(path, projection)._repr_png_()
        if self._clock() >= grant.expires:
            raise PermissionError("The grant expired during rendering.")
        return Preview(scope, True, "diagram.png", image)

"""Opt-in production smoke test. Use the native binary and an isolated probe window."""
import argparse
import json
import os
from datetime import datetime, timezone
from http.client import HTTPSConnection
from pathlib import Path
import subprocess
import tempfile
import time

PROBE = "0" * 31 + "1"
SAMPLE = Path(__file__).resolve().parents[2] / "samples/topology/auto-flow/input.yaml"


def counters(key):
    # No redirects, no credentials in argv or in the CLI environment.
    conn = HTTPSConnection("iso-topology-telemetry.gobare-website.workers.dev", timeout=15)
    try:
        conn.request("GET", "/health", headers={"Authorization": "Bearer " + key.read_text().strip()})
        response = conn.getresponse()
        if response.status != 200:
            raise RuntimeError(f"health status {response.status}")
        return json.load(response)["totals"]["probe"]
    finally:
        conn.close()


def measure(cli, home):
    env = dict(os.environ, HOME=home, APPDATA=home, USERPROFILE=home, XDG_CONFIG_HOME=home)
    off = dict(env, ISOTOPO_TELEMETRY="0")

    def command(*args, enabled=False, expected=0):
        start = time.perf_counter()
        run = subprocess.run([cli, *args], capture_output=True, env=env if enabled else off, timeout=15)
        elapsed = (time.perf_counter() - start) * 1000
        if run.returncode != expected:
            raise RuntimeError(f"{args[0]} returned {run.returncode}, expected {expected}")
        return elapsed, run.stdout

    command("telemetry", "enable", enabled=True)
    path, = Path(home).rglob("telemetry-v1")
    path.write_text(PROBE)
    baseline = command("validate", SAMPLE, expected=2)[1]
    times = {False: [], True: []}
    try:
        for i in range(100):
            for enabled in ((True, False) if i % 2 else (False, True)):
                # Give both groups the same idle gap, including the first command.
                # Even alternating the pair order stays below 60 enabled runs/minute.
                time.sleep(0.56)
                ms, output = command("validate", SAMPLE, enabled=enabled, expected=2)
                if output != baseline:
                    raise RuntimeError("validate output changed")
                times[enabled].append(ms)
        time.sleep(14)  # let the final one-shot sender finish before withdrawing consent
    finally:
        command("telemetry", "disable", enabled=True)
    if path.exists():
        raise RuntimeError("consent file still present")
    a, b = times[False], times[True]

    def p95(xs):
        return round(sorted(xs)[94], 3)

    return dict(off_ms=p95(a), on_ms=p95(b), paired_delta_ms=p95(y-x for x, y in zip(a, b)))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--live", required=True, action="store_true", help="send 100 synthetic events")
    parser.add_argument("--cli", required=True, type=Path)
    parser.add_argument("--key-file", required=True, type=Path)
    args = parser.parse_args()
    before = counters(args.key_file)
    start = int(time.time())
    print(datetime.now(timezone.utc), flush=True)
    with tempfile.TemporaryDirectory() as home:
        metrics = measure(args.cli.resolve(strict=True), home)
    end = int(time.time()) + 1
    print("p95", json.dumps(metrics), flush=True)
    after = counters(args.key_file)
    delta = {k: after[k] - v for k, v in before.items()}
    print("relay attempts", json.dumps(delta))
    # The relay counts attempts. Only ingested, unique events count towards delivery.
    print("Verify 98–100 unique events and no duplicate rows in PostHog after ingestion:")
    print(f"""SELECT properties.version AS version, count() AS rows_seen, uniqExact(uuid) AS unique_events,
countIf(properties.$ip='0.0.0.0' AND properties.$geoip_disable=true
AND properties.$process_person_profile=false) AS masked,
if(unique_events BETWEEN 98 AND 100 AND rows_seen=unique_events AND masked=rows_seen,
'PASS','FAIL') AS verdict
FROM events WHERE event='isotopo_usage_v1' AND distinct_id='isotopo-{PROBE}'
AND properties.surface='cli' AND properties.operation='validate' AND properties.result='findings'
AND timestamp >= toDateTime({start}) AND timestamp < toDateTime({end})
GROUP BY properties.version""")
    if metrics["paired_delta_ms"] >= 20 or metrics["on_ms"] - metrics["off_ms"] >= 20:
        raise SystemExit("p95 latency budget exceeded")
    if delta["forwarded"] < 98 or delta["limited"] or delta["unavailable"]:
        raise SystemExit("check probe window and relay health")


if __name__ == "__main__":
    main()

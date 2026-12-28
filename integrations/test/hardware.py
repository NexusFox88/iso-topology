"""Smoke-test the offline player. Optionally record a local demonstration."""

import itertools
import json
import math
import re
import subprocess
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

from playwright.sync_api import sync_playwright

root = Path(sys.argv[1]).resolve()
record = len(sys.argv) > 2
out = root.parent / (root.name + "-frames")
out.mkdir(exist_ok=True)


def check_geometry(projection, folder):
    data = json.loads((root / (projection + ".json")).read_text())
    svg = ET.parse(root / folder / "diagram.svg").getroot()
    tx, ty = [float(svg.get("data-scene-t" + axis)) for axis in "xy"]
    ports = {}
    for item in data["objects"]:
        assert len(item["ports"]) == 4 and item["selectionRegions"]
        assert all(len(region) >= 3 for region in item["selectionRegions"])
        assert (root / item["fallback"]).exists()
        for port in item["ports"]:
            x, y, z = port["wx"], port["wy"], port["wz"]
            if projection == "iso":
                x, y = (x - y) * math.sqrt(3) / 2, (x + y) / 2 - z
            ports[item["id"] + "." + port["name"]] = (tx + x, ty + y)
    for i, link in enumerate(data["connections"]):
        path = svg.find(f".//*[@data-connector='{i}']")
        points = [
            tuple(map(float, point))
            for point in re.findall(r"[ML]\s*([-0-9.]+)[ ,]+([-0-9.]+)", path.get("d"))
        ]
        for pos, key in [(0, "fromRef"), (-1, "toRef")]:
            assert math.dist(ports[link[key]], points[pos]) < 0.02, (projection, key)
        assert len(points) == 2 if i == 0 else len(points) >= 4
        if i == 1:
            assert path.get("stroke-dasharray")
        for (x, y), (u, v) in itertools.pairwise(points):
            if projection == "iso":
                assert abs(abs(x - u) - math.sqrt(3) * abs(y - v)) < 0.04
            else:
                assert abs(x - u) < 0.02 or abs(y - v) < 0.02
    return data["connections"]


assert check_geometry("iso", "devices") == check_geometry("top", "plan")
print("Ports, hit polygons and segment axes match both static projections.")
with sync_playwright() as pw:
    browser = pw.chromium.launch()
    for preference in ["reduce", "no-preference"]:
        options = {"width": 1120, "height": 840}
        ctx = browser.new_context(
            offline=True,
            reduced_motion=preference,
            viewport=options,
            **(
                {"record_video_dir": out, "record_video_size": options}
                if record
                else {}
            ),
        )
        page = ctx.new_page()
        for folder in ["devices", "plan", "layers"]:
            dir = root / folder
            timeline = json.loads((dir / "manifest.json").read_text())["timeline"]
            page.goto((dir / "player.html").as_uri())
            slider = page.locator("input[type=range]")
            if preference == "reduce":
                page.wait_for_timeout(850)
                assert slider.input_value() == "0"
                assert page.locator("figure svg [data-connector]").count() >= 2
                for ix, event in enumerate(timeline["events"]):
                    page.locator("#next").click()
                    page.wait_for_timeout(780 if record else 40)
                    page.screenshot(path=out / (folder + "-" + str(ix) + ".png"))
                assert int(slider.input_value()) > 0
                page.locator("#previous").click()
            else:
                page.locator("#restart").click()
                if page.locator("#toggle").inner_text() == "Play":
                    page.locator("#toggle").click()
                page.wait_for_function(
                    "()=>Number(document.querySelector('input').value)>500",
                    timeout=4000,
                )
                if record:
                    page.wait_for_timeout(timeline["duration_ms"] - 300)
            print(preference, folder, slider.input_value(), flush=True)
        video = page.video if record else None
        ctx.close()
        if video:
            subprocess.run(
                [
                    "ffmpeg",
                    "-loglevel",
                    "error",
                    "-i",
                    str(video.path()),
                    "-c:v",
                    "libx264",
                    "-pix_fmt",
                    "yuv420p",
                    "-movflags",
                    "+faststart",
                    "-crf",
                    "16",
                    str(out / (preference + ".mp4")),
                ],
                check=True,
            )
    browser.close()

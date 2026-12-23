"""Render deterministic SVG frames from the published placement figures."""

import subprocess
from concurrent.futures import ThreadPoolExecutor
from copy import deepcopy
from math import pi, sin
from pathlib import Path
from xml.etree import ElementTree as ET

FPS = 30
SVG = "http://www.w3.org/2000/svg"
ET.register_namespace("", SVG)
ET.register_namespace("xlink", "http://www.w3.org/1999/xlink")
scenes = [ET.parse(p).getroot() for p in sorted(Path(".").glob("0*.svg"))] + [
    ET.parse("comparison.svg").getroot()
]


def smooth(t, start, stop):
    x = max(0, min(1, (t - start) / (stop - start)))
    return x * x * (3 - 2 * x)


def pod(scene, i):
    return scene.find(f'.//*[@data-part-id="pod_{i:02d}"]')


def spread(scene, t):
    strength = smooth(t, 8.25, 8.6) * (1 - smooth(t, 12.98, 13.4))
    for cls in ["service", "tip", "feed"]:
        for el in scene.findall(f'./*[@class="{cls}"]'):
            el.set("opacity", str(1 - strength))
    for label, value in zip(
        scene.findall('./*[@class="summary"]'), ["8 → 4", "2 → 4", "2 → 4"]
    ):
        label[-1].text = value
    scene.find('./*[@class="heading"]')[0].text = "Redistributing four pods"
    model = scene.find('./*[@class="model"]')
    for idx, start, dx, dy, lift in [
        (8, 8.78, 1100, 112, 194),
        (4, 9.62, 735.33, 219, 119),
        (7, 10.46, 914.67, -51, 195),
        (3, 11.3, 550, 56, 138),
    ]:
        prop = smooth(t, start, start + 1.48)
        if prop == 0:
            continue
        group = pod(scene, idx)
        model.remove(group)
        model.append(group)
        y = dy * prop - lift * sin(pi * prop) ** 0.78
        group.set("transform", f"translate({dx * prop} {y}) " + group.get("transform"))
        if idx in (7, 3):
            for number in (idx, idx - 1):
                mark = deepcopy(
                    pod(scenes[2], number).find('.//*[@data-face="top-content"]')
                )
                mark.set("opacity", str(smooth(prop, 0, 0.18)))
                pod(scene, number).append(mark)


def still(i, t):
    scene = deepcopy(scenes[i])
    if i == 0 and t >= 8.25:
        spread(scene, t)
    for number, line in enumerate(scene.findall('.//*[@class="stream"]')):
        if line.get("stroke-dasharray") != "none":
            continue
        pulse = deepcopy(line)
        pulse.attrib.update(
            {
                "stroke": "#783DCD",
                "stroke-width": "4.5",
                "stroke-dasharray": "22 226",
                "stroke-dashoffset": str(-t * 230 + number * 51),
                "stroke-linecap": "round",
            }
        )
        for feed in scene.findall('.//*[@class="feed"]'):
            if line in feed:
                feed.append(pulse)
                break
    return scene


def draw(index):
    t = index / FPS
    k = 0
    for start, stop, dest in [
        (3.84, 4.28, 1),
        (7.74, 8.19, 0),
        (12.93, 13.42, 2),
        (16.05, 16.51, 3),
        (19.74, 20.35, 4),
        (24.38, 25, 0),
    ]:
        if t < stop:
            break
        k = dest
    scene = still(k, t)
    if t > start:
        other = still(dest, t)
        for e in other.iter():
            for key, val in e.attrib.items():
                if key == "id":
                    e.set(key, "next" + val)
                elif val.startswith("url(#"):
                    e.set(key, val.replace("url(#", "url(#next"))
        other.set("opacity", str(smooth(t, start, stop)))
        scene.append(other)
    return subprocess.run(
        ["resvg", "--width", "1760", "-", "-c"],
        input=ET.tostring(scene),
        stdout=subprocess.PIPE,
        check=True,
    ).stdout


if __name__ == "__main__":
    with (
        ThreadPoolExecutor(max_workers=4) as pool,
        subprocess.Popen(
            [
                "ffmpeg",
                "-hide_banner",
                "-loglevel",
                "error",
                "-y",
                "-f",
                "image2pipe",
                "-framerate",
                str(FPS),
                "-vcodec",
                "png",
                "-i",
                "-",
                "-vf",
                "scale=out_color_matrix=bt709,format=yuv420p",
                "-colorspace",
                "bt709",
                "-color_primaries",
                "bt709",
                "-color_trc",
                "bt709",
                "-c:v",
                "libx264",
                "-preset",
                "fast",
                "-crf",
                "15",
                "-movflags",
                "+faststart",
                "placement.mp4",
            ],
            stdin=subprocess.PIPE,
        ) as proc,
    ):
        for start in range(0, FPS * 25, FPS):
            for image in pool.map(draw, range(start, start + FPS)):
                proc.stdin.write(image)
        proc.stdin.close()
        assert proc.wait() == 0

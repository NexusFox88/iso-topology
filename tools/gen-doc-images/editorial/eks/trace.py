"""Follow native ALB connector geometry for four illustrative requests."""

import itertools
import subprocess as sp
from concurrent.futures import ThreadPoolExecutor
from math import dist
from pathlib import Path
from xml.etree import ElementTree as ET

src = Path(__file__).resolve().parents[4] / "docs/assets/eks"
scenes = [(src / (s + ".svg")).read_text() for s in ["targets", "targets-remaining"]]
paths = [
    {
        p.get("data-to"): [
            tuple(map(float, x.split(",")[:2])) for x in p.get("data-route").split()
        ]
        for p in ET.fromstring(s).findall(".//*[@data-connector]")
    }
    for s in scenes
]
assert len(paths[0]) == 13 and all(paths[0][k] == v for k, v in paths[1].items())


def point(pts, f):
    lengths = [dist(a, b) for a, b in itertools.pairwise(pts)]
    at = sum(lengths) * f
    for a, b, length in zip(pts, pts[1:], lengths):
        if at <= length:
            return tuple(x + (y - x) * at / length for x, y in zip(a, b))
        at -= length
    return pts[-1]


def frame(n):
    t = n / 24
    step = int(t // 3)
    sec = t % 3
    down = int(step > 1)
    destination = ["A2", "B3", "B3", "C1"][step]
    svg = scenes[down]
    active = "alb" if sec < 1.1 else destination
    f = max(0, min(1, (sec - 0.1) / 0.9 if active == "alb" else (sec - 1.16) / 1.42))
    pts = paths[down][active]
    x, y = point(pts, f)
    elems = ""
    title = "8 healthy targets" if down else "12 healthy targets"
    elems += (
        '<g font-family="Helvetica Neue" fill="#232F3E"><text x="42" y="64" font-size="37" font-weight="bold">'
        + title
        + '</text><text x="42" y="117" font-size="31">Request '
        + str(step + 1)
        + "  →  "
        + destination
        + "</text></g>"
    )
    if f > 0 and f < 1:
        trail = [point(pts, max(0, f - j * 0.008)) for j in range(28)]
        elems += (
            '<polyline fill="none" stroke="#E96000" stroke-width="10" points="'
            + " ".join("{:f},{:f}".format(*v) for v in trail)
            + f'"/><circle cx="{x:f}" cy="{y:f}" r="15" fill="#F17203" stroke="white" stroke-width="4"/>'
        )
    name = Path("trace") / f"{n:04d}"
    name.with_suffix(".svg").write_text(svg.replace("</svg>", elems + "</svg>"))
    sp.run(
        ["resvg", "--width", "1600", str(name) + ".svg", str(name) + ".png"], check=True
    )


Path("trace").mkdir(exist_ok=True)
with ThreadPoolExecutor(5) as pool:
    list(pool.map(frame, range(288)))

sp.run(
    [
        "ffmpeg",
        "-loglevel",
        "error",
        "-framerate",
        "24",
        "-i",
        "trace/%04d.png",
        "-vf",
        "pad=1600:976:0:0:white,format=yuv420p",
        "-crf",
        "15",
        "-movflags",
        "+faststart",
        "trace.mp4",
    ],
    check=True,
)

"""Build finished EKS figures from the four manifest-managed Studio exports."""

import hashlib
import re
import subprocess
import sys
from base64 import b64encode
from pathlib import Path
from zipfile import ZipFile

repo = Path(__file__).resolve().parents[4]
src = repo / "docs/assets"
root = src / "eks"
stages = [p.stem for p in sorted(root.glob("0*.svg"))]
AZ = "ABC"
mark = (
    (src / "mark.svg")
    .read_text()
    .split('aria-label="iso-topology">')[1]
    .split("</svg>")[0]
)


def icon(name, x, y, size):
    return f'<image x="{x}" y="{y}" width="{size}" height="{size}" xlink:href="data:image/svg+xml;base64,{b64encode(icons[name]).decode()}"/>'


def text(x, y, s, size, color="#232F3E", w=500, ls=0, align="start", mono=False):
    return (
        f'<text x="{x}" y="{y}" fill="{color}" font-size="{size}" font-weight="{w}" letter-spacing="{ls}" text-anchor="{align}"'
        + (' font-family="Menlo,monospace"' if mono else "")
        + f">{s}</text>"
    )


def line(x, y, xx, yy, color="#CBDAE5", width=1):
    return f'<path d="M{x} {y}L{xx} {yy}" stroke="{color}" stroke-width="{width}"/>'


def rect(x, y, w, h, c, rad=0):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{rad}" fill="{c}"/>'


def dot(x, y, r, c):
    return f'<circle cx="{x}" cy="{y}" r="{r}" fill="{c}"/>'


def group(name, body, extra=""):
    return f'<g class="{name}" {extra}>{body}</g>'


w, h = 1760, 990
gray = "#4B5B6D"
mint = "#087443"
red = "#C6272B"
blue = "#83C3FF"
white = "#232F3E"


def frame(i):
    s = (root / (stages[i] + ".svg")).read_text()
    tx, ty = map(
        float, re.search('data-scene-tx="(.*?)" data-scene-ty="(.*?)"', s).groups()
    )
    raw = s.split('stroke="none"/>', 1)[1].split("</svg>")[0]
    svg = '<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="1760" height="990" viewBox="0 0 1760 990" font-family="Helvetica Neue,Arial,sans-serif">'
    svg += '<defs><pattern id="grid" width="69.282" height="40" patternUnits="userSpaceOnUse"><path d="M0 0L69.282 40 M0 40L69.282 0" stroke="#147EBA" opacity=".07" stroke-width="1"/></pattern></defs>'
    svg += rect(0, 0, w, h, "#FFFFFF")
    lost = i % 2
    counts = [8, 2, 2] if i < 2 else [4, 4, 4]
    alive = 12 - counts[0] * lost
    svg += (
        icon("eks", 65, 23, 58)
        + text(143, 63, "Amazon EKS", 30, white, 600, -0.5)
        + text(351, 62, "/   Failure domains", 27, gray, 400)
    )
    titles = [
        "Eight pods share one zone",
        "Zone A goes offline",
        "Four pods per zone",
        "The same zone goes offline",
    ]
    svg += group("heading", text(63, 137, titles[i], 64, white, 500, -1.6))
    svg += line(68, 170, 1692, 170)
    svg += group(
        "total",
        text(1420, 112, str(alive), 86, white, 500, -3, "end")
        + text(1436, 111, "/ 12", 44, gray, 400, -1)
        + text(1692, 109, "pods online", 29, white, 450, -0.6, "end")
        + "".join(
            rect(1322 + 31 * j, 136, 26, 9, mint if j < alive else red)
            for j in range(12)
        ),
    )
    for z, cx in enumerate([330, 880, 1430]):
        dead = lost and z == 0
        stroke = red if dead else "#147EBA"
        svg += group(
            "shade",
            rect(cx - 256, 241, 512, 641, "#FFF7F6" if dead else "#F7FBFE")
            + rect(cx - 256, 241, 512, 641, "url(#grid)")
            + f'<rect x="{cx - 256}" y="241" width="512" height="641" fill="none" stroke="{stroke}" stroke-width="2" stroke-dasharray="9 6"/>',
        )
        col = red if dead else "#364454"
        yy = 212
        both = ""
        for j in range(2):
            x = cx + (-1 if j == 0 else 1) * 92.67
            y = 610 + (-51 if j == 0 else 51) - (counts[z] // 2 - 1) * 56 - 85 - 51.8
            if (z, j) == (0, 0):
                path = f"M707 {yy} H{x + 18} q-18 0 -18 18 V{y}"
            elif (z, j) == (2, 1):
                path = f"M1053 {yy} H{x - 18} q18 0 18 18 V{y}"
            else:
                path = f"M{x} {yy if z != 1 else 244} V{y}"
            both += f'<path class="stream" d="{path}" stroke="{col}" fill="none" stroke-width="2.5" stroke-opacity=".83" stroke-dasharray="{"7 7" if dead else "none"}"/>'
            if j == 1 - z // 2 and z != 1:
                both += dot(x, yy, 4, col)
            if dead:
                cy = yy + (y - yy) * 0.50 if j else yy
                xx = x if j else 558
                both += (
                    dot(xx, cy, 15, "#FFE0DD")
                    + line(xx - 6, cy - 6, xx + 6, cy + 6, red, 3)
                    + line(xx - 6, cy + 6, xx + 6, cy - 6, red, 3)
                )
        svg += group("feed", both)
    svg += group("model", raw, f'transform="translate({880 - tx:.3f} {610 - ty:.3f})"')
    for z, cx in enumerate([330, 880, 1430]):
        dead = lost and z == 0
        col = red if dead else mint
        for j in range(2):
            x = cx + (-1 if j == 0 else 1) * 92.67
            y = 610 + (-51 if j == 0 else 51) - (counts[z] // 2 - 1) * 56 - 85 - 51.8
            svg += group("tip", dot(x, y, 7, "#FFFFFF") + dot(x, y, 4, col))
        body = (
            line(cx - 233, 797, cx + 233, 797, "#B2D8ED", 1.25)
            + dot(cx - 223, 840, 6, col)
            + text(cx - 204, 850, "Availability Zone " + AZ[z], 26, white, 500, -0.6)
        )
        body += text(
            cx + 230,
            850,
            (str(counts[z]) + " offline" if dead else str(counts[z]) + " pods"),
            26,
            col if dead else white,
            500,
            -0.6,
            "end",
        )
        svg += group("summary", body)
    svg += group(
        "service",
        rect(661, 181, 438, 62, "#FFFFFF")
        + icon("alb", 668, 186, 52)
        + text(731, 221, "ALB", 26, "#693CC5", 500, 0.2)
        + line(797, 212, 835, 212, gray, 2.2)
        + line(825, 204, 835, 212, gray, 2.2)
        + line(825, 220, 835, 212, gray, 2.2)
        + text(854, 221, "Checkout service", 25, white, 500, -0.2),
    )
    svg += line(68, 897, 1692, 897)
    svg += group(
        "legend",
        text(68, 953, f"0{i + 1} / 04", 20, gray, 400, 0, mono=True)
        + line(191, 929, 191, 956, "#43556B")
        + text(
            219,
            952,
            "1 layer = 1 pod     ·     1 stack = 1 worker node",
            23,
            gray,
            400,
            -0.1,
        )
        + text(
            1234,
            952,
            ("Before rescheduling" if lost else "Illustrative placement"),
            22,
            gray,
            400,
            0,
            "end",
        ),
    )
    svg += f'<g transform="translate(1440 919) scale(.84)">{mark}</g>' + text(
        1501, 954, "iso-topology", 32, white, 600, -1.4
    )
    return svg + "</svg>"


def unique(s, idx):
    return re.sub(
        r'((?<!-)id="|url\(#)([a-zA-Z][\w-]+)(?=["\)])', lambda m: m[1] + idx + m[2], s
    )


def plate():
    s = frame(0).split('<g class="heading"')[0]
    s += text(63, 146, "Same outage. Twice as many pods online.", 66, white, 500, -1.5)
    s += line(68, 196, 1692, 196) + line(880, 234, 880, 856, "#CBD7DE")
    for j in range(2):
        x = 66 + j * 853
        s += text(
            x, 272, "Concentrated" if not j else "Evenly spread", 36, white, 500, -0.7
        )
        s += text(
            x + 774,
            272,
            ("8 / 2 / 2" if j == 0 else "4 / 4 / 4"),
            26,
            gray,
            400,
            0,
            "end",
            True,
        )
        raw = frame(1 + j * 2)
        body = raw[raw.index('<g class="shade"') : raw.index('<g class="legend"')]
        body = body.replace('height="641"', 'height="548"')
        body = re.sub(r'<g class="summary" *>.*?</g>', "", body)
        defs = raw[raw.index("<defs>") : raw.index("</defs>") + 7]
        s += group(
            "compare",
            unique(defs + body, "panel" + str(j)),
            f'transform="translate({x - 37} 220) scale(.482)"',
        )
        for z in range(3):
            cx = x - 37 + 0.482 * (330 + z * 550)
            label = (
                f"{'ABC'[z]}  "
                + (
                    ["8 lost", "2 live", "2 live"]
                    if not j
                    else ["4 lost", "4 live", "4 live"]
                )[z]
            )
            s += text(
                cx, 641, label, 24, red if not z else white, 500, 0, "middle", True
            )
        n = 4 + 4 * j
        s += text(x - 3, 772, str(n), 100, white, 500, -3) + text(
            x + 80, 768, "of 12 online", 35, gray, 400, -0.6
        )
        s += text(
            x + 773, 769, str(round(n / 12 * 100, 1)) + "%", 57, mint, 500, -1, "end"
        )
        s += "".join(
            rect(x + 65 * k, 807, 56, 18, mint if k < n else red) for k in range(12)
        )
    s += (
        line(68, 897, 1692, 897)
        + text(68, 952, "Zone A unavailable", 25, red, 500)
        + text(
            300, 952, "·    6 worker nodes    ·    Before rescheduling", 24, gray, 400
        )
    )
    s += f'<g transform="translate(1440 919) scale(.84)">{mark}</g>' + text(
        1501, 954, "iso-topology", 32, white, 600, -1.4
    )
    return s + "</svg>"


if __name__ == "__main__":
    with ZipFile(sys.argv[1]) as package:
        eks = package.read(
            "Architecture-Service-Icons_07312026/Arch_Containers/64/Arch_Amazon-Elastic-Kubernetes-Service_64.svg"
        )
    assert (
        hashlib.sha256(eks).hexdigest()
        == "abda372bab3e7e0e873edf2b078972625b2cff255d8626fbf955546e71bdf9cb"
    )
    icons = {"eks": eks, "alb": (repo / "tools/aws-example/icons/alb.svg").read_bytes()}
    for name, s in zip(
        stages + ["comparison"], [frame(i) for i in range(4)] + [plate()]
    ):
        svg = Path(name + ".svg")
        svg.write_text(s)
        subprocess.run(
            ["resvg", "--width", "2112", str(svg), name + ".png"], check=True
        )

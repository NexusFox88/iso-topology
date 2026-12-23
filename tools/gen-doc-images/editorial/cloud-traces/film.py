import math
import re
import subprocess as sp
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from xml.sax.saxutils import escape

ASSETS = Path("docs/assets/cloud-traces")
FPS = 24
W = 1200


def txt(x, y, v, sz=18, w=600, col="#202124", align="start"):
    return f'<text x="{x}" y="{y}" text-anchor="{align}" font-family="Source Sans Pro" font-weight="{w}" font-size="{sz}" fill="{col}">{escape(v)}</text>'


def line(x, y, x2, y2, color, w=2):
    return f'<path d="M{x} {y} L{x2} {y2}" stroke="{color}" fill="none" stroke-width="{w}"/>'


def rect(x, y, w, h, c, r=0):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{r}" fill="{c}"/>'


def dot(x, y, r, c, b="none", bw=0):
    return f'<circle cx="{x}" cy="{y}" r="{r}" fill="{c}" stroke="{b}" stroke-width="{bw}"/>'


def follow(p, f):
    ds = [math.dist(a, b) for a, b in zip(p, p[1:])]
    u = max(0, min(1, f)) * sum(ds)
    for a, b, l in zip(p, p[1:], ds):
        if l > 0 and u <= l:
            return tuple(x + (y - x) * u / l for x, y in zip(a, b))
        u -= l
    return p[-1]


def path(p, c, width, dashes=""):
    ds = " ".join("%.2f,%.2f" % t for t in p)
    return f'<polyline points="{ds}" stroke="{c}" fill="none" stroke-width="{width}" stroke-linecap="round" stroke-linejoin="round" {dashes}/>'


def tip(pts, c):
    a, b = pts[-2:]
    t = math.atan2(b[1] - a[1], b[0] - a[0])
    xy = [b] + [
        (b[0] - 10 * math.cos(t + d), b[1] - 10 * math.sin(t + d)) for d in [0.4, -0.4]
    ]
    return (
        '<polygon points="'
        + " ".join("%.2f,%.2f" % v for v in xy)
        + '" fill="'
        + c
        + '"/>'
    )


gold = "#A35400"
blue = "#1967D2"
green = "#137333"
purple = "#7739B8"
azblue = "#0067B8"
# Directed edges. Negative signs mark returning DNS answers, with a 1-based index for reverse traces.
azure = [
    (
        3.3,
        "Resolve the storage account",
        "files.blob.core.windows.net",
        "Forward the query to the inbound endpoint.",
        [0, 1, 2],
    ),
    (
        2.5,
        "Return the private address",
        "files.blob.core.windows.net",
        "The Blob private DNS zone returns 10.4.1.4.",
        [-3, -2, -1],
    ),
    (
        3.2,
        "Read an object over HTTPS",
        "10.4.1.4   /   TCP 443",
        "The client reaches Storage via the Blob PE.",
        [4, 6, 7],
    ),
    (
        3.3,
        "Resolve a second name",
        "ops-vault.vault.azure.net",
        "The same resolver checks a different zone.",
        [0, 1, 3],
    ),
    (
        2.5,
        "Return the vault address",
        "ops-vault.vault.azure.net",
        "The vault private DNS zone returns 10.4.1.5.",
        [-4, -2, -1],
    ),
    (
        3.2,
        "Read a secret over HTTPS",
        "10.4.1.5   /   TCP 443",
        "The hub now routes to the vault PE.",
        [4, 5, 8],
    ),
]
google = [
    (
        3,
        "Index a policy document",
        "Cloud Storage publishes an event.",
        "Pub/Sub triggers the indexer.",
        [0, 1],
        0,
    ),
    (
        3.5,
        "Store a passage",
        "“Returns within 30 days.”",
        "Write the text and vector to AlloyDB.",
        [2, 3, 4],
        0,
    ),
    (
        3,
        "Ask a question",
        "“Can I return it after 21 days?”",
        "Use the same embedding model.",
        [5, 7, 8],
        1,
    ),
    (
        2.7,
        "Retrieve the passage",
        "Search AlloyDB by vector.",
        "Return the matching policy text.",
        [9, 10],
        1,
    ),
    (
        3.5,
        "Answer with context",
        "Gemini receives the passage.",
        "“Yes, the limit is 30 days.”",
        [11, 12, 6],
        1,
    ),
    (
        2.2,
        "Save the response",
        "Log the answer in BigQuery",
        "for later evaluation.",
        [13],
        1,
    ),
    (
        3.6,
        "Check against test cases",
        "A separate Pub/Sub event starts",
        "a check with stored test prompts.",
        [14, 15],
        2,
    ),
    (
        4.0,
        "Score the answer",
        "Read the logged response.",
        "Write scores to a separate table.",
        [17, 16],
        2,
    ),
]


class Art:
    def __init__(self, name):
        self.name = name
        self.az = name == "azure"
        self.h = 700 if self.az else 888
        self.acts = azure if self.az else google
        self.total = sum(a[0] for a in self.acts)
        self.edges = {}
        self.colors = {}
        raw = (ASSETS / (name + ".svg")).read_text()
        x, y, w, h = map(float, re.search('viewBox="(.*?)"', raw)[1].split())
        self.k = (1180 if self.az else 1158) / w
        self.ox = (10 if self.az else 21) - x * self.k
        self.oy = (54 if self.az else 74) - y * self.k
        self.ids = {}
        for m in re.finditer(
            r'<path data-connector="(\d+)" data-from="(.*?)" data-to="(.*?)" data-route="(.*?)" d="[^"]+" fill="none" stroke="(.*?)"',
            raw,
        ):
            i, a, b, r, c = m.groups()
            i = int(i)
            pts = [tuple(map(float, t.split(",")[:2])) for t in r.split()]
            self.edges[i] = [
                (self.ox + u * self.k, self.oy + v * self.k) for u, v in pts
            ]
            self.colors[i] = c
            self.ids[i] = (a, b)
        assert len(self.edges) == (9 if self.az else 18)
        # Display-only fine adjustment to the AlloyDB caption, centered under the cylinder.
        if not self.az:
            raw = raw.replace(
                'data-screen-label="1" data-part-id="db"',
                'data-screen-label="1" data-part-id="db" transform="translate(102 22)"',
            )
        raw = raw.split(">", 1)[1].rsplit("</svg>", 1)[0]
        self.base = (
            f'<g transform="translate({self.ox} {self.oy}) scale({self.k})">'
            + raw
            + "</g>"
        )
        self.active = self.base.replace(
            'data-layer="connectors"', 'data-layer="connectors" opacity="0.34"'
        ).replace(
            'data-layer="connector-overlay"',
            'data-layer="connector-overlay" opacity="0.25"',
        ) + self.head(True)
        self.base += "".join(tip(self.edges[i], c) for i, c in self.colors.items())
        self.base += self.head()

    def head(self, play=False):
        if self.az:
            s = (
                rect(38, 27, 5, 58, "#0078D4")
                + txt(58, 49, "Azure Private Link", 30, 600, "#152D42")
                + txt(
                    58,
                    78,
                    "Hybrid DNS and private endpoint routing",
                    20,
                    400,
                    "#41576B",
                )
            )
            if play:
                return s
            for i, j in [(0, 1), (1, 2), (2, 3), (4, 4), (6, 5), (7, 6)]:
                x, y = follow(self.edges[i], 0.43 if i != 1 else 0.50)
                s += dot(x, y, 12, "#107C10", "white", 2) + txt(
                    x, y + 5, str(j), 15, 700, "white", "middle"
                )
            return s
        s = (
            rect(0, 0, W, 61, "#4285F4")
            + rect(0, 58, 9, self.h - 58, "#4285F4")
            + rect(W - 9, 58, 9, self.h - 58, "#4285F4")
            + rect(0, self.h - 9, W, 9, "#4285F4")
        )
        s += txt(29, 39, "Google Cloud", 26, 600, "white") + txt(
            1170,
            39,
            "Retrieval-augmented generation with AlloyDB",
            24,
            600,
            "white",
            "end",
        )
        for x, y, k, title, col in [
            (42, 135, 1, "Ingestion", blue),
            (978, 193, 2, "Serving", green),
            (56, 690, 3, "Evaluation", gold),
        ]:
            s += (
                dot(x + 12, y - 7, 12, col)
                + txt(x + 12, y - 2, str(k), 16, 700, "white", "middle")
                + txt(x + 34, y, title, 22, 600, col)
            )
        return s

    def key(self, time):
        play = time != None
        out = ""
        offset = 0
        if play:
            for step, item in enumerate(self.acts):
                if time < offset + item[0]:
                    break
                offset += item[0]
            duration, title, desc, last, steps = item[:5]
            f = (time - offset) / duration
            color = (
                (purple if step % 3 != 2 else azblue)
                if self.az
                else [blue, green, gold][item[5]]
            )
            turns = [
                (self.edges[i] if i >= 0 else self.edges[-1 - i][::-1]) for i in steps
            ]
            weights = [
                sum(math.dist(a, b) for a, b in zip(p, p[1:])) ** 0.55 for p in turns
            ]
            length = sum(weights)
            u = (f - 0.045) * length / 0.855
            for path_i, (p, ww) in enumerate(zip(turns, weights)):
                local = u / ww
                if time >= 0:
                    out += path(
                        p,
                        color,
                        4.0,
                        'stroke-dasharray="6 5"' if self.az and step % 3 != 2 else "",
                    ) + tip(p, color)
                if 0 <= local < 1:
                    x, y = follow(p, local)
                    out += path(
                        [follow(p, local - j * 0.009) for j in range(23)], color, 6.5
                    )
                    out += dot(x, y, 11, "white", color, 2) + dot(x, y, 6, color)
                u -= ww
            out += rect(0, self.h - 5, W * (time / self.total), 5, color)
        if self.az:
            x = 40
            if not play:
                out += txt(x, 516, "Follow the Blob request", 23, 600, "#142F45")
                out += path(
                    [(x, 545), (x + 44, 545)], purple, 3, 'stroke-dasharray="6 5"'
                ) + txt(x + 58, 551, "DNS lookup", 18, 600, purple)
                out += line(x, 575, x + 44, 575, azblue, 3) + txt(
                    x + 58, 581, "HTTPS via ExpressRoute", 18, 600, azblue
                )
                out += txt(x, 613, "PE = private endpoint", 16, 400, "#41576B")
            else:
                out += (
                    txt(
                        x,
                        512,
                        "DNS lookup"
                        if step % 3 == 0
                        else ("DNS response" if step % 3 == 1 else "HTTPS request"),
                        18,
                        600,
                        color,
                    )
                    + txt(x, 550, title, 26, 600, "#16293A")
                    + txt(x, 581, desc, 20, 600, color)
                    + txt(x, 613, last, 18, 400, "#354D61")
                )
            out += txt(x, 669, "Blob PE   10.4.1.4", 17, 600, azblue) + txt(
                x + 172, 669, "Vault PE   10.4.1.5", 17, 600, azblue
            )
        else:
            x = 822
            if not play:
                out += txt(x, 713, "What happens to a passage?", 23, 600, "#202124")
                out += txt(
                    x,
                    748,
                    "Index it once. Retrieve it at query time.",
                    18,
                    400,
                    "#3C4043",
                ) + txt(x, 774, "Evaluate the answer offline.", 18, 400, "#3C4043")
                out += path(
                    [(x, 811), (x + 40, 811)], "#5F6368", 2.8, 'stroke-dasharray="6 5"'
                ) + txt(x + 51, 817, "Response log", 17, 600, "#5F6368")
            else:
                out += (
                    txt(
                        x,
                        701,
                        ["Data ingestion", "Online serving", "Offline evaluation"][
                            item[5]
                        ],
                        19,
                        600,
                        color,
                    )
                    + txt(x, 742, title, 26, 600, "#202124")
                    + txt(x, 779, desc, 19, 400, "#3C4043")
                    + txt(x, 807, last, 19, 400, "#3C4043")
                )
        return out

    def svg(self, time=None):
        return (
            f'<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="2400" height="{2 * self.h}" viewBox="0 0 {W} {self.h}">'
            + rect(0, 0, W, self.h, "white")
            + (self.base if time is None else self.active)
            + self.key(time)
            + "</svg>"
        )

    def render(self, svg, width):
        return sp.run(
            ["resvg", "--use-fonts-dir", FONTS, "-w", str(width), "-", "-c"],
            input=svg.encode(),
            stderr=sp.DEVNULL,
            stdout=sp.PIPE,
            check=True,
        ).stdout

    def movie(self, work):
        dest = work / (self.name + "-raw.mp4")
        movie = sp.Popen(
            [
                "ffmpeg",
                "-loglevel",
                "error",
                "-y",
                "-f",
                "image2pipe",
                "-framerate",
                str(FPS),
                "-i",
                "-",
                "-an",
                "-c:v",
                "libx264",
                "-pix_fmt",
                "yuv420p",
                "-crf",
                "15",
                "-preset",
                "veryfast",
                "-movflags",
                "+faststart",
                dest,
            ],
            stdin=sp.PIPE,
        )
        with ThreadPoolExecutor(5) as pool:
            for data in pool.map(
                lambda i: self.render(self.svg(i / FPS), 1800),
                range(round(self.total * FPS)),
            ):
                movie.stdin.write(data)
        movie.stdin.close()
        assert movie.wait() == 0


def produce(a, work):
    n = a.name
    (ASSETS / (n + ".png")).write_bytes(a.render(a.svg(), 2400))
    a.movie(work)
    chapters = [";FFMETADATA1"]
    now = 0
    for seconds, title, *_ in a.acts:
        end = now + round(seconds * 1000)
        chapters.append(
            f"[CHAPTER]\nTIMEBASE=1/1000\nSTART={now}\nEND={end}\ntitle={title}"
        )
        now = end
    metadata = work / "chapters.txt"
    metadata.write_text("\n".join(chapters) + "\n")
    raw = work / (n + "-raw.mp4")
    sub = Path(__file__).with_name(n + ".zh.srt")
    sp.run(
        [
            "ffmpeg",
            "-v",
            "error",
            "-y",
            "-i",
            raw,
            "-i",
            metadata,
            "-i",
            sub,
            "-map",
            "0:v",
            "-map",
            "2:0",
            "-map_chapters",
            "1",
            "-c:v",
            "copy",
            "-c:s",
            "mov_text",
            "-metadata:s:s:0",
            "language=zho",
            "-disposition:s:0",
            "0",
            "-movflags",
            "+faststart",
            ASSETS / (n + ".mp4"),
        ],
        check=True,
    )


if __name__ == "__main__":
    from tempfile import TemporaryDirectory

    FONTS = (
        Path(
            sp.check_output(
                ["go", "list", "-m", "-f", "{{.Dir}}", "oss.terrastruct.com/d2"],
                text=True,
            ).strip()
        )
        / "d2renderers/d2fonts/ttf"
    )
    with TemporaryDirectory() as work:
        for name in ("azure", "google"):
            produce(Art(name), Path(work))

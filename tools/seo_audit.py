#!/usr/bin/env python3
"""Audit deployed documentation against docs.json; Python standard library only.

Run after a deployment, not during a PR build. Emits a JSON evidence report and
exits nonzero on incomplete checks, inconsistent metadata, or broken owned downloads.
Downloads are checked against this checkout. At the deployed revision, first run
python3 integrations/examples/service-map/build.py to recreate the Pages downloads.
The audit does not measure rankings, indexing, browser performance, or AI recommendations.
"""

import argparse
import concurrent.futures
from datetime import datetime, timezone
from html.parser import HTMLParser
import hashlib
import json
from pathlib import Path
import re
import time
from urllib.error import HTTPError, URLError
from urllib.parse import unquote, urljoin, urlsplit
from urllib.request import Request, urlopen
from urllib.robotparser import RobotFileParser
import xml.etree.ElementTree as ET


class Metadata(HTMLParser):
    def __init__(self):
        super().__init__()
        self.title = ""
        self.in_title = False
        self.canonicals = []
        self.meta = {}
        self.h1 = 0
        self.structured = []
        self.in_json = False
        self.download_links = []
        self.caption_languages = []
        self.video_requires_origin = False
        self.unchecked_tracks = []

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        # Explicit downloads and playable media; do not crawl every icon/image,
        # script, stylesheet, or third-party link on the documentation site.
        attribute = "href" if tag == "a" else "src" if tag in {"video", "audio", "source", "track"} else None
        if attribute and attrs.get(attribute):
            self.download_links.append((tag, attrs[attribute]))
        if tag == "video":
            self.video_requires_origin = "crossorigin" not in attrs
        if tag == "track" and attrs.get("kind") == "captions":
            if self.video_requires_origin:
                self.unchecked_tracks.append(attrs.get("src", ""))
            self.caption_languages.append(attrs.get("srclang", ""))
        if tag == "title":
            self.in_title = True
        elif tag == "h1":
            self.h1 += 1
        elif tag == "meta":
            key = attrs.get("name", attrs.get("property", "")).lower()
            self.meta.setdefault(key, []).append(attrs.get("content", ""))
        elif tag == "link" and "canonical" in attrs.get("rel", "").split():
            self.canonicals.append(attrs.get("href", ""))
        elif tag == "script" and attrs.get("type") == "application/ld+json":
            self.in_json = True
            self.structured.append("")

    def handle_endtag(self, tag):
        if tag == "video":
            self.video_requires_origin = False
        if tag == "title":
            self.in_title = False
        elif tag == "script":
            self.in_json = False

    def handle_data(self, data):
        if self.in_title:
            self.title += data
        if self.in_json:
            self.structured[-1] += data


def normalized(url):
    p = urlsplit(url)
    return p.scheme, p.netloc.lower(), p.path.rstrip("/"), p.query


def navigation_pages(value):
    """Collect page strings only, never tab labels or external navigation links."""
    pages = set()
    if isinstance(value, dict):
        for key, item in value.items():
            if key == "pages":
                for page in item:
                    if isinstance(page, str) and not urlsplit(page).scheme:
                        route = "/" + page.strip("/")
                        pages.add(route.removesuffix("/index") or "/")
                    elif isinstance(page, dict):
                        pages.update(navigation_pages(page))
            elif isinstance(item, (dict, list)):
                pages.update(navigation_pages(item))
    elif isinstance(value, list):
        for item in value:
            pages.update(navigation_pages(item))
    return pages


MAX_RESPONSE_BYTES = 8 * 1024 * 1024
DISCOVERY_BOTS = ("Googlebot", "bingbot", "OAI-SearchBot", "PerplexityBot",
                  "Claude-SearchBot", "ChatGPT-User", "Perplexity-User", "Claude-User")

# Editorial entry points, deliberately checked in the article body rather than
# the navigation shell. A healthy metadata response alone can hide an empty page.
AGENT_GUIDE = "/guides/ai-architecture-diagram-workflow"
LAYOUT_GUIDE = "/guides/preserve-diagram-layout"
COMPARISON = "/articles/mermaid-to-isometric-architecture-diagrams"
PRODUCT = "/concepts/what-is-iso-topology"
CLOUD_GUIDE = "/guides/agent-isometric-cloud-architecture"
TOOL_SELECTION = "/guides/open-source-architecture-diagram-tools"
EDIT_GUIDE = "/articles/edit-architecture-diagrams-with-ai"
CLAUDE_GUIDE = "/guides/claude-code-architecture-diagram"
STUDIO_GUIDE = "/guides/studio"
VSCODE_GUIDE = "/integrations/vscode"
CURSOR_GUIDE = "/integrations/cursor"
CORE_PAGE_LINKS = {
    # Follow actual reader journeys. The showroom links to onboarding and the
    # comparison; its footer navigation is not a substitute for article links.
    "/": {"/quickstart", "/agent/workflow", COMPARISON, VSCODE_GUIDE, CURSOR_GUIDE},
    "/zh": {"/zh/quickstart", "/zh/agent/workflow", "/zh" + COMPARISON, "/zh" + VSCODE_GUIDE, "/zh" + CURSOR_GUIDE},
    "/blog": {COMPARISON, EDIT_GUIDE, "/articles/pipeline-diagram-diff"},
    "/zh/blog": {"/zh" + COMPARISON, "/zh" + EDIT_GUIDE, "/zh/articles/pipeline-diagram-diff"},
    "/integrations": {VSCODE_GUIDE, CURSOR_GUIDE, "/integrations/obsidian", "/agent/clients"},
    "/zh/integrations": {"/zh" + VSCODE_GUIDE, "/zh" + CURSOR_GUIDE, "/zh/integrations/obsidian", "/zh/guides/agent-clients"},
    VSCODE_GUIDE: {CURSOR_GUIDE, "/solutions/office-network", "/articles/kubernetes-diagram-vscode"},
    CURSOR_GUIDE: {VSCODE_GUIDE, "/articles/pipeline-diagram-diff", "/agent/clients"},
    "/zh" + VSCODE_GUIDE: {"/zh" + CURSOR_GUIDE, "/zh/solutions/office-network", "/zh/articles/kubernetes-diagram-vscode"},
    "/zh" + CURSOR_GUIDE: {"/zh" + VSCODE_GUIDE, "/zh/articles/pipeline-diagram-diff", "/zh/guides/agent-clients"},
    "/quickstart": {AGENT_GUIDE, LAYOUT_GUIDE, COMPARISON, CLOUD_GUIDE},
    AGENT_GUIDE: {"/quickstart", LAYOUT_GUIDE, COMPARISON},
    LAYOUT_GUIDE: {"/quickstart", AGENT_GUIDE, COMPARISON},
    COMPARISON: {"/quickstart", AGENT_GUIDE, LAYOUT_GUIDE},
    PRODUCT: {"/quickstart", CLOUD_GUIDE, EDIT_GUIDE, TOOL_SELECTION},
    CLOUD_GUIDE: {"/quickstart", EDIT_GUIDE, LAYOUT_GUIDE, "/solutions/aws-multi-az"},
    CLAUDE_GUIDE: {STUDIO_GUIDE, CLOUD_GUIDE},
    STUDIO_GUIDE: {CLOUD_GUIDE, CLAUDE_GUIDE},
    TOOL_SELECTION: {CLOUD_GUIDE, EDIT_GUIDE},
    EDIT_GUIDE: {"/getting-started/01-install", "/guides/studio"},
    "/zh" + PRODUCT: {"/zh/quickstart", "/zh" + CLOUD_GUIDE, "/zh" + EDIT_GUIDE, "/zh" + TOOL_SELECTION},
}


class ArticleContent(HTMLParser):
    """Read Mintlify's server-rendered article, excluding shell/hidden markup.

    This is a crawlability check, not a browser visibility or ranking score.
    The host's content wrapper is intentional: fail if it disappears, so a
    provider markup change cannot silently turn this into a navigation check.
    """
    VOID = {"area", "base", "br", "col", "embed", "hr", "img", "input",
            "link", "meta", "param", "source", "track", "wbr"}

    def __init__(self):
        super().__init__()
        self.stack = []
        self.text = []
        self.links = set()

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        inside, excluded = self.stack[-1][1:] if self.stack else (False, False)
        inside = inside or (tag == "div" and attrs.get("id") == "content")
        excluded = (excluded or tag in {"script", "style", "template", "svg", "nav"}
                    or "hidden" in attrs or attrs.get("aria-hidden") == "true")
        if inside and not excluded and tag == "a" and attrs.get("href"):
            if "nofollow" not in attrs.get("rel", "").lower().split():
                self.links.add(attrs["href"])
        if tag not in self.VOID:
            self.stack.append((tag, inside, excluded))

    def handle_startendtag(self, tag, attrs):
        self.handle_starttag(tag, attrs)
        self.handle_endtag(tag)

    def handle_endtag(self, tag):
        for i in range(len(self.stack) - 1, -1, -1):
            if self.stack[i][0] == tag:
                del self.stack[i:]
                break

    def handle_data(self, data):
        if self.stack and self.stack[-1][1] and not self.stack[-1][2]:
            self.text.append(data)


def core_page_errors(url, body, required_links):
    content = ArticleContent()
    content.feed(body)
    errors = []
    if not "".join(content.text).strip():
        errors.append("missing server-rendered article text")
    actual = {normalized(urljoin(url, href)) for href in content.links}
    for path in sorted(required_links):
        if normalized(urljoin(url, path)) not in actual:
            errors.append(f"missing crawlable article link to {path}")
    return errors


def markdown_errors(url, final, headers, body):
    """Markdown is a retrieval surface, not a separate search landing page."""
    errors = []
    if normalized(final) != normalized(url):
        errors.append(f"unexpected redirect to {final}")
    content_type = header(headers, "content-type").split(";")[0].strip().lower()
    if content_type not in {"text/markdown", "text/plain", "text/x-markdown"}:
        errors.append("response is not Markdown/plain text")
    if re.search(r"<!doctype\s+html|<html\b", body, re.I):
        errors.append("HTML document returned for Markdown")
    if not re.search(r"^#\s+\S", body, re.M):
        errors.append("missing Markdown page heading")
    return errors


def fetch_bytes(url):
    # Retry transient transport errors, rate limits and 5xx only, at most twice.
    for attempt in range(3):
        try:
            with urlopen(Request(url, headers={"User-Agent": "iso-topology-seo-audit/1.0"}), timeout=20) as r:
                body = r.read(MAX_RESPONSE_BYTES + 1)
                if len(body) > MAX_RESPONSE_BYTES:
                    raise ValueError("response exceeds the 8 MiB audit limit")
                return r.url, dict(r.headers.items()), body
        except HTTPError as exc:
            if attempt == 2 or (exc.code != 429 and exc.code < 500):
                raise
        except (URLError, TimeoutError):
            if attempt == 2:
                raise
        time.sleep(attempt + 1)


def fetch(url):
    final, headers, body = fetch_bytes(url)
    return final, headers, body.decode("utf-8")


def header(headers, name):
    return next((v for k, v in headers.items() if k.lower() == name.lower()), "")


def page_errors(url, final, headers, body):
    errors = []
    meta = Metadata()
    meta.feed(body)
    if normalized(final) != normalized(url):
        errors.append(f"unexpected redirect to {final}")
    if "text/html" not in header(headers, "content-type"):
        errors.append("response is not HTML")
    if len(meta.canonicals) != 1 or normalized(meta.canonicals[0]) != normalized(url):
        errors.append(f"canonical mismatch: {meta.canonicals}")
    if not meta.title.strip():
        errors.append("missing title")
    if not any(s.strip() for s in meta.meta.get("description", [])):
        errors.append("missing description")
    if urlsplit(url).path.rstrip("/") in {
        "/guides/edit-ai-generated-diagrams", "/zh/guides/edit-ai-generated-diagrams",
        "/examples/custom-logos", "/zh/examples/custom-logos",
    } and sorted(meta.caption_languages) != ["en", "zh"]:
        errors.append("missing or duplicate English/Chinese video caption tracks")
    if any(normalized(urljoin(url, src))[:2] != normalized(url)[:2] for src in meta.unchecked_tracks):
        errors.append("cross-origin captions require crossorigin on the video element")
    if meta.h1 != 1:
        errors.append(f"expected one H1, found {meta.h1}")
    directives = ",".join(meta.meta.get("robots", []) + meta.meta.get("googlebot", []) +
                          meta.meta.get("bingbot", []) + [header(headers, "x-robots-tag")]).lower()
    if re.search(r"\b(noindex|none|nosnippet)\b|\bmax-snippet\s*:\s*0\b", directives):
        errors.append(f"indexing or snippet restriction: {directives}")
    og_urls = meta.meta.get("og:url", [])
    if len(og_urls) != 1 or normalized(og_urls[0]) != normalized(url):
        errors.append(f"og:url mismatch: {og_urls}")
    entities = []
    for block in meta.structured:
        try:
            doc = json.loads(block)
            entities.extend(doc.get("@graph", [doc]) if isinstance(doc, dict) else doc)
        except (ValueError, TypeError):
            errors.append("invalid JSON-LD")
    pages = [e for e in entities if isinstance(e, dict) and e.get("@type") == "WebPage"]
    if not pages or any(normalized(e.get("url", "")) != normalized(url) for e in pages):
        errors.append("missing or inconsistent WebPage JSON-LD URL")
    return errors, meta



DOWNLOAD_SUFFIXES = {".yaml", ".yml", ".d2", ".mmd", ".json", ".txt", ".diff", ".patch", ".vtt", ".svg", ".png", ".mp4", ".pdf", ".zip"}
RAW_DOCS = re.compile(r"^/NexusFox88/iso-topology/[0-9a-f]{40}/docs/(.+)$")
DOWNLOAD_MIME = {".svg": "image/svg+xml", ".png": "image/png", ".mp4": "video/mp4",
                 ".vtt": "text/vtt", ".pdf": "application/pdf"}


JSDELIVR_DOCS = re.compile(r"^/gh/NexusFox88/iso-topology@[0-9a-f]{40}/docs/(.+)$")


def download_source(address, base, docs_root):
    """Map only owned, explicit public file locations to a checkout source.

    Pages downloads use a digest manifest, a generated example or playground/.
    A missing mapped file is an error, not a reason to silently skip its URL.
    """
    u = urlsplit(address)
    path = unquote(u.path)
    if u.netloc.lower() == "nexusfox88.github.io" and path.startswith("/iso-topology/files/"):
        from site_assets import URL, index, source
        if not address.startswith(URL):
            raise ValueError("Use the HTTPS public download URL")
        return source(address[len(URL):], index(), docs_root.parent)
    if Path(path).suffix.lower() not in DOWNLOAD_SUFFIXES:
        return None
    if (u.scheme, u.netloc.lower()) == (urlsplit(base).scheme, urlsplit(base).netloc.lower()):
        if not path.startswith(("/assets/", "/agent/schema/")):
            return None
        root, relative = docs_root, path.lstrip("/")
    elif u.scheme == "https" and u.netloc.lower() == "raw.githubusercontent.com" and RAW_DOCS.fullmatch(path):
        root, relative = docs_root, RAW_DOCS.fullmatch(path).group(1)
    elif u.scheme == "https" and u.netloc.lower() == "cdn.jsdelivr.net" and JSDELIVR_DOCS.fullmatch(path):
        root, relative = docs_root, JSDELIVR_DOCS.fullmatch(path).group(1)
    elif u.scheme == "https" and u.netloc.lower() == "nexusfox88.github.io" and path.startswith("/iso-topology/"):
        root, relative = docs_root.parent / "playground", path.removeprefix("/iso-topology/")
        if relative in {"service-map.zip", "service-map/service.isotopo.json"}:
            root = docs_root.parent / "dist/playground"
    else:
        return None
    root = root.resolve()
    file = (root / relative).resolve()
    if not file.is_relative_to(root):
        raise ValueError("download path escapes its source root")
    return file



def svg_structure(data):
    """Normalize host serialization without discarding drawing or language changes.

    The host may spell empty elements differently or trim a path's trailing
    space, or omit xml:lang when the same text element retains an identical lang.
    Keep text/tails, comments, styles, other attributes, and path commands.
    Path whitespace: https://www.w3.org/TR/SVG/paths.html#PathDataBNF
    """
    output = []

    class SVGTarget(ET.C14NWriterTarget):
        root_seen = False

        def start(self, tag, attrs):
            if not self.root_seen:
                if tag != "{http://www.w3.org/2000/svg}svg":
                    raise ValueError("expected an SVG root")
                self.root_seen = True
            if tag == "{http://www.w3.org/2000/svg}path" and "d" in attrs:
                attrs = dict(attrs)
                attrs["d"] = attrs["d"].strip(" \t\r\n")
            # SVG 2 defines both attributes; an identical pair carries the same
            # language as lang alone. Do not erase conflicts or a lone xml:lang.
            # https://www.w3.org/TR/SVG2/struct.html#LangSpaceAttrs
            xml_lang = "{http://www.w3.org/XML/1998/namespace}lang"
            if (tag == "{http://www.w3.org/2000/svg}text" and xml_lang in attrs
                    and attrs.get("lang") == attrs[xml_lang]):
                attrs = dict(attrs)
                del attrs[xml_lang]
            return super().start(tag, attrs)

        def doctype(self, name, pubid, system):
            raise ValueError("SVG doctypes are outside the generated-artifact audit")

    # A streaming target preserves processing instructions/comments outside
    # the root too; converting only the root tree would silently discard them.
    parser = ET.XMLParser(target=SVGTarget(output.append, with_comments=True))
    parser.feed(data)
    parser.close()
    return "".join(output)


def audit_downloads(pages, base, docs_root, loader):
    downloads, errors = {}, []
    for page in pages:
        for tag, href in page.pop("download_links", []):
            address = urlsplit(urljoin(page["url"], href))._replace(fragment="").geturl()
            try:
                source = download_source(address, base, docs_root)
            except ValueError as exc:
                errors.append(f"{address}: {exc}")
                continue
            if source is None:
                # Unpinned caption URLs used to silently skip MIME and CORS checks.
                host = urlsplit(address).hostname
                if tag == "track" and host in {"raw.githubusercontent.com", "cdn.jsdelivr.net"}:
                    errors.append(f"{address}: use a commit-pinned project caption URL")
                continue
            entry = downloads.setdefault(address, {"source": source, "referenced_by": set(), "track": False})
            entry["referenced_by"].add(page["url"])
            entry["track"] |= tag == "track"

    def inspect(address):
        entry = downloads[address]
        row = {"url": address, "referenced_by": sorted(entry["referenced_by"]), "errors": []}
        problems = row["errors"]
        try:
            expected = entry["source"].read_bytes()
            final, headers, body = loader(address)
            row.update(final=final, bytes=len(body), sha256=hashlib.sha256(body).hexdigest(),
                       expected_sha256=hashlib.sha256(expected).hexdigest(),
                       content_type=header(headers, "content-type"))
            if normalized(final) != normalized(address):
                problems.append(f"unexpected redirect to {final}")
            mime = row["content_type"].split(";", 1)[0].strip().lower()
            if not mime or mime in {"text/html", "application/xhtml+xml"}:
                problems.append("download response is missing a content type or is HTML")
            required = DOWNLOAD_MIME.get(entry["source"].suffix.lower())
            if required and mime != required:
                problems.append(f"expected content type {required}, received {mime}")
            row["bytes_match"] = body == expected
            row["comparison"] = "bytes"
            if body != expected:
                if entry["source"].suffix.lower() == ".svg" and mime == "image/svg+xml":
                    row["comparison"] = "svg_structure"
                    if svg_structure(body) != svg_structure(expected):
                        problems.append("download SVG structure differs from checkout source")
                else:
                    problems.append("download bytes differ from checkout source")
            origin = urlsplit(base).scheme + "://" + urlsplit(base).netloc
            if entry["track"] and normalized(address)[:2] != normalized(base)[:2]:
                if header(headers, "access-control-allow-origin") not in {"*", origin}:
                    problems.append("cross-origin caption track lacks matching CORS permission")
        except Exception as exc:
            problems.append(f"{type(exc).__name__}: {exc}")
        row["passed"] = not problems
        return row

    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
        rows = list(pool.map(inspect, sorted(downloads)))
    for row in rows:
        errors.extend(f"{row['url']}: {err}" for err in row["errors"])
    return rows, errors


def audit(config, base, loader=fetch, download_loader=fetch_bytes, docs_root=None, core_links=None):
    docs_root = Path(docs_root) if docs_root is not None else Path(__file__).resolve().parents[1] / "docs"
    pages = navigation_pages(config["navigation"])
    if not pages:
        raise ValueError("docs.json navigation contains no pages")
    expected = {normalized(base + p) for p in pages}
    report = {"checked_at": datetime.now(timezone.utc).isoformat(), "base": base,
              "expected_pages": len(pages), "errors": [], "pages": []}
    errors = report["errors"]
    core_links = core_links or {}
    for path in sorted(core_links.keys() - pages):
        errors.append(f"core page missing from navigation: {path}")
    robots = None
    markdown_urls = set()
    for path in ["/robots.txt", "/sitemap.xml", "/llms.txt", "/llms-full.txt"]:
        url = base + path
        try:
            final, headers, body = loader(url)
            if normalized(final) != normalized(url):
                errors.append(f"{url}: unexpected redirect to {final}")
            if path == "/robots.txt":
                robots = RobotFileParser(url)
                robots.parse(body.splitlines())
                if normalized(base + "/sitemap.xml") not in {normalized(u) for u in robots.site_maps() or []}:
                    errors.append(f"{url}: missing canonical sitemap reference")
            elif path == "/sitemap.xml":
                tree = ET.fromstring(body)
                locs = [e.text or "" for e in tree.findall("{*}url/{*}loc")]
                actual = {normalized(u) for u in locs}
                if not expected <= actual:
                    errors.append(f"{url}: missing pages: {sorted(expected - actual)}")
                if any(urlsplit(u).netloc != urlsplit(base).netloc for u in locs):
                    errors.append(f"{url}: contains a different host")
                if len(locs) != len(actual):
                    errors.append(f"{url}: duplicate URLs")
            else:
                links = re.findall(r"\]\((https?://[^)\s]+)\)", body) if path == "/llms.txt" else re.findall(r"^Source:\s*(https?://\S+)", body, re.M)
                actual = set()
                for link in links:
                    p = urlsplit(link)
                    # Exclude true external sources, but reject the provider alias.
                    if p.hostname and p.hostname.startswith("iso-topology.mintlify.") and p.netloc != urlsplit(base).netloc:
                        errors.append(f"{url}: wrong documentation origin: {link}")
                    if p.netloc == urlsplit(base).netloc:
                        page = p.path.removesuffix(".md")
                        canonical = normalized(base + (page.removesuffix("/index") or "/"))
                        actual.add(canonical)
                        if path == "/llms.txt" and canonical in expected:
                            if p.scheme != "https" or not p.path.endswith(".md") or p.query or p.fragment:
                                errors.append(f"{url}: invalid Markdown entry: {link}")
                            else:
                                markdown_urls.add(link)
                if not expected <= actual:
                    errors.append(f"{url}: index does not cover all navigation pages: {sorted(expected - actual)}")
        except Exception as exc:
            errors.append(f"{url}: {type(exc).__name__}: {exc}")

    def inspect(path):
        url = base + path
        try:
            final, headers, body = loader(url)
            problems, meta = page_errors(url, final, headers, body)
            if path in core_links:
                problems.extend(core_page_errors(url, body, core_links[path]))
            if robots:
                for bot in DISCOVERY_BOTS:
                    if not robots.can_fetch(bot, url):
                        problems.append(f"robots.txt blocks {bot}")
            return {"url": url, "final": final, "title": meta.title,
                    "canonical": meta.canonicals, "errors": problems, "download_links": meta.download_links}
        except Exception as exc:
            return {"url": url, "errors": [f"{type(exc).__name__}: {exc}"]}

    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        report["pages"] = list(pool.map(inspect, sorted(pages)))
    for page in report["pages"]:
        errors.extend(f"{page['url']}: {err}" for err in page["errors"])

    def inspect_markdown(url):
        try:
            final, headers, body = loader(url)
            problems = markdown_errors(url, final, headers, body)
            if robots:
                for bot in DISCOVERY_BOTS:
                    if not robots.can_fetch(bot, url):
                        problems.append(f"robots.txt blocks {bot}")
            return {"url": url, "final": final, "content_type": header(headers, "content-type"),
                    "bytes": len(body.encode("utf-8")), "errors": problems}
        except Exception as exc:
            return {"url": url, "errors": [f"{type(exc).__name__}: {exc}"]}

    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        report["markdown"] = list(pool.map(inspect_markdown, sorted(markdown_urls)))
    for page in report["markdown"]:
        errors.extend(f"{page['url']}: {err}" for err in page["errors"])
    report["probe_user_agent"] = "iso-topology-seo-audit/1.0"
    report["analytics_note"] = "Active probes can count as agent views, especially Markdown requests. Capture historical analytics before running; this report does not establish historical bot coverage or failures."
    report["downloads"], download_errors = audit_downloads(report["pages"], base, docs_root, download_loader)
    errors.extend(download_errors)
    report["download_extensions"] = sorted(DOWNLOAD_SUFFIXES)
    report["download_scope"] = "Explicit file links and media sources under documentation assets/schema, commit-pinned GitHub Raw/jsDelivr docs, and project GitHub Pages; excludes arbitrary third-party links and image-only references."
    report["passed"] = not errors
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--config", type=Path, default=Path(__file__).resolve().parents[1] / "docs/docs.json")
    parser.add_argument("--output", type=Path, help="Save JSON evidence in addition to stdout")
    args = parser.parse_args()
    config = json.loads(args.config.read_text())
    base = config["seo"]["metatags"]["canonical"].rstrip("/")
    if urlsplit(base).scheme != "https":
        parser.error("canonical must be an HTTPS URL")
    report = audit(config, base, docs_root=args.config.parent, core_links=CORE_PAGE_LINKS)
    text = json.dumps(report, indent=2, ensure_ascii=False) + "\n"
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(text)
    print(text, end="")
    return 0 if report["passed"] else 1


if __name__ == "__main__":
    raise SystemExit(main())

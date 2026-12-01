#!/usr/bin/env python3
"""Audit deployed documentation against docs.json; Python standard library only.

Run after a deployment, not during a PR build. Emits a JSON evidence report and
exits nonzero on incomplete checks or inconsistent metadata. It does not measure
rankings, indexing, browser performance, or AI recommendations.
"""

import argparse
import concurrent.futures
from datetime import datetime, timezone
from html.parser import HTMLParser
import json
from pathlib import Path
import re
import time
from urllib.error import HTTPError, URLError
from urllib.parse import urlsplit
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

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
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


def fetch(url):
    # Retry transient transport errors, rate limits and 5xx only, at most twice.
    for attempt in range(3):
        try:
            with urlopen(Request(url, headers={"User-Agent": "iso-topology-seo-audit/1.0"}), timeout=20) as r:
                return r.url, dict(r.headers.items()), r.read().decode("utf-8")
        except HTTPError as exc:
            if attempt == 2 or (exc.code != 429 and exc.code < 500):
                raise
        except (URLError, TimeoutError):
            if attempt == 2:
                raise
        time.sleep(attempt + 1)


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


def audit(config, base, loader=fetch):
    pages = navigation_pages(config["navigation"])
    if not pages:
        raise ValueError("docs.json navigation contains no pages")
    expected = {normalized(base + p) for p in pages}
    report = {"checked_at": datetime.now(timezone.utc).isoformat(), "base": base,
              "expected_pages": len(pages), "errors": [], "pages": []}
    errors = report["errors"]
    robots = None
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
                        actual.add(normalized(base + (page.removesuffix("/index") or "/")))
                if not expected <= actual:
                    errors.append(f"{url}: index does not cover all navigation pages: {sorted(expected - actual)}")
        except Exception as exc:
            errors.append(f"{url}: {type(exc).__name__}: {exc}")

    def inspect(path):
        url = base + path
        try:
            final, headers, body = loader(url)
            problems, meta = page_errors(url, final, headers, body)
            if robots:
                for bot in ["Googlebot", "bingbot", "OAI-SearchBot"]:
                    if not robots.can_fetch(bot, url):
                        problems.append(f"robots.txt blocks {bot}")
            return {"url": url, "final": final, "title": meta.title,
                    "canonical": meta.canonicals, "errors": problems}
        except Exception as exc:
            return {"url": url, "errors": [f"{type(exc).__name__}: {exc}"]}

    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        report["pages"] = list(pool.map(inspect, sorted(pages)))
    for page in report["pages"]:
        errors.extend(f"{page['url']}: {err}" for err in page["errors"])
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
    report = audit(config, base)
    text = json.dumps(report, indent=2, ensure_ascii=False) + "\n"
    if args.output:
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(text)
    print(text, end="")
    return 0 if report["passed"] else 1


if __name__ == "__main__":
    raise SystemExit(main())

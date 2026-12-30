#!/usr/bin/env python3
"""Check the bilingual website. After reviewing translations, run with --write."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
from urllib.parse import urljoin

from reference import DOCS, FENCE, blocks, table_shapes, routes as reference_routes

LOCK = Path(__file__).with_name("site_i18n.json")
# Both paths have published inbound links. Keep them stable.
ALIASES = {"agent/clients": "zh/guides/agent-clients"}
LEGACY = {"getting-started/00-onboarding"}


def localized(slug):
    return ALIASES.get(slug, "zh/" + slug)


def pair_nav(config):
    languages = {v["language"]: v["tabs"] for v in config["navigation"]["languages"]}
    result = []

    def compare(en, zh):
        if len(en) != len(zh):
            raise ValueError(f"Navigation sizes differ at {en[:1]}")
        for a, b in zip(en, zh):
            if isinstance(a, str):
                if b != localized(a):
                    raise ValueError(f"Expected {localized(a)}, found {b}")
                result.append(a)
            else:
                key = "groups" if "groups" in a else "pages"
                compare(a[key], b[key])

    compare(languages["en"], languages["zh"])
    if len(set(result)) != len(result):
        raise ValueError("Duplicate navigation route")
    return result


def contract(text, slug):
    # Translated prompts, captions and alt text are reviewed as prose. Other
    # executable content must be shared even if the sections appear in a different order.
    snippets = []
    for info, body in blocks(text):
        language = (info.split() or ["text"])[0]
        if language == "text":
            body = ""
        elif language == "markdown":
            body = re.sub(r"!\[[^\]]*\]", "![]", body)
        elif language == "yaml" and slug == "guides/animate-a-path":
            body = re.sub(r"^(\s*(?:title|summary|caption):) .+$", r"\1", body, flags=re.M)
        elif language == "bash" and slug == "agent/clients":
            body = re.sub(r"^#.*$", "#", body, flags=re.M)
        snippets.append((language, body))
    return {
        "snippets": Counter(snippets),
        "tables": Counter(table_shapes(text)),
        "files": set(re.findall(r"/assets/[\w./-]+\.(?:d2|json|yaml|zip|sql)\b", text)),
        "downloads": set(re.findall(r"https://nexusfox88.github.io/iso-topology/files/[a-f0-9]{64}/[\w.-]+", text)),
    }


def compare_pair(slug, en, zh):
    if not re.search(r"[\u4e00-\u9fff]", zh.split("\n---\n", 1)[-1]):
        raise ValueError(f"{slug}: missing Chinese body")
    a, b = contract(en, slug), contract(zh, slug)
    for name in a:
        if a[name] != b[name]:
            raise ValueError(f"{slug}: {name} mismatch ({str(a[name]-b[name])[:130]}, {str(b[name]-a[name])[:130]})")
    return {k: hashlib.sha256(v.encode()).hexdigest() for k, v in (("en", en), ("zh", zh))}


def check_links(route, alternate, text, pages):
    # Resolve repository-relative Markdown as well as absolute Mintlify links.
    body = FENCE.sub("", text)
    links = re.findall(r'(?:\]\(|href=")([./][^#\s)"]*)', body)
    for link in links:
        target = urljoin("/" + route, link).strip("/") or "index"
        target = target.removesuffix(".mdx").removesuffix(".md")
        if target == "zh":
            target = "zh/index"
        if target in pages and target != alternate and route.startswith("zh/") != target.startswith("zh/"):
            raise ValueError(f"{route}: link {link} leaves this language")
    if 'mode: "custom"' in text or 'className="iso-post-meta"' in text:
        destination = {"index": "/", "zh/index": "/zh"}.get(alternate, "/" + alternate)
        if f'href="{destination}" hrefLang=' not in body:
            raise ValueError(f"{route}: missing edition link to {destination}")


def check(write, reviewed):
    config = json.loads((DOCS / "docs.json").read_text())
    pairs = pair_nav(config)
    reference = set(reference_routes(config))
    routes = set(pairs) | LEGACY
    files = {}
    for file in DOCS.rglob("*"):
        name = file.relative_to(DOCS)
        if file.suffix not in (".md", ".mdx") or name.parts[0] == "assets" or file.stem == "README":
            continue
        key = name.with_suffix("").as_posix()
        if key in files:
            raise ValueError("Duplicate page: " + key)
        files[key] = file
    expected = routes | set(map(localized, routes))
    if expected != set(files):
        raise ValueError(f"Orphan or missing pages: {expected ^ set(files)}")

    previous = json.loads(LOCK.read_text()) if LOCK.exists() else {}
    current = {}
    failures = []
    for slug in sorted(routes):
        try:
            en, zh = [files[k].read_text() for k in (slug, localized(slug))]
            check_links(slug, localized(slug), en, expected)
            check_links(localized(slug), slug, zh, expected)
            hashes = compare_pair(slug, en, zh)
            # Reference has its own contract generator and review lock.
            if slug in reference:
                continue
            current[slug] = hashes
            old = previous.get(slug, {})
            changed = [k for k in hashes if hashes[k] != old.get(k)]
            if changed and not write:
                failures.append(f"{slug}: review {changed} and run python3 tools/site_i18n.py --write")
            if len(changed) == 1 and write and slug not in reviewed:
                failures.append(f"{slug}: review both editions first, or acknowledge an editorial fix with --reviewed {slug}")
        except ValueError as err:
            failures.append(str(err))
    if not write and previous.keys() - current.keys():
        failures.append("Removed pages require a fresh bilingual review")
    if failures:
        raise ValueError("\n".join(failures))
    if write:
        LOCK.write_text(json.dumps(current, indent=2, sort_keys=True) + "\n")
    print(f"Website: {len(pairs)} navigation pairs, {len(routes - set(pairs))} legacy pairs checked.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument("--check", action="store_true")
    action.add_argument("--write", action="store_true")
    parser.add_argument("--reviewed", action="append", default=[], metavar="SLUG",
                        help="Confirm a reviewed editorial change in one language")
    args = parser.parse_args()
    check(args.write, args.reviewed)

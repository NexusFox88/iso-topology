"""Offline regression checks for failure modes that could hide a broken deployment."""
import copy
import unittest
import tempfile
from pathlib import Path
from unittest.mock import patch
from urllib.error import HTTPError

from seo_audit import CORE_PAGE_LINKS, audit, navigation_pages, page_errors, fetch_bytes, MAX_RESPONSE_BYTES, markdown_errors, DISCOVERY_BOTS, core_page_errors


BASE = "https://iso-topology.beauty"
CONFIG = {"navigation": {"tabs": [{"tab": "Docs", "groups": [{"pages": ["index", "quickstart"]}]}]}}


def html(url):
    return f'''<html><head><title>Example</title><meta name="description" content="A useful page">
<link rel="canonical" href="{url}"><meta property="og:url" content="{url}">
<script type="application/ld+json">{{"@graph":[{{"@type":"WebPage","url":"{url}"}}]}}</script>
</head><body><h1>Example</h1></body></html>'''


def fixtures():
    urls = [BASE + "/", BASE + "/quickstart"]
    return {
        "/robots.txt": "User-agent: *\nAllow: /\nSitemap: " + BASE + "/sitemap.xml",
        "/sitemap.xml": '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">' +
                        "".join(f"<url><loc>{u}</loc></url>" for u in urls) + "</urlset>",
        "/llms.txt": f"[Home]({BASE}/index.md)\n[Start]({BASE}/quickstart.md)",
        "/llms-full.txt": "\n".join("Source: " + u for u in urls),
        "/index.md": "# Home\n\nWelcome to the documentation.",
        "/quickstart.md": "# Quickstart\n\nCreate a diagram.",
        "/": html(urls[0]), "/quickstart": html(urls[1]),
    }


class AuditTest(unittest.TestCase):
    def run_audit(self, files):
        def loader(url):
            path = url.removeprefix(BASE)
            if path not in files:
                raise HTTPError(url, 404, "Not Found", {}, None)
            return url, {"Content-Type": "text/markdown" if path.endswith(".md") else "text/html"}, files[path]
        return audit(CONFIG, BASE, loader)

    def test_caption_tracks_must_survive_page_rendering(self):
        for path in (
            "/guides/edit-ai-generated-diagrams", "/zh/guides/edit-ai-generated-diagrams",
            "/examples/custom-logos", "/zh/examples/custom-logos",
        ):
            url = BASE + path
            for languages, passed in [([], False), (["en"], False), (["en", "en"], False), (["en", "zh"], True)]:
                body = html(url) + "".join(f'<track kind="captions" srclang="{lang}" src="https://example.test/{lang}.vtt" />' for lang in languages)
                errors, _ = page_errors(url, url, {"Content-Type": "text/html"}, body)
                self.assertEqual(not errors, passed, errors)

    def test_cross_origin_captions_need_video_opt_in(self):
        for attr, src, ok in [("", "https://cdn.example.org/test.vtt", False),
                              ('crossorigin="anonymous"', "https://cdn.example.org/test.vtt", True),
                              ("", "/test.vtt", True)]:
            with self.subTest(attr=attr, src=src):
                body = html(BASE) + f'<video {attr}><track kind="captions" src="{src}"></video>'
                errors, _ = page_errors(BASE, BASE, {"Content-Type": "text/html"}, body)
                self.assertEqual(not errors, ok, errors)

    def test_language_indexes_and_routes(self):
        nav = {"languages": [
            {"language": "zh", "pages": ["zh/index", "zh/quickstart"]},
            {"language": "en", "default": True, "pages": ["index", "quickstart"]},
        ]}
        self.assertEqual(navigation_pages(nav), {"/", "/quickstart", "/zh", "/zh/quickstart"})

    def test_healthy_deployment(self):
        self.assertTrue(self.run_audit(fixtures())["passed"])

    def test_missing_markdown_fails_even_when_html_and_index_are_healthy(self):
        files = fixtures()
        del files["/quickstart.md"]
        report = self.run_audit(files)
        self.assertTrue(all(not row["errors"] for row in report["pages"]))
        self.assertFalse(report["passed"])
        self.assertTrue(any("quickstart.md: HTTPError: HTTP Error 404" in e for e in report["errors"]))

    def test_markdown_retrieval_failures(self):
        url = BASE + "/quickstart.md"
        for final, content_type, body, marker in [
            (BASE + "/login", "text/markdown", "# Login", "redirect"),
            (url, "text/html", html(url), "not Markdown"),
            (url, "text/plain", html(url), "HTML document"),
            (url, "text/markdown", "", "heading"),
        ]:
            with self.subTest(marker=marker):
                errors = markdown_errors(url, final, {"Content-Type": content_type}, body)
                self.assertTrue(any(marker in e for e in errors), errors)
        self.assertEqual(markdown_errors(url, url,
            {"Content-Type": "text/markdown; charset=utf-8", "X-Robots-Tag": "noindex"},
            "# Quickstart\n\n<Card>Valid MDX component</Card>"), [])

    def test_search_and_retrieval_bots_can_read_markdown(self):
        for bot in DISCOVERY_BOTS:
            with self.subTest(bot=bot):
                files = fixtures()
                files["/robots.txt"] += f"\nUser-agent: {bot}\nDisallow: /quickstart.md"
                report = self.run_audit(files)
                self.assertTrue(any(f"quickstart.md: robots.txt blocks {bot}" in e for e in report["errors"]))

    def test_index_must_offer_markdown_not_only_html(self):
        files = fixtures()
        files["/llms.txt"] = files["/llms.txt"].replace("/quickstart.md", "/quickstart")
        self.assertTrue(any("invalid Markdown entry" in e for e in self.run_audit(files)["errors"]))

    def test_provider_aliases_cannot_replace_the_public_origin(self):
        for suffix in ("site", "app"):
            with self.subTest(alias=suffix):
                alias = f"https://iso-topology.mintlify.{suffix}"
                files = {p: text.replace(BASE, alias) for p, text in fixtures().items()}
                report = self.run_audit(files)
                self.assertFalse(report["passed"])
                for marker in ["canonical mismatch", "sitemap", "wrong documentation origin", "JSON-LD"]:
                    self.assertTrue(any(marker in e for e in report["errors"]), marker)

    def test_missing_page_cannot_silently_pass(self):
        files = fixtures()
        del files["/quickstart"]
        self.assertTrue(any("404" in e for e in self.run_audit(files)["errors"]))

    def test_missing_index_entry(self):
        for path in ["/sitemap.xml", "/llms.txt", "/llms-full.txt"]:
            files = fixtures()
            files[path] = files[path].replace("quickstart", "different-page")
            with self.subTest(path=path):
                self.assertFalse(self.run_audit(files)["passed"])

    def test_bot_specific_robots(self):
        files = fixtures()
        files["/robots.txt"] += "\nUser-agent: Googlebot\nDisallow: /quickstart"
        self.assertTrue(any("blocks Googlebot" in e for e in self.run_audit(files)["errors"]))

    def test_headers_and_meta_restrictions(self):
        for directive in ["noindex", "none", "nosnippet", "max-snippet:0"]:
            for header in [True, False]:
                with self.subTest(directive=directive, header=header):
                    headers = {"Content-Type": "text/html"}
                    body = html(BASE)
                    if header:
                        headers["X-Robots-Tag"] = directive
                    else:
                        body += f'<meta name="googlebot" content="{directive}">'
                    problems, _ = page_errors(BASE, BASE, headers, body)
                    self.assertTrue(any("restriction" in p for p in problems))

    def test_duplicate_and_homepage_canonicals(self):
        body = html(BASE + "/quickstart") + f'<link rel="canonical" href="{BASE}">'
        problems, _ = page_errors(BASE + "/quickstart", BASE + "/quickstart", {"Content-Type": "text/html"}, body)
        self.assertTrue(any("canonical mismatch" in p for p in problems))

    def test_navigation_does_not_collect_titles_or_external_links(self):
        config = copy.deepcopy(CONFIG)
        config["navigation"]["tabs"].append({"tab": "News", "href": "https://example.com"})
        self.assertEqual(navigation_pages(config["navigation"]), {"/", "/quickstart"})


class CoreDiscoveryTest(unittest.TestCase):
    def test_landing_pages_link_to_their_guides_in_both_languages(self):
        docs = Path(__file__).resolve().parents[1] / "docs"
        for route in ("/", "/zh", "/integrations", "/zh/integrations", "/blog", "/zh/blog"):
            source = {"/": "index", "/zh": "zh/index"}.get(route, route.lstrip("/")) + ".mdx"
            with self.subTest(route=route):
                page = (docs / source).read_text(encoding="utf-8")
                body = f'<div id="content">{page}</div>'
                self.assertEqual(core_page_errors(BASE + route, body, CORE_PAGE_LINKS[route]), [])

    def test_editor_guides_link_to_the_review_exercises_in_both_languages(self):
        for prefix in ("", "/zh"):
            for editor, exercise in (("vscode", "/solutions/office-network"),
                                     ("cursor", "/articles/pipeline-diagram-diff")):
                route = f"{prefix}/integrations/{editor}"
                link = prefix + exercise
                with self.subTest(route=route):
                    body = f'<div id="content">Edit <nav><a href="{link}">Menu</a></nav></div>'
                    self.assertIn(f"missing crawlable article link to {link}",
                                  core_page_errors(BASE + route, body, CORE_PAGE_LINKS[route]))

    def test_cloud_and_editor_handoffs_require_visible_links(self):
        cloud = "/guides/agent-isometric-cloud-architecture"
        claude = "/guides/claude-code-architecture-diagram"
        studio = "/guides/studio"
        for route, link in ((cloud, "/solutions/aws-multi-az"), (claude, studio), (studio, claude)):
            with self.subTest(route=route):
                body = f'<nav><a href="{link}">Menu</a></nav><div id="content">Steps</div>'
                errors = core_page_errors(BASE + route, body, CORE_PAGE_LINKS[route])
                self.assertIn(f"missing crawlable article link to {link}", errors)

    def test_shell_and_script_cannot_substitute_for_an_article(self):
        body = html(BASE) + '''<nav><a href="/quickstart">Start</a></nav>
        <script>self.data={"body":"Rendered later","href":"/quickstart"}</script>'''
        problems = core_page_errors(BASE + "/", body, {"/quickstart"})
        self.assertIn("missing server-rendered article text", problems)
        self.assertIn("missing crawlable article link to /quickstart", problems)

    def test_article_links_resolve_relative_paths_and_fragments(self):
        body = '''<div id="content"><p>Create your first diagram.</p>
        <img src="/example.svg"/><a href="../quickstart#install">CLI quickstart</a>
        <div><a href="https://iso-topology.beauty/guides/layout">Layout</a></div>
        </div>'''
        self.assertEqual(core_page_errors(BASE + "/guides/agent", body,
                         {"/quickstart", "/guides/layout"}), [])

    def test_hidden_nofollow_and_navigation_links_do_not_pass(self):
        for markup in [
            '<div hidden><a href="/quickstart">Start</a></div>',
            '<div aria-hidden="true"><a href="/quickstart">Start</a></div>',
            '<template><a href="/quickstart">Start</a></template>',
            '<nav><a href="/quickstart">Start</a></nav>',
            '<a rel="nofollow" href="/quickstart">Start</a>',
            '<a onclick="navigate(\'/quickstart\')">Start</a>',
            '<a href="https://another.example/quickstart">Start</a>',
        ]:
            with self.subTest(markup=markup):
                body = '<div id="content"><p>Visible body</p>' + markup + '</div>'
                self.assertEqual(core_page_errors(BASE + "/", body, {"/quickstart"}),
                                 ["missing crawlable article link to /quickstart"])

    def test_core_checks_fail_the_deployment_not_just_an_auxiliary_report(self):
        files = fixtures()
        def loader(url):
            path = url.removeprefix(BASE)
            return url, {"Content-Type": "text/markdown" if path.endswith(".md") else "text/html"}, files[path]
        report = audit(CONFIG, BASE, loader, core_links={"/": {"/quickstart"}, "/missing": set()})
        self.assertFalse(report["passed"])
        self.assertIn("core page missing from navigation: /missing", report["errors"])
        self.assertTrue(any("missing crawlable article link" in e for e in report["errors"]))


class DownloadAuditTest(unittest.TestCase):
    def run_downloads(self, markup, source_files, responses):
        calls = []
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            docs = root / "docs"
            docs.mkdir()
            for path, data in source_files.items():
                file = root / path
                file.parent.mkdir(parents=True, exist_ok=True)
                file.write_bytes(data)
            files = fixtures()
            # Two pages reference the same file: it should be fetched only once.
            for path in ["/", "/quickstart"]:
                files[path] += markup

            def page_loader(url):
                return url, {"Content-Type": "text/markdown" if url.endswith(".md") else "text/html"}, files[url.removeprefix(BASE)]

            def file_loader(url):
                calls.append(url)
                value = responses[url]
                if isinstance(value, Exception):
                    raise value
                return value

            report = audit(CONFIG, BASE, page_loader, file_loader, docs)
        return report, calls

    def test_legacy_mermaid_url_is_flagged_even_when_bytes_match(self):
        url = BASE + "/assets/service.mmd"
        data = b"flowchart LR\n  A --> B\n"
        report, calls = self.run_downloads(
            '<a href="/assets/service.mmd">Mermaid source</a>',
            {"docs/assets/service.mmd": data},
            {url: (BASE + "/files/service.mmd", {"Content-Type": "text/plain"}, data)},
        )
        self.assertEqual(calls, [url])
        self.assertFalse(report["passed"])
        self.assertIn("unexpected redirect", report["errors"][0])

    def test_downloads_are_deduplicated_and_binary_bytes_are_preserved(self):
        url = BASE + "/assets/output.png"
        data = b"\x89PNG\x00\xff"
        report, calls = self.run_downloads(
            '<a href="/assets/output.png#preview">PNG</a>',
            {"docs/assets/output.png": data}, {url: (url, {"Content-Type": "image/png"}, data)})
        self.assertTrue(report["passed"], report["errors"])
        self.assertEqual(calls, [url])
        row = report["downloads"][0]
        self.assertEqual(row["referenced_by"], [BASE + "/", BASE + "/quickstart"])
        self.assertEqual(row["sha256"], row["expected_sha256"])
        self.assertEqual(row["bytes"], len(data))

    def test_broken_download_fails_otherwise_healthy_pages(self):
        url = BASE + "/assets/source.d2"
        sources = {"docs/assets/source.d2": b"a -> b"}
        cases = [
            (HTTPError(url, 404, "Not Found", {}, None), "404"),
            ((url, {"Content-Type": "text/html"}, b"a -> b"), "HTML"),
            ((url, {"Content-Type": "text/plain"}, b"old source"), "bytes differ"),
            ((BASE + "/login", {"Content-Type": "text/plain"}, b"a -> b"), "redirect"),
        ]
        for response, expected_error in cases:
            with self.subTest(expected_error=expected_error):
                report, _ = self.run_downloads('<a href="/assets/source.d2">Source</a>', sources, {url: response})
                self.assertTrue(all(not p["errors"] for p in report["pages"]))
                self.assertFalse(report["passed"])
                self.assertTrue(any(expected_error in error for error in report["errors"]), report)

    def test_svg_serialization_is_distinct_from_content_changes(self):
        url = BASE + "/assets/diagram.svg"
        before = b'<svg xmlns="http://www.w3.org/2000/svg"><g id="x"></g><path d="M 0 0 L 2 2 " fill="none"/><text xml:space="preserve">A B</text></svg>'
        equivalent = before.replace(b'<g id="x"></g>', b'<g id="x"/>').replace(b'L 2 2 "', b'L 2 2"')
        for body, passed in [(equivalent, True),
                             (equivalent.replace(b"L 2 2", b"L 3 2"), False),
                             (equivalent.replace(b"A B", b"A  B"), False),
                             (equivalent.replace(b'fill="none"', b'fill="red"'), False),
                             (b'<?xml-stylesheet href="changed.css"?>' + equivalent, False),
                             (b'<!DOCTYPE svg [<!ENTITY x "changed">]>' + equivalent, False)]:
            with self.subTest(passed=passed, body=body):
                report, _ = self.run_downloads('<a href="/assets/diagram.svg">SVG</a>',
                    {"docs/assets/diagram.svg": before}, {url: (url, {"Content-Type": "image/svg+xml"}, body)})
                self.assertEqual(report["passed"], passed, report)
                self.assertFalse(report["downloads"][0]["bytes_match"])
                self.assertEqual(report["downloads"][0]["comparison"], "svg_structure")

    def test_svg_redundant_language_attribute_is_distinct_from_language_changes(self):
        url = BASE + "/assets/diagram.svg"
        before = b'<svg xmlns="http://www.w3.org/2000/svg"><text lang="en" xml:lang="en" xml:space="preserve">A B</text></svg>'
        equivalent = before.replace(b' xml:lang="en"', b'')
        cases = [
            (before, equivalent, True),
            (before, equivalent.replace(b'lang="en"', b'lang="ja"'), False),
            (before, equivalent.replace(b' lang="en"', b''), False),
            (before, before.replace(b'xml:lang="en"', b'xml:lang="ja"'), False),
            (before.replace(b' lang="en"', b''), equivalent.replace(b' lang="en"', b''), False),
            (before, equivalent.replace(b' xml:space="preserve"', b''), False),
            (before, equivalent.replace(b'A B', b'A  B'), False),
        ]
        for source, response, passed in cases:
            with self.subTest(source=source, response=response):
                report, _ = self.run_downloads('<a href="/assets/diagram.svg">SVG</a>',
                    {"docs/assets/diagram.svg": source},
                    {url: (url, {"Content-Type": "image/svg+xml"}, response)})
                self.assertEqual(report["passed"], passed, report)

    def test_missing_checkout_source_is_not_silently_skipped(self):
        report, calls = self.run_downloads('<a href="/assets/missing.yaml">YAML</a>', {}, {})
        self.assertFalse(report["passed"])
        self.assertIn("FileNotFoundError", report["downloads"][0]["errors"][0])
        self.assertEqual(calls, [])

    def test_pinned_raw_template_is_checked(self):
        url = "https://raw.githubusercontent.com/NexusFox88/iso-topology/" + "a" * 40 + "/docs/assets/template.txt"
        data = b"Change record"
        report, calls = self.run_downloads(f'<a href="{url}">Template</a>',
            {"docs/assets/template.txt": data}, {url: (url, {"Content-Type": "text/plain"}, data)})
        self.assertTrue(report["passed"], report["errors"])
        self.assertEqual(calls, [url])

    def test_diff_download_is_not_skipped_when_host_returns_404(self):
        for extension in ["diff", "patch"]:
            with self.subTest(extension=extension):
                path = f"assets/change.{extension}"
                url = BASE + "/" + path
                source = b"--- before\n+++ after\n@@ -1 +1 @@\n-old\n+new\n"
                report, calls = self.run_downloads(f'<a href="/{path}">Changes</a>',
                    {"docs/" + path: source},
                    {url: HTTPError(url, 404, "Not Found", {}, None)})
                self.assertFalse(report["passed"])
                self.assertEqual(calls, [url])
                self.assertIn("404", report["errors"][0])

                pinned = "https://raw.githubusercontent.com/NexusFox88/iso-topology/" + "a" * 40 + "/docs/" + path
                report, calls = self.run_downloads(f'<a href="{pinned}">Changes</a>',
                    {"docs/" + path: source},
                    {pinned: (pinned, {"Content-Type": "text/plain"}, source)})
                self.assertTrue(report["passed"], report["errors"])
                self.assertEqual(calls, [pinned])

    def test_unpinned_caption_cannot_skip_media_checks(self):
        for prefix in ("raw.githubusercontent.com/NexusFox88/iso-topology/main",
                       "cdn.jsdelivr.net/gh/NexusFox88/iso-topology@main"):
            url = f"https://{prefix}/docs/assets/claude-code/en.vtt"
            with self.subTest(url=url):
                report, calls = self.run_downloads(f'<track src="{url}" />', {}, {})
                self.assertFalse(report["passed"])
                self.assertIn("commit-pinned", str(report["errors"]))
                self.assertEqual(calls, [])

    def test_pinned_cdn_caption_content_type_cors_and_source(self):
        url = "https://cdn.jsdelivr.net/gh/NexusFox88/iso-topology@" + "a" * 40 + "/docs/assets/captions.vtt"
        source = b"WEBVTT\n\n00:00.000 --> 00:01.000\nHello\n"
        for mime, cors, body, passed in [
            ("text/vtt; charset=utf-8", "*", source, True),
            ("text/plain", "*", source, False),
            ("text/vtt", "", source, False),
            ("text/vtt", "*", b"WEBVTT\nchanged", False),
        ]:
            with self.subTest(mime=mime, cors=cors, body=body):
                report, calls = self.run_downloads(f'<track src="{url}" />',
                    {"docs/assets/captions.vtt": source},
                    {url: (url, {"Content-Type": mime, "Access-Control-Allow-Origin": cors}, body)})
                self.assertEqual(report["passed"], passed, report)
                self.assertEqual(calls, [url])

    def test_generated_service_map_downloads_match_the_build(self):
        for relative in ("service-map.zip", "service-map/service.isotopo.json"):
            url = "https://nexusfox88.github.io/iso-topology/" + relative
            for data in (b"built", b"stale"):
                with self.subTest(path=relative, data=data):
                    report, calls = self.run_downloads(f'<a href="{url}">Download</a>',
                        {"dist/playground/" + relative: b"built"},
                        {url: (url, {"Content-Type": "application/octet-stream"}, data)})
                    self.assertEqual(calls, [url])
                    self.assertEqual(report["passed"], data == b"built", report)

    def test_cross_origin_caption_type_and_cors(self):
        url = "https://nexusfox88.github.io/iso-topology/captions.vtt"
        data = b"WEBVTT\n"
        for mime, cors, passed in [("text/vtt", "*", True), ("text/vtt", BASE, True),
                                   ("text/vtt", "", False), ("text/vtt", "https://elsewhere.test", False),
                                   ("text/plain", "*", False)]:
            with self.subTest(mime=mime, cors=cors):
                report, _ = self.run_downloads(f'<track src="{url}" />',
                    {"playground/captions.vtt": data},
                    {url: (url, {"Content-Type": mime, "Access-Control-Allow-Origin": cors}, data)})
                self.assertEqual(report["passed"], passed, report)

    def test_media_sources_are_checked_but_unowned_links_are_not_fetched(self):
        url = BASE + "/assets/demo.mp4"
        data = b"video fixture"
        markup = ('<video><source src="/assets/demo.mp4" /></video>'
                  '<a href="https://unrelated.test/file.yaml">External</a>'
                  '<a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/a.txt">Unpinned</a>'
                  '<a href="https://raw.githubusercontent.com/other/repo/' + 'a'*40 + '/docs/assets/a.txt">Other</a>'
                  '<img src="/assets/icon.svg" />')
        report, calls = self.run_downloads(markup, {"docs/assets/demo.mp4": data},
            {url: (url, {"Content-Type": "video/mp4"}, data)})
        self.assertTrue(report["passed"], report["errors"])
        self.assertEqual(calls, [url])

    def test_encoded_traversal_cannot_read_outside_checkout(self):
        report, calls = self.run_downloads('<a href="/assets/%2e%2e/%2e%2e/private.txt">Bad</a>', {}, {})
        self.assertFalse(report["passed"])
        self.assertTrue(any("escapes" in error for error in report["errors"]))
        self.assertEqual(calls, [])

    def test_fetch_rejects_oversize_responses(self):
        class Response:
            url = BASE + "/assets/large.zip"
            headers = {"Content-Type": "application/zip"}
            def __enter__(self): return self
            def __exit__(self, *args): return None
            def read(self, limit):
                self.limit = limit
                return b"x" * limit
        response = Response()
        with patch("seo_audit.urlopen", return_value=response):
            with self.assertRaisesRegex(ValueError, "8 MiB"):
                fetch_bytes(response.url)
        self.assertEqual(response.limit, MAX_RESPONSE_BYTES + 1)



class ContentAddressedDownloads(unittest.TestCase):
    def test_static_file_is_checked_and_never_overwritten(self):
        from site_assets import build, object_key, source
        from seo_audit import download_source
        from site_assets import URL

        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            path = root / "docs/assets/en.vtt"
            path.parent.mkdir(parents=True)
            path.write_bytes(b"WEBVTT\n")
            key = object_key(path)
            files = {key: "docs/assets/en.vtt"}
            with patch("site_assets.index", return_value=files):
                self.assertEqual(download_source(URL + key, BASE, root / "docs"), path.resolve())
                for invalid in ("../en.vtt", "abcd/en.vtt", key + "?changed", key.replace("en.", "zh.")):
                    with self.assertRaises(ValueError):
                        download_source(URL + invalid, BASE, root / "docs")
            with self.assertRaises(ValueError):
                source(key, {key: "docs/assets/../not-an-asset"}, root)
            path.write_bytes(b"WEBVTT\nchanged")
            with self.assertRaises(ValueError):
                source(key, files, root)
            with patch("site_assets.index", return_value=files), patch("site_assets.source", return_value=path):
                dest = root / "files" / key
                dest.parent.mkdir(parents=True)
                dest.write_bytes(b"original")
                with self.assertRaises(ValueError):
                    build(root / "files")
                self.assertEqual(dest.read_bytes(), b"original")



if __name__ == "__main__":
    unittest.main()

"""Offline regression checks for failure modes that could hide a broken deployment."""
import copy
import unittest
from urllib.error import HTTPError

from seo_audit import audit, navigation_pages, page_errors


BASE = "https://iso-topology.mintlify.site"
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
        "/": html(urls[0]), "/quickstart": html(urls[1]),
    }


class AuditTest(unittest.TestCase):
    def run_audit(self, files):
        def loader(url):
            path = url.removeprefix(BASE)
            if path not in files:
                raise HTTPError(url, 404, "Not Found", {}, None)
            return url, {"Content-Type": "text/html"}, files[path]
        return audit(CONFIG, BASE, loader)

    def test_language_indexes_and_routes(self):
        nav = {"languages": [
            {"language": "zh", "pages": ["zh/index", "zh/quickstart"]},
            {"language": "en", "default": True, "pages": ["index", "quickstart"]},
        ]}
        self.assertEqual(navigation_pages(nav), {"/", "/quickstart", "/zh", "/zh/quickstart"})

    def test_healthy_deployment(self):
        self.assertTrue(self.run_audit(fixtures())["passed"])

    def test_current_alias_regression(self):
        files = {p: text.replace(BASE, "https://iso-topology.mintlify.app") for p, text in fixtures().items()}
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


if __name__ == "__main__":
    unittest.main()

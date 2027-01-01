import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import site_i18n as site


def menus(en, zh):
    return {"navigation": {"languages": [
        {"language": lang, "tabs": [{"groups": [{"pages": pages}]}]}
        for lang, pages in (("en", en), ("zh", zh))
    ]}}


class SiteParity(unittest.TestCase):
    def test_client_guide_switch_and_redirect(self):
        self.assertEqual(site.pair_nav(menus(["agent/clients"], ["zh/agent/clients"])), ["agent/clients"])
        with self.assertRaisesRegex(ValueError, "Expected zh/agent/clients"):
            site.pair_nav(menus(["agent/clients"], ["zh/guides/agent-clients"]))
        config = json.loads((site.DOCS / "docs.json").read_text())
        self.assertEqual([item["destination"] for item in config["redirects"]
                          if item["source"] == "/zh/guides/agent-clients"], ["/zh/agent/clients"])

    def test_navigation(self):
        for pages in (["zh/b", "zh/a"], ["zh/a"], ["b", "a"]):
            with self.assertRaises(ValueError):
                site.pair_nav(menus(["a", "b"], pages))
        with self.assertRaisesRegex(ValueError, "Duplicate"):
            site.pair_nav(menus(["a", "a"], ["zh/a", "zh/a"]))

    def test_contract(self):
        for extra, message in (
            ("```bash\nisotopo render\n```\n", "snippets"),
            ("| A | B |\n|---|---|\n| 1 | 2 |\n", "tables"),
            ("[example](/assets/blog/sample.yaml)", "files"),
            ("https://nexusfox88.github.io/iso-topology/files/" + "0"*64 + "/a.zip", "downloads"),
        ):
            with self.subTest(message), self.assertRaisesRegex(ValueError, message):
                site.compare_pair("a", "Intro\n" + extra, "说明")
        with self.assertRaisesRegex(ValueError, "Chinese body"):
            site.compare_pair("a", "Intro", "---\ntitle: 说明\n---\nIntro")

    def test_language_links(self):
        pages = {"guides/a", "zh/guides/a", "agent/MCP", "zh/agent/MCP"}
        for link in ('[English](/guides/a)', '<a href="/guides/a" hrefLang="en">English</a>'):
            with self.assertRaisesRegex(ValueError, "language switching"):
                site.check_links("zh/guides/a", "guides/a", link, pages)
        site.check_links("zh/guides/a", "guides/a", '<link rel="alternate" hrefLang="en" href="https://iso-topology.beauty/guides/a" />', pages)
        with self.assertRaisesRegex(ValueError, "leaves this language"):
            site.check_links("zh/guides/a", "guides/a", "[MCP](../../agent/MCP.md)", pages)

    def test_review(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "zh").mkdir()
            (root / "docs.json").write_text(json.dumps(menus(["a"], ["zh/a"])))
            (root / "a.md").write_text("English")
            (root / "zh/a.mdx").write_text("中文")
            with patch.multiple(site, DOCS=root, LOCK=root / "lock.json", LEGACY=set(),
                                reference_routes=lambda config: []):
                site.check(True, [])
                (root / "a.md").write_text("New wording")
                with self.assertRaisesRegex(ValueError, "review"):
                    site.check(False, [])
                with self.assertRaisesRegex(ValueError, "--reviewed"):
                    site.check(True, [])
                site.check(True, ["a"])
                site.check(False, [])
                (root / "b.md").write_text("Extra")
                with self.assertRaisesRegex(ValueError, "Orphan"):
                    site.check(False, [])


if __name__ == "__main__":
    unittest.main()

"""Check the public entry paths against the files a reader will actually open."""
import html
import json
import re
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
DOCS = HERE.parents[1] / "docs"
INSTALL = "npx skills add NexusFox88/iso-topology-skills --skill draw-iso-diagram"


def read(path):
    return path.read_text(encoding="utf-8")


def page(slug):
    path = DOCS / slug.strip("/")
    return read(next(p for p in (path.with_suffix(".mdx"), path.with_suffix(".md")) if p.is_file()))


class TestJourneys(unittest.TestCase):
    def test_one_install_for_all_clients(self):
        for prefix in ("", "/zh"):
            start = page(prefix + "/integrations")
            # JSX string literals preserve two hyphens through MDX typography.
            self.assertIn('<code>{"' + INSTALL + '"}</code>', start)
            self.assertEqual(start.count("data-iso-copy"), 1)
            self.assertNotIn("isotopo setup ", start)
            for language in ("en", "zh"):
                self.assertIn(f'srcLang="{language}"', start)
            skill = page(prefix + "/agent/skill")
            self.assertIn(INSTALL, skill)
            self.assertIn(prefix + "/agent/compatibility", skill)
            clients = page(prefix + "/agent/compatibility")
            for name in ("Pi", "OpenCode", "Codex", "Claude Code", "Cursor"):
                self.assertIn(name, clients)
            self.assertIn("skill:draw-iso-diagram", clients)
            self.assertIn("opencode debug skill", clients)

    def test_mcp_reference_matches_cli_targets(self):
        help_text = read(DOCS.parent / "cmd/isotopo/setup.go").split("const setupHelp = `")[1].split("`")[0]
        clients = {entry.strip().split()[0] for row in help_text.splitlines()
                   if row.startswith("  ") and ", " in row for entry in row.split(", ")}
        self.assertIn("opencode", clients)
        for slug in ("agent/clients", "zh/guides/agent-clients"):
            commands = set(re.findall(r"isotopo setup ([a-z][a-z-]*)", page(slug)))
            self.assertEqual(clients | {"generic"}, commands)

    def test_quickstart_moves_only_the_reporting_read(self):
        folder = DOCS / "assets/read-routing"
        before, after = [json.loads(read(folder / (name + ".isotopo.json")))
                         for name in ("primary", "replica")]
        self.assertEqual(before["layout_state"], after["layout_state"])
        def edges(project):
            return set(re.findall(r"from: (\w+)\.[^,]+, to: (\w+)\.", project["source"]))
        shared = {("orders", "primary"), ("primary", "replica")}
        self.assertEqual(edges(before), shared | {("reports", "primary")})
        self.assertEqual(edges(after), shared | {("reports", "replica")})
        for prefix in ("", "/zh"):
            guide = page(prefix + "/quickstart")
            for name in ("primary", "replica"):
                for ext in ("png", "isotopo.json"):
                    self.assertIn(f"/assets/read-routing/{name}.{ext}", guide)
            self.assertIn("isotopo review", guide)
            self.assertIn("isotopo studio replica.isotopo.json", guide)
            self.assertIn(prefix + "/quickstart", page(prefix + "/index"))

    def test_every_artwork_leads_to_its_own_edit_and_guide(self):
        plates = json.loads(read(HERE / "plates.json"))
        cases = json.loads(read(DOCS / "assets/gallery/provenance.json"))
        for prefix, lang in (("", "en"), ("/zh", "zh")):
            gallery = page(prefix + "/gallery")
            cards = gallery.split('className="iso-print"')[1:]
            self.assertEqual(len(cards), len(plates))
            for plate, card in zip(plates, cards):
                with self.subTest(lang=lang, name=plate["id"]):
                    base = "/assets/plates/" + plate["id"]
                    guide = prefix + plate["guide"]
                    self.assertIn('href="' + guide + '"', card)
                    path, _, anchor = guide.partition("#")
                    target = page(path)
                    self.assertTrue(target)
                    if anchor:
                        section = target.split('id="' + anchor + '"')[1].split('<a id=')[0]
                        self.assertIn(base + '.isotopo.json', section)
                    self.assertIn('data-task="' + plate["task"] + '"', card)
                    if plate in plates[:6]:
                        self.assertIn(html.escape(plate["check"][lang]), card)
                    self.assertIn('href="' + base + '.isotopo.json" download=', card)
                    self.assertIn('href="' + base + '.svg"', card)
                    self.assertIn(html.escape(plate["change"][lang]), card)
                    self.assertEqual(card.count("data-iso-copy"), 1)
            templates = page(prefix + "/guides/start-from-gallery")
            for case in cases:
                with self.subTest(lang=lang, name=case["id"]):
                    self.assertIn(prefix + "/guides/start-from-gallery#" + case["id"], gallery)
                    self.assertIn(case["template"], templates)
                    self.assertTrue(page(prefix + case["page"]))


class TestFirstVisit(unittest.TestCase):
    def test_editor_targets_match_the_deployed_build_inputs(self):
        # Read the actual Pages generator without executing a build in a unit test.
        import ast
        tree = ast.parse(read(DOCS.parent/'tools/cloud-editor/build.py'))
        pages = next(ast.literal_eval(node.value) for node in tree.body
                     if isinstance(node, ast.Assign) and getattr(node.targets[0], 'id', '') == 'pages')
        script = read(DOCS/'home-carousel.js')
        targets = dict(re.findall(r"\['/assets/([^']+)\.isotopo\.json', '([a-z]+)'\]", script))
        self.assertEqual(set(targets.values()), {'aws', 'azure', 'gcp', 'network'})
        for asset, slug in targets.items():
            self.assertEqual(pages[slug][3], asset)
            self.assertTrue((DOCS/f'assets/{asset}.isotopo.json').is_file())
            if slug == 'network':
                continue
            for prefix in ('', '/zh'):
                for path in ('/index', '/gallery'):
                    self.assertIn(f'/assets/{asset}.isotopo.json', page(prefix+path))

    def test_first_edit_and_embed_entry_points(self):
        for prefix in ('', '/zh'):
            home = page(prefix+'/index')
            self.assertLess(home.index('id="try-an-edit"'), home.index('className="iso-desktop"'))
            self.assertIn('href="#try-an-edit"', home)
            self.assertIn('/assets/read-routing/try.mp4', page(prefix+'/quickstart'))
            self.assertIn(f'href="{prefix}/guides/embed"', page(prefix+'/integrations'))
            guide = page(prefix+'/guides/embed')
            for fragment in ('## EventCatalog', '## Quarkus', 'id="runtimes"',
                             'services/PaymentService@2.0.0 --depth 2 --stdout',
                             'python3 adapter.py snapshots/before.json initial --strict',
                             '0.1.0-alpha.4', '0.30.0', '0.31.0'):
                self.assertIn(fragment, guide)

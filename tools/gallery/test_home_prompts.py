"""The landing-page request starts from the user's system, not a gallery case."""
from pathlib import Path
import re
import unittest

ROOT = Path(__file__).resolve().parents[2]


class HomePrompts(unittest.TestCase):
    def test_localized_onboarding_is_self_contained(self):
        for language in ('index.mdx', 'zh/index.mdx'):
            with self.subTest(language=language):
                page = (ROOT / 'docs' / language).read_text()
                prompt = re.search(r'```text wrap\n(.*?)\n```', page, re.S).group(1)
                commands = ['npm install -g @nexusfox88/iso-topology@latest',
                            'isotopo doctor', 'isotopo design system.d2 diagram']
                offsets = [prompt.index(cmd) for cmd in commands]
                self.assertEqual(offsets, sorted(offsets))
                self.assertIn('Node.js 20+', prompt)
                self.assertNotIn('draw-iso-diagram', prompt)
                self.assertNotIn('/agent/skill', prompt)
                self.assertIn('iso-topology', prompt)
                self.assertIn('2.5D', prompt)
                self.assertIn('SVG', prompt)
                self.assertNotIn('start-from-gallery', prompt)
                self.assertIn('editable project' if language == 'index.mdx' else '可编辑项目', prompt)
                self.assertIn('Ask me' if language == 'index.mdx' else '先问我', prompt)

    def test_tutorial_and_landing_page_are_separate(self):
        for locale in ('', 'zh'):
            with self.subTest(locale=locale):
                folder = ROOT / 'docs' / locale
                page = (folder / 'index.mdx').read_text()
                article = (folder / 'articles/edit-architecture-diagrams-with-ai.md').read_text()
                self.assertNotIn('iso-workbench', page)
                self.assertNotIn('/assets/plates/dispatch.', page)
                hero = page.split('className="iso-system-hero"', 1)[1].split('</section>', 1)[0]
                art = re.search(r'href="/assets/plates/([\w-]+)\.svg"', hero).group(1)
                self.assertIn(f'/assets/plates/{art}.isotopo.json', hero)
                self.assertNotIn(f'data-work="{art}"', page)
                self.assertIn('/assets/kite/walkthrough.mp4', page)
                self.assertIn('/assets/kite/kite.isotopo.json', page)
                self.assertEqual(re.findall(r'data-seek="([0-9.]+)"', page), ['0', '9.2', '24.9'])
                self.assertEqual(re.findall(r'data-workflow-panel="(\w+)"', article),
                                 ['edit', 'source', 'studio'])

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
                self.assertIn('/getting-started/01-install', prompt)
                self.assertIn('iso-topology', prompt)
                self.assertIn('2.5D', prompt)
                self.assertIn('SVG', prompt)
                self.assertNotIn('start-from-gallery', prompt)
                self.assertIn('editable project' if language == 'index.mdx' else '可编辑项目', prompt)
                self.assertIn('Ask me' if language == 'index.mdx' else '先问我', prompt)

"""Keep the homepage's short tasks and copied Gallery requests together."""
import json
from pathlib import Path
import re
import unittest

ROOT = Path(__file__).resolve().parents[2]


class HomePrompts(unittest.TestCase):
    def test_every_homepage_case_has_the_same_full_request_as_the_guide(self):
        script = (ROOT / 'docs/home-prompts.js').read_text()
        bundle = json.loads(script.split('window.isoHomepagePrompts = ', 1)[1].rsplit(';\nwindow.dispatchEvent', 1)[0])
        for language in ('index.mdx', 'zh/index.mdx'):
            page = (ROOT / 'docs' / language).read_text()
            cases = set(re.findall(r'/guides/start-from-gallery#([a-z0-9-]+)', page))
            self.assertEqual(cases, set(bundle), language)
            for case in cases:
                with self.subTest(language=language, case=case):
                    entry = bundle[case]
                    self.assertTrue(entry['summary_zh'])
                    self.assertLess(len(entry['summary']), 110)
                    self.assertIn(entry['summary'], entry['prompt'])
                    self.assertEqual(entry['prompt'] + '\n',
                                     (ROOT / f'docs/assets/gallery/{case}-agent.txt').read_text())

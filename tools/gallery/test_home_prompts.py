"""Keep the homepage's short tasks and copied Gallery requests together."""
import json
from pathlib import Path
import re
import unittest

ROOT = Path(__file__).resolve().parents[2]


class HomePrompts(unittest.TestCase):
    def test_every_homepage_case_has_setup_and_its_template_guide(self):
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
                    self.assertTrue(entry['prompt'].startswith(entry['summary']))
                    self.assertTrue(entry['prompt_zh'].startswith(entry['summary_zh']))
                    self.assertIn('Install iso-topology', entry['prompt'])
                    self.assertIn('安装 iso-topology', entry['prompt_zh'])
                    for key in ('prompt', 'prompt_zh'):
                        self.assertIn(f'/guides/start-from-gallery#{case}', entry[key])
                        self.assertIn('SVG', entry[key])
                    self.assertIn(f'#{case}', page)

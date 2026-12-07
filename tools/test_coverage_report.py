import unittest
from coverage_report import summarize


class CoverageReportTest(unittest.TestCase):
    def test_cross_package_blocks_count_once(self):
        report = summarize('mode: set\nexample/api/a.go:1.1,2.2 3 0\n'
                           'example/api/a.go:1.1,2.2 3 1\n'
                           'example/api/a.go:1.1,2.2 3 0\n'
                           'example/cli/main.go:1.1,4.2 2 0\n')
        self.assertEqual(report['total']['statements'], 5)
        self.assertEqual(report['total']['covered'], 3)
        self.assertEqual(report['total']['percent'], 60.0)
        self.assertEqual(report['packages'][1]['percent'], 0.0)

    def test_repeated_execution_is_not_extra_coverage(self):
        report = summarize('mode: atomic\nexample/a.go:1.1,2.2 3 100\n'
                           'example/a.go:1.1,2.2 3 2\n')
        self.assertEqual(report['total']['statements'], 3)
        self.assertEqual(report['total']['percent'], 100.0)

    def test_rejects_empty_or_inconsistent_profile(self):
        for text in ('', 'mode: set\n', 'mode: set\na.go:1.1,2.2 1 0\na.go:1.1,2.2 2 1\n'):
            with self.assertRaises(ValueError):
                summarize(text)


if __name__ == '__main__':
    unittest.main()

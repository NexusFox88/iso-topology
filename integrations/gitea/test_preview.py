import unittest
from preview import markup


class Check(unittest.TestCase):
    def test_rejections(self):
        for value in [b'../source',b'https://example.invalid',b'<script>',b'X'*17000,b'file:///etc',b'A.A']:
            with self.assertRaises(ValueError):
                markup(b'{"services":["A","B","'+value+b'"],"links":[["A","B"]]}')
        with self.assertRaises(ValueError):
            markup(b'{"links":[],"links":[],"services":[]}')
        self.assertIn("Cart → Store",markup(b'{"services":["Cart","Store"],"links":[["Cart","Store"]]}'))


if __name__=="__main__":
    unittest.main()

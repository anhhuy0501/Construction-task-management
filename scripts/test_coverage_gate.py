import unittest

from coverage_gate import combine, passes


class CoverageTests(unittest.TestCase):
    def test_strict_threshold(self):
        for hits in (8999, 9000, 9001):
            self.assertEqual(passes(hits, 10000), hits == 9001)
        self.assertTrue(passes(900001, 1000000))

    def test_union_by_block_weighted_by_statements(self):
        first = "mode: set\na.go:1.1,2.1 9 0\nb.go:1.1,2.1 1 0"
        second = "mode: set\na.go:1.1,2.1 9 1"
        self.assertEqual(combine([first, second, second])[1:], (9, 10))

    def test_invalid_profiles(self):
        valid = "mode: set\na.go:1.1,2.1 9 1"
        for bad in ("", "mode: set", "mode: set\nbad", valid.replace("9", "8")):
            with self.assertRaises(ValueError):
                combine([valid, bad])
        with self.assertRaises(ValueError):
            combine([valid.replace("9", "0")])

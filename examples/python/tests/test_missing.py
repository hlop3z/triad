import contextlib
import io
import unittest

from missing.users import greet


class MissingTest(unittest.TestCase):
    def test_greets_only_users_who_exist(self):
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            greet(1)
            greet(2)
        self.assertEqual(out.getvalue(), "Ada\n")

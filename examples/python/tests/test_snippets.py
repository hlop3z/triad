"""Runs every check_* function in snippets/, so each snippet on the site executes."""

import importlib
import inspect
import pkgutil
import unittest

import snippets


class SnippetsTest(unittest.TestCase):
    def test_snippets(self):
        count = 0
        for info in pkgutil.iter_modules(snippets.__path__):
            module = importlib.import_module(f"snippets.{info.name}")
            for name, check in inspect.getmembers(module, inspect.isfunction):
                if name.startswith("check_"):
                    with self.subTest(f"{info.name}.{name}"):
                        check()
                    count += 1
        self.assertGreater(count, 0)

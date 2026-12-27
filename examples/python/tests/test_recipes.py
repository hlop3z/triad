import asyncio
import contextlib
import io
import sys
import tempfile
import unittest
from pathlib import Path

import httpx
from fastapi.testclient import TestClient
from jinja2 import UndefinedError
from pydantic import ValidationError

from recipes import (
    cleanup,
    command,
    database,
    files,
    http_client,
    json_api,
    json_config,
    limit,
    templates,
)
from tally.__main__ import main as tally


class RecipesTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)

    def fetch(self, handler):
        transport = httpx.MockTransport(handler)
        with httpx.Client(base_url="http://test", transport=transport) as client:
            return http_client.fetch_user(client, 1)

    def test_http_client(self):
        ok = self.fetch(lambda _: httpx.Response(200, json={"id": 1, "name": "Ada"}))
        self.assertEqual(ok, http_client.User(1, "Ada"))
        self.assertIsNone(self.fetch(lambda _: httpx.Response(404)))

        def time_out(request):
            raise httpx.ReadTimeout("slow", request=request)

        for handler in (
            lambda _: httpx.Response(500),
            lambda _: httpx.Response(200, text="not json"),
            lambda _: httpx.Response(200, json={}),
            time_out,
        ):
            with self.assertRaises(http_client.ApiError):
                self.fetch(handler)

    def test_json_api(self):
        client = TestClient(json_api.create_app())
        created = client.post("/notes", json={"text": "hi"})
        self.assertEqual(created.status_code, 201)
        self.assertEqual(client.get("/notes/1").json(), {"id": 1, "text": "hi"})
        self.assertEqual(client.get("/notes/2").status_code, 404)
        self.assertEqual(client.post("/notes", json={"text": ""}).status_code, 422)

    def test_json_config(self):
        self.assertEqual(json_config.parse('{"host": "a"}').port, 8080)
        for bad in ('{"port": 80}', '{"host": "a", "prot": 80}', "{"):
            with self.assertRaises(ValidationError):
                json_config.parse(bad)

    def test_files(self):
        log, report = self.folder / "log", self.folder / "report"
        log.write_text("WARN a\nINFO b\nWARN c\n", encoding="utf-8")
        files.write_report(report, files.count_levels(log))
        self.assertEqual(report.read_text(encoding="utf-8"), "INFO,1\nWARN,2\n")

    def test_limit(self):
        running = peak = 0

        async def work(n):
            nonlocal running, peak
            running += 1
            peak = max(peak, running)
            await asyncio.sleep(0.001)
            running -= 1
            if n == 2:
                raise ValueError("two")
            return n

        results = asyncio.run(limit.run_all([1, 2, 3, 4], work, limit=2))
        self.assertEqual((results[0], results[2:]), (1, [3, 4]))
        self.assertIsInstance(results[1], ValueError)
        self.assertEqual(peak, 2)

    def test_cleanup(self):
        path = self.folder / "settings.txt"
        with cleanup.replace_file(path) as file:
            file.write("new")
        with self.assertRaises(ZeroDivisionError), cleanup.replace_file(path) as file:
            file.write("half")
            _ = 1 / 0
        self.assertEqual(path.read_text(encoding="utf-8"), "new")
        self.assertEqual(list(self.folder.iterdir()), [path])

    def test_database(self):
        account = database.Account
        with contextlib.closing(database.open_db(":memory:")) as db:
            database.add(db, account("Ada", 1000))
            database.add(db, account("Lin", 0))
            database.transfer(db, "Ada", "Lin", 250)
            self.assertEqual(database.find(db, "Lin"), account("Lin", 250))
            self.assertIsNone(database.find(db, "x' OR '1'='1"))
            for bad in (
                ("Ada", "Lin", 9999),
                ("Ada", "Bob", 1),
                ("Bob", "Ada", 1),
                ("Ada", "Lin", -1),
            ):
                with self.assertRaises(database.TransferError):
                    database.transfer(db, *bad)
            # Failed transfers changed nothing.
            self.assertEqual(
                database.list_all(db), [account("Ada", 750), account("Lin", 250)]
            )

    def test_command(self):
        self.assertTrue(command.run("git", "--version").startswith("git version"))
        sleep = "import time; time.sleep(60)"
        for args, message in (
            (("git", "nope"), "not a git command"),
            (("no-such-program",), "can't start"),
            ((sys.executable, "-c", sleep), "took over"),
        ):
            with self.assertRaisesRegex(command.CommandError, message):
                command.run(*args, timeout=1 if "-c" in args else 10)

    def test_templates(self):
        self.assertEqual(
            templates.render("A & B", []),
            "<h1>A &amp; B</h1>\n<p>No comments yet.</p>\n",
        )
        self.assertEqual(
            templates.render("Hi", [templates.Comment("Ada", "<b>")]),
            "<h1>Hi</h1>\n<ul>\n  <li>Ada: &lt;b&gt;</li>\n</ul>\n",
        )
        with self.assertRaises(UndefinedError):
            templates.env.from_string("{{ nope }}").render()

    def test_tally(self):
        path = self.folder / "text"
        path.write_text("b a\nB c\n", encoding="utf-8")
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            self.assertEqual(tally([str(path), "--limit", "2"]), 0)
        self.assertEqual(out.getvalue(), "    2 b\n    1 a\n")
        with contextlib.redirect_stderr(io.StringIO()):
            self.assertEqual(tally([str(self.folder / "nope")]), 1)

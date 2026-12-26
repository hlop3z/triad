import asyncio
import logging
import unittest

from errors.users import UserStoreUnavailable, find_user, handle


class Store:
    """Plays back one step per call; the last step repeats."""

    def __init__(self, *steps):
        self.steps = list(steps)
        self.calls = 0

    async def fetch(self, user_id):
        self.calls += 1
        step = self.steps.pop(0) if len(self.steps) > 1 else self.steps[0]
        if step == "hang":
            await asyncio.sleep(60)
        if isinstance(step, Exception):
            raise step
        return step


class ErrorsTest(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        logging.disable()
        self.addCleanup(logging.disable, logging.NOTSET)

    async def check(self, store, status, calls):
        self.assertEqual((await handle(store, 42))[0], status)
        self.assertEqual(store.calls, calls)

    async def test_success_after_retry(self):
        await self.check(Store(ConnectionError(), "Ada"), 200, 2)

    async def test_not_found_is_not_retried(self):
        await self.check(Store(None), 404, 1)

    async def test_retries_run_out(self):
        await self.check(Store(ConnectionError()), 503, 3)

    async def test_deadline(self):
        await self.check(Store("hang"), 503, 1)

    async def test_unexpected_error_is_not_retried(self):
        await self.check(Store(ValueError("bug")), 500, 1)

    async def test_cancellation_passes_through(self):
        task = asyncio.create_task(handle(Store("hang"), 42))
        await asyncio.sleep(0)
        task.cancel()
        with self.assertRaises(asyncio.CancelledError):
            await task

    async def test_cause_is_kept(self):
        cause = ConnectionError("connection lost")
        with self.assertRaises(UserStoreUnavailable) as caught:
            await find_user(Store(cause), 42)
        self.assertIs(caught.exception.__cause__, cause)

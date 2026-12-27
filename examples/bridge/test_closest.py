import random
import time
import unittest

import closest as fast
import slow


class ClosestTest(unittest.TestCase):
    def test_use(self):
        # region use
        from closest import closest

        assert closest("pyton", ["rust", "python", "go"]) == ("python", 1)
        # endregion

    def test_same_as_python(self):
        rng = random.Random(1)
        words = ["".join(rng.choices("abcdé", k=rng.randrange(9))) for _ in range(200)]
        for word in words[:50]:
            self.assertEqual(fast.closest(word, words), slow.closest(word, words))

    def test_errors(self):
        for module in (slow, fast):
            with self.assertRaisesRegex(ValueError, "options is empty"):
                module.closest("a", [])
        with self.assertRaises(TypeError):
            fast.closest("a", [1])


def measure() -> None:
    """Run with: uv run python test_closest.py"""
    rng = random.Random(1)
    letters = "abcdefghijklmnopqrstuvwxyz"
    words = ["".join(rng.choices(letters, k=rng.randint(4, 12))) for _ in range(50_000)]
    for module in (slow, fast):
        times = []
        for _ in range(5):
            start = time.perf_counter()
            module.closest("recieve", words)
            times.append(time.perf_counter() - start)
        print(f"{module.__name__:8} {min(times) * 1000:8.1f} ms")


if __name__ == "__main__":
    measure()

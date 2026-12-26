"""The entry point. It reads arguments, prints, and picks the exit code."""

import argparse
import sys
from pathlib import Path

from tally.words import top_words


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="tally")
    parser.add_argument("path", type=Path)
    parser.add_argument("--limit", type=int, default=10)
    args = parser.parse_args(argv)

    try:
        with args.path.open(encoding="utf-8") as file:
            words = top_words(file, args.limit)
    except (OSError, UnicodeDecodeError) as exc:
        print(f"tally: {exc}", file=sys.stderr)
        return 1

    for word, count in words:
        print(f"{count:>5} {word}")
    return 0


if __name__ == "__main__":
    sys.exit(main())

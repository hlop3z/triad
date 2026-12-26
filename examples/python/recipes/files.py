import sys
from collections import Counter
from pathlib import Path


def count_levels(path: Path) -> Counter[str]:
    counts: Counter[str] = Counter()
    with path.open(encoding="utf-8") as log:
        for line in log:  # one line in memory at a time
            level, _, _ = line.partition(" ")
            counts[level.strip()] += 1
    return counts


def write_report(path: Path, counts: Counter[str]) -> None:
    with path.open("w", encoding="utf-8", newline="\n") as report:
        for level, count in sorted(counts.items()):
            report.write(f"{level},{count}\n")


def main() -> int:
    if len(sys.argv) != 3:
        print("usage: files.py LOG REPORT", file=sys.stderr)
        return 2
    try:
        write_report(Path(sys.argv[2]), count_levels(Path(sys.argv[1])))
    except OSError as exc:  # the message includes the path
        print(exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())

"""The logic. It knows nothing about files, arguments or printing."""

from collections import Counter
from collections.abc import Iterable


def top_words(lines: Iterable[str], limit: int) -> list[tuple[str, int]]:
    counts = Counter(word.lower() for line in lines for word in line.split())
    return sorted(counts.items(), key=lambda item: (-item[1], item[0]))[:limit]

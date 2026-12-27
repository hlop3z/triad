# region python
def distance(a: str, b: str) -> int:
    row = list(range(len(b) + 1))
    for i, x in enumerate(a):
        corner, row[0] = row[0], i + 1
        for j, y in enumerate(b):
            change = corner + (x != y)
            corner = row[j + 1]
            row[j + 1] = min(change, corner + 1, row[j] + 1)
    return row[-1]


def closest(word: str, options: list[str]) -> tuple[str, int]:
    """Return the most similar option, and how many edits away it is."""
    if not options:
        raise ValueError("options is empty")
    return min(((o, distance(word, o)) for o in options), key=lambda pair: pair[1])


# endregion

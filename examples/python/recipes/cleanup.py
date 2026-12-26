import os
import tempfile
from collections.abc import Iterator
from contextlib import contextmanager
from pathlib import Path
from typing import TextIO


@contextmanager
def replace_file(path: Path) -> Iterator[TextIO]:
    """Write a whole new version of path, or leave the old one alone."""
    file = tempfile.NamedTemporaryFile(
        "w", dir=path.parent, encoding="utf-8", delete=False
    )
    try:
        with file:
            yield file
            file.flush()
            os.fsync(file.fileno())
        os.replace(file.name, path)  # readers see the old file or the new one
    except BaseException:  # includes Ctrl+C; we always re-raise
        os.unlink(file.name)
        raise


def main() -> None:
    with replace_file(Path("settings.txt")) as file:
        file.write("theme=dark\n")


if __name__ == "__main__":
    main()

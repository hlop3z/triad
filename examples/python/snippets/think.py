import asyncio
import tempfile
from dataclasses import dataclass, field
from pathlib import Path
from typing import Protocol


# region fail
def parse_port(text: str) -> int:
    port = int(text)  # raises ValueError
    if not 0 < port < 65536:
        raise ValueError(f"port {port} is out of range")
    return port


# endregion


# region behavior
class Notifier(Protocol):
    def send(self, text: str) -> str: ...


class Email:  # never mentions Notifier
    def send(self, text: str) -> str:
        return f"email: {text}"


def alert(notifier: Notifier) -> str:
    return notifier.send("disk full")


# endregion


# region change
@dataclass
class Post:
    tags: list[str] = field(default_factory=list)


def add_tag(post: Post, tag: str) -> None:
    post.tags.append(tag)  # the caller's post changes; the call doesn't show it


# endregion


async def fetch_user() -> str:
    return "Ada"


async def fetch_orders() -> int:
    return 3


# region together
async def load() -> tuple[str, int]:
    async with asyncio.TaskGroup() as group:
        user = group.create_task(fetch_user())
        orders = group.create_task(fetch_orders())
    return user.result(), orders.result()


# endregion


# region cleanup
def first_line(path: Path) -> str:
    with path.open(encoding="utf-8") as file:
        return file.readline().rstrip("\n")
    # closed here, even if readline raised


# endregion


def check_think():
    assert parse_port("80") == 80
    for bad in ("x", "0", "65536"):
        try:
            parse_port(bad)
        except ValueError:
            continue
        raise AssertionError(bad)
    assert alert(Email()) == "email: disk full"
    post = Post()
    add_tag(post, "python")
    assert post.tags == ["python"]
    assert asyncio.run(load()) == ("Ada", 3)
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder, "a.txt")
        path.write_text("one\ntwo\n", encoding="utf-8")
        assert first_line(path) == "one"

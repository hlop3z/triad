import asyncio
from collections.abc import Awaitable, Callable


async def run_all[T, R](
    items: list[T], work: Callable[[T], Awaitable[R]], limit: int
) -> list[R | Exception]:
    """Run work on every item. Results keep the order of the items."""
    slots = asyncio.Semaphore(limit)

    async def run(item: T) -> R | Exception:
        async with slots:
            try:
                return await work(item)
            except Exception as exc:  # one failure doesn't stop the others
                return exc

    async with asyncio.TaskGroup() as group:
        tasks = [group.create_task(run(item)) for item in items]
    return [task.result() for task in tasks]


async def resize(name: str) -> str:
    await asyncio.sleep(0.01)  # stands in for real work
    if name.endswith(".txt"):
        raise ValueError(f"{name} is not an image")
    return f"small-{name}"


async def main() -> None:
    names = ["a.png", "notes.txt", "b.png"]
    for result in await run_all(names, resize, limit=2):
        print(f"error: {result}" if isinstance(result, Exception) else result)


if __name__ == "__main__":
    asyncio.run(main())

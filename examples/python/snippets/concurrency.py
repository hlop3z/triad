import asyncio
from concurrent.futures import ProcessPoolExecutor


# region channel
async def produce(queue: asyncio.Queue[int]) -> None:
    for n in range(3):
        await queue.put(n)  # waits while the queue is full
    queue.shutdown()  # no more items


async def consume() -> int:
    queue: asyncio.Queue[int] = asyncio.Queue(maxsize=1)
    total = 0
    async with asyncio.TaskGroup() as group:
        group.create_task(produce(queue))
        try:
            while True:
                total += await queue.get()
        except asyncio.QueueShutDown:
            pass
    return total


# endregion


# region cpu
def count_primes(limit: int) -> int:
    return sum(all(n % d for d in range(2, n)) for n in range(2, limit))


def count_all(limits: list[int]) -> list[int]:
    with ProcessPoolExecutor() as pool:  # separate processes get around the GIL
        return list(pool.map(count_primes, limits))


# endregion


def check_concurrency():
    assert asyncio.run(consume()) == 3
    assert count_all([10, 20]) == [4, 8]

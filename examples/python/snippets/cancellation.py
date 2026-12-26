import asyncio

cleaned = []


async def slow() -> str:
    await asyncio.sleep(60)
    return "done"


# region timeout
async def fetch() -> str:
    try:
        async with asyncio.timeout(0.05):
            return await slow()
    except TimeoutError:
        return "too slow"


# endregion


# region cooperate
async def worker() -> None:
    try:
        while True:
            await asyncio.sleep(0.01)  # CancelledError is raised at an await
    finally:
        cleaned.append("worker")  # runs; the error then carries on up


async def stop_worker() -> None:
    task = asyncio.create_task(worker())
    await asyncio.sleep(0.02)
    task.cancel()
    await asyncio.wait([task])


# endregion


def check_cancellation():
    assert asyncio.run(fetch()) == "too slow"
    asyncio.run(stop_worker())
    assert cleaned == ["worker"]

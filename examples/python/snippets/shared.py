import threading


# region counter
class Counter:
    def __init__(self) -> None:
        self._lock = threading.Lock()
        self._hits: dict[str, int] = {}

    def add(self, page: str) -> None:
        with self._lock:  # nothing stops you from touching _hits without it
            self._hits[page] = self._hits.get(page, 0) + 1

    def get(self, page: str) -> int:
        with self._lock:
            return self._hits.get(page, 0)


# endregion


# region use
def count() -> int:
    counter = Counter()
    threads = [threading.Thread(target=counter.add, args=("/",)) for _ in range(50)]
    for thread in threads:
        thread.start()
    for thread in threads:
        thread.join()
    return counter.get("/")


# endregion


def check_shared():
    assert count() == 50

from collections.abc import Callable, Hashable, Iterable


# region function
def index_by[K: Hashable, V](items: Iterable[V], key: Callable[[V], K]) -> dict[K, V]:
    return {key(item): item for item in items}


# endregion


# region type
class Stack[T]:
    def __init__(self) -> None:
        self._items: list[T] = []

    def push(self, item: T) -> None:
        self._items.append(item)

    def pop(self) -> T | None:
        return self._items.pop() if self._items else None


# endregion


def check_generics():
    assert index_by(["go", "rust"], len) == {2: "go", 4: "rust"}
    stack = Stack[int]()
    stack.push(1)
    assert (stack.pop(), stack.pop()) == (1, None)

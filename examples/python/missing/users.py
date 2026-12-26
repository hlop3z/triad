from dataclasses import dataclass


@dataclass
class User:
    name: str


USERS = {1: User("Ada")}


def find_user(user_id: int) -> User | None:
    return USERS.get(user_id)


def greet(user_id: int) -> None:
    # region use
    user = find_user(user_id)
    if user is not None:
        print(user.name)
    # endregion

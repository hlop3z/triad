from dataclasses import dataclass


def check_default():
    settings = {"retries": 0}
    # region default
    retries = settings.get("retries", 3)  # 0: the key exists
    timeout = settings.get("timeout", 30)  # 30: it doesn't
    # endregion
    assert (retries, timeout) == (0, 30)


# region field
@dataclass
class User:
    name: str
    nickname: str | None = None


def display_name(user: User) -> str:
    return user.name if user.nickname is None else user.nickname


# endregion


def check_field():
    assert display_name(User("Ada")) == "Ada"
    assert display_name(User("Ada", "Countess")) == "Countess"

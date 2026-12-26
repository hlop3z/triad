from dataclasses import dataclass


# region model
@dataclass
class Item:
    name: str
    cents: int
    quantity: int = 1


@dataclass
class Order:
    items: list[Item]

    def total(self) -> int:
        return sum(item.cents * item.quantity for item in self.items)


# endregion


# region variants
@dataclass
class Card:
    last4: str


@dataclass
class Cash:
    pass


type Payment = Card | Cash


# endregion


# region reuse
@dataclass
class User:
    name: str

    def greeting(self) -> str:
        return f"Hi, {self.name}"


@dataclass
class Admin(User):  # an Admin is a User
    level: int = 1


# endregion


def check_modeling():
    order = Order([Item("pen", 150, 2), Item("book", 900)])
    assert order.total() == 1200
    payment: Payment = Card("4242")
    assert payment == Card("4242") and Cash() == Cash()
    assert Admin("Ada").greeting() == "Hi, Ada"

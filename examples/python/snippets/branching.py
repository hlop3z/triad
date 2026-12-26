from dataclasses import dataclass


# region types
@dataclass
class Card:
    last4: str


@dataclass
class Transfer:
    bank: str
    days: int


def describe(payment: Card | Transfer) -> str:
    match payment:
        case Card(last4):
            return f"card ending {last4}"
        case Transfer(bank, days) if days > 1:
            return f"{bank}, arrives in {days} days"
        case Transfer(bank):
            return f"{bank}, arrives tomorrow"


# endregion


# region command
def run(text: str) -> str:
    match text.split():
        case ["quit"]:
            return "bye"
        case ["move", x, y]:
            return f"to {x},{y}"
        case _:
            return "unknown command"


# endregion


def check_branching():
    assert describe(Card("4242")) == "card ending 4242"
    assert describe(Transfer("ACME", 3)) == "ACME, arrives in 3 days"
    assert describe(Transfer("ACME", 1)) == "ACME, arrives tomorrow"
    assert [run(t) for t in ("quit", "move 3 4", "move 3")] == [
        "bye",
        "to 3,4",
        "unknown command",
    ]

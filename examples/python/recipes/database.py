import sqlite3
import sys
from contextlib import closing
from dataclasses import dataclass


@dataclass(frozen=True)
class Account:
    name: str
    cents: int


class TransferError(Exception):
    pass


def open_db(path: str) -> sqlite3.Connection:
    db = sqlite3.connect(path)
    db.execute(
        "CREATE TABLE IF NOT EXISTS accounts"
        " (name TEXT PRIMARY KEY, cents INTEGER NOT NULL)"
    )
    return db


def add(db: sqlite3.Connection, account: Account) -> None:
    with db:
        db.execute(
            "INSERT INTO accounts (name, cents) VALUES (?, ?) ON CONFLICT DO NOTHING",
            (account.name, account.cents),
        )


def find(db: sqlite3.Connection, name: str) -> Account | None:
    query = "SELECT name, cents FROM accounts WHERE name = ?"
    row = db.execute(query, (name,)).fetchone()
    return Account(*row) if row else None


def list_all(db: sqlite3.Connection) -> list[Account]:
    rows = db.execute("SELECT name, cents FROM accounts ORDER BY name")
    return [Account(*row) for row in rows]


def transfer(db: sqlite3.Connection, source: str, target: str, cents: int) -> None:
    if cents <= 0:
        raise TransferError("the amount must be positive")
    with db:  # commits at the end, or rolls back on an exception
        taken = db.execute(
            "UPDATE accounts SET cents = cents - ? WHERE name = ? AND cents >= ?",
            (cents, source, cents),
        )
        if taken.rowcount != 1:
            raise TransferError(f"{source} can't pay {cents} cents")
        given = db.execute(
            "UPDATE accounts SET cents = cents + ? WHERE name = ?", (cents, target)
        )
        if given.rowcount != 1:
            raise TransferError(f"no account for {target}")


def main() -> int:
    try:
        with closing(open_db("bank.db")) as db:
            add(db, Account("Ada", 1000))
            add(db, Account("Lin", 0))
            transfer(db, "Ada", "Lin", 250)
            for account in list_all(db):
                print(account.name, account.cents)
            if find(db, "Bob") is None:
                print("Bob has no account")
    except (sqlite3.Error, TransferError) as exc:
        print(exc, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())

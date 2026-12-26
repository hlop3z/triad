import sys
from dataclasses import dataclass

import httpx


@dataclass
class User:
    id: int
    name: str


class ApiError(Exception):
    """The API can't be reached, or answered with something unusable."""


def fetch_user(client: httpx.Client, user_id: int) -> User | None:
    try:
        response = client.get(f"/users/{user_id}")
        if response.status_code == httpx.codes.NOT_FOUND:
            return None
        response.raise_for_status()  # httpx doesn't raise for 4xx or 5xx by itself
        body = response.json()
        return User(id=body["id"], name=body["name"])
    except (httpx.HTTPError, ValueError, KeyError) as exc:
        raise ApiError(f"fetch user {user_id}") from exc


def main() -> int:
    base_url = "https://jsonplaceholder.typicode.com"
    with httpx.Client(base_url=base_url, timeout=5) as client:
        try:
            user = fetch_user(client, 1)
        except ApiError as exc:
            print(f"{exc}: {exc.__cause__}", file=sys.stderr)
            return 1
    print(user.name if user else "no such user")
    return 0


if __name__ == "__main__":
    sys.exit(main())

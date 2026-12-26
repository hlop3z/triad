import asyncio
import logging
import random

log = logging.getLogger(__name__)


# region define
class UserError(Exception):
    """Base class: callers can catch everything from this module."""


class UserNotFound(UserError):
    def __init__(self, user_id: int) -> None:
        super().__init__(f"user {user_id} not found")
        self.user_id = user_id


class UserStoreUnavailable(UserError):
    """Temporary: the same read may work later."""


# endregion


# region translate
async def find_user(store, user_id: int) -> str:
    try:
        row = await store.fetch(user_id)
    except (ConnectionError, TimeoutError) as exc:  # only what we can translate
        raise UserStoreUnavailable(f"fetch user {user_id}") from exc
    if row is None:
        raise UserNotFound(user_id)
    return row


# endregion


async def find_user_with_retry(store, user_id: int, attempts: int = 3) -> str:
    async with asyncio.timeout(2):  # one deadline for all attempts
        for attempt in range(1, attempts + 1):
            try:
                return await find_user(store, user_id)
            except UserStoreUnavailable:
                if attempt == attempts:
                    raise
                await asyncio.sleep(random.uniform(0, 0.05 * 2**attempt))
    raise AssertionError("unreachable: attempts must be at least 1")


# region boundary
async def handle(store, user_id: int) -> tuple[int, str]:
    """The boundary: log once, and return a safe message."""
    try:
        return 200, await find_user_with_retry(store, user_id)
    except UserNotFound:
        return 404, "User not found."
    except UserStoreUnavailable, TimeoutError:
        log.exception("find user failed", extra={"user_id": user_id})
        return 503, "Please try again shortly."
    except Exception:  # a bug; CancelledError is not an Exception, so it passes
        log.exception("unexpected error", extra={"user_id": user_id})
        return 500, "Something went wrong."


# endregion

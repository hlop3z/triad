# Error handling in Python, Go, and Rust

Status: design reference (2026-12-26) for the
[Python → Go and Rust field guide](PYTHON-GO-RUST-GUIDE.md).

The principles are the same in all three languages. The implementation isn't,
and shouldn't be. Recommendations come from official guidance, research, and the
source code of widely used libraries; see [Sources](#sources). Where a rule is
this guide's own judgment, it says so.

- [The short version](#the-short-version)
- [Part 1: Principles for every language](#part-1-principles-for-every-language)
- [Part 2: What popular libraries do](#part-2-what-popular-libraries-do)
- [Part 3: The same program in each language](#part-3-the-same-program-in-each-language)
- [Part 4: Language notes](#part-4-language-notes)
- [Anti-patterns](#anti-patterns)
- [Review checklist](#review-checklist)

## The short version

1. **Separate bugs from expected failures.** Fix bugs; handle failures.
2. **Design errors around what the caller will do**, not where they happened.
3. **Add context as an error travels up, and keep the original cause.**
4. **Handle each error once.** Log it or return it, not both.
5. **Translate at boundaries.** Users get a safe message; logs get the detail.
6. **Retry only temporary failures of repeatable operations**, in one layer, with
   limits, jitter, and a deadline.
7. **Test the failure paths.**

The last one has strong evidence. A study of 198 failures in five distributed
systems found that 92% of the catastrophic ones came from mishandling errors the
software had already signaled. In 35%, the cause was trivial, such as an empty
error handler. [[Yuan 2014]](#sources)

## Part 1: Principles for every language

### Classify by what happens next

| Kind | Example | Response | Retry? | HTTP |
| --- | --- | --- | --- | --- |
| Invalid input | malformed email | Say what to fix; report all problems together | No | 400 / 422 |
| Domain outcome | not found, out of credit | Let the caller decide | No | 404 / 409 / 403 |
| Temporary failure | connection lost, overloaded | Retry within limits, or degrade | If repeatable | 503 / 429 |
| Permanent failure | bad credentials, missing config | Stop and alert an operator | No | 500 |
| Cancelled | the user left, shutdown | Clean up and stop | No | none |
| Bug | broken invariant | Fail loudly; fix the code | No | 500 |

The same event can belong to different rows. A missing file is a domain outcome
when you're checking whether it exists, and a permanent failure when it's your
config. The code with that context should classify it.

### Bugs are not recoverable errors

A bug means the program's assumptions are wrong, so carrying on may corrupt data.
Use `panic!`, `panic`, or an unexpected exception. An expected failure, such as bad
input or a lost connection, belongs in the function's contract. Libraries should
return errors rather than choose to end the caller's program.
[[Duffy]](#sources) [[Rust Book]](#sources) [[Uber]](#sources)

**Trade-off:** a server usually shouldn't die because one request hit a bug. Catch
it at the request boundary, log it, return a 500, and don't reuse any state that
request may have damaged.

### Design errors for the caller

PEP 8 says to base exception hierarchies on the distinctions that *catching* code
needs, not on where exceptions are raised. That works in every language.

- Give a condition its own type or kind only if a caller would act on it.
- Put useful data in fields. Nobody should have to parse a message.
- Published error types are part of your API, so document and test them. Start
  with few: adding is easier than removing.

### Add context and keep the cause

Each layer adds what only it knows: the operation and its key identifiers. The
result should read as a path to the cause:

```text
find user 42: user store unavailable: connection lost
```

Go and Rust messages are lowercase with no final period, because they get joined.
Skip "failed to", which piles up at each level. Leave out passwords, tokens, and
personal data: `reqwest` warns that its errors may include URLs with secrets, and
SQLAlchemy can hide query parameters.

**Trade-off:** exposing a cause makes it something callers can depend on. Expose it
when it's part of your contract. Otherwise keep it readable for debugging, but not
matchable.

### Handle once, at a boundary

An error is handled when someone recovers, degrades, translates it for a user, or
ends the operation. Any other code should pass it on. Logging *and* returning
produces several log entries for one failure.

| Layer | Job |
| --- | --- |
| Driver or client | Report what happened |
| Repository or adapter | Translate vendor errors into your domain's errors |
| Domain or service | Return domain errors; know nothing about HTTP or SQL |
| Entry point (HTTP, CLI, worker) | Log once; map to a status, exit code, or requeue |

### Validate at the edge

Turn raw input into a type that can only hold valid data, then use that type
everywhere inside. Validation should collect every problem with its location, as
Pydantic does. Operational failures usually stop at the first one.

### Clean up on every path

- Tie cleanup to scope: `with`, `defer`, or `Drop`.
- Make changes all-or-nothing: use a transaction, or write a temporary file and
  rename it.
- Don't let a cleanup error hide the original one.
- Closing a file you wrote can fail, and that can mean lost data. Check it.

### Retries, timeouts, and idempotency

- **Set a deadline on every remote call.** Pass the remaining time down instead of
  starting a new timeout in each layer.
- **A timeout doesn't mean nothing happened.** The payment may have gone through.
  Retry an operation with side effects only if it's idempotent, for example by
  sending the same idempotency key each time.
- **Retry in one layer.** Three layers with 4 attempts each can turn one click into
  64 database calls.
- **Use a limit, exponential backoff, and jitter.** Google's SRE book describes at
  most three attempts per request, with retries kept below 10% of a client's
  requests.
- **Let the error say whether a retry is safe.** pgx has `SafeToRetry`, and Stripe's
  client follows a `Stripe-Should-Retry` header.
- **Cancellation isn't a failure.** Stop, clean up, and pass it on. Don't retry it
  or alert on it.

### Report errors for two audiences

**Operators** get one structured record: operation, stable error type, identifiers,
trace ID, and the full cause chain. Count failures by error type. Keep that value to
a small fixed set, never the message. OpenTelemetry advises against recording an
exception more than once, or marking an operation as failed when a retry succeeded.

**API clients** get a stable code to match on and a message about what to do next.
RFC 9457 is the standard JSON format:

```json
{
  "type": "https://example.com/problems/out-of-credit",
  "title": "You do not have enough credit.",
  "status": 403,
  "detail": "Your balance is 30, but this costs 50.",
  "instance": "/errors/01JG3Z"
}
```

Never send stack traces, SQL, or internal hostnames. Use `instance`, or a request
ID, to connect a support question to the logs.

## Part 2: What popular libraries do

| Library | Worth copying |
| --- | --- |
| **httpx** (Python) | A hierarchy by what went wrong: `TimeoutException` and `NetworkError` under `TransportError`. Catch broadly or narrowly |
| **SQLAlchemy** (Python) | Wraps driver errors but keeps the original in `.orig`; some errors link to a documentation page by code |
| **Pydantic** (Python) | Reports every problem, each with a location, a machine-readable type, and a message |
| **Stripe** (Python) | Errors carry a code, HTTP status, and request ID |
| **io/fs** (Go) | `PathError` holds the operation, path, and cause; `errors.Is(err, fs.ErrNotExist)` still works through it |
| **pgx** (Go) | `PgError` exposes the SQLSTATE code; `SafeToRetry` is true only if nothing was sent |
| **Kubernetes** (Go) | Helpers such as `IsNotFound` and `IsConflict`, plus a suggested retry delay |
| **std::io** (Rust) | One opaque error type with a `kind()` to match on |
| **reqwest** (Rust) | Private internals with questions such as `is_timeout()` and `is_connect()` |
| **sqlx** (Rust) | A `#[non_exhaustive]` enum, so new variants don't break callers |
| **ripgrep** (Rust) | `anyhow` in the application, with one place that prints errors and picks the exit code |

**The shared pattern:** a small public way to ask "what kind of failure is this?",
structured details, and the original cause kept underneath.

Popular doesn't mean perfect:

- Go deprecated `net.Error.Temporary()` because "temporary" was never well defined.
  Name something precise, such as "safe to retry".
- `requests` describes its base exception as "ambiguous". httpx's tree is a better
  model.
- sqlx prints the cause in its message *and* exposes it as the source. Rust's
  documentation says to do one or the other, because reports repeat it.

## Part 3: The same program in each language

Look up a user in an unreliable store: translate errors, retry temporary failures
under one deadline, and respond safely at the boundary. A lookup only reads, so it's
safe to repeat.

Each version was run against success after a retry, not found, retries exhausted, and
a deadline (Python 3.14, Go 1.26, Rust 1.97). The Python and Go tests also covered
unexpected errors and cancellation.

### Python

```python
import asyncio
import logging
import random

log = logging.getLogger(__name__)


class UserError(Exception):
    """Base class: callers can catch everything from this module."""


class UserNotFound(UserError):
    def __init__(self, user_id: int) -> None:
        super().__init__(f"user {user_id} not found")
        self.user_id = user_id


class UserStoreUnavailable(UserError):
    """Temporary: the same read may work later."""


async def find_user(store, user_id: int) -> str:
    try:
        row = await store.fetch(user_id)
    except (ConnectionError, TimeoutError) as exc:  # only what we can translate
        raise UserStoreUnavailable(f"fetch user {user_id}") from exc
    if row is None:
        raise UserNotFound(user_id)
    return row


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


async def handle(store, user_id: int) -> tuple[int, str]:
    """The boundary: log once, and return a safe message."""
    try:
        return 200, await find_user_with_retry(store, user_id)
    except UserNotFound:
        return 404, "User not found."
    except (UserStoreUnavailable, TimeoutError):
        log.exception("find user failed", extra={"user_id": user_id})
        return 503, "Please try again shortly."
    except Exception:  # a bug; CancelledError is not an Exception, so it passes
        log.exception("unexpected error", extra={"user_id": user_id})
        return 500, "Something went wrong."
```

**Notice:** `from exc` keeps the cause. `except Exception` appears once, at the
boundary, and lets cancellation through. `log.exception` records the whole chain.

### Go

```go
package users

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"time"
)

// Callers may test for these with errors.Is.
var (
	ErrNotFound    = errors.New("user not found")
	ErrUnavailable = errors.New("user store unavailable") // temporary
)

// Errors the store is documented to return.
var (
	ErrNoRow    = errors.New("no row")
	ErrConnLost = errors.New("connection lost")
)

type Store interface {
	Fetch(ctx context.Context, id int) (string, error)
}

func Find(ctx context.Context, s Store, id int) (string, error) {
	name, err := s.Fetch(ctx, id)
	switch {
	case err == nil:
		return name, nil
	case errors.Is(err, ErrNoRow):
		return "", fmt.Errorf("find user %d: %w", id, ErrNotFound)
	case errors.Is(err, ErrConnLost):
		// %w: part of our contract. %v: detail callers can't depend on.
		return "", fmt.Errorf("find user %d: %w: %v", id, ErrUnavailable, err)
	default:
		return "", fmt.Errorf("find user %d: %w", id, err)
	}
}

func FindWithRetry(ctx context.Context, s Store, id, attempts int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second) // covers all attempts
	defer cancel()

	for attempt := 1; ; attempt++ {
		name, err := Find(ctx, s, id)
		if err == nil || !errors.Is(err, ErrUnavailable) || attempt >= attempts {
			return name, err
		}
		select {
		case <-time.After(rand.N(50 * time.Millisecond << attempt)):
		case <-ctx.Done():
			return "", fmt.Errorf("%w (last error: %w)", ctx.Err(), err)
		}
	}
}

// Handle is the boundary: log once, and return a safe message.
func Handle(ctx context.Context, s Store, id int) (int, string) {
	name, err := FindWithRetry(ctx, s, id, 3)
	switch {
	case err == nil:
		return http.StatusOK, name
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound, "User not found."
	case errors.Is(err, context.Canceled):
		return 499, "" // the caller has gone; not our failure
	case errors.Is(err, ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		slog.ErrorContext(ctx, "find user failed", "user_id", id, "err", err)
		return http.StatusServiceUnavailable, "Please try again shortly."
	default:
		slog.ErrorContext(ctx, "unexpected error", "user_id", id, "err", err)
		return http.StatusInternalServerError, "Something went wrong."
	}
}
```

**Notice:** the driver's error is formatted with `%v`, so it's readable but callers
can't match it. `499` is an unofficial status meaning the client left.

### Rust

```rust
use std::{io, time::Duration};

use anyhow::Context;

#[derive(Debug, thiserror::Error)]
#[non_exhaustive] // new variants won't break callers
pub enum UserError {
    #[error("user {0} not found")]
    NotFound(u64),
    // The message leaves out the source, so reports don't print it twice.
    #[error("user store unavailable while fetching user {id}")]
    Unavailable { id: u64, source: io::Error },
}

impl UserError {
    pub fn is_retryable(&self) -> bool {
        matches!(self, Self::Unavailable { .. })
    }
}

pub trait Store {
    fn fetch(&self, id: u64) -> impl Future<Output = io::Result<Option<String>>>;
}

pub async fn find_user(store: &impl Store, id: u64) -> Result<String, UserError> {
    store
        .fetch(id)
        .await
        .map_err(|source| UserError::Unavailable { id, source })?
        .ok_or(UserError::NotFound(id))
}

/// Application code: `anyhow` adds context, and the typed error stays inside.
pub async fn find_user_with_retry(
    store: &impl Store,
    id: u64,
    attempts: u32,
) -> anyhow::Result<String> {
    let retry = async {
        let mut attempt = 1;
        loop {
            match find_user(store, id).await {
                Err(e) if e.is_retryable() && attempt < attempts => {
                    let cap = 50 * 2u64.pow(attempt);
                    tokio::time::sleep(Duration::from_millis(fastrand::u64(0..cap))).await;
                    attempt += 1;
                }
                result => return result,
            }
        }
    };
    // One deadline for all attempts. On expiry the future is dropped.
    let name = tokio::time::timeout(Duration::from_secs(2), retry)
        .await
        .context("find user: deadline exceeded")?
        .context("find user")?;
    Ok(name)
}

/// The boundary: log once, and return a safe message.
pub async fn handle(store: &impl Store, id: u64) -> (u16, String) {
    let err = match find_user_with_retry(store, id, 3).await {
        Ok(name) => return (200, name),
        Err(err) => err,
    };
    if let Some(UserError::NotFound(_)) = err.downcast_ref() {
        return (404, "User not found.".into());
    }
    eprintln!("find user failed user_id={id} err={err:#}"); // use `tracing` in real code
    let temporary = err.is::<tokio::time::error::Elapsed>()
        || err.downcast_ref().is_some_and(UserError::is_retryable);
    if temporary {
        (503, "Please try again shortly.".into())
    } else {
        (500, "Something went wrong.".into())
    }
}
```

**Notice:** the domain returns a typed error, and the application uses `anyhow`.
`{err:#}` prints the whole chain. For brevity this treats every I/O error as
temporary; real code should check `source.kind()` first.

### How they differ

| | Python | Go | Rust |
| --- | --- | --- | --- |
| Failure is visible in | documentation | the signature (`error`) | the signature (`Result<T, E>`) |
| Propagation | automatic | `if err != nil { return … }` | `?` |
| If you forget | it travels up to a boundary | it's silently ignored | the compiler warns; you can't use the value |
| Keep the cause | `raise … from exc` | `%w` | `source()` |
| Match | `except Type` | `errors.Is`, `errors.AsType` | `match`, `kind()` |
| Cleanup | `with` | `defer` | `Drop` |
| Cancellation | `CancelledError` is raised | you check `ctx` | the future is dropped |
| **Main risk** | catching too much | ignoring an error | `unwrap()` on a real failure |

**Why:** Python assumes most code can't handle a failure, so errors travel by
themselves. Go wants each failure visible where it happens, at the cost of
repetition. Rust puts failure in the type, so the compiler can check it, at the cost
of more design up front.

## Part 4: Language notes

### Python

- Give each library one base exception, derived from `Exception`.
- Keep `try` blocks small, and catch only what you can handle or translate.
- Use `raise New(...) from exc` to translate, a bare `raise` to pass on, and
  `exc.add_note()` to add detail without changing the type.
- Use `from None` only when the cause would mislead, and copy over what matters.
- **Exception or return value?** Return `None` when absence is ordinary
  (`find_user`). Raise when the caller asked for something that should exist
  (`get_user`).
- Libraries should log little and never configure logging.
- Always re-raise `asyncio.CancelledError`. `TaskGroup` and `asyncio.timeout` depend
  on it.

**Concurrent work** can fail in several places at once, so `TaskGroup` raises an
`ExceptionGroup`:

```python
async def load_all(store, ids: list[int]) -> list[str]:
    async with asyncio.TaskGroup() as group:  # one failure cancels the rest
        tasks = [group.create_task(find_user(store, i)) for i in ids]
    return [task.result() for task in tasks]
```

Handle it with `except*`. Beware: an exception raised inside `except*` reaches the
caller wrapped in a new `ExceptionGroup`. To raise a plain one, catch
`ExceptionGroup` and inspect it. Starting to raise groups from an existing function
breaks its callers.

**Safe writes:**

```python
def save(path: Path, text: str) -> None:
    tmp = path.with_suffix(".tmp")
    try:
        tmp.write_text(text, encoding="utf-8")
        tmp.replace(path)  # readers see the old file or the new one, never half
    finally:
        tmp.unlink(missing_ok=True)
```

### Go

| Does the caller need to match it? | Use |
| --- | --- |
| No | `errors.New` or `fmt.Errorf` |
| Yes, and there's no extra data | a sentinel: `var ErrNotFound = errors.New(…)` |
| Yes, and it needs data | a type: `type NotFoundError struct { … }` |

- Use `%w` when the cause is part of your contract, and `%v` when it's a detail.
- Match with `errors.Is` and `errors.AsType` (Go 1.26; `errors.As` before that).
  Never use `==` on an error that may be wrapped, or compare text.
- Handle the error first and return, so the normal path stays unindented.
- Pass `ctx` as the first argument, and `defer cancel()` right after creating one.
- Use `panic` for bugs and impossible startup states. Use `recover` only at a
  boundary. It works only in the goroutine that panicked, so one unrecovered panic in
  any goroutine ends the program.

**Concurrent work:** `errgroup` returns the first error and cancels the rest. Use
`errors.Join` when you need all of them.

```go
func LoadAll(ctx context.Context, find func(context.Context, int) (string, error), ids []int) ([]string, error) {
	names := make([]string, len(ids))
	g, ctx := errgroup.WithContext(ctx) // the first error cancels ctx
	g.SetLimit(8)
	for i, id := range ids {
		g.Go(func() error {
			name, err := find(ctx, id)
			if err != nil {
				return err
			}
			names[i] = name
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("load users: %w", err)
	}
	return names, nil
}
```

**Cleanup that can fail:**

```go
func Save(path string, data []byte) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err // *fs.PathError already names the operation and path
	}
	// Close can report a failed write, so don't drop its error.
	defer func() { err = errors.Join(err, f.Close()) }()

	_, err = f.Write(data)
	return err
}
```

### Rust

- `Option` means absence is normal. `Result` means it needs an explanation.
- **Libraries** define their own error types, often with `thiserror`.
  **Applications** can use `anyhow` and `.context("…")`. Keep `anyhow` out of a
  library's public API.
- `thiserror`'s `#[from]` is convenient but adds no context. Prefer `map_err` when
  the same source error can come from several operations.
- Either print the source in the message or return it from `source()`, not both.
- Error types should be `Send + Sync + 'static`, so they can cross threads and tasks.
- Use `expect("why this can't fail")` for proven invariants. `unwrap()` is fine in
  tests and examples.
- `Drop` can't return an error. Call `flush`, `sync_all`, or `commit` yourself.

**An enum or an opaque struct?** An enum is simple and lets callers match on data,
but every variant is public. For a library that must stay stable, hide the internals
behind a kind, as `std::io` does:

```rust
use std::{error, fmt, io};

/// The public type: the fields are private, so the internals can change.
#[derive(Debug)]
pub struct Error {
    kind: ErrorKind,
    source: Option<Box<dyn error::Error + Send + Sync>>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[non_exhaustive]
pub enum ErrorKind {
    NotFound,
    Unavailable,
}

impl Error {
    pub fn kind(&self) -> ErrorKind {
        self.kind
    }
}

impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(match self.kind {
            ErrorKind::NotFound => "user not found",
            ErrorKind::Unavailable => "user store unavailable",
        })
    }
}

impl error::Error for Error {
    fn source(&self) -> Option<&(dyn error::Error + 'static)> {
        self.source.as_deref().map(|e| e as _)
    }
}

impl From<io::Error> for Error {
    fn from(e: io::Error) -> Self {
        let kind = match e.kind() {
            io::ErrorKind::NotFound => ErrorKind::NotFound,
            _ => ErrorKind::Unavailable,
        };
        Self { kind, source: Some(Box::new(e)) }
    }
}
```

**Async:** a spawned task has two layers of failure.

```rust
use anyhow::Context;
use tokio::task::JoinSet;

async fn load_all(ids: Vec<u64>) -> anyhow::Result<Vec<String>> {
    let mut tasks = JoinSet::new();
    for id in ids {
        tasks.spawn(find_user(id));
    }
    let mut names = Vec::new();
    while let Some(joined) = tasks.join_next().await {
        // Two layers: did the task finish (or panic), then did the work succeed?
        names.push(joined.context("user task failed")?.context("load users")?);
    }
    Ok(names) // in completion order; an early return drops the set and aborts the rest
}
```

Cancelling drops the future at its current `.await`, and no code after that point
runs. In `select!` loops, use operations documented as cancellation safe. Tokio lists
`recv` as safe and `read_exact` as unsafe.

## Anti-patterns

| Don't | Why | Instead |
| --- | --- | --- |
| `except Exception: pass`, `_ = f()`, `let _ = f()` | The failure disappears | Handle it, or comment on why it's safe to ignore |
| Log and re-raise at every layer | One failure looks like many | Log at the boundary |
| `raise AppError("failed")` | No cause and no context | Name the operation and keep the cause |
| `if "not found" in str(err)` | Breaks when the wording changes | Match a type, kind, or code |
| Return `-1`, `""`, or `nil, nil` for failure | Looks like a valid result | Return an error or an explicit absence |
| One giant error type for everything | Callers can't tell what a function can return | Smaller types per module or operation |
| A new type for every failure | A large API nobody matches on | Add types when callers need them |
| Retry on any error | Repeats bugs and overloads services | Retry known temporary failures |
| Show `str(err)` to users | Leaks internals and doesn't help | A safe message and a request ID |
| `panic` / `unwrap` for bad input | Users can crash your program | Return an error |

## Review checklist

**Any change**

- [ ] Does each error say what was being attempted, with identifiers but no secrets?
- [ ] Is the original cause kept?
- [ ] Is each error handled exactly once?
- [ ] Is every ignored error deliberate and explained?
- [ ] Is cleanup correct if any line fails?
- [ ] Are the failure paths tested, including timeout and cancellation?

**Libraries**

- [ ] Can callers distinguish the cases they'd act on, without reading text?
- [ ] Are possible errors documented?
- [ ] Can you add new errors, or change dependencies, without breaking callers?
- [ ] Does it avoid ending the process or configuring logging?

**Applications**

- [ ] Does each entry point have one place that maps errors to responses?
- [ ] Does every remote call have a deadline?
- [ ] Are retries limited, jittered, in one layer, and safe to repeat?
- [ ] Can a support request be traced to a log entry?

## Sources

Library behavior was read from each project's main branch on 2026-12-26 and may
differ from released versions.

**Research and engineering practice**

- Yuan 2014: [Simple Testing Can Prevent Most Critical Failures](https://www.usenix.org/conference/osdi14/technical-sessions/presentation/yuan) (figures from the abstract and excerpts)
- Duffy: [The Error Model](https://joeduffyblog.com/2016/02/07/the-error-model/)
- Google SRE: [Handling Overload](https://sre.google/sre-book/handling-overload/), [Addressing Cascading Failures](https://sre.google/sre-book/addressing-cascading-failures/)
- AWS: [Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter) (read as search excerpts)
- [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457.html)
- OpenTelemetry: [Recording errors](https://github.com/open-telemetry/semantic-conventions/blob/main/docs/general/recording-errors.md) (still in development)

**Python:** [PEP 8](https://peps.python.org/pep-0008/#programming-recommendations),
[errors tutorial](https://docs.python.org/3/tutorial/errors.html),
[asyncio cancellation](https://docs.python.org/3/library/asyncio-task.html#task-cancellation),
[PEP 654](https://peps.python.org/pep-0654/),
[httpx](https://github.com/encode/httpx/blob/master/httpx/_exceptions.py),
[requests](https://github.com/psf/requests/blob/main/src/requests/exceptions.py),
[SQLAlchemy](https://github.com/sqlalchemy/sqlalchemy/blob/main/lib/sqlalchemy/exc.py),
[Pydantic](https://github.com/pydantic/pydantic/blob/main/docs/errors/errors.md),
[Stripe](https://github.com/stripe/stripe-python/blob/master/stripe/_error.py)

**Go:** [Working with Errors](https://go.dev/blog/go1.13-errors),
[Code Review Comments](https://go.dev/wiki/CodeReviewComments),
[Google best practices](https://google.github.io/styleguide/go/best-practices),
[Uber style guide](https://github.com/uber-go/guide/blob/master/style.md),
[errors](https://pkg.go.dev/errors), [io/fs](https://pkg.go.dev/io/fs),
[errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup),
[pgx](https://github.com/jackc/pgx/blob/master/pgconn/errors.go),
[Kubernetes](https://github.com/kubernetes/apimachinery/blob/master/pkg/api/errors/errors.go)

**Rust:** [Rust Book: to panic or not](https://doc.rust-lang.org/book/ch09-03-to-panic-or-not-to-panic.html),
[API Guidelines](https://rust-lang.github.io/api-guidelines/interoperability.html),
[std Error](https://doc.rust-lang.org/std/error/trait.Error.html),
[thiserror](https://github.com/dtolnay/thiserror),
[anyhow](https://github.com/dtolnay/anyhow),
[A study of std::io::Error](https://matklad.github.io/2020/10/15/study-of-std-io-error.html),
[Modular Errors in Rust](https://sabrinajewson.org/blog/errors),
[reqwest](https://github.com/seanmonstar/reqwest/blob/master/src/error.rs),
[sqlx](https://github.com/launchbadge/sqlx/blob/main/sqlx-core/src/error.rs),
[ripgrep](https://github.com/BurntSushi/ripgrep/blob/master/crates/core/main.rs),
[Tokio select!](https://docs.rs/tokio/latest/tokio/macro.select.html)

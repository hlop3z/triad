# Brief: Python → Go and Rust field guide

Status: started (2026-12-26). The site and the sample
[Errors page](docs/docs/concepts/errors.mdx) are built. Next: review that page and
adjust the template before writing the rest.

To continue, give this file to whoever writes the docs, person or AI.

## Goal

A compact desk reference that makes switching between Python, Go, and Rust
intuitive. Python is the baseline: each topic starts from what a Python
developer knows, shows the Go and Rust versions, and explains **why** they
differ.

**Reader:** an experienced developer who is comfortable in Python.

**It works if** the reader can open one page mid-task, find the idiomatic Go or
Rust version, and avoid the mistake Python habits would lead to.

### Not this

- A beginner's course. Don't explain what a loop or a function is.
- A full language specification.
- Python written in Go or Rust syntax. Show the idiomatic way, even when it
  looks nothing like the Python.

## Core principle: error handling

Error handling is the most important topic in the guide. The principles, tested
examples, and sources are in [ERROR-HANDLING.md](ERROR-HANDLING.md). Every other
page and recipe should follow it.

## Structure

Decided: **organize by topic, not by language.** One page covers one idea in all
three languages.

| Approach | Trade-off | Decision |
| --- | --- | --- |
| By topic | Each idea lives in one place and is quick to look up; pages are longer | **Chosen** |
| By language pair (Python → Go, Python → Rust, Go vs. Rust) | Good for learning one language at a time; repeats content | Rejected |

The Go vs. Rust comparison goes in each page's "Key differences" section.
Topics that belong to one language, such as ownership, get their own page.

### Contents

**1. Think in Python / Go / Rust** (the centerpiece; start here)

How each language wants you to approach the same problem, and why:

- a value that may be missing
- an operation that may fail
- shared behavior across types
- changing shared data
- doing several things at once
- cleaning up a resource

**2. Quick reference** (tables and short snippets)

- Variables, constants, mutability, type inference
- Basic types, conversions, strings
- Operators and control flow
- Collections: list, dict, set, and tuple equivalents
- Functions, closures, `*args` / `**kwargs` equivalents
- Commands: run, build, test, format, lint, add a dependency

**3. Core concepts**

| Page | Python | Go | Rust |
| --- | --- | --- | --- |
| Data modeling | classes, dataclasses | structs, methods, composition | structs, enums |
| Shared behavior | duck typing, protocols, ABCs | implicit interfaces | traits |
| Generics | type hints | type parameters, constraints | generics, trait bounds |
| Missing values | `None` | zero values, `nil`, `value, ok` | `Option<T>` |
| Errors | exceptions | `error` values, wrapping | `Result<T, E>`, `?` |
| Branching on shape | `match`, `isinstance` | type switches | pattern matching, destructuring |
| Values and memory | object references, GC | values, pointers, GC | stack/heap, moves, `Copy`, `Clone` |
| Ownership (Rust only) | none | none | ownership, borrowing, lifetimes |
| Iteration | iterators, comprehensions, generators | `range`, iterator functions | iterators, adapters |
| Decorators | `@decorator` | wrapper functions, middleware | wrapper functions, macros |
| Concurrency | threads, `asyncio`, processes | goroutines, channels, `select` | threads, channels, async, `Future` |
| Cancellation | task cancellation, timeouts | `context.Context` | dropped futures, timeouts |
| Shared state | locks, the GIL | mutexes, race detector | `Arc`, `Mutex`, `Send`, `Sync` |
| Project layout | packages, `pyproject.toml` | packages, modules | crates, modules, Cargo |

**4. Recipes** (complete, runnable programs)

- Call an HTTP API with a timeout and error handling
- Serve a small JSON API
- Parse and write JSON, including missing and unknown fields
- Read and write files, including line by line
- Run tasks concurrently with a limit, collecting errors
- Clean up resources: `with` / `defer` / `Drop`
- Write tests, including table-driven tests and test doubles
- Lay out a small application

## Page template

Use this for core concept pages:

1. **Concept:** what it does, in one or two sentences.
2. **Python:** the familiar version.
3. **Go:** the idiomatic version.
4. **Rust:** the idiomatic version.
5. **Key differences:** what changes in how you think, and why. Include when the
   Go or Rust approach is the better one, and what it costs.
6. **Pitfalls:** mistakes that Python habits cause.
7. **When it matters:** real situations where this comes up.

Skip a section that has nothing useful to say. Quick reference pages use tables,
and recipes use code with short notes.

## Example: a missing value

This shows the intended style. Each snippet is an excerpt; `find_user` and its
equivalents look up a user who may not exist.

**Python:** any value could be `None`. Type hints can say so, but nothing checks
at runtime.

```python
user = find_user(user_id)
if user is not None:
    print(user.name)
```

**Go:** return a second value that says whether it was found.

```go
user, ok := findUser(id)
if ok {
    fmt.Println(user.Name)
}
```

**Rust:** absence is part of the type.

```rust
if let Some(user) = find_user(id) {
    println!("{}", user.name);
}
```

**Key differences:** Python relies on you to remember the check. Go makes absence
visible by convention, but the compiler won't stop you from ignoring `ok`. Rust
won't let you use the value until you handle the missing case.

**Pitfall:** in Go, avoid returning `nil, nil` to mean "not found". The caller
sees no error, uses the pointer, and panics. Return `ok`, or an error such as
`ErrNotFound` if the lookup itself can also fail.

## Rules for the content

- **Every snippet must compile.** Keep examples as real files, check them
  automatically, and pull them into the pages. The old go-learn notes appear to
  contain broken snippets.
- State the Python, Go, and Rust versions used. Check current documentation
  rather than relying on memory.
- Prefer the standard library. When a third-party package is the normal choice,
  as with async and HTTP in Rust, say so and say why.
- Show realistic failures and edge cases, not only the happy path.
- In Go, prefer structs and specific types. Don't recreate Python with
  `map[string]any`.
- In Rust, don't use `.unwrap()` or `.clone()` to dodge a problem without
  explaining it.
- Keep examples short, and use the same scenario in all three languages.

## Material to reuse

Both repos are private and archived. Use them for ideas, and recheck all code.

- **[go-learn](https://github.com/hlop3z-attic/go-learn):** the best starting
  point is `docs/docs/pythonic/` (kwargs, decorators, operators, strings, data
  types), plus `union-any.md` and `advanced/pointers.md`. It has no page
  dedicated to goroutines, channels, or `context`.
  - `pythonic/kwargs.md`: the last example calls `method` with the wrong
    arguments.
  - `packages/vendors/goja.md`: `add` uses undefined variables.
- **[rust-learn](https://github.com/hlop3z-attic/rust-learn):** very few notes.
  `examples/` and `library_template/` may help with recipes and project layout.

## Suggested order

1. Write the **Errors** page as the sample, condensed from
   [ERROR-HANDLING.md](ERROR-HANDLING.md). It exercises the whole template.
2. Review it and adjust the template.
3. Write "Think in Python / Go / Rust".
4. Write the remaining core concepts, then the quick reference, then recipes.

## Decisions

- **Audience:** other readers too, since this repo is public.
- **Location:** this repo. The old ones stay archived.
- **Format:** Docusaurus, in `docs/`.
- **Layout:** short snippets are shown together; long programs use tabs.
- **Snippets:** pulled from tested files in `examples/`. See the [README](README.md).

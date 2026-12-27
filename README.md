# Triad

One problem. Three languages. Different ways of thinking.

A field guide to Go and Rust for Python developers.

- `docs/`: the Docusaurus site
- `examples/`: the code shown on the site, with tests
- [ERROR-HANDLING.md](ERROR-HANDLING.md): the full error-handling reference
- [PYTHON-GO-RUST-GUIDE.md](PYTHON-GO-RUST-GUIDE.md): the plan for the guide

## Run it

```sh
cd docs
corepack pnpm install
corepack pnpm dev
```

## Add a snippet

Put the code in `examples/`, with a test. Then point an empty code fence at it:

````md
```go file=go/errors/users/users.go region=define
```
````

`region` is optional. It picks the lines between `// region define` and
`// endregion` (`#` in Python). A missing file or region fails the build.

While `pnpm dev` is running, save the page again to pick up a change in `examples/`.

Wrap short snippets in `<Compare>` to show them all at once, and long programs in
`<Languages>` to put them in tabs.

## Test the examples

```sh
cd examples/python && uv run python -m unittest
cd examples/go && go test ./...
cd examples/rust && cargo test --workspace
cd examples/bridge && uv run python -m unittest  # needs Rust
```

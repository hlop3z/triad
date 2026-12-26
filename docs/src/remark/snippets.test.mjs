import assert from "node:assert/strict";
import { test } from "node:test";
import { extract } from "./snippets.mjs";

const SOURCE = `import a

# region one
def one():
    # region body
    if x:
        go()
    # endregion


# endregion


def two(): ...
`;

test("a region is dedented and leaves out its markers", () => {
  assert.equal(extract(SOURCE, "body"), "if x:\n    go()");
});

test("a whole file drops markers without leaving double gaps", () => {
  const flat = "a\n\n// region x\n\nb\n\n// endregion\n\nc\n";
  assert.equal(extract(flat), "a\n\nb\n\nc");
});

test("a missing region is an error", () => {
  assert.throws(() => extract(SOURCE, "nope"), /"nope" not found/);
});

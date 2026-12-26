// Fills empty code fences from the tested files in /examples:
//
//   ```go file=go/errors/users/users.go region=define
//   ```
//
// `region` picks the lines between `region <name>` and `endregion` comments.
// A missing file or region fails the build, so pages can't drift from the code.
import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const EXAMPLES = fileURLToPath(new URL("../../../examples/", import.meta.url));
const START = /^\s*(?:#|\/\/) region (\S+)\s*$/;
const END = /^\s*(?:#|\/\/) endregion\s*$/;
const TITLES = { python: "Python", go: "Go", rust: "Rust" };

export function extract(source, region) {
  const lines = source.replaceAll("\r\n", "\n").split("\n");
  const out = [];
  let inside = !region;
  let found = !region;
  let skipBlank = false;

  for (const line of lines) {
    const start = line.match(START);
    if (start || END.test(line)) {
      if (region && start?.[1] === region) inside = found = true;
      else if (region && !start) inside = false;
      // Don't leave a double gap where the marker was.
      skipBlank = out.length === 0 || out.at(-1).trim() === "";
      continue;
    }
    if (!inside || (skipBlank && line.trim() === "")) continue;
    skipBlank = false;
    out.push(line);
  }
  if (!found) throw new Error(`region "${region}" not found`);

  const text = out.join("\n").trimEnd();
  if (!text) throw new Error(`region "${region}" is empty`);
  const indents = text
    .split("\n")
    .filter((line) => line.trim())
    .map((line) => line.match(/^\s*/)[0].length);
  const indent = Math.min(...indents);
  return text
    .split("\n")
    .map((line) => line.slice(indent))
    .join("\n");
}

function visit(node, fn) {
  if (node.type === "code") fn(node);
  node.children?.forEach((child) => visit(child, fn));
}

export default function snippets() {
  return (tree, vfile) => {
    visit(tree, (node) => {
      const file = node.meta?.match(/(?:^|\s)file=(\S+)/)?.[1];
      if (!file) return;
      const region = node.meta.match(/(?:^|\s)region=(\S+)/)?.[1];
      try {
        node.value = extract(readFileSync(path.join(EXAMPLES, file), "utf8"), region);
      } catch (cause) {
        throw new Error(`${vfile.path}: snippet ${file}: ${cause.message}`, { cause });
      }
      if (!/(?:^|\s)title=/.test(node.meta) && TITLES[node.lang]) {
        node.meta += ` title="${TITLES[node.lang]}"`;
      }
    });
  };
}

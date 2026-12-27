import type { SidebarsConfig } from "@docusaurus/plugin-content-docs";

const sidebars: SidebarsConfig = {
  guide: [
    "think",
    {
      type: "category",
      label: "Quick reference",
      collapsed: false,
      items: [
        "reference/basics",
        "reference/numbers",
        "reference/text",
        "reference/collections",
        "reference/functions",
        "reference/names",
        "reference/commands",
      ],
    },
    {
      type: "category",
      label: "Core concepts",
      collapsed: false,
      items: [
        "concepts/data-modeling",
        "concepts/shared-behavior",
        "concepts/generics",
        "concepts/missing-values",
        "concepts/errors",
        "concepts/branching",
        "concepts/values-and-memory",
        "concepts/ownership",
        "concepts/iteration",
        "concepts/decorators",
        "concepts/concurrency",
        "concepts/cancellation",
        "concepts/shared-state",
        "concepts/project-layout",
      ],
    },
    {
      type: "category",
      label: "Recipes",
      collapsed: false,
      items: [
        "recipes/http-client",
        "recipes/json-api",
        "recipes/json",
        "recipes/files",
        "recipes/dates",
        "recipes/database",
        "recipes/run-commands",
        "recipes/templates",
        "recipes/concurrent-limit",
        "recipes/cleanup",
        "recipes/testing",
        "recipes/small-app",
        "recipes/publish",
        "recipes/rust-from-python",
      ],
    },
  ],
};

export default sidebars;

import type { SidebarsConfig } from "@docusaurus/plugin-content-docs";

const sidebars: SidebarsConfig = {
  guide: [
    {
      type: "category",
      label: "Core concepts",
      collapsible: false,
      items: ["concepts/errors"],
    },
  ],
};

export default sidebars;

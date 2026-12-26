import type * as Preset from "@docusaurus/preset-classic";
import type { Config } from "@docusaurus/types";
import { type PrismTheme, themes as prismThemes } from "prism-react-renderer";
import snippets from "./src/remark/snippets.mjs";

const repo = "https://github.com/hlop3z/triad";

// The stock comment colors are too faint, and our comments carry meaning.
const withComments = (theme: PrismTheme, color: string): PrismTheme => ({
  ...theme,
  styles: [...theme.styles, { types: ["comment"], style: { color } }],
});

const config: Config = {
  title: "Triad",
  tagline: "One problem. Three languages. Different ways of thinking.",
  favicon: "img/logo.svg",
  future: { v4: true },

  url: "https://hlop3z.github.io",
  baseUrl: "/triad/",
  organizationName: "hlop3z",
  projectName: "triad",
  trailingSlash: false,

  onBrokenLinks: "throw",
  onBrokenAnchors: "throw",
  markdown: {
    hooks: { onBrokenMarkdownLinks: "throw", onBrokenMarkdownImages: "throw" },
  },

  presets: [
    [
      "classic",
      {
        docs: {
          routeBasePath: "/",
          sidebarPath: "./sidebars.ts",
          editUrl: `${repo}/tree/main/docs/`,
          remarkPlugins: [snippets],
        },
        pages: { remarkPlugins: [snippets] },
        blog: false,
        theme: { customCss: "./src/css/custom.css" },
      } satisfies Preset.Options,
    ],
  ],

  themes: [
    [
      "@easyops-cn/docusaurus-search-local",
      {
        hashed: true,
        indexBlog: false,
        docsRouteBasePath: "/",
        highlightSearchTermsOnTargetPage: true,
        searchResultLimits: 8,
      },
    ],
  ],

  themeConfig: {
    colorMode: { respectPrefersColorScheme: true },
    navbar: {
      title: "Triad",
      logo: { alt: "", src: "img/logo.svg" },
      items: [
        { to: "/concepts/errors", label: "Errors", position: "left" },
        { href: repo, label: "GitHub", position: "right" },
      ],
    },
    prism: {
      theme: withComments(prismThemes.github, "#636357"),
      darkTheme: withComments(prismThemes.oneDark, "#a3acba"),
      additionalLanguages: ["rust", "go", "python"],
    },
  } satisfies Preset.ThemeConfig,
};

export default config;

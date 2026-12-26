import { Children, isValidElement, type ReactElement, type ReactNode } from "react";
import TabItem from "@theme/TabItem";
import Tabs from "@theme/Tabs";

const LABELS: Record<string, string> = { python: "Python", go: "Go", rust: "Rust" };

function languageOf(fence: ReactElement): string {
  const code = (fence.props as { children?: ReactElement }).children;
  const className = (code?.props as { className?: string })?.className ?? "";
  const language = className.match(/language-(\w+)/)?.[1];
  if (!language || !LABELS[language]) {
    throw new Error("<Languages> accepts only python, go and rust code fences");
  }
  return language;
}

/** Short snippets side by side or stacked, all visible at once. */
export function Compare({ children }: { children: ReactNode }) {
  return <div className="compare">{children}</div>;
}

/** Long programs in tabs. The chosen language is remembered across pages. */
export function Languages({ children }: { children: ReactNode }) {
  const fences = Children.toArray(children).filter(isValidElement);
  return (
    <Tabs groupId="language" className="languages">
      {fences.map((fence) => {
        const language = languageOf(fence);
        return (
          <TabItem
            key={language}
            value={language}
            label={LABELS[language]}
            attributes={{ className: `tab-${language}` }}
          >
            {fence}
          </TabItem>
        );
      })}
    </Tabs>
  );
}

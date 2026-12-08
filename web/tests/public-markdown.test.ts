import { describe, expect, it } from "vitest";
import { renderArticleMarkdown } from "../src/public/markdown";

describe("public markdown renderer", () => {
  it("renders headings with unique ids and extracts TOC", () => {
    const md = "# Intro\n\n## Details\n\n## Details\n\n### Deep";
    const { html, toc } = renderArticleMarkdown(md, 2);
    expect(toc).toEqual([
      { id: "intro", text: "Intro", level: 1 },
      { id: "details", text: "Details", level: 2 },
      { id: "details-1", text: "Details", level: 2 },
    ]);
    expect(html).toContain('id="intro"');
    expect(html).toContain('id="details-1"');
  });

  it("preserves math blocks and inline math for KaTeX with plain-text fallback", () => {
    const md = "Energy $E = mc^2$ and:\n\n$$\na^2 + b^2 = c^2\n$$\n\nCode `$not_math$`";
    const { html } = renderArticleMarkdown(md);
    expect(html).toContain('class="cb-math-inline" data-math="E = mc^2">$E = mc^2$');
    expect(html).toContain('class="cb-math-block" data-math="a^2 + b^2 = c^2">$$a^2 + b^2 = c^2$$');
    expect(html).toContain("<code>$not_math$</code>");
  });

  it("emits pre.mermaid for mermaid fences and supports image width tokens", () => {
    const md = "```mermaid\ngraph TD\n  A --> B\n```\n\n![diagram w-60%](/uploads/x.webp)";
    const { html } = renderArticleMarkdown(md);
    expect(html).toContain('<pre class="mermaid">graph TD');
    expect(html).toContain('loading="lazy"');
    expect(html).toContain("width: 60%");
  });
});

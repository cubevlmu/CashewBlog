// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from "vitest";
import { enhanceArticleDom } from "../src/public/enhancements";

afterEach(() => {
  document.head.innerHTML = "";
  document.body.innerHTML = "";
  delete window.__CASHEW_CDN__;
});

describe("public on-demand enhancements", () => {
  it("loads nothing when article DOM has no code, math, mermaid, or images", async () => {
    const div = document.createElement("div");
    div.innerHTML = "<p>Plain text article</p>";
    document.body.appendChild(div);

    const cleanup = await enhanceArticleDom(div, { isDark: false });
    expect(document.head.querySelectorAll("script, link")).toHaveLength(0);
    cleanup();
  });

  it("degrades silently when CDN script or stylesheet fails to load", async () => {
    window.__CASHEW_CDN__ = {
      hljsScript: "https://invalid.local/hljs.js",
      hljsCssLight: "https://invalid.local/hljs.css",
      katexScript: "https://invalid.local/katex.js",
      katexCss: "https://invalid.local/katex.css",
      mermaidScript: "https://invalid.local/mermaid.js",
      mediumZoomScript: "https://invalid.local/zoom.js",
      timeoutMs: 100,
    };

    const div = document.createElement("div");
    const pre = document.createElement("pre");
    pre.className = "mermaid";
    pre.textContent = "graph TD\n  A --> B";
    div.innerHTML = `
      <pre><code class="language-ts">const x = 1;</code></pre>
      <span class="cb-math-inline" data-math="x^2">$x^2$</span>
      <img src="/uploads/test.webp" alt="img" />
    `;
    div.appendChild(pre);
    document.body.appendChild(div);

    // Silence happy-dom script/stylesheet network errors by mocking head.appendChild
    const origAppend = document.head.appendChild.bind(document.head);
    document.head.appendChild = ((node: Node) => {
      if (node instanceof HTMLScriptElement || node instanceof HTMLLinkElement) {
        queueMicrotask(() => node.onerror?.(new Event("error")));
        return node;
      }
      return origAppend(node);
    }) as typeof document.head.appendChild;

    const cleanup = await enhanceArticleDom(div, { isDark: false });
    // Original fallback DOM remains intact and unblocked
    expect(div.querySelector("pre code")?.textContent).toBe("const x = 1;");
    expect(div.querySelector(".cb-math-inline")?.textContent).toBe("$x^2$");
    expect(div.querySelector("pre.mermaid")?.textContent).toBe("graph TD\n  A --> B");
    expect(div.querySelector("img")?.getAttribute("src")).toBe("/uploads/test.webp");
    cleanup();
  });
});

import MarkdownIt from "markdown-it";
import type { TocHeading } from "./state";

export interface RenderedMarkdown {
  html: string;
  toc: TocHeading[];
}

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function slugifyHeading(text: string, seen: Map<string, number>): string {
  const base =
    text
      .trim()
      .toLowerCase()
      .replace(/[^\p{L}\p{N}_-]+/gu, "-")
      .replace(/^-+|-+$/g, "") || "section";
  const count = seen.get(base) ?? 0;
  seen.set(base, count + 1);
  return count === 0 ? base : `${base}-${count}`;
}

interface MathToken {
  placeholder: string;
  display: boolean;
  latex: string;
}

/**
 * Extracts $$...$$ and $...$ math regions outside fenced/inline code so markdown-it
 * does not mangle underscores or backslashes, while preserving plain-text fallback.
 */
function extractMath(source: string): { text: string; tokens: MathToken[] } {
  const tokens: MathToken[] = [];
  let out = "";
  let i = 0;

  const pushToken = (display: boolean, latex: string) => {
    const id = tokens.length;
    const placeholder = display
      ? `\n\nCB_MATH_BLOCK_${id}_TOKEN\n\n`
      : `CB_MATH_INLINE_${id}_TOKEN`;
    tokens.push({ placeholder: placeholder.trim(), display, latex });
    out += placeholder;
  };

  while (i < source.length) {
    // Skip fenced code blocks ``` or ~~~
    if ((i === 0 || source[i - 1] === "\n") && (source.startsWith("```", i) || source.startsWith("~~~", i))) {
      const fence = source.slice(i, i + 3);
      const end = source.indexOf(`\n${fence}`, i + 3);
      if (end !== -1) {
        const lineEnd = source.indexOf("\n", end + 4);
        const stop = lineEnd === -1 ? source.length : lineEnd + 1;
        out += source.slice(i, stop);
        i = stop;
        continue;
      }
    }

    // Skip inline code spans
    if (source[i] === "`") {
      let tickCount = 0;
      while (source[i + tickCount] === "`") tickCount++;
      const closing = source.indexOf("`".repeat(tickCount), i + tickCount);
      if (closing !== -1) {
        out += source.slice(i, closing + tickCount);
        i = closing + tickCount;
        continue;
      }
    }

    // Escaped dollar
    if (source[i] === "\\" && source[i + 1] === "$") {
      out += "\\$";
      i += 2;
      continue;
    }

    // Display math $$...$$
    if (source[i] === "$" && source[i + 1] === "$") {
      const end = source.indexOf("$$", i + 2);
      if (end !== -1) {
        const latex = source.slice(i + 2, end).trim();
        if (latex) {
          pushToken(true, latex);
          i = end + 2;
          continue;
        }
      }
    }

    // Inline math $...$ (single line, non-empty, not preceded/followed by space inappropriately)
    if (source[i] === "$" && source[i + 1] !== "$" && source[i + 1] !== " " && source[i + 1] !== "\n") {
      let j = i + 1;
      let found = -1;
      while (j < source.length && source[j] !== "\n") {
        if (source[j] === "\\" && j + 1 < source.length) {
          j += 2;
          continue;
        }
        if (source[j] === "$" && source[j - 1] !== " ") {
          found = j;
          break;
        }
        j++;
      }
      if (found !== -1 && found > i + 1) {
        const latex = source.slice(i + 1, found);
        pushToken(false, latex);
        i = found + 1;
        continue;
      }
    }

    out += source[i];
    i++;
  }

  return { text: out, tokens };
}

function createMarkdownRenderer() {
  const md = new MarkdownIt({
    html: false,
    linkify: true,
    typographer: false,
    breaks: false,
  });

  const defaultFence = md.renderer.rules.fence;
  md.renderer.rules.fence = (tokens, idx, options, env, self) => {
    const token = tokens[idx];
    const info = token.info.trim().split(/\s+/)[0]?.toLowerCase() ?? "";
    if (info === "mermaid") {
      return `<pre class="mermaid">${escapeHtml(token.content)}</pre>\n`;
    }
    return defaultFence
      ? defaultFence(tokens, idx, options, env, self)
      : `<pre><code>${escapeHtml(token.content)}</code></pre>\n`;
  };

  const defaultImage = md.renderer.rules.image;
  md.renderer.rules.image = (tokens, idx, options, env, self) => {
    const token = tokens[idx];
    token.attrSet("loading", "lazy");
    const alt = token.content ?? "";
    const widthMatch = /(?:^|\s)w-(\d{1,3}%)(?:\s|$)/.exec(alt);
    if (widthMatch) {
      token.attrSet("style", `width: ${widthMatch[1]}; max-width: 100%;`);
      token.content = alt.replace(widthMatch[0], " ").trim();
      if (token.children) {
        for (const child of token.children) {
          if (child.type === "text") {
            child.content = child.content.replace(widthMatch[0], " ").trim();
          }
        }
      }
    }
    return defaultImage
      ? defaultImage(tokens, idx, options, env, self)
      : self.renderToken(tokens, idx, options);
  };

  return md;
}

const md = createMarkdownRenderer();

/**
 * Isolated Markdown-to-HTML renderer for public articles and series overviews.
 * Designed so it can be replaced later if the backend provides pre-rendered HTML.
 */
export function renderArticleMarkdown(markdown: string, tocMaxDepth = 3): RenderedMarkdown {
  const { text, tokens } = extractMath(markdown ?? "");
  const env = {};
  const parsed = md.parse(text, env);
  const toc: TocHeading[] = [];
  const seenIds = new Map<string, number>();

  for (let i = 0; i < parsed.length; i++) {
    const token = parsed[i];
    if (token.type === "heading_open") {
      const level = Number(token.tag.slice(1));
      const inline = parsed[i + 1];
      const headingText =
        inline?.children
          ?.filter((c) => c.type === "text" || c.type === "code_inline")
          .map((c) => c.content)
          .join("") ?? inline?.content ?? "";
      const id = slugifyHeading(headingText, seenIds);
      token.attrSet("id", id);
      if (level >= 1 && level <= tocMaxDepth && headingText.trim()) {
        toc.push({ id, text: headingText.trim(), level });
      }
    }
  }

  let html = md.renderer.render(parsed, md.options, env);

  for (const item of tokens) {
    const escapedLatex = escapeHtml(item.latex);
    const replacement = item.display
      ? `<div class="cb-math-block" data-math="${escapedLatex}">$$${escapedLatex}$$</div>`
      : `<span class="cb-math-inline" data-math="${escapedLatex}">$${escapedLatex}$</span>`;
    if (item.display) {
      html = html.replace(`<p>${item.placeholder}</p>`, () => replacement);
    }
    html = html.replace(item.placeholder, () => replacement);
  }

  return { html, toc };
}

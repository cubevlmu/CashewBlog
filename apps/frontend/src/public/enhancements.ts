export interface EnhancementCdnConfig {
  hljsScript: string;
  hljsCssLight: string;
  hljsCssDark: string;
  katexScript: string;
  katexCss: string;
  mermaidScript: string;
  mediumZoomScript: string;
  timeoutMs: number;
}

const DEFAULT_CDN: EnhancementCdnConfig = {
  hljsScript: "https://cdn.jsdelivr.net/npm/@highlightjs/cdn-assets@11.11.1/highlight.min.js",
  hljsCssLight: "https://cdn.jsdelivr.net/npm/@highlightjs/cdn-assets@11.11.1/styles/github.min.css",
  hljsCssDark: "https://cdn.jsdelivr.net/npm/@highlightjs/cdn-assets@11.11.1/styles/github-dark.min.css",
  katexScript: "https://cdn.jsdelivr.net/npm/katex@0.16.21/dist/katex.min.js",
  katexCss: "https://cdn.jsdelivr.net/npm/katex@0.16.21/dist/katex.min.css",
  mermaidScript: "https://cdn.jsdelivr.net/npm/mermaid@11.4.1/dist/mermaid.min.js",
  mediumZoomScript: "https://cdn.jsdelivr.net/npm/medium-zoom@1.1.0/dist/medium-zoom.min.js",
  timeoutMs: 8000,
};

declare global {
  interface Window {
    __CASHEW_CDN__?: Partial<EnhancementCdnConfig>;
    hljs?: {
      highlightElement: (el: HTMLElement) => void;
    };
    katex?: {
      render: (tex: string, el: HTMLElement, options?: { displayMode?: boolean; throwOnError?: boolean }) => void;
    };
    mermaid?: {
      initialize: (config: Record<string, unknown>) => void;
      run: (options: { nodes: HTMLElement[] }) => Promise<void>;
    };
    mediumZoom?: (elements: NodeListOf<Element> | HTMLElement[], options?: Record<string, unknown>) => {
      detach: () => void;
    };
  }
}

export function getCdnConfig(): EnhancementCdnConfig {
  return {
    ...DEFAULT_CDN,
    ...(typeof window !== "undefined" ? window.__CASHEW_CDN__ : undefined),
  };
}

const loadedScripts = new Map<string, Promise<void>>();
const loadedStyles = new Map<string, Promise<void>>();

export function loadScriptOnce(src: string, timeoutMs = 8000): Promise<void> {
  const cached = loadedScripts.get(src);
  if (cached) return cached;

  const promise = new Promise<void>((resolve, reject) => {
    const existing = document.querySelector<HTMLScriptElement>(`script[data-cb-cdn="${src}"]`);
    if (existing?.dataset.loaded === "1") {
      resolve();
      return;
    }

    const script = document.createElement("script");
    script.src = src;
    script.async = true;
    script.crossOrigin = "anonymous";
    script.dataset.cbCdn = src;

    const timer = window.setTimeout(() => {
      cleanup();
      loadedScripts.delete(src);
      script.remove();
      reject(new Error(`Timeout loading script: ${src}`));
    }, timeoutMs);

    const cleanup = () => {
      window.clearTimeout(timer);
      script.onload = null;
      script.onerror = null;
    };

    script.onload = () => {
      cleanup();
      script.dataset.loaded = "1";
      resolve();
    };
    script.onerror = () => {
      cleanup();
      loadedScripts.delete(src);
      script.remove();
      reject(new Error(`Failed loading script: ${src}`));
    };

    document.head.appendChild(script);
  });

  loadedScripts.set(src, promise);
  return promise;
}

export function loadStyleOnce(href: string, id?: string, timeoutMs = 8000): Promise<void> {
  const key = id ?? href;
  const cached = loadedStyles.get(key);
  if (cached && document.querySelector(`link[data-cb-style-key="${key}"][href="${href}"]`)) {
    return cached;
  }

  const promise = new Promise<void>((resolve, reject) => {
    const old = document.querySelector<HTMLLinkElement>(`link[data-cb-style-key="${key}"]`);
    if (old && old.getAttribute("href") === href && old.dataset.loaded === "1") {
      resolve();
      return;
    }
    if (old) old.remove();

    const link = document.createElement("link");
    link.rel = "stylesheet";
    link.href = href;
    link.crossOrigin = "anonymous";
    link.dataset.cbStyleKey = key;

    const timer = window.setTimeout(() => {
      cleanup();
      loadedStyles.delete(key);
      link.remove();
      reject(new Error(`Timeout loading stylesheet: ${href}`));
    }, timeoutMs);

    const cleanup = () => {
      window.clearTimeout(timer);
      link.onload = null;
      link.onerror = null;
    };

    link.onload = () => {
      cleanup();
      link.dataset.loaded = "1";
      resolve();
    };
    link.onerror = () => {
      cleanup();
      loadedStyles.delete(key);
      link.remove();
      reject(new Error(`Failed loading stylesheet: ${href}`));
    };

    document.head.appendChild(link);
  });

  loadedStyles.set(key, promise);
  return promise;
}

export async function enhanceArticleDom(
  container: HTMLElement,
  options: { isDark: boolean },
): Promise<() => void> {
  const cdn = getCdnConfig();
  const cleanups: Array<() => void> = [];

  const codeBlocks = Array.from(
    container.querySelectorAll<HTMLElement>("pre code:not(.language-mermaid)"),
  );
  const mathBlocks = Array.from(
    container.querySelectorAll<HTMLElement>(".cb-math-block, .cb-math-inline"),
  );
  const mermaidNodes = Array.from(
    container.querySelectorAll<HTMLElement>("pre.mermaid, pre code.language-mermaid"),
  );
  const images = Array.from(container.querySelectorAll<HTMLImageElement>("img"));

  const tasks: Promise<void>[] = [];

  if (codeBlocks.length > 0) {
    // Attach lightweight copy buttons immediately (works even if CDN highlight.js fails).
    for (const el of codeBlocks) {
      const pre = el.parentElement;
      if (!pre || pre.tagName !== "PRE" || pre.querySelector(".cb-code-copy")) continue;
      pre.classList.add("cb-code-pre");
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "cb-code-copy";
      btn.textContent = "复制";
      btn.setAttribute("aria-label", "复制代码");
      let resetTimer: number | null = null;
      const onClick = async () => {
        try {
          await navigator.clipboard.writeText(el.textContent ?? "");
          btn.textContent = "已复制";
          btn.classList.add("is-copied");
          if (resetTimer !== null) window.clearTimeout(resetTimer);
          resetTimer = window.setTimeout(() => {
            btn.textContent = "复制";
            btn.classList.remove("is-copied");
          }, 1800);
        } catch {
          // Ignore clipboard denial
        }
      };
      btn.addEventListener("click", onClick);
      pre.appendChild(btn);
      cleanups.push(() => {
        if (resetTimer !== null) window.clearTimeout(resetTimer);
        btn.removeEventListener("click", onClick);
        btn.remove();
      });
    }

    tasks.push(
      Promise.all([
        loadStyleOnce(
          options.isDark ? cdn.hljsCssDark : cdn.hljsCssLight,
          "cb-hljs-theme",
          cdn.timeoutMs,
        ),
        loadScriptOnce(cdn.hljsScript, cdn.timeoutMs),
      ])
        .then(() => {
          if (!window.hljs) return;
          for (const el of codeBlocks) {
            if (!el.isConnected) continue;
            el.removeAttribute("data-highlighted");
            window.hljs.highlightElement(el);
          }
        })
        .catch(() => {
          // Silent degradation to plain <pre><code>
        }),
    );
  }

  if (mathBlocks.length > 0) {
    tasks.push(
      Promise.all([
        loadStyleOnce(cdn.katexCss, "cb-katex-css", cdn.timeoutMs),
        loadScriptOnce(cdn.katexScript, cdn.timeoutMs),
      ])
        .then(() => {
          if (!window.katex) return;
          for (const el of mathBlocks) {
            if (!el.isConnected) continue;
            const tex = el.dataset.math;
            if (!tex) continue;
            const displayMode = el.classList.contains("cb-math-block");
            window.katex.render(tex, el, { displayMode, throwOnError: false });
          }
        })
        .catch(() => {
          // Silent degradation to plain-text $...$ / $$...$$
        }),
    );
  }

  if (mermaidNodes.length > 0) {
    tasks.push(
      loadScriptOnce(cdn.mermaidScript, cdn.timeoutMs)
        .then(async () => {
          if (!window.mermaid) return;
          const nodesToRun: HTMLElement[] = [];
          for (const node of mermaidNodes) {
            if (!node.isConnected) continue;
            if (node.tagName === "CODE" && node.parentElement?.tagName === "PRE") {
              const pre = node.parentElement;
              pre.classList.add("mermaid");
              pre.textContent = node.textContent ?? "";
              nodesToRun.push(pre);
            } else {
              nodesToRun.push(node);
            }
          }
          if (!nodesToRun.length) return;
          window.mermaid.initialize({
            startOnLoad: false,
            theme: options.isDark ? "dark" : "default",
            securityLevel: "strict",
          });
          await window.mermaid.run({ nodes: nodesToRun });
        })
        .catch(() => {
          // Silent degradation to raw mermaid source text
        }),
    );
  }

  if (images.length > 0) {
    tasks.push(
      loadScriptOnce(cdn.mediumZoomScript, cdn.timeoutMs)
        .then(() => {
          if (!window.mediumZoom) return;
          const connected = images.filter((img) => img.isConnected);
          if (!connected.length) return;
          const zoom = window.mediumZoom(connected, {
            margin: 24,
            background: options.isDark ? "rgba(9, 9, 11, 0.9)" : "rgba(255, 255, 255, 0.9)",
          });
          cleanups.push(() => zoom.detach());
        })
        .catch(() => {
          // Silent degradation to regular <img>
        }),
    );
  }

  await Promise.allSettled(tasks);
  return () => {
    for (const fn of cleanups) {
      try {
        fn();
      } catch {
        // Ignore cleanup errors
      }
    }
  };
}

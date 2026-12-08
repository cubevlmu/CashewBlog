import { ref } from "vue";
import type { BootstrapDto } from "../api/types";
import { publicApi, PublicApiError } from "./api";
import { materialPalette, type MaterialPalette } from "../theme-colors";

export interface TocHeading {
  id: string;
  text: string;
  level: number;
}

export interface BannerContext {
  title: string;
  subtitle?: string;
  date?: string;
}

export const bootstrap = ref<BootstrapDto | null>(null);
export const bootstrapLoading = ref(false);
export const bootstrapError = ref<string | null>(null);
export const activeToc = ref<TocHeading[]>([]);
export const activeHeadingId = ref<string>("");
export const bannerContext = ref<BannerContext>({ title: "" });
export const customLayoutOverride = ref<"default" | "wide" | "fullWidth" | null>(null);
export const navProgress = ref(false);

export const publicToastOpen = ref(false);
export const publicToastMessage = ref("");

const THEME_KEY = "cashew-public-theme";
const ANNOUNCEMENT_DISMISSED_KEY = "cashew-announcement-dismissed";
export const publicDark = ref(false);
export const announcementDismissed = ref(false);

let umamiInjected = false;

let applyThemeCallback:
  | ((
      isDark: boolean,
      colors: {
        light: MaterialPalette;
        dark: MaterialPalette;
      },
    ) => void)
  | null = null;

export function showPublicToast(message: string) {
  publicToastMessage.value = message;
  publicToastOpen.value = true;
}

export function setBannerContext(ctx: BannerContext) {
  bannerContext.value = ctx;
}

export function clearBannerContext() {
  bannerContext.value = { title: "" };
  customLayoutOverride.value = null;
}

export function registerPublicThemeApplier(
  cb: (
    isDark: boolean,
    colors: {
      light: MaterialPalette;
      dark: MaterialPalette;
    },
  ) => void,
) {
  applyThemeCallback = cb;
  syncPublicTheme();
}

export function resolveInitialDark(defaultMode: "light" | "dark" | "system" = "system"): boolean {
  try {
    const saved = localStorage.getItem(THEME_KEY);
    if (saved === "dark") return true;
    if (saved === "light") return false;
  } catch {
    // Ignore storage access errors
  }
  if (defaultMode === "dark") return true;
  if (defaultMode === "light") return false;
  return typeof window !== "undefined" && window.matchMedia("(prefers-color-scheme: dark)").matches;
}

export function syncPublicTheme() {
  const appearance = bootstrap.value?.settings.appearance;
  const hue = appearance?.themeHue ?? 315;
  const style = appearance?.themeStyle ?? "tonalSpot";
  const spec = appearance?.themeSpec ?? "2025";
  const light = materialPalette(hue, style, spec, false);
  const dark = materialPalette(hue, style, spec, true);

  document.documentElement.classList.toggle("public-dark", publicDark.value);
  const active = publicDark.value ? dark : light;
  const rootStyle = document.documentElement.style;
  rootStyle.setProperty("--md-sys-color-primary", active.primary);
  rootStyle.setProperty("--md-sys-color-on-primary", active.onPrimary);
  rootStyle.setProperty("--md-sys-color-primary-container", active.primaryContainer);
  rootStyle.setProperty("--md-sys-color-on-primary-container", active.onPrimaryContainer);
  rootStyle.setProperty("--md-sys-color-secondary", active.secondary);
  rootStyle.setProperty("--md-sys-color-surface", active.surfaceContainerLowest);
  rootStyle.setProperty("--md-sys-color-surface-low", active.surfaceContainerLow);
  rootStyle.setProperty("--md-sys-color-surface-container", active.surface);
  rootStyle.setProperty("--md-sys-color-surface-high", active.surfaceContainerHigh);
  rootStyle.setProperty("--md-sys-color-on-surface", active.onSurface);
  rootStyle.setProperty("--md-sys-color-on-surface-variant", active.onSurfaceVariant);
  rootStyle.setProperty("--md-sys-color-outline", active.outline);
  rootStyle.setProperty("--cb-primary", active.primary);
  rootStyle.setProperty("--cb-primary-soft", active.primaryContainer);

  applyThemeCallback?.(publicDark.value, { light, dark });
}

export function togglePublicTheme() {
  publicDark.value = !publicDark.value;
  try {
    localStorage.setItem(THEME_KEY, publicDark.value ? "dark" : "light");
  } catch {
    // Best effort
  }
  syncPublicTheme();
}

export function dismissAnnouncement(signature: string) {
  announcementDismissed.value = true;
  try {
    localStorage.setItem(ANNOUNCEMENT_DISMISSED_KEY, signature);
  } catch {
    // Best effort
  }
}

export async function loadBootstrap(force = false): Promise<BootstrapDto | null> {
  if (bootstrap.value && !force) return bootstrap.value;
  bootstrapLoading.value = true;
  bootstrapError.value = null;
  try {
    const data = await publicApi.getBootstrap();
    bootstrap.value = data;
    publicDark.value = resolveInitialDark(data.settings.appearance.defaultMode);
    try {
      const sig = `${data.settings.announcement.title}::${data.settings.announcement.content}`;
      announcementDismissed.value =
        data.settings.announcement.closable &&
        localStorage.getItem(ANNOUNCEMENT_DISMISSED_KEY) === sig;
    } catch {
      announcementDismissed.value = false;
    }
    syncPublicTheme();
    applySiteMeta(data);
    return data;
  } catch (err) {
    if (err instanceof PublicApiError && err.code === "setup_required") {
      window.location.assign("/setup");
      return null;
    }
    bootstrapError.value =
      err instanceof Error ? err.message : "站点配置加载失败，请稍后重试。";
    return null;
  } finally {
    bootstrapLoading.value = false;
  }
}

export function setPageDescription(description: string | null | undefined) {
  if (typeof document === "undefined") return;
  const fallback = bootstrap.value?.settings.seo.defaultDescription ?? "";
  const content = (description || fallback).trim();
  if (!content) return;
  let meta = document.querySelector<HTMLMetaElement>('meta[name="description"]');
  if (!meta) {
    meta = document.createElement("meta");
    meta.name = "description";
    document.head.appendChild(meta);
  }
  meta.content = content;
}

function applySiteMeta(data: BootstrapDto) {
  if (typeof document === "undefined") return;
  const { general, seo, analytics } = data.settings;
  if (general.language) document.documentElement.lang = general.language;
  if (general.favicon) {
    let icon = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
    if (!icon) {
      icon = document.createElement("link");
      icon.rel = "icon";
      document.head.appendChild(icon);
    }
    icon.href = general.favicon;
  }
  if (seo.defaultDescription) {
    setPageDescription(seo.defaultDescription);
  }
  if (seo.keywords?.length) {
    let kw = document.querySelector<HTMLMetaElement>('meta[name="keywords"]');
    if (!kw) {
      kw = document.createElement("meta");
      kw.name = "keywords";
      document.head.appendChild(kw);
    }
    kw.content = seo.keywords.join(", ");
  }
  if (!umamiInjected && analytics.umami.enable && analytics.umami.scriptUrl && analytics.umami.websiteId) {
    umamiInjected = true;
    const script = document.createElement("script");
    script.async = true;
    script.defer = true;
    script.src = analytics.umami.scriptUrl;
    script.dataset.websiteId = analytics.umami.websiteId;
    document.head.appendChild(script);
  }
}

export function formatPublicDate(iso: string | null | undefined, timeZone?: string): string {
  if (!iso) return "—";
  try {
    return new Intl.DateTimeFormat("zh-CN", {
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      timeZone: timeZone || bootstrap.value?.settings.general.timezone || undefined,
    }).format(new Date(iso));
  } catch {
    return iso.slice(0, 10);
  }
}

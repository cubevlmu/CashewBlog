import { ref } from "vue";
import type { BootstrapDto } from "../api/types";
import { publicApi, PublicApiError } from "./api";
import { themeSwatches } from "../theme-colors";

export interface TocHeading {
  id: string;
  text: string;
  level: number;
}

export const bootstrap = ref<BootstrapDto | null>(null);
export const bootstrapLoading = ref(false);
export const bootstrapError = ref<string | null>(null);
export const activeToc = ref<TocHeading[]>([]);

const THEME_KEY = "cashew-public-theme";
export const publicDark = ref(false);

let applyThemeCallback: ((isDark: boolean, colors: { lightPrimary: string; darkPrimary: string; lightSecondary: string; darkSecondary: string }) => void) | null = null;

export function registerPublicThemeApplier(
  cb: (isDark: boolean, colors: { lightPrimary: string; darkPrimary: string; lightSecondary: string; darkSecondary: string }) => void,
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
  const light = themeSwatches(hue, style, spec, false);
  const dark = themeSwatches(hue, style, spec, true);

  document.documentElement.classList.toggle("public-dark", publicDark.value);
  applyThemeCallback?.(publicDark.value, {
    lightPrimary: light.primary,
    darkPrimary: dark.primary,
    lightSecondary: light.secondary,
    darkSecondary: dark.secondary,
  });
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

export async function loadBootstrap(force = false): Promise<BootstrapDto | null> {
  if (bootstrap.value && !force) return bootstrap.value;
  bootstrapLoading.value = true;
  bootstrapError.value = null;
  try {
    const data = await publicApi.getBootstrap();
    bootstrap.value = data;
    publicDark.value = resolveInitialDark(data.settings.appearance.defaultMode);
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

function applySiteMeta(data: BootstrapDto) {
  if (typeof document === "undefined") return;
  const { general } = data.settings;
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

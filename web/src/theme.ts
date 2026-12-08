import { ref } from "vue";

export const dark = ref(localStorage.getItem("cashew-admin-theme") === "dark");

let themeListener: ((isDark: boolean) => void) | null = null;

export function bindThemeSync(listener: (isDark: boolean) => void): void {
  themeListener = listener;
  listener(dark.value);
}

function apply(isDark: boolean) {
  document.documentElement.classList.toggle("admin-dark", isDark);
  themeListener?.(isDark);
}

apply(dark.value);

export function toggleTheme() {
  dark.value = !dark.value;
  apply(dark.value);
  localStorage.setItem("cashew-admin-theme", dark.value ? "dark" : "light");
}

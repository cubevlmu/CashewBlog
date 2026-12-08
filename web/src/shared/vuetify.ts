import "vuetify/styles";
import { createVuetify, type ThemeDefinition } from "vuetify";
import { md3 } from "vuetify/blueprints";
import { aliases, mdi } from "vuetify/iconsets/mdi-svg";
import { materialPalette, type ThemeSpec, type ThemeStyle } from "../theme-colors";

export interface AppVuetifyOptions {
  defaultTheme?: "light" | "dark";
  hue?: number;
  style?: ThemeStyle;
  spec?: ThemeSpec;
  primaryLight?: string;
  primaryDark?: string;
  secondaryLight?: string;
  secondaryDark?: string;
}

export function createAppVuetify(options: AppVuetifyOptions = {}) {
  const hue = options.hue ?? 315;
  const style = options.style ?? "tonalSpot";
  const spec = options.spec ?? "2025";
  const m3Light = materialPalette(hue, style, spec, false);
  const m3Dark = materialPalette(hue, style, spec, true);

  const light: ThemeDefinition = {
    dark: false,
    colors: {
      primary: options.primaryLight ?? m3Light.primary,
      secondary: options.secondaryLight ?? m3Light.secondary,
      tertiary: m3Light.tertiary,
      background: "#f8fafc",
      "on-background": "#0f172a",
      surface: "#ffffff",
      "on-surface": "#0f172a",
      "surface-light": "#f1f5f9",
      "on-surface-light": "#0f172a",
      "surface-variant": "#e2e8f0",
      "on-surface-variant": "#1e293b",
      "inverse-surface": "#1e293b",
      "on-inverse-surface": "#f8fafc",
      error: "#dc2626",
      info: "#0284c7",
      success: "#16a34a",
      warning: "#d97706",
    },
  };

  const dark: ThemeDefinition = {
    dark: true,
    colors: {
      primary: options.primaryDark ?? m3Dark.primary,
      secondary: options.secondaryDark ?? m3Dark.secondary,
      tertiary: m3Dark.tertiary,
      background: "#121316",
      "on-background": "#f1f5f9",
      surface: "#1b1c20",
      "on-surface": "#f1f5f9",
      "surface-light": "#22242a",
      "on-surface-light": "#f1f5f9",
      "surface-variant": "#2b2d34",
      "on-surface-variant": "#e2e8f0",
      "inverse-surface": "#e2e8f0",
      "on-inverse-surface": "#0f172a",
      error: "#f87171",
      info: "#38bdf8",
      success: "#4ade80",
      warning: "#fbbf24",
    },
  };

  return createVuetify({
    blueprint: md3,
    icons: {
      defaultSet: "mdi",
      aliases,
      sets: { mdi },
    },
    theme: {
      defaultTheme: options.defaultTheme ?? "light",
      themes: { light, dark },
    },
    defaults: {
      VCard: {
        rounded: "lg",
      },
      VSheet: {
        rounded: "lg",
      },
      VAlert: {
        rounded: "lg",
      },
      VChip: {
        rounded: "lg",
      },
      VBtn: {
        color: undefined,
        rounded: "lg",
      },
      VTab: {
        rounded: "0",
      },
      VListItem: {
        rounded: "lg",
      },
      VAvatar: {
        rounded: "lg",
      },
      VTextField: {
        density: "comfortable",
        hideDetails: "auto",
        rounded: "lg",
      },
      VTextarea: {
        density: "comfortable",
        hideDetails: "auto",
        rounded: "lg",
      },
      VSelect: {
        density: "comfortable",
        hideDetails: "auto",
        rounded: "lg",
      },
      VCombobox: {
        density: "comfortable",
        hideDetails: "auto",
        rounded: "lg",
      },
      VAutocomplete: {
        density: "comfortable",
        hideDetails: "auto",
        rounded: "lg",
      },
      VSwitch: {
        color: "primary",
        hideDetails: "auto",
      },
      VCheckbox: {
        color: "primary",
        hideDetails: "auto",
      },
      VDialog: {
        maxWidth: 640,
      },
      VSnackbar: {
        color: "inverse-surface",
        rounded: "lg",
      },
    },
  });
}

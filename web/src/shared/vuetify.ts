import "vuetify/styles";
import { createVuetify, type ThemeDefinition } from "vuetify";
import { aliases, mdi } from "vuetify/iconsets/mdi-svg";

export interface AppVuetifyOptions {
  defaultTheme?: "light" | "dark";
  primaryLight?: string;
  primaryDark?: string;
  secondaryLight?: string;
  secondaryDark?: string;
}

export function createAppVuetify(options: AppVuetifyOptions = {}) {
  const light: ThemeDefinition = {
    dark: false,
    colors: {
      primary: options.primaryLight ?? "#ea580c",
      secondary: options.secondaryLight ?? "#64748b",
      background: "#f8fafc",
      surface: "#ffffff",
      "surface-variant": "#f1f5f9",
      error: "#dc2626",
      info: "#0284c7",
      success: "#16a34a",
      warning: "#d97706",
    },
  };

  const dark: ThemeDefinition = {
    dark: true,
    colors: {
      primary: options.primaryDark ?? "#fb923c",
      secondary: options.secondaryDark ?? "#94a3b8",
      background: "#09090b",
      surface: "#18181b",
      "surface-variant": "#27272a",
      error: "#f87171",
      info: "#38bdf8",
      success: "#4ade80",
      warning: "#fbbf24",
    },
  };

  return createVuetify({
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
      VBtn: {
        variant: "flat",
      },
      VTextField: {
        variant: "outlined",
        density: "comfortable",
        hideDetails: "auto",
      },
      VTextarea: {
        variant: "outlined",
        density: "comfortable",
        hideDetails: "auto",
      },
      VSelect: {
        variant: "outlined",
        density: "comfortable",
        hideDetails: "auto",
      },
      VCombobox: {
        variant: "outlined",
        density: "comfortable",
        hideDetails: "auto",
      },
      VAutocomplete: {
        variant: "outlined",
        density: "comfortable",
        hideDetails: "auto",
      },
      VCard: {
        elevation: 0,
        border: true,
      },
    },
  });
}

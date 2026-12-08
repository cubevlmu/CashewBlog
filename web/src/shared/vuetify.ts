import "vuetify/styles";
import { createVuetify, type ThemeDefinition } from "vuetify";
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
      "on-primary": m3Light.onPrimary,
      "primary-container": m3Light.primaryContainer,
      "on-primary-container": m3Light.onPrimaryContainer,
      secondary: options.secondaryLight ?? m3Light.secondary,
      "secondary-container": m3Light.secondaryContainer,
      "on-secondary-container": m3Light.onSecondaryContainer,
      tertiary: m3Light.tertiary,
      background: m3Light.surfaceContainerLow,
      surface: m3Light.surfaceContainerLowest,
      "surface-light": m3Light.surface,
      "surface-variant": m3Light.surfaceContainerHigh,
      "on-surface": m3Light.onSurface,
      "on-surface-variant": m3Light.onSurfaceVariant,
      error: "#ba1a1a",
      info: "#0284c7",
      success: "#146c2e",
      warning: "#9a5b00",
    },
  };

  const dark: ThemeDefinition = {
    dark: true,
    colors: {
      primary: options.primaryDark ?? m3Dark.primary,
      "on-primary": m3Dark.onPrimary,
      "primary-container": m3Dark.primaryContainer,
      "on-primary-container": m3Dark.onPrimaryContainer,
      secondary: options.secondaryDark ?? m3Dark.secondary,
      "secondary-container": m3Dark.secondaryContainer,
      "on-secondary-container": m3Dark.onSecondaryContainer,
      tertiary: m3Dark.tertiary,
      background: m3Dark.background,
      surface: m3Dark.surfaceContainerLow,
      "surface-light": m3Dark.surface,
      "surface-variant": m3Dark.surfaceContainerHigh,
      "on-surface": m3Dark.onSurface,
      "on-surface-variant": m3Dark.onSurfaceVariant,
      error: "#ffb4ab",
      info: "#38bdf8",
      success: "#6dd58c",
      warning: "#ffb951",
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
      VCard: {
        rounded: "xl",
        elevation: 0,
        border: true,
      },
      VBtn: {
        variant: "flat",
        rounded: "pill",
      },
      VChip: {
        rounded: "lg",
      },
      VNavigationDrawer: {
        elevation: 0,
      },
      VTextField: {
        variant: "outlined",
        rounded: "lg",
        density: "comfortable",
        hideDetails: "auto",
        color: "primary",
      },
      VTextarea: {
        variant: "outlined",
        rounded: "lg",
        density: "comfortable",
        hideDetails: "auto",
        color: "primary",
      },
      VSelect: {
        variant: "outlined",
        rounded: "lg",
        density: "comfortable",
        hideDetails: "auto",
        color: "primary",
      },
      VCombobox: {
        variant: "outlined",
        rounded: "lg",
        density: "comfortable",
        hideDetails: "auto",
        color: "primary",
      },
      VAutocomplete: {
        variant: "outlined",
        rounded: "lg",
        density: "comfortable",
        hideDetails: "auto",
        color: "primary",
      },
      VSwitch: {
        color: "primary",
        hideDetails: "auto",
        inset: true,
      },
      VCheckbox: {
        color: "primary",
        hideDetails: "auto",
      },
      VAlert: {
        rounded: "xl",
      },
      VDialog: {
        maxWidth: 640,
      },
    },
  });
}

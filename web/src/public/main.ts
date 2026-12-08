import { createApp } from "vue";
import "github-markdown-css/github-markdown-light.css";
import "../utilities.css";
import "./markdown.css";
import PublicApp from "./PublicApp.vue";
import { router } from "./router";
import { createAppVuetify } from "../shared/vuetify";
import { publicDark, registerPublicThemeApplier, resolveInitialDark } from "./state";

publicDark.value = resolveInitialDark("system");

const vuetify = createAppVuetify({
  defaultTheme: publicDark.value ? "dark" : "light",
});

registerPublicThemeApplier((isDark, { light, dark }) => {
  Object.assign(vuetify.theme.themes.value.light.colors, {
    primary: light.primary,
    "on-primary": light.onPrimary,
    "primary-container": light.primaryContainer,
    "on-primary-container": light.onPrimaryContainer,
    secondary: light.secondary,
    "secondary-container": light.secondaryContainer,
    "on-secondary-container": light.onSecondaryContainer,
    tertiary: light.tertiary,
    background: light.surfaceContainerLow,
    surface: light.surfaceContainerLowest,
    "surface-light": light.surface,
    "surface-variant": light.surfaceContainerHigh,
    "on-surface": light.onSurface,
    "on-surface-variant": light.onSurfaceVariant,
  });
  Object.assign(vuetify.theme.themes.value.dark.colors, {
    primary: dark.primary,
    "on-primary": dark.onPrimary,
    "primary-container": dark.primaryContainer,
    "on-primary-container": dark.onPrimaryContainer,
    secondary: dark.secondary,
    "secondary-container": dark.secondaryContainer,
    "on-secondary-container": dark.onSecondaryContainer,
    tertiary: dark.tertiary,
    background: dark.background,
    surface: dark.surfaceContainerLow,
    "surface-light": dark.surface,
    "surface-variant": dark.surfaceContainerHigh,
    "on-surface": dark.onSurface,
    "on-surface-variant": dark.onSurfaceVariant,
  });
  vuetify.theme.global.name.value = isDark ? "dark" : "light";
});

const app = createApp(PublicApp);
app.use(vuetify);
app.use(router).mount("#app");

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
    secondary: light.secondary,
    tertiary: light.tertiary,
  });
  Object.assign(vuetify.theme.themes.value.dark.colors, {
    primary: dark.primary,
    secondary: dark.secondary,
    tertiary: dark.tertiary,
  });
  vuetify.theme.global.name.value = isDark ? "dark" : "light";
});

const app = createApp(PublicApp);
app.use(vuetify);
app.use(router).mount("#app");

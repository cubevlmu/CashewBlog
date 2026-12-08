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

registerPublicThemeApplier((isDark, colors) => {
  vuetify.theme.themes.value.light.colors.primary = colors.lightPrimary;
  vuetify.theme.themes.value.light.colors.secondary = colors.lightSecondary;
  vuetify.theme.themes.value.dark.colors.primary = colors.darkPrimary;
  vuetify.theme.themes.value.dark.colors.secondary = colors.darkSecondary;
  vuetify.theme.global.name.value = isDark ? "dark" : "light";
});

const app = createApp(PublicApp);
app.use(vuetify);
app.use(router).mount("#app");

import { createApp } from "vue";
import "./utilities.css";
import App from "./App.vue";
import Field from "./components/Field.vue";
import { router } from "./router";
import { goToEntrance } from "./entrance";
import { onUnauthorized } from "./api/http";
import { session } from "./state";
import { createAppVuetify } from "./shared/vuetify";
import { bindThemeSync, dark } from "./theme";

const vuetify = createAppVuetify({
  defaultTheme: dark.value ? "dark" : "light",
});

bindThemeSync((isDark) => {
  vuetify.theme.global.name.value = isDark ? "dark" : "light";
});

const app = createApp(App);
app.use(vuetify);
app.component("Field", Field);

onUnauthorized(() => {
  session.value = { authenticated: false, name: null, expiresAt: null };
  goToEntrance(router.currentRoute.value.fullPath);
});

app.use(router).mount("#app");

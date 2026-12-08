<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useDisplay } from "vuetify";
import AdminNavigation from "./components/AdminNavigation.vue";
import CacheManagementDialog from "./components/CacheManagementDialog.vue";
import ConfirmDialogHost from "./shared/ConfirmDialogHost.vue";
import {
  navigationTrail,
  pageDescription,
  pageIcon,
  pageTitle,
} from "./navigation";
import { dark, toggleTheme } from "./theme";
import { router } from "./router";
import { goToEntrance } from "./entrance";
import { http } from "./api/http";
import { attempt, failure, session } from "./state";
import { initializeCache } from "./browser-cache";
import {
  mdiCogOutline,
  mdiDatabaseOutline,
  mdiMenu,
  mdiOpenInNew,
  mdiPlus,
  mdiWeatherNight,
  mdiWeatherSunny,
} from "./shared/icons";

const route = useRoute();
const { mdAndDown } = useDisplay();
const isMobile = computed(() => mdAndDown.value);
const drawer = ref(
  typeof window !== "undefined" && window.matchMedia("(max-width: 1023px)").matches
    ? false
    : localStorage.getItem("cashew-admin-collapsed") !== "true",
);

watch(isMobile, (mobile) => {
  drawer.value = !mobile;
});

watch(drawer, (value) => {
  if (!isMobile.value) {
    localStorage.setItem("cashew-admin-collapsed", String(!value));
  }
});

const showMenu = computed(
  () =>
    session.value?.authenticated &&
    !["/setup", "/admin/setup"].includes(route.path),
);
const trail = computed(() =>
  navigationTrail(route.path).map((item) => ({
    title: item.label,
    to: item.to,
    disabled: !item.to,
  })),
);
const title = computed(() => pageTitle(route.path));
const icon = computed(() => pageIcon(route.path));
const description = computed(() => pageDescription(route.path));
const cacheDialog = ref(false);

function routeTransitionKey(r: { path: string; matched: { path: string }[] }): string {
  const matched = r.matched[0]?.path;
  if (matched === "/admin/posts/:id" || matched === "/admin/pages/:id") {
    return matched;
  }
  return r.path;
}

onMounted(() => {
  void initializeCache();
});

onBeforeUnmount(() => {
  // Handled by Vuetify display composable
});

async function navigate(path: string) {
  if (isMobile.value) drawer.value = false;
  await router.push(path);
}

async function logout() {
  await attempt(async () => {
    await http.post("/api/admin/logout");
    session.value = null;
    goToEntrance();
  });
}
</script>

<template>
  <v-app>
    <ConfirmDialogHost />
    <CacheManagementDialog v-model:visible="cacheDialog" />

    <template v-if="showMenu">
      <v-navigation-drawer
        v-model="drawer"
        :temporary="isMobile"
        :permanent="!isMobile"
        width="268"
        color="surface-light"
        border="e"
      >
        <AdminNavigation :collapsed="false" @navigate="navigate" @logout="logout" />
      </v-navigation-drawer>

      <v-app-bar flat border="b" height="64" color="surface">
        <template #prepend>
          <v-btn
            :icon="mdiMenu"
            variant="text"
            aria-label="展开或收起侧边栏"
            title="展开或收起侧边栏"
            @click="drawer = !drawer"
          />
          <v-avatar color="primary" variant="tonal" size="32" rounded="lg" class="ml-1 mr-2">
            <v-icon :icon="icon" size="18" />
          </v-avatar>
          <span class="text-subtitle-2 font-weight-bold">{{ title }}</span>
        </template>

        <template #append>
          <v-btn
            href="/"
            target="_blank"
            rel="noopener"
            variant="text"
            size="small"
            :prepend-icon="mdiOpenInNew"
            class="mr-1"
          >
            访问站点
          </v-btn>
          <v-btn
            :icon="dark ? mdiWeatherSunny : mdiWeatherNight"
            variant="text"
            aria-label="切换后台明暗模式"
            title="切换后台明暗模式"
            @click="toggleTheme"
          />
          <v-btn
            :icon="mdiCogOutline"
            variant="text"
            aria-label="站点设置"
            title="站点设置"
            @click="navigate('/admin/settings/general')"
          />
          <v-btn
            :icon="mdiDatabaseOutline"
            variant="text"
            aria-label="浏览器缓存管理"
            title="浏览器缓存管理"
            @click="cacheDialog = true"
          />
        </template>
      </v-app-bar>

      <v-main>
        <v-container fluid class="cb-container px-4 py-6 px-sm-7">
          <header
            v-if="!route.meta.bare"
            class="d-flex flex-wrap align-end justify-space-between ga-4 mb-6"
          >
            <div>
              <v-breadcrumbs :items="trail" class="pa-0 mb-1 text-caption" />
              <h1 class="text-h5 text-sm-h4 font-weight-bold">{{ title }}</h1>
              <p class="mt-2 mb-0 text-body-2 cb-muted">{{ description }}</p>
            </div>
            <v-btn
              v-if="route.path === '/admin'"
              color="primary"
              :prepend-icon="mdiPlus"
              @click="navigate('/admin/posts/new')"
            >
              写文章
            </v-btn>
          </header>

          <v-alert
            v-if="failure"
            type="error"
            variant="tonal"
            closable
            class="mb-4"
            @click:close="failure = ''"
          >
            <div style="white-space: pre-line">{{ failure }}</div>
          </v-alert>

          <RouterView v-slot="{ Component, route: r }">
            <Transition name="cb-route" mode="out-in">
              <div v-if="Component" :key="routeTransitionKey(r)" class="cb-route-frame">
                <component :is="Component" />
              </div>
            </Transition>
          </RouterView>
        </v-container>
      </v-main>
    </template>

    <RouterView v-else-if="route.meta.login" />

    <v-main v-else>
      <div class="d-flex align-center justify-center fill-height pa-4 pa-sm-8" style="min-height: 100dvh">
        <div style="width: 100%; max-width: 52rem">
          <v-alert
            v-if="failure"
            type="error"
            variant="tonal"
            closable
            class="mb-4"
            @click:close="failure = ''"
          >
            <div style="white-space: pre-line">{{ failure }}</div>
          </v-alert>
          <RouterView v-slot="{ Component, route: r }">
            <Transition name="cb-route" mode="out-in">
              <div v-if="Component" :key="routeTransitionKey(r)" class="cb-route-frame">
                <component :is="Component" />
              </div>
            </Transition>
          </RouterView>
        </div>
      </div>
    </v-main>
  </v-app>
</template>

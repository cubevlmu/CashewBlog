<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute } from "vue-router";
import { useDisplay } from "vuetify";
import { Icon } from "@iconify/vue";
import type { NavItem, SidebarPage } from "../api/types";
import {
  bootstrap,
  bootstrapError,
  bootstrapLoading,
  loadBootstrap,
  publicDark,
  togglePublicTheme,
} from "./state";
import SidebarWidgets from "./components/SidebarWidgets.vue";
import SearchDialog from "./components/SearchDialog.vue";
import {
  mdiChevronDown,
  mdiMagnify,
  mdiMenu,
  mdiOpenInNew,
  mdiRefresh,
  mdiWeatherNight,
  mdiWeatherSunny,
} from "../shared/icons";

const route = useRoute();
const { mdAndDown } = useDisplay();
const drawer = ref(false);
const searchOpen = ref(false);
const logoSrc = "/cashew_logo.png";

const currentPage = computed<SidebarPage>(
  () => (route.meta.sidebarPage as SidebarPage | undefined) ?? "home",
);

const isFullWidth = computed(() => route.meta.fullWidth === true);
const showSidebar = computed(
  () =>
    !isFullWidth.value &&
    route.meta.sidebar !== false &&
    bootstrap.value?.settings.sidebar.enable !== false,
);

const navItems = computed<NavItem[]>(() => {
  const configured = bootstrap.value?.settings.navigation;
  if (configured?.length) return configured;
  return [
    { id: "home", label: "首页", icon: null, type: "home", target: "", openInNewTab: false, children: [] },
    { id: "archive", label: "归档", icon: null, type: "archive", target: "", openInNewTab: false, children: [] },
    { id: "categories", label: "分类", icon: null, type: "categories", target: "", openInNewTab: false, children: [] },
    { id: "tags", label: "标签", icon: null, type: "tags", target: "", openInNewTab: false, children: [] },
    { id: "series", label: "系列", icon: null, type: "series", target: "", openInNewTab: false, children: [] },
  ];
});

function navTo(item: NavItem): string {
  switch (item.type) {
    case "home":
      return "/";
    case "archive":
      return "/archive";
    case "categories":
      return "/categories";
    case "tags":
      return "/tags";
    case "series":
      return "/series";
    case "rss":
      return "/rss.xml";
    case "page":
      return `/${item.target.replace(/^\/+/, "")}`;
    case "url":
      return item.target || "/";
  }
}

function isExternalNav(item: NavItem): boolean {
  if (item.openInNewTab || item.type === "rss") return true;
  if (item.type === "url") {
    return /^https?:\/\//i.test(item.target);
  }
  return false;
}

const bannerImage = computed(() => {
  const b = bootstrap.value?.settings.banner;
  if (!b || bootstrap.value?.settings.appearance.backgroundMode === "none") return null;
  const list = mdAndDown.value && b.mobile.length ? b.mobile : b.desktop;
  return list[0] ?? null;
});

function onKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
    event.preventDefault();
    searchOpen.value = true;
  }
}

onMounted(() => {
  void loadBootstrap();
  window.addEventListener("keydown", onKeydown);
});
onBeforeUnmount(() => {
  window.removeEventListener("keydown", onKeydown);
});
</script>

<template>
  <v-app>
    <SearchDialog v-model:visible="searchOpen" />

    <v-navigation-drawer v-model="drawer" temporary width="280">
      <div class="pa-4 d-flex align-center ga-3" style="border-bottom: 1px solid var(--cb-border)">
        <img :src="bootstrap?.settings.general.favicon || logoSrc" alt="" width="28" height="28" style="border-radius: 6px" />
        <span class="font-weight-bold cb-truncate">
          {{ bootstrap?.settings.general.siteName ?? "CashewBlog" }}
        </span>
      </div>
      <v-list nav density="compact" color="primary">
        <template v-for="item in navItems" :key="item.id">
          <v-list-group v-if="item.children.length" :value="item.id">
            <template #activator="{ props: actProps }">
              <v-list-item v-bind="actProps" :title="item.label" />
            </template>
            <v-list-item
              v-for="child in item.children"
              :key="child.id"
              :title="child.label"
              :to="isExternalNav(child) ? undefined : navTo(child)"
              :href="isExternalNav(child) ? navTo(child) : undefined"
              :target="child.openInNewTab ? '_blank' : undefined"
              @click="drawer = false"
            />
          </v-list-group>
          <v-list-item
            v-else
            :title="item.label"
            :to="isExternalNav(item) ? undefined : navTo(item)"
            :href="isExternalNav(item) ? navTo(item) : undefined"
            :target="item.openInNewTab ? '_blank' : undefined"
            @click="drawer = false"
          />
        </template>
      </v-list>
    </v-navigation-drawer>

    <v-app-bar flat border="b" height="64">
      <v-container class="d-flex align-center justify-space-between py-0" style="max-width: 1280px">
        <div class="d-flex align-center ga-2" style="min-width: 0">
          <v-btn
            :icon="mdiMenu"
            variant="text"
            class="d-md-none"
            aria-label="打开导航菜单"
            @click="drawer = !drawer"
          />
          <RouterLink to="/" class="d-flex align-center ga-2 cb-link-plain" style="min-width: 0">
            <img
              :src="bootstrap?.settings.general.favicon || logoSrc"
              alt=""
              width="28"
              height="28"
              style="border-radius: 6px; object-fit: cover; flex-shrink: 0"
            />
            <span class="text-subtitle-1 font-weight-bold cb-truncate">
              {{ bootstrap?.settings.general.siteName ?? "CashewBlog" }}
            </span>
          </RouterLink>
        </div>

        <nav class="d-none d-md-flex align-center ga-1" aria-label="主导航">
          <template v-for="item in navItems" :key="item.id">
            <v-menu v-if="item.children.length" open-on-hover>
              <template #activator="{ props: menuProps }">
                <v-btn v-bind="menuProps" variant="text" color="secondary" :append-icon="mdiChevronDown">
                  <Icon v-if="item.icon" :icon="item.icon" width="16" height="16" class="mr-1" />
                  {{ item.label }}
                </v-btn>
              </template>
              <v-list density="compact" min-width="160">
                <v-list-item
                  v-for="child in item.children"
                  :key="child.id"
                  :to="isExternalNav(child) ? undefined : navTo(child)"
                  :href="isExternalNav(child) ? navTo(child) : undefined"
                  :target="child.openInNewTab ? '_blank' : undefined"
                >
                  <template #prepend>
                    <Icon v-if="child.icon" :icon="child.icon" width="16" height="16" class="mr-2" />
                  </template>
                  <v-list-item-title>{{ child.label }}</v-list-item-title>
                </v-list-item>
              </v-list>
            </v-menu>

            <v-btn
              v-else-if="isExternalNav(item)"
              :href="navTo(item)"
              :target="item.openInNewTab ? '_blank' : undefined"
              :rel="item.openInNewTab ? 'noopener' : undefined"
              variant="text"
              color="secondary"
              :append-icon="mdiOpenInNew"
            >
              {{ item.label }}
            </v-btn>

            <v-btn v-else :to="navTo(item)" variant="text" color="secondary">
              <Icon v-if="item.icon" :icon="item.icon" width="16" height="16" class="mr-1" />
              {{ item.label }}
            </v-btn>
          </template>
        </nav>

        <div class="d-flex align-center ga-1">
          <v-btn
            :icon="mdiMagnify"
            variant="text"
            color="secondary"
            aria-label="搜索文章"
            title="搜索 (Ctrl+K)"
            @click="searchOpen = true"
          />
          <v-btn
            v-if="bootstrap?.settings.appearance.allowModeSwitch !== false"
            :icon="publicDark ? mdiWeatherSunny : mdiWeatherNight"
            variant="text"
            color="secondary"
            aria-label="切换明暗主题"
            title="切换明暗主题"
            @click="togglePublicTheme"
          />
        </div>
      </v-container>
    </v-app-bar>

    <v-main>
      <div
        v-if="route.meta.showHero && bootstrap && (bannerImage || bootstrap.settings.banner.homeText.enable)"
        class="home-hero"
        :style="bannerImage ? { backgroundImage: `url(${bannerImage})` } : undefined"
      >
        <div class="home-hero-scrim" />
        <v-container class="position-relative py-10 py-md-14 text-center" style="max-width: 1280px; z-index: 1">
          <h1 class="text-h4 text-md-h3 font-weight-bold text-white ma-0">
            {{ bootstrap.settings.banner.homeText.title || bootstrap.settings.general.siteName }}
          </h1>
          <p
            v-if="bootstrap.settings.banner.homeText.subtitles[0] || bootstrap.settings.general.subtitle"
            class="ma-0 mt-3 text-subtitle-1 text-white"
            style="opacity: 0.9"
          >
            {{ bootstrap.settings.banner.homeText.subtitles[0] || bootstrap.settings.general.subtitle }}
          </p>
        </v-container>
      </div>

      <v-container
        class="py-6"
        :fluid="isFullWidth"
        :style="isFullWidth ? undefined : 'max-width: 1280px'"
      >
        <v-alert
          v-if="bootstrapError"
          type="error"
          variant="tonal"
          class="mb-4"
        >
          <div class="d-flex flex-wrap align-center justify-space-between ga-2">
            <span>{{ bootstrapError }}</span>
            <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" :loading="bootstrapLoading" @click="loadBootstrap(true)">
              重试
            </v-btn>
          </div>
        </v-alert>

        <v-row v-if="showSidebar">
          <v-col cols="12" lg="8" xl="9">
            <RouterView :key="route.fullPath" />
          </v-col>
          <v-col cols="12" lg="4" xl="3">
            <SidebarWidgets :page="currentPage" />
          </v-col>
        </v-row>

        <RouterView v-else :key="route.fullPath" />
      </v-container>
    </v-main>

    <v-footer border="t" class="py-5 text-center justify-center">
      <v-container style="max-width: 1280px">
        <div
          v-if="bootstrap?.settings.footer.html"
          class="mb-2 text-body-2"
          v-html="bootstrap.settings.footer.html"
        />
        <div class="text-caption cb-muted">
          © {{ new Date().getFullYear() }} {{ bootstrap?.settings.general.siteName ?? "CashewBlog" }} · Powered by CashewBlog
        </div>
      </v-container>
    </v-footer>
  </v-app>
</template>

<style scoped>
.home-hero {
  position: relative;
  background-color: #3f3f46;
  background-size: cover;
  background-position: center;
  overflow: hidden;
}
.home-hero-scrim {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, rgba(15, 23, 42, 0.68), rgba(24, 24, 27, 0.55));
}
</style>

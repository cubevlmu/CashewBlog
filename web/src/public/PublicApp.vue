<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { Icon } from "@iconify/vue";
import type { NavItem, SidebarPage } from "../api/types";
import { initializeCache } from "../browser-cache";
import {
  announcementDismissed,
  bootstrap,
  bootstrapError,
  bootstrapLoading,
  customLayoutOverride,
  loadBootstrap,
  navProgress,
  previewNotice,
  publicDark,
  publicToastMessage,
  publicToastOpen,
  togglePublicTheme,
} from "./state";
import BannerStage from "./components/BannerStage.vue";
import CategoryBar from "./components/CategoryBar.vue";
import FloatingControls from "./components/FloatingControls.vue";
import SearchDialog from "./components/SearchDialog.vue";
import SidebarWidgets from "./components/SidebarWidgets.vue";
import TextureLayer from "./components/TextureLayer.vue";
import {
  mdiChevronDown,
  mdiClose,
  mdiEyeOutline,
  mdiMagnify,
  mdiMenu,
  mdiOpenInNew,
  mdiRefresh,
  mdiWeatherNight,
  mdiWeatherSunny,
} from "../shared/icons";

const route = useRoute();
const drawer = ref(false);
const drawerTab = ref<"sidebar" | "nav">("sidebar");
const searchOpen = ref(false);
const scrolled = ref(false);
const logoSrc = "/cashew_logo.png";

const currentPage = computed<SidebarPage>(
  () => (route.meta.sidebarPage as SidebarPage | undefined) ?? "home",
);

const isHome = computed(
  () => route.path === "/" || route.path.startsWith("/page/"),
);

const isFullWidth = computed(
  () => route.meta.fullWidth === true || customLayoutOverride.value === "fullWidth",
);
const sidebarCfg = computed(() => bootstrap.value?.settings.sidebar);
const sidebarEnabled = computed(
  () =>
    !isFullWidth.value &&
    customLayoutOverride.value !== "wide" &&
    route.meta.sidebar !== false &&
    sidebarCfg.value?.enable !== false,
);

function hasVisibleWidgetsIn(col: "primary" | "secondary"): boolean {
  const list = sidebarCfg.value?.widgets ?? [];
  return list.some(
    (w) =>
      w.enable &&
      w.type !== "toc" &&
      (w.column ?? "primary") === col &&
      (w.pages.length === 0 || w.pages.includes(currentPage.value)) &&
      !(w.type === "announcement" && (!bootstrap.value?.settings.announcement.enable || announcementDismissed.value)),
  );
}

const isDualColumn = computed(
  () => sidebarEnabled.value && sidebarCfg.value?.arrangement === "dual",
);

const showPrimarySidebar = computed(
  () =>
    sidebarEnabled.value &&
    (isDualColumn.value
      ? hasVisibleWidgetsIn("primary")
      : hasVisibleWidgetsIn("primary") || hasVisibleWidgetsIn("secondary")),
);

const showSecondarySidebar = computed(
  () => isDualColumn.value && hasVisibleWidgetsIn("secondary"),
);

const hasDrawerSidebar = computed(
  () => showPrimarySidebar.value || showSecondarySidebar.value,
);

const effectiveDrawerTab = computed<"sidebar" | "nav">(() =>
  hasDrawerSidebar.value ? drawerTab.value : "nav",
);

watch(
  () => route.fullPath,
  () => {
    drawer.value = false;
  },
);

const primaryOnRight = computed(
  () => !isDualColumn.value && sidebarCfg.value?.side === "right",
);

const bannerEnabled = computed(() => {
  const b = bootstrap.value?.settings.banner;
  return (
    bootstrap.value?.settings.appearance.backgroundMode !== "none" &&
    !!b &&
    (b.desktop.length > 0 || b.mobile.length > 0 || (isHome.value && b.homeText.enable))
  );
});

const transparentAppBar = computed(() => bannerEnabled.value && !scrolled.value);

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

function onScroll() {
  scrolled.value = window.scrollY > 48;
}

function onKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
    event.preventDefault();
    searchOpen.value = true;
  }
}

onMounted(() => {
  void loadBootstrap();
  onScroll();
  window.addEventListener("scroll", onScroll, { passive: true });
  window.addEventListener("keydown", onKeydown);
  void initializeCache();
});

onBeforeUnmount(() => {
  window.removeEventListener("scroll", onScroll);
  window.removeEventListener("keydown", onKeydown);
});
</script>

<template>
  <v-app>
    <v-system-bar
      v-if="previewNotice"
      color="info"
      height="36"
      class="justify-center text-caption font-weight-medium px-4"
    >
      <v-icon :icon="mdiEyeOutline" size="15" class="mr-2" />
      <span>{{ previewNotice }}</span>
    </v-system-bar>

    <TextureLayer />
    <SearchDialog v-model:visible="searchOpen" />
    <FloatingControls />

    <v-snackbar v-model="publicToastOpen" location="bottom center" timeout="2600">
      {{ publicToastMessage }}
    </v-snackbar>

    <v-navigation-drawer v-model="drawer" temporary width="320" color="surface-light">
      <div class="d-flex flex-column fill-height">
        <div class="pa-4 d-flex align-center justify-space-between ga-3" style="border-bottom: 1px solid var(--cb-border); flex-shrink: 0">
          <div class="d-flex align-center ga-3" style="min-width: 0">
            <img :src="bootstrap?.settings.general.favicon || logoSrc" alt="" width="28" height="28" style="border-radius: 8px; flex-shrink: 0" />
            <span class="font-weight-bold cb-truncate">
              {{ bootstrap?.settings.general.siteName ?? "CashewBlog" }}
            </span>
          </div>
          <v-btn :icon="mdiClose" variant="text" size="small" aria-label="关闭菜单" @click="drawer = false" />
        </div>

        <div v-if="hasDrawerSidebar" style="flex: 0 0 auto; border-bottom: 1px solid var(--cb-border)">
          <v-tabs
            v-model="drawerTab"
            grow
            height="44"
            color="primary"
            slider-color="primary"
            bg-color="transparent"
          >
            <v-tab value="sidebar" rounded="0">侧边栏</v-tab>
            <v-tab value="nav" rounded="0">导航</v-tab>
          </v-tabs>
        </div>

        <div class="flex-grow-1 overflow-y-auto cb-scrollbar">
          <div v-if="effectiveDrawerTab === 'sidebar'" class="pa-3 d-flex flex-column ga-4 cb-drawer-sidebars">
            <SidebarWidgets
              v-if="showPrimarySidebar"
              :page="currentPage"
              :column="isDualColumn ? 'primary' : 'all'"
            />
            <SidebarWidgets
              v-if="showSecondarySidebar"
              :page="currentPage"
              column="secondary"
            />
          </div>

          <v-list v-else nav density="compact" color="primary" class="pa-2">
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
        </div>
      </div>
    </v-navigation-drawer>

    <v-app-bar
      flat
      height="64"
      class="cb-public-bar"
      :class="{
        'cb-public-bar--transparent': transparentAppBar,
        'cb-public-bar--frosted': !transparentAppBar,
      }"
    >
      <v-progress-linear
        v-if="navProgress"
        indeterminate
        color="primary"
        height="3"
        class="cb-route-progress"
      />
      <v-container class="d-flex align-center justify-space-between py-0 cb-public-container">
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
              style="border-radius: 8px; object-fit: cover; flex-shrink: 0"
            />
            <span class="text-subtitle-1 font-weight-bold cb-truncate">
              {{ bootstrap?.settings.general.siteName ?? "CashewBlog" }}
            </span>
          </RouterLink>
        </div>

        <nav
          v-if="bootstrap?.settings.appearance.topAppBarAlign === 'left'"
          class="d-none d-md-flex align-center ga-1 mr-auto ml-6"
          aria-label="主导航"
        >
          <template v-for="item in navItems" :key="item.id">
            <v-menu v-if="item.children.length" open-on-hover>
              <template #activator="{ props: menuProps }">
                <v-btn v-bind="menuProps" variant="text" :append-icon="mdiChevronDown">
                  <Icon v-if="item.icon" :icon="item.icon" width="16" height="16" class="mr-1" />
                  {{ item.label }}
                </v-btn>
              </template>
              <v-list density="compact" min-width="168">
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
              :append-icon="mdiOpenInNew"
            >
              {{ item.label }}
            </v-btn>

            <v-btn v-else :to="navTo(item)" variant="text">
              <Icon v-if="item.icon" :icon="item.icon" width="16" height="16" class="mr-1" />
              {{ item.label }}
            </v-btn>
          </template>
        </nav>

        <nav v-else class="d-none d-md-flex align-center ga-1" aria-label="主导航">
          <template v-for="item in navItems" :key="item.id">
            <v-menu v-if="item.children.length" open-on-hover>
              <template #activator="{ props: menuProps }">
                <v-btn v-bind="menuProps" variant="text" :append-icon="mdiChevronDown">
                  <Icon v-if="item.icon" :icon="item.icon" width="16" height="16" class="mr-1" />
                  {{ item.label }}
                </v-btn>
              </template>
              <v-list density="compact" min-width="168">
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
              :append-icon="mdiOpenInNew"
            >
              {{ item.label }}
            </v-btn>

            <v-btn v-else :to="navTo(item)" variant="text">
              <Icon v-if="item.icon" :icon="item.icon" width="16" height="16" class="mr-1" />
              {{ item.label }}
            </v-btn>
          </template>
        </nav>

        <div class="d-flex align-center ga-1">
          <v-btn
            :icon="mdiMagnify"
            variant="text"
            aria-label="搜索文章"
            title="搜索 (Ctrl+K)"
            @click="searchOpen = true"
          />
          <v-btn
            v-if="bootstrap?.settings.appearance.allowModeSwitch !== false"
            :icon="publicDark ? mdiWeatherSunny : mdiWeatherNight"
            variant="text"
            aria-label="切换明暗主题"
            title="切换明暗主题"
            @click="togglePublicTheme"
          />
        </div>
      </v-container>
    </v-app-bar>

    <v-main class="cb-public-main" :class="{ 'cb-public-main--with-banner': bannerEnabled }">
      <BannerStage v-if="bootstrap" :is-home="isHome" />

      <v-container
        class="position-relative py-6 pt-md-7"
        :class="{ 'cb-public-container': !isFullWidth }"
        :fluid="isFullWidth"
        :style="isFullWidth ? undefined : 'z-index: 2'"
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

        <!-- Desktop layout 0.2 : 0.75 : 2 : 0.75 : 0.2 via CSS Grid; mobile hides sidebars into drawer -->
        <div
          class="cb-public-grid"
          :class="{
            'cb-public-grid--both': showPrimarySidebar && showSecondarySidebar,
            'cb-public-grid--left': showPrimarySidebar && !showSecondarySidebar && !primaryOnRight,
            'cb-public-grid--right': (!showPrimarySidebar && showSecondarySidebar) || (showPrimarySidebar && !showSecondarySidebar && primaryOnRight),
          }"
        >
          <!-- Primary Sidebar -->
          <div
            v-if="showPrimarySidebar"
            class="cb-public-sidebar"
            :style="{ order: primaryOnRight ? 3 : 1 }"
          >
            <SidebarWidgets :page="currentPage" :column="isDualColumn ? 'primary' : 'all'" />
          </div>

          <!-- Main Content -->
          <div
            class="cb-public-content-col"
            style="order: 2"
          >
            <CategoryBar />
            <RouterView />
          </div>

          <!-- Secondary Sidebar (Dual mode only) -->
          <div
            v-if="showSecondarySidebar"
            class="cb-public-sidebar"
            style="order: 3"
          >
            <SidebarWidgets :page="currentPage" column="secondary" />
          </div>
        </div>
      </v-container>
    </v-main>

    <v-footer color="transparent" class="py-3 text-center justify-center cb-public-footer">
      <div class="px-4 text-caption cb-muted cb-public-container">
        <div
          v-if="bootstrap?.settings.footer.html"
          class="mb-1"
          v-html="bootstrap.settings.footer.html"
        />
        <div>
          © {{ new Date().getFullYear() }} {{ bootstrap?.settings.general.siteName ?? "CashewBlog" }} · Powered by CashewBlog
        </div>
      </div>
    </v-footer>
  </v-app>
</template>

<style scoped>
.cb-route-progress {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  z-index: 10;
}

.cb-public-bar {
  transition:
    background-color 0.25s cubic-bezier(0.2, 0, 0, 1),
    color 0.2s ease,
    box-shadow 0.25s cubic-bezier(0.2, 0, 0, 1);
}

.cb-public-bar--transparent {
  background-color: transparent !important;
  color: #ffffff !important;
  box-shadow: none !important;
}

.cb-public-bar--transparent :deep(.v-btn) {
  color: #ffffff !important;
}

.cb-public-bar--frosted {
  background-color: rgba(255, 255, 255, 0.88) !important;
  backdrop-filter: blur(12px);
  -webkit-backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--cb-border) !important;
}

.public-dark .cb-public-bar--frosted {
  background-color: rgba(27, 28, 32, 0.88) !important;
}

.cb-public-container {
  width: 100%;
  max-width: 100%;
  margin-left: auto;
  margin-right: auto;
}

@media (min-width: 960px) {
  .cb-public-container {
    width: 94%;
    max-width: 1200px;
  }
}

@media (min-width: 1280px) {
  .cb-public-container {
    width: 89.19%;
    max-width: 1920px;
  }
}

.cb-public-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 1.25rem;
  align-items: start;
}

.cb-public-sidebar {
  display: none;
  min-width: 0;
}

@media (min-width: 960px) {
  .cb-public-sidebar {
    display: block;
  }
  .cb-public-grid--both {
    grid-template-columns: minmax(0, 0.65fr) minmax(0, 2fr) minmax(0, 0.65fr);
  }
  .cb-public-grid--left {
    grid-template-columns: minmax(0, 0.65fr) minmax(0, 2.65fr);
  }
  .cb-public-grid--right {
    grid-template-columns: minmax(0, 2.65fr) minmax(0, 0.65fr);
  }
}

.cb-drawer-sidebars :deep(aside) {
  height: auto !important;
}

.cb-public-content-col {
  min-width: 0;
  min-height: 55vh;
}

.cb-public-main--with-banner {
  padding-top: 0 !important;
}

.cb-public-footer {
  position: relative;
  z-index: 2;
}
</style>

import { createRouter, createWebHistory } from "vue-router";
import { bootstrap, clearBannerContext, navProgress } from "./state";

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior(to, _from, savedPosition) {
    if (savedPosition) return savedPosition;
    if (to.hash) return { el: to.hash, behavior: "smooth" };
    return { top: 0 };
  },
  routes: [
    {
      path: "/",
      component: () => import("./views/HomeView.vue"),
      meta: { sidebarPage: "home", showHero: true },
    },
    {
      path: "/page/:page(\\d+)",
      component: () => import("./views/HomeView.vue"),
      meta: { sidebarPage: "home", showHero: true },
    },
    {
      path: "/posts/:slug(.*)",
      component: () => import("./views/PostView.vue"),
      meta: { sidebarPage: "post" },
    },
    {
      path: "/archive",
      component: () => import("./views/ArchiveView.vue"),
      meta: { sidebarPage: "archive" },
    },
    {
      path: "/categories",
      component: () => import("./views/CategoriesView.vue"),
      meta: { sidebarPage: "categories" },
    },
    {
      path: "/tags",
      component: () => import("./views/TagsView.vue"),
      meta: { sidebarPage: "tags" },
    },
    {
      path: "/series",
      component: () => import("./views/SeriesView.vue"),
      meta: { sidebarPage: "series" },
    },
    {
      path: "/series/:slug",
      component: () => import("./views/SeriesDetailView.vue"),
      meta: { sidebarPage: "series" },
    },
    {
      path: "/500",
      component: () => import("./views/ErrorView.vue"),
      props: { code: 500 },
      meta: { sidebarPage: "notFound", sidebar: false },
    },
    {
      path: "/404",
      component: () => import("./views/ErrorView.vue"),
      props: { code: 404 },
      meta: { sidebarPage: "notFound" },
    },
    {
      path: "/:slug(.*)+",
      component: () => import("./views/CustomPageView.vue"),
      meta: { sidebarPage: "page" },
    },
  ],
});

router.beforeEach((to, from) => {
  navProgress.value = true;
  if (to.path !== from.path) {
    clearBannerContext();
  }
});

router.afterEach((to) => {
  navProgress.value = false;
  const siteName = bootstrap.value?.settings.general.siteName;
  if ((to.path === "/" || to.path.startsWith("/page/")) && siteName) {
    document.title = siteName;
  }
});

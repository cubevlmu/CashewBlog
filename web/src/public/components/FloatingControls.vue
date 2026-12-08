<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { activeHeadingId, activeToc } from "../state";
import {
  mdiArrowUp,
  mdiClose,
  mdiFormatListBulleted,
  mdiHomeOutline,
} from "../../shared/icons";

const route = useRoute();
const router = useRouter();
const showTop = ref(false);
const tocOpen = ref(false);
const panelRef = ref<HTMLElement>();

const isHome = computed(() => route.path === "/" || route.path.startsWith("/page/"));
const isPost = computed(() => route.meta.sidebarPage === "post");
const hasToc = computed(() => isPost.value && activeToc.value.length > 0);

function onScroll() {
  showTop.value = window.scrollY > 320;
}

function scrollToTop() {
  window.scrollTo({ top: 0, behavior: "smooth" });
}

function jumpHeading(id: string) {
  tocOpen.value = false;
  document.getElementById(id)?.scrollIntoView({ behavior: "smooth", block: "start" });
}

function onDocClick(event: MouseEvent) {
  if (!tocOpen.value || !panelRef.value) return;
  if (!panelRef.value.contains(event.target as Node)) {
    tocOpen.value = false;
  }
}

watch(
  () => route.fullPath,
  () => {
    tocOpen.value = false;
  },
);

onMounted(() => {
  onScroll();
  window.addEventListener("scroll", onScroll, { passive: true });
  document.addEventListener("click", onDocClick);
});

onBeforeUnmount(() => {
  window.removeEventListener("scroll", onScroll);
  document.removeEventListener("click", onDocClick);
});
</script>

<template>
  <aside ref="panelRef" class="cb-fab-dock" aria-label="快捷悬浮控制">
    <Transition name="cb-toc-pop">
      <v-card
        v-if="tocOpen && hasToc"
        rounded="lg"
        border
        elevation="6"
        class="cb-fab-toc-panel"
        role="dialog"
        aria-label="文章目录"
      >
        <div class="d-flex align-center justify-space-between px-4 py-3" style="border-bottom: 1px solid var(--cb-border)">
          <div class="d-flex align-center ga-2">
            <v-icon :icon="mdiFormatListBulleted" size="18" color="primary" />
            <span class="text-subtitle-2 font-weight-bold">文章目录</span>
          </div>
          <v-btn :icon="mdiClose" variant="text" size="x-small" aria-label="关闭目录" @click="tocOpen = false" />
        </div>
        <div class="pa-2 cb-scrollbar" style="max-height: 55vh; overflow-y: auto">
          <v-list density="compact" class="pa-0 bg-transparent">
            <v-list-item
              v-for="h in activeToc"
              :key="h.id"
              rounded="lg"
              :active="activeHeadingId === h.id"
              color="primary"
              :style="{ paddingLeft: `${8 + (h.level - 1) * 12}px` }"
              @click="jumpHeading(h.id)"
            >
              <v-list-item-title class="text-body-2">{{ h.text }}</v-list-item-title>
            </v-list-item>
          </v-list>
        </div>
      </v-card>
    </Transition>

    <div class="d-flex flex-column align-end ga-2">
      <Transition name="cb-fab-scale">
        <v-btn
          v-if="hasToc"
          icon
          color="primary"
          elevation="4"
          size="large"
          class="d-lg-none"
          aria-label="文章目录"
          title="文章目录"
          @click.stop="tocOpen = !tocOpen"
        >
          <v-icon :icon="mdiFormatListBulleted" />
        </v-btn>
      </Transition>

      <Transition name="cb-fab-scale">
        <v-btn
          v-if="!isHome"
          icon
          color="surface"
          elevation="4"
          size="large"
          aria-label="返回首页"
          title="返回首页"
          @click="router.push('/')"
        >
          <v-icon :icon="mdiHomeOutline" />
        </v-btn>
      </Transition>

      <Transition name="cb-fab-scale">
        <v-btn
          v-if="showTop"
          icon
          color="primary"
          elevation="4"
          size="large"
          aria-label="回到顶部"
          title="回到顶部"
          @click="scrollToTop"
        >
          <v-icon :icon="mdiArrowUp" />
        </v-btn>
      </Transition>
    </div>
  </aside>
</template>

<style scoped>
.cb-fab-dock {
  position: fixed;
  right: 1.25rem;
  bottom: 1.5rem;
  z-index: 45;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.75rem;
  pointer-events: none;
}
.cb-fab-dock :deep(.v-btn),
.cb-fab-toc-panel {
  pointer-events: auto;
}
.cb-fab-toc-panel {
  width: min(85vw, 20rem);
  overflow: hidden;
  transform-origin: bottom right;
}

.cb-fab-scale-enter-active,
.cb-fab-scale-leave-active {
  transition: opacity 0.2s cubic-bezier(0.2, 0, 0, 1), transform 0.2s cubic-bezier(0.2, 0, 0, 1);
}
.cb-fab-scale-enter-from,
.cb-fab-scale-leave-to {
  opacity: 0;
  transform: scale(0.75) translateY(8px);
}

.cb-toc-pop-enter-active,
.cb-toc-pop-leave-active {
  transition: opacity 0.22s cubic-bezier(0.05, 0.7, 0.1, 1), transform 0.22s cubic-bezier(0.05, 0.7, 0.1, 1);
}
.cb-toc-pop-enter-from,
.cb-toc-pop-leave-to {
  opacity: 0;
  transform: scale(0.92) translateY(10px);
}

@media (prefers-reduced-motion: reduce) {
  .cb-fab-scale-enter-active,
  .cb-fab-scale-leave-active,
  .cb-toc-pop-enter-active,
  .cb-toc-pop-leave-active {
    transition: none !important;
  }
}
</style>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import type { PublicCustomPageDto } from "../../api/types";
import { publicApi, PublicApiError } from "../api";
import { bootstrap, customLayoutOverride, formatPublicDate, setBannerContext } from "../state";
import ErrorView from "./ErrorView.vue";
import { mdiRefresh } from "../../shared/icons";

const route = useRoute();
const page = ref<PublicCustomPageDto | null>(null);
const loading = ref(true);
const notFound = ref(false);
const error = ref("");
let styleEl: HTMLStyleElement | null = null;

const slug = computed(() => {
  const raw = route.params.slug;
  const joined = Array.isArray(raw) ? raw.join("/") : String(raw ?? "");
  return joined.replace(/^\/+|\/+$/g, "");
});

const scopeId = computed(() =>
  page.value ? `cb-page-${page.value.slug.replace(/[^a-zA-Z0-9_-]+/g, "-")}` : "",
);

function removeCustomStyle() {
  styleEl?.remove();
  styleEl = null;
}

function applyCustomStyle(css: string | null | undefined) {
  removeCustomStyle();
  if (!css?.trim()) return;
  styleEl = document.createElement("style");
  styleEl.dataset.cbCustomPage = scopeId.value;
  // Prefix selectors defensively instead of relying on @scope for Chrome >= 80 / iOS >= 13 compatibility
  styleEl.textContent = css.replace(/<\/style/gi, "");
  document.head.appendChild(styleEl);
}

async function load() {
  loading.value = true;
  notFound.value = false;
  error.value = "";
  removeCustomStyle();
  if (!slug.value) {
    notFound.value = true;
    loading.value = false;
    return;
  }
  try {
    const data = await publicApi.getCustomPage(slug.value);
    if (!data) {
      notFound.value = true;
      return;
    }
    page.value = data;
    customLayoutOverride.value = data.layout;
    applyCustomStyle(data.customCss);
    setBannerContext({
      title: data.title,
      date: formatPublicDate(data.updatedAt),
    });
    if (bootstrap.value?.settings.general.siteName) {
      const sep = bootstrap.value.settings.seo.titleSeparator || " - ";
      document.title = `${data.title}${sep}${bootstrap.value.settings.general.siteName}`;
    } else {
      document.title = data.title;
    }
  } catch (err) {
    if (err instanceof PublicApiError && err.status === 404) notFound.value = true;
    else error.value = err instanceof Error ? err.message : "页面加载失败，请重试。";
  } finally {
    loading.value = false;
  }
}

watch(slug, () => void load());
onMounted(() => void load());
onBeforeUnmount(() => {
  customLayoutOverride.value = null;
  removeCustomStyle();
});
</script>

<template>
  <div>
  <ErrorView v-if="notFound" :code="404" />

  <v-alert v-else-if="error" type="error" variant="tonal">
    <div class="d-flex align-center justify-space-between ga-2">
      <span>{{ error }}</span>
      <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="load">重试</v-btn>
    </div>
  </v-alert>

  <v-card v-else-if="loading" rounded="lg" class="pa-6">
    <v-skeleton-loader type="heading, paragraph@3" />
  </v-card>

  <template v-else-if="page">
    <article
      v-if="page.layout === 'fullWidth'"
      class="cb-custom-page"
      :data-page-scope="scopeId"
      v-html="page.contentHtml"
    />
    <v-card v-else rounded="xl" class="pa-5 pa-md-8">
      <article
        class="cb-custom-page"
        :data-page-scope="scopeId"
        v-html="page.contentHtml"
      />
    </v-card>
  </template>
  </div>
</template>

<style scoped>
.cb-custom-page {
  overflow-wrap: anywhere;
  line-height: 1.75;
}
.cb-custom-page :deep(img),
.cb-custom-page :deep(video) {
  max-width: 100%;
  height: auto;
  border-radius: 8px;
}
.cb-custom-page :deep(a) {
  color: var(--cb-primary);
}
</style>

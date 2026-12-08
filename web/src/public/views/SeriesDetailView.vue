<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import type { SeriesDetailDto } from "../../api/types";
import { publicApi, PublicApiError } from "../api";
import { renderArticleMarkdown } from "../markdown";
import { bootstrap, formatPublicDate, setBannerContext } from "../state";
import ErrorView from "./ErrorView.vue";
import { mdiBookOpenPageVariantOutline, mdiRefresh } from "../../shared/icons";

const route = useRoute();
const series = ref<SeriesDetailDto | null>(null);
const loading = ref(true);
const notFound = ref(false);
const error = ref("");

const slug = computed(() => String(route.params.slug ?? ""));
const overviewHtml = computed(() =>
  series.value?.description?.trim()
    ? renderArticleMarkdown(series.value.description).html
    : "",
);

async function load() {
  loading.value = true;
  notFound.value = false;
  error.value = "";
  try {
    const data = await publicApi.getSeriesBySlug(slug.value);
    if (!data) {
      notFound.value = true;
      return;
    }
    series.value = data;
    setBannerContext({
      title: data.title,
      subtitle: `${data.status === "completed" ? "已完结" : "连载中"} · ${data.posts.length} 篇文章`,
    });
    const siteName = bootstrap.value?.settings.general.siteName;
    if (siteName) {
      document.title = `${data.title}${bootstrap.value?.settings.seo.titleSeparator || " - "}${siteName}`;
    }
  } catch (err) {
    if (err instanceof PublicApiError && err.status === 404) notFound.value = true;
    else error.value = err instanceof Error ? err.message : "系列详情加载失败，请重试。";
  } finally {
    loading.value = false;
  }
}

watch(slug, () => void load());
onMounted(() => void load());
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

  <v-card v-else-if="loading" rounded="xl" class="pa-6">
    <v-skeleton-loader type="heading, list-item@5" />
  </v-card>

  <v-card v-else-if="series" rounded="xl" class="pa-5 pa-md-7">
    <div class="d-flex align-center ga-3 mb-4">
      <v-avatar color="primary" variant="tonal" rounded="lg">
        <v-icon :icon="mdiBookOpenPageVariantOutline" />
      </v-avatar>
      <div>
        <h1 class="text-h5 font-weight-bold ma-0">{{ series.title }}</h1>
        <p class="ma-0 text-body-2 cb-muted">
          {{ series.status === "completed" ? "已完结" : "连载中" }} · {{ series.posts.length }} 篇文章
        </p>
      </div>
    </div>

    <v-sheet v-if="overviewHtml" rounded="lg" color="surface-variant" class="pa-4 mb-5">
      <div class="cb-article-body markdown-body" v-html="overviewHtml" />
    </v-sheet>

    <div v-if="!series.posts.length" class="py-8 text-center text-body-2 cb-muted">
      该系列暂无已发布文章。
    </div>

    <v-list v-else density="comfortable" class="pa-0 bg-transparent">
      <v-list-item
        v-for="(post, idx) in series.posts"
        :key="post.id"
        :to="`/posts/${encodeURIComponent(post.slug)}`"
        rounded="lg"
      >
        <template #prepend>
          <v-chip size="x-small" color="primary" variant="tonal" class="mr-3">
            {{ String(idx + 1).padStart(2, "0") }}
          </v-chip>
        </template>
        <v-list-item-title class="font-weight-medium">{{ post.title }}</v-list-item-title>
        <template #append>
          <span class="cb-mono text-caption cb-muted">{{ formatPublicDate(post.publishedAt) }}</span>
        </template>
      </v-list-item>
    </v-list>
  </v-card>
  </div>
</template>

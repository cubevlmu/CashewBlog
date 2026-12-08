<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import type { PostSummaryDto } from "../../api/types";
import { publicApi } from "../api";
import { bootstrap, formatPublicDate, setBannerContext } from "../state";
import { mdiClose, mdiRefresh } from "../../shared/icons";

const route = useRoute();
const router = useRouter();
const posts = ref<PostSummaryDto[]>([]);
const loading = ref(true);
const error = ref("");

const categorySlug = computed(() =>
  typeof route.query.category === "string" ? route.query.category : "",
);
const tagSlug = computed(() =>
  typeof route.query.tag === "string" ? route.query.tag : "",
);
const uncategorized = computed(() => route.query.uncategorized === "true");

const filterTitle = computed(() => {
  if (categorySlug.value) {
    const found = bootstrap.value?.categories.find((c) => c.slug === categorySlug.value);
    return `分类：${found?.name ?? categorySlug.value}`;
  }
  if (tagSlug.value) {
    const found = bootstrap.value?.tags.find((t) => t.slug === tagSlug.value);
    return `标签：#${found?.name ?? tagSlug.value}`;
  }
  if (uncategorized.value) return "未分类文章";
  return "";
});

const filteredPosts = computed(() => {
  return posts.value.filter((post) => {
    if (uncategorized.value && post.category) return false;
    if (categorySlug.value && post.category?.slug !== categorySlug.value) return false;
    if (tagSlug.value && !post.tags.some((t) => t.slug === tagSlug.value)) return false;
    return true;
  });
});

const groupedByYear = computed(() => {
  const groups = new Map<string, PostSummaryDto[]>();
  for (const post of filteredPosts.value) {
    const year = post.publishedAt ? String(new Date(post.publishedAt).getFullYear()) : "未标注";
    const list = groups.get(year) ?? [];
    list.push(post);
    groups.set(year, list);
  }
  return Array.from(groups.entries()).map(([year, items]) => ({ year, items }));
});

async function load() {
  loading.value = true;
  error.value = "";
  try {
    posts.value = await publicApi.getArchive();
  } catch (err) {
    error.value = err instanceof Error ? err.message : "归档加载失败，请重试。";
  } finally {
    loading.value = false;
  }
}

watch(
  [filterTitle, () => filteredPosts.value.length],
  () => {
    const title = filterTitle.value || "文章归档";
    setBannerContext({
      title,
      subtitle: `共 ${filteredPosts.value.length} 篇文章`,
    });
    const siteName = bootstrap.value?.settings.general.siteName;
    if (siteName) {
      document.title = `${title}${bootstrap.value?.settings.seo.titleSeparator || " - "}${siteName}`;
    }
  },
  { immediate: true },
);

onMounted(() => void load());
</script>

<template>
  <v-card rounded="xl" class="pa-5 pa-md-7">
    <div class="d-flex flex-wrap align-center justify-space-between ga-3 mb-5">
      <div>
        <h1 class="text-h5 font-weight-bold ma-0">文章归档</h1>
        <p class="ma-0 mt-1 text-body-2 cb-muted">共 {{ filteredPosts.length }} 篇文章</p>
      </div>
      <v-chip
        v-if="filterTitle"
        color="primary"
        variant="tonal"
        closable
        :close-icon="mdiClose"
        @click:close="router.push('/archive')"
      >
        {{ filterTitle }}
      </v-chip>
    </div>

    <v-alert v-if="error" type="error" variant="tonal" class="mb-4">
      <div class="d-flex align-center justify-space-between ga-2">
        <span>{{ error }}</span>
        <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="load">重试</v-btn>
      </div>
    </v-alert>

    <v-skeleton-loader v-else-if="loading" type="list-item-two-line@6" />

    <div v-else-if="!groupedByYear.length" class="py-10 text-center text-body-2 cb-muted">
      没有符合条件的文章。
    </div>

    <div v-else class="d-flex flex-column ga-6">
      <section
        v-for="(group, idx) in groupedByYear"
        :key="group.year"
        class="cb-reveal"
        :style="{ '--cb-delay': `${Math.min(idx, 6) * 50}ms` }"
      >
        <div class="d-flex align-center ga-3 mb-2">
          <h2 class="text-h6 font-weight-bold ma-0">{{ group.year }}</h2>
          <v-chip size="x-small" color="secondary" variant="tonal">{{ group.items.length }} 篇</v-chip>
        </div>
        <v-list density="compact" class="pa-0 bg-transparent">
          <v-list-item
            v-for="post in group.items"
            :key="post.id"
            :to="`/posts/${encodeURIComponent(post.slug)}`"
            rounded="lg"
          >
            <template #prepend>
              <span class="cb-mono text-caption cb-muted mr-4" style="min-width: 5.5rem">
                {{ formatPublicDate(post.publishedAt) }}
              </span>
            </template>
            <v-list-item-title class="text-body-2 font-weight-medium">{{ post.title }}</v-list-item-title>
            <template #append>
              <v-chip v-if="post.category" size="x-small" color="secondary" variant="tonal" class="d-none d-sm-inline-flex">
                {{ post.category.name }}
              </v-chip>
            </template>
          </v-list-item>
        </v-list>
      </section>
    </div>
  </v-card>
</template>

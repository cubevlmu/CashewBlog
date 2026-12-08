<script setup lang="ts">
import { onMounted, ref } from "vue";
import type { SeriesSummaryDto } from "../../api/types";
import { publicApi } from "../api";
import { bootstrap, formatPublicDate, setBannerContext } from "../state";
import { mdiBookOpenPageVariantOutline, mdiRefresh } from "../../shared/icons";

const items = ref<SeriesSummaryDto[]>([]);
const loading = ref(true);
const error = ref("");

async function load() {
  loading.value = true;
  error.value = "";
  try {
    items.value = (await publicApi.getSeries()).filter((s) => s.count > 0);
    setBannerContext({ title: "系列", subtitle: `共 ${items.value.length} 个系列` });
    const siteName = bootstrap.value?.settings.general.siteName;
    if (siteName) {
      document.title = `系列${bootstrap.value?.settings.seo.titleSeparator || " - "}${siteName}`;
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : "系列加载失败，请重试。";
  } finally {
    loading.value = false;
  }
}

onMounted(() => void load());
</script>

<template>
  <v-card rounded="xl" class="pa-5 pa-md-7">
    <div class="d-flex align-center ga-3 mb-5">
      <v-avatar color="primary" variant="tonal" rounded="lg">
        <v-icon :icon="mdiBookOpenPageVariantOutline" />
      </v-avatar>
      <div>
        <h1 class="text-h5 font-weight-bold ma-0">系列</h1>
        <p class="ma-0 text-body-2 cb-muted">共 {{ items.length }} 个系列</p>
      </div>
    </div>

    <v-alert v-if="error" type="error" variant="tonal" class="mb-4">
      <div class="d-flex align-center justify-space-between ga-2">
        <span>{{ error }}</span>
        <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="load">重试</v-btn>
      </div>
    </v-alert>

    <v-skeleton-loader v-else-if="loading" type="list-item-two-line@4" />

    <div v-else-if="!items.length" class="py-10 text-center text-body-2 cb-muted">暂无系列</div>

    <div v-else class="d-flex flex-column ga-3">
      <v-card
        v-for="(s, idx) in items"
        :key="s.slug"
        :to="`/series/${encodeURIComponent(s.slug)}`"
        variant="outlined"
        rounded="lg"
        class="pa-4 cb-hover-card cb-reveal"
        :style="{ '--cb-delay': `${Math.min(idx, 10) * 40}ms` }"
      >
        <div class="d-flex align-center justify-space-between ga-2 mb-1">
          <span class="text-subtitle-1 font-weight-bold">{{ s.title }}</span>
          <v-chip size="x-small" :color="s.status === 'completed' ? 'secondary' : 'primary'" variant="tonal">
            {{ s.status === "completed" ? "已完结" : "连载中" }}
          </v-chip>
        </div>
        <div class="text-caption cb-muted mb-2">
          {{ s.count }} 篇文章
          <template v-if="s.latestPublishedAt"> · 最近更新 {{ formatPublicDate(s.latestPublishedAt) }}</template>
          <template v-if="s.defaultCategory"> · {{ s.defaultCategory.name }}</template>
        </div>
        <p v-if="s.description" class="ma-0 text-body-2 cb-muted">{{ s.description }}</p>
      </v-card>
    </div>
  </v-card>
</template>

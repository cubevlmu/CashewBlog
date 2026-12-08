<script setup lang="ts">
import { onMounted, ref } from "vue";
import type { TagSummaryDto } from "../../api/types";
import { publicApi } from "../api";
import { bootstrap, setBannerContext } from "../state";
import { mdiRefresh, mdiTagMultipleOutline } from "../../shared/icons";

const items = ref<TagSummaryDto[]>([]);
const loading = ref(true);
const error = ref("");

async function load() {
  loading.value = true;
  error.value = "";
  try {
    items.value = await publicApi.getTags();
    setBannerContext({ title: "标签", subtitle: `共 ${items.value.length} 个标签` });
    const siteName = bootstrap.value?.settings.general.siteName;
    if (siteName) {
      document.title = `标签${bootstrap.value?.settings.seo.titleSeparator || " - "}${siteName}`;
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : "标签加载失败，请重试。";
  } finally {
    loading.value = false;
  }
}

onMounted(() => void load());
</script>

<template>
  <v-card rounded="lg" class="pa-5 pa-md-7">
    <div class="d-flex align-center ga-3 mb-5">
      <v-avatar color="primary" variant="tonal" rounded="lg">
        <v-icon :icon="mdiTagMultipleOutline" />
      </v-avatar>
      <div>
        <h1 class="text-h5 font-weight-bold ma-0">标签</h1>
        <p class="ma-0 text-body-2 cb-muted">共 {{ items.length }} 个标签</p>
      </div>
    </div>

    <v-alert v-if="error" type="error" variant="tonal" class="mb-4">
      <div class="d-flex align-center justify-space-between ga-2">
        <span>{{ error }}</span>
        <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="load">重试</v-btn>
      </div>
    </v-alert>

    <v-skeleton-loader v-else-if="loading" type="chip@6" />

    <div v-else-if="!items.length" class="py-10 text-center text-body-2 cb-muted">暂无标签</div>

    <div v-else class="d-flex flex-wrap ga-3">
      <v-chip
        v-for="(tag, idx) in items"
        :key="tag.slug"
        :to="`/archive?tag=${encodeURIComponent(tag.slug)}`"
        color="primary"
        variant="tonal"
        size="large"
        class="cb-reveal"
        :style="{ '--cb-delay': `${Math.min(idx, 16) * 20}ms` }"
      >
        # {{ tag.name }}
        <span class="ml-2 text-caption font-weight-bold">{{ tag.count }}</span>
      </v-chip>
    </div>
  </v-card>
</template>

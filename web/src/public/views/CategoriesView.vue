<script setup lang="ts">
import { onMounted, ref } from "vue";
import type { CategorySummaryDto } from "../../api/types";
import { publicApi } from "../api";
import { bootstrap, setBannerContext } from "../state";
import { mdiFolderOutline, mdiRefresh } from "../../shared/icons";

const items = ref<CategorySummaryDto[]>([]);
const loading = ref(true);
const error = ref("");

async function load() {
  loading.value = true;
  error.value = "";
  try {
    items.value = await publicApi.getCategories();
    setBannerContext({ title: "分类", subtitle: `共 ${items.value.length} 个分类` });
    const siteName = bootstrap.value?.settings.general.siteName;
    if (siteName) {
      document.title = `分类${bootstrap.value?.settings.seo.titleSeparator || " - "}${siteName}`;
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : "分类加载失败，请重试。";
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
        <v-icon :icon="mdiFolderOutline" />
      </v-avatar>
      <div>
        <h1 class="text-h5 font-weight-bold ma-0">分类</h1>
        <p class="ma-0 text-body-2 cb-muted">共 {{ items.length }} 个分类</p>
      </div>
    </div>

    <v-alert v-if="error" type="error" variant="tonal" class="mb-4">
      <div class="d-flex align-center justify-space-between ga-2">
        <span>{{ error }}</span>
        <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="load">重试</v-btn>
      </div>
    </v-alert>

    <v-skeleton-loader v-else-if="loading" type="list-item@4" />

    <div v-else-if="!items.length" class="py-10 text-center text-body-2 cb-muted">暂无分类</div>

    <v-row v-else>
      <v-col v-for="(cat, idx) in items" :key="cat.slug" cols="12" sm="6">
        <v-card
          :to="`/archive?category=${encodeURIComponent(cat.slug)}`"
          variant="outlined"
          rounded="lg"
          class="pa-4 d-flex align-center justify-space-between ga-3 cb-hover-card cb-reveal"
          :style="{ '--cb-delay': `${Math.min(idx, 10) * 35}ms` }"
        >
          <div style="min-width: 0">
            <div class="text-subtitle-1 font-weight-bold cb-truncate">{{ cat.name }}</div>
            <div v-if="cat.description" class="text-caption cb-muted cb-truncate">{{ cat.description }}</div>
          </div>
          <v-chip size="small" color="primary" variant="tonal">{{ cat.count }} 篇</v-chip>
        </v-card>
      </v-col>
    </v-row>
  </v-card>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import type { Paged, PostSummaryDto } from "../../api/types";
import { publicApi } from "../api";
import { bootstrap, setPageDescription } from "../state";
import PostCard from "../components/PostCard.vue";
import { mdiRefresh } from "../../shared/icons";

const route = useRoute();
const router = useRouter();
const data = ref<Paged<PostSummaryDto> | null>(null);
const loading = ref(true);
const error = ref("");

const currentPage = computed(() => {
  const param = Number(route.params.page ?? route.query.page ?? 1);
  return Number.isInteger(param) && param > 0 ? param : 1;
});

const isGrid = computed(
  () => bootstrap.value?.settings.appearance.postList.layout === "grid",
);

async function load() {
  loading.value = true;
  error.value = "";
  try {
    const pageSize = bootstrap.value?.settings.article.pageSize;
    data.value = await publicApi.getPosts({
      page: currentPage.value,
      pageSize,
    });
    setPageDescription(bootstrap.value?.settings.seo.defaultDescription);
  } catch (err) {
    error.value = err instanceof Error ? err.message : "文章列表加载失败，请重试。";
  } finally {
    loading.value = false;
  }
}

function goPage(nextPage: number) {
  if (nextPage <= 1) {
    void router.push("/");
  } else {
    void router.push(`/page/${nextPage}`);
  }
}

watch(currentPage, () => void load());
onMounted(() => void load());
</script>

<template>
  <div class="d-flex flex-column ga-4">
    <v-alert v-if="error" type="error" variant="tonal">
      <div class="d-flex flex-wrap align-center justify-space-between ga-2">
        <span>{{ error }}</span>
        <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="load">重试</v-btn>
      </div>
    </v-alert>

    <template v-else-if="loading">
      <v-row v-if="isGrid">
        <v-col v-for="i in 4" :key="i" cols="12" md="6">
          <v-skeleton-loader type="image, article" />
        </v-col>
      </v-row>
      <template v-else>
        <v-skeleton-loader v-for="i in 3" :key="i" type="article" />
      </template>
    </template>

    <v-card v-else-if="!data?.items.length" rounded="lg" class="pa-10 text-center cb-reveal">
      <p class="ma-0 text-body-1 cb-muted">还没有已发布的文章。</p>
    </v-card>

    <template v-else>
      <v-row v-if="isGrid">
        <v-col v-for="(post, idx) in data.items" :key="post.id" cols="12" md="6">
          <PostCard :post="post" :index="idx" grid />
        </v-col>
      </v-row>
      <template v-else>
        <PostCard v-for="(post, idx) in data.items" :key="post.id" :post="post" :index="idx" />
      </template>

      <div v-if="data.totalPages > 1" class="d-flex justify-center pt-2 cb-reveal" :style="{ '--cb-delay': `${Math.min(data.items.length, 8) * 45}ms` }">
        <v-pagination
          :model-value="currentPage"
          :length="data.totalPages"
          :total-visible="7"
          @update:model-value="goPage"
        />
      </div>
    </template>
  </div>
</template>

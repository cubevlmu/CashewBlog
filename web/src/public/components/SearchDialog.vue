<script setup lang="ts">
import { ref, watch } from "vue";
import { useRouter } from "vue-router";
import type { SearchResponseDto } from "../../api/types";
import { publicApi } from "../api";
import { formatPublicDate } from "../state";
import { mdiClose, mdiMagnify, mdiRefresh } from "../../shared/icons";

const visible = defineModel<boolean>("visible", { required: true });
const router = useRouter();
const query = ref("");
const page = ref(1);
const result = ref<SearchResponseDto | null>(null);
const loading = ref(false);
const error = ref("");
let debounceTimer: ReturnType<typeof setTimeout> | undefined;

async function runSearch(resetPage = true) {
  const q = query.value.trim();
  if (!q) {
    result.value = null;
    error.value = "";
    return;
  }
  if (resetPage) page.value = 1;
  loading.value = true;
  error.value = "";
  try {
    result.value = await publicApi.search(q, page.value, 10);
  } catch (err) {
    error.value = err instanceof Error ? err.message : "搜索失败，请重试。";
  } finally {
    loading.value = false;
  }
}

watch(query, () => {
  clearTimeout(debounceTimer);
  debounceTimer = setTimeout(() => void runSearch(true), 260);
});

function openPost(slug: string) {
  visible.value = false;
  void router.push(`/posts/${encodeURIComponent(slug)}`);
}

function changePage(nextPage: number) {
  page.value = nextPage;
  void runSearch(false);
}
</script>

<template>
  <v-dialog v-model="visible" max-width="720" scrollable>
    <v-card rounded="lg">
      <div class="d-flex align-center ga-2 px-4 pt-4 pb-3" style="border-bottom: 1px solid var(--cb-border)">
        <v-text-field
          v-model="query"
          :prepend-inner-icon="mdiMagnify"
          placeholder="搜索文章标题、正文或标签…"
          aria-label="搜索文章"
          autofocus
          clearable
          density="comfortable"
          @keydown.enter="runSearch(true)"
        />
        <v-btn :icon="mdiClose" variant="text" color="secondary" aria-label="关闭搜索" @click="visible = false" />
      </div>

      <v-progress-linear v-if="loading" indeterminate color="primary" height="2" />

      <v-card-text class="pa-4" style="min-height: 16rem; max-height: 65dvh">
        <v-alert v-if="error" type="error" variant="tonal" class="mb-3">
          <div class="d-flex align-center justify-space-between ga-2">
            <span>{{ error }}</span>
            <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="runSearch(false)">重试</v-btn>
          </div>
        </v-alert>

        <div v-if="!query.trim()" class="py-12 text-center text-body-2 cb-muted">
          输入关键词开始搜索站内文章（快捷键 Ctrl+K / ⌘K）
        </div>

        <div v-else-if="!loading && result && !result.items.length" class="py-12 text-center text-body-2 cb-muted">
          未找到与「{{ query }}」相关的文章
        </div>

        <div v-else-if="result" class="d-flex flex-column ga-2">
          <div class="text-caption cb-muted mb-1">
            共找到 {{ result.totalItems }} 条结果
          </div>
          <v-card
            v-for="hit in result.items"
            :key="hit.slug"
            variant="outlined"
            rounded="lg"
            class="pa-3 search-hit"
            @click="openPost(hit.slug)"
          >
            <!-- Server-escaped HTML with <mark> highlights -->
            <div class="text-subtitle-1 font-weight-bold search-highlight" v-html="hit.titleHtml" />
            <p class="ma-0 mt-1 text-body-2 cb-muted search-highlight" v-html="hit.snippetHtml" />
            <div class="d-flex flex-wrap align-center ga-2 mt-2">
              <span class="text-caption cb-muted">{{ formatPublicDate(hit.publishedAt) }}</span>
              <v-chip
                v-for="tag in hit.matchedTags"
                :key="tag"
                size="x-small"
                color="primary"
                variant="tonal"
              >
                {{ tag }}
              </v-chip>
            </div>
          </v-card>

          <div v-if="result.totalPages > 1" class="d-flex justify-center pt-3">
            <v-pagination
              :model-value="page"
              :length="result.totalPages"
              :total-visible="5"
              density="compact"
              @update:model-value="changePage"
            />
          </div>
        </div>
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

<style scoped>
.search-hit {
  cursor: pointer;
  transition: border-color 0.15s, background-color 0.15s;
}
.search-hit:hover {
  border-color: var(--cb-primary);
  background: var(--cb-soft);
}
.search-highlight :deep(mark) {
  background: var(--cb-primary-soft);
  color: var(--cb-primary);
  padding: 0 2px;
  border-radius: 3px;
}
</style>

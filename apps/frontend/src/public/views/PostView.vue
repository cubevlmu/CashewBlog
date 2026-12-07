<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import type { PostDetailDto } from "../../api/types";
import { publicApi, PublicApiError } from "../api";
import { renderArticleMarkdown } from "../markdown";
import { enhanceArticleDom } from "../enhancements";
import { activeToc, bootstrap, formatPublicDate, publicDark } from "../state";
import ErrorView from "./ErrorView.vue";
import {
  mdiBookOpenPageVariantOutline,
  mdiCalendarOutline,
  mdiChevronLeft,
  mdiChevronRight,
  mdiClockOutline,
  mdiEyeOutline,
  mdiFolderOutline,
  mdiFormatListBulleted,
  mdiInformationOutline,
  mdiRefresh,
} from "../../shared/icons";

const route = useRoute();
const post = ref<PostDetailDto | null>(null);
const loading = ref(true);
const notFound = ref(false);
const error = ref("");
const articleBody = ref<HTMLElement>();
const mobileTocOpen = ref(false);
let cleanupEnhancements: (() => void) | null = null;

const slug = computed(() => String(route.params.slug ?? ""));
const isPreview = computed(() => route.query.preview === "true");

const rendered = computed(() => {
  if (!post.value) return { html: "", toc: [] };
  const depth = bootstrap.value?.settings.article.toc.depth ?? 3;
  return renderArticleMarkdown(post.value.contentMarkdown, depth);
});

const showLastUpdatedNotice = computed(() => {
  if (!post.value || !bootstrap.value?.settings.article.lastUpdated.enable) return false;
  const minDays = bootstrap.value.settings.article.lastUpdated.minimumAgeDays;
  const diffDays = (Date.now() - new Date(post.value.updatedAt).getTime()) / (1000 * 60 * 60 * 24);
  return diffDays >= minDays;
});

async function runEnhancements() {
  cleanupEnhancements?.();
  cleanupEnhancements = null;
  await nextTick();
  if (!articleBody.value) return;
  cleanupEnhancements = await enhanceArticleDom(articleBody.value, {
    isDark: publicDark.value,
  });
}

async function load() {
  loading.value = true;
  notFound.value = false;
  error.value = "";
  activeToc.value = [];
  try {
    const data = await publicApi.getPost(slug.value, isPreview.value);
    if (!data) {
      notFound.value = true;
      return;
    }
    post.value = data;
    activeToc.value =
      bootstrap.value?.settings.article.toc.enable !== false ? rendered.value.toc : [];
    if (bootstrap.value?.settings.general.siteName) {
      const sep = bootstrap.value.settings.seo.titleSeparator || " - ";
      document.title = `${data.seoTitle || data.title}${sep}${bootstrap.value.settings.general.siteName}`;
    } else {
      document.title = data.seoTitle || data.title;
    }
    if (data.status === "published" && !isPreview.value) {
      void publicApi.recordView(data.slug).then((res) => {
        if (res && post.value) post.value.viewCount = res.viewCount;
      }).catch(() => {
        // Non-critical analytics
      });
    }
    await runEnhancements();
  } catch (err) {
    if (err instanceof PublicApiError && err.status === 404) {
      notFound.value = true;
    } else {
      error.value = err instanceof Error ? err.message : "文章加载失败，请重试。";
    }
  } finally {
    loading.value = false;
  }
}

function scrollToHeading(id: string) {
  mobileTocOpen.value = false;
  document.getElementById(id)?.scrollIntoView({ behavior: "smooth", block: "start" });
}

watch(publicDark, () => {
  if (post.value) void runEnhancements();
});
watch([slug, isPreview], () => void load());
onMounted(() => void load());
onBeforeUnmount(() => {
  activeToc.value = [];
  cleanupEnhancements?.();
});
</script>

<template>
  <ErrorView v-if="notFound" :code="404" />

  <v-alert v-else-if="error" type="error" variant="tonal">
    <div class="d-flex flex-wrap align-center justify-space-between ga-2">
      <span>{{ error }}</span>
      <v-btn size="small" variant="text" :prepend-icon="mdiRefresh" @click="load">重试</v-btn>
    </div>
  </v-alert>

  <v-card v-else-if="loading" rounded="lg" class="pa-6">
    <v-skeleton-loader type="heading, text@2, image, paragraph@3" />
  </v-card>

  <div v-else-if="post" class="d-flex flex-column ga-4">
    <v-alert v-if="post.status !== 'published' || isPreview" type="info" variant="tonal" density="compact">
      当前为预览模式（状态：{{ post.status }}），仅管理员可见。
    </v-alert>

    <v-card rounded="lg" class="pa-5 pa-md-8">
      <div class="d-flex flex-wrap align-center ga-3 mb-3 text-caption cb-muted">
        <span>{{ post.wordCount.toLocaleString("zh-CN") }} 字</span>
        <span class="d-inline-flex align-center ga-1">
          <v-icon :icon="mdiClockOutline" size="14" />
          约 {{ Math.max(1, Math.ceil(post.wordCount / 300)) }} 分钟
        </span>
        <span class="d-inline-flex align-center ga-1">
          <v-icon :icon="mdiEyeOutline" size="14" />
          {{ post.viewCount }} 次阅读
        </span>
      </div>

      <h1 class="text-h4 text-md-h3 font-weight-bold mb-4" style="line-height: 1.3">
        {{ post.title }}
      </h1>

      <div class="d-flex flex-wrap align-center ga-3 mb-5 text-body-2 cb-muted">
        <span class="d-inline-flex align-center ga-1">
          <v-icon :icon="mdiCalendarOutline" size="16" />
          发布于 {{ formatPublicDate(post.publishedAt) }}
        </span>
        <span v-if="post.updatedAt !== post.publishedAt">
          更新于 {{ formatPublicDate(post.updatedAt) }}
        </span>
        <RouterLink
          v-if="post.category"
          :to="`/archive?category=${encodeURIComponent(post.category.slug)}`"
          class="d-inline-flex align-center ga-1 text-primary cb-link-plain"
        >
          <v-icon :icon="mdiFolderOutline" size="16" />
          {{ post.category.name }}
        </RouterLink>
      </div>

      <div v-if="post.tags.length" class="d-flex flex-wrap ga-2 mb-5">
        <v-chip
          v-for="tag in post.tags"
          :key="tag.slug"
          :to="`/archive?tag=${encodeURIComponent(tag.slug)}`"
          size="small"
          color="secondary"
          variant="tonal"
        >
          # {{ tag.name }}
        </v-chip>
      </div>

      <div v-if="post.cover" class="mb-6">
        <img
          :src="post.cover.url"
          :alt="post.cover.alt ?? post.title"
          style="width: 100%; max-height: 28rem; object-fit: cover; border-radius: 12px; display: block"
        />
      </div>

      <!-- Mobile TOC -->
      <div v-if="rendered.toc.length" class="d-lg-none mb-5">
        <v-btn
          variant="outlined"
          color="secondary"
          size="small"
          :prepend-icon="mdiFormatListBulleted"
          @click="mobileTocOpen = !mobileTocOpen"
        >
          {{ mobileTocOpen ? "收起目录" : "文章目录" }}
        </v-btn>
        <v-sheet v-if="mobileTocOpen" border rounded="lg" class="pa-3 mt-2">
          <a
            v-for="h in rendered.toc"
            :key="h.id"
            :href="`#${h.id}`"
            class="d-block cb-link-plain text-body-2 py-1"
            :style="{ paddingLeft: `${(h.level - 1) * 12}px` }"
            @click.prevent="scrollToHeading(h.id)"
          >
            {{ h.text }}
          </a>
        </v-sheet>
      </div>

      <div
        ref="articleBody"
        class="cb-article-body markdown-body"
        v-html="rendered.html"
      />

      <!-- Series navigation -->
      <v-sheet v-if="post.series && post.seriesPosts.length" border rounded="lg" class="pa-4 mt-6">
        <div class="d-flex align-center ga-2 mb-3">
          <v-icon :icon="mdiBookOpenPageVariantOutline" color="primary" />
          <RouterLink
            :to="`/series/${encodeURIComponent(post.series.slug)}`"
            class="text-subtitle-1 font-weight-bold cb-link-plain"
          >
            系列：{{ post.series.title }}
          </RouterLink>
        </div>
        <v-list density="compact" class="pa-0 bg-transparent">
          <v-list-item
            v-for="(sp, idx) in post.seriesPosts"
            :key="sp.slug"
            :to="`/posts/${encodeURIComponent(sp.slug)}`"
            :active="sp.slug === post.slug"
            color="primary"
            rounded="lg"
          >
            <v-list-item-title class="text-body-2">
              {{ idx + 1 }}. {{ sp.title }}
            </v-list-item-title>
          </v-list-item>
        </v-list>
      </v-sheet>

      <!-- Related posts -->
      <div v-if="post.related?.length" class="mt-6 pt-5" style="border-top: 1px solid var(--cb-border)">
        <div class="text-subtitle-1 font-weight-bold mb-3">相关文章</div>
        <v-row>
          <v-col v-for="rel in post.related" :key="rel.id" cols="12" sm="6">
            <v-card :to="`/posts/${encodeURIComponent(rel.slug)}`" variant="outlined" rounded="lg" class="pa-3 fill-height">
              <div class="text-body-2 font-weight-bold mb-1">{{ rel.title }}</div>
              <div class="text-caption cb-muted">{{ formatPublicDate(rel.publishedAt) }}</div>
            </v-card>
          </v-col>
        </v-row>
      </div>
    </v-card>

    <v-alert v-if="showLastUpdatedNotice" type="info" variant="tonal" :icon="mdiInformationOutline">
      本文最后更新于 {{ formatPublicDate(post.updatedAt) }}，部分内容可能已过时，请留意时效性。
    </v-alert>

    <!-- Prev / Next -->
    <v-row>
      <v-col cols="12" md="6">
        <v-card
          v-if="post.next"
          :to="`/posts/${encodeURIComponent(post.next.slug)}`"
          rounded="lg"
          class="pa-4 d-flex align-center ga-3 fill-height"
        >
          <v-icon :icon="mdiChevronLeft" color="primary" />
          <div style="min-width: 0">
            <div class="text-caption cb-muted">上一篇（较新）</div>
            <div class="text-body-2 font-weight-bold cb-truncate">{{ post.next.title }}</div>
          </div>
        </v-card>
      </v-col>
      <v-col cols="12" md="6">
        <v-card
          v-if="post.previous"
          :to="`/posts/${encodeURIComponent(post.previous.slug)}`"
          rounded="lg"
          class="pa-4 d-flex align-center justify-end text-right ga-3 fill-height"
        >
          <div style="min-width: 0">
            <div class="text-caption cb-muted">下一篇（较早）</div>
            <div class="text-body-2 font-weight-bold cb-truncate">{{ post.previous.title }}</div>
          </div>
          <v-icon :icon="mdiChevronRight" color="primary" />
        </v-card>
      </v-col>
    </v-row>
  </div>
</template>

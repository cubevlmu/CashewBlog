<script setup lang="ts">
import { computed } from "vue";
import type { PostSummaryDto } from "../../api/types";
import { bootstrap, formatPublicDate } from "../state";
import {
  mdiCalendarOutline,
  mdiEyeOutline,
  mdiFolderOutline,
  mdiPinOutline,
} from "../../shared/icons";

const props = withDefaults(
  defineProps<{
    post: PostSummaryDto;
    index?: number;
    grid?: boolean;
  }>(),
  { index: 0, grid: false },
);

const postListCfg = computed(() => bootstrap.value?.settings.appearance.postList);
const coverOnLeft = computed(() => !props.grid && postListCfg.value?.cover === "left");
const paddingClass = computed(() => {
  switch (postListCfg.value?.cardWidth) {
    case "compact":
      return "pa-4";
    case "relaxed":
      return "pa-6";
    default:
      return "pa-5";
  }
});
</script>

<template>
  <v-card
    rounded="xl"
    class="overflow-hidden post-card cb-hover-card cb-reveal fill-height"
    :style="{ '--cb-delay': `${Math.min(index, 6) * 30}ms` }"
  >
    <div
      class="d-flex fill-height"
      :class="[
        grid ? 'flex-column' : coverOnLeft ? 'flex-column flex-md-row-reverse' : 'flex-column flex-md-row',
      ]"
    >
      <div :class="[paddingClass, 'flex-grow-1 d-flex flex-column']" style="min-width: 0">
        <div class="d-flex flex-wrap align-center ga-2 mb-2 text-caption cb-muted">
          <v-chip v-if="post.isPinned" size="x-small" color="primary" variant="flat" :prepend-icon="mdiPinOutline">
            置顶
          </v-chip>
          <span class="d-inline-flex align-center ga-1">
            <v-icon :icon="mdiCalendarOutline" size="14" />
            {{ formatPublicDate(post.publishedAt) }}
          </span>
          <RouterLink
            v-if="post.category"
            :to="`/archive?category=${encodeURIComponent(post.category.slug)}`"
            class="d-inline-flex align-center ga-1 text-primary cb-link-plain"
          >
            <v-icon :icon="mdiFolderOutline" size="14" />
            {{ post.category.name }}
          </RouterLink>
          <span class="d-inline-flex align-center ga-1">
            <v-icon :icon="mdiEyeOutline" size="14" />
            {{ post.viewCount }}
          </span>
          <span>{{ post.wordCount }} 字</span>
        </div>

        <RouterLink
          :to="`/posts/${encodeURIComponent(post.slug)}`"
          class="post-card-title text-h6 font-weight-bold cb-link-plain mb-2"
        >
          {{ post.title }}
        </RouterLink>

        <p v-if="post.description" class="ma-0 mb-3 text-body-2 cb-muted post-card-desc">
          {{ post.description }}
        </p>

        <div v-if="post.tags.length" class="d-flex flex-wrap ga-1 mt-auto pt-1">
          <v-chip
            v-for="tag in post.tags"
            :key="tag.slug"
            :to="`/archive?tag=${encodeURIComponent(tag.slug)}`"
            size="x-small"
            rounded="pill"
            color="secondary"
            variant="tonal"
          >
            # {{ tag.name }}
          </v-chip>
        </div>
      </div>

      <RouterLink
        v-if="post.cover"
        :to="`/posts/${encodeURIComponent(post.slug)}`"
        class="post-card-cover"
        :class="{ 'post-card-cover--grid': grid }"
      >
        <img
          :src="post.cover.thumbUrl ?? post.cover.url"
          :alt="post.cover.alt ?? post.title"
          loading="lazy"
        />
      </RouterLink>
    </div>
  </v-card>
</template>

<style scoped>
.post-card-title {
  transition: color 0.18s cubic-bezier(0.2, 0, 0, 1);
}
.post-card:hover .post-card-title {
  color: var(--cb-primary);
  text-decoration: none;
}
.post-card-desc {
  line-height: 1.65;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.post-card-cover {
  display: block;
  width: 100%;
  height: 12rem;
  flex-shrink: 0;
  overflow: hidden;
  background: var(--cb-soft);
}
@media (min-width: 960px) {
  .post-card-cover:not(.post-card-cover--grid) {
    width: 15rem;
    height: auto;
    min-height: 11.5rem;
  }
}
.post-card-cover--grid {
  order: -1;
  height: 12.5rem;
}
.post-card-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 0.35s cubic-bezier(0.2, 0, 0, 1);
}
.post-card:hover .post-card-cover img {
  transform: scale(1.04);
}

@media (prefers-reduced-motion: reduce) {
  .post-card-cover img {
    transition: none;
  }
  .post-card:hover .post-card-cover img {
    transform: none;
  }
}
</style>

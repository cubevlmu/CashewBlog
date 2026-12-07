<script setup lang="ts">
import type { PostSummaryDto } from "../../api/types";
import { formatPublicDate } from "../state";
import {
  mdiCalendarOutline,
  mdiEyeOutline,
  mdiFolderOutline,
  mdiPinOutline,
} from "../../shared/icons";

defineProps<{ post: PostSummaryDto }>();
</script>

<template>
  <v-card rounded="lg" class="overflow-hidden post-card">
    <div class="d-flex flex-column flex-md-row">
      <div class="pa-5 flex-grow-1 d-flex flex-column" style="min-width: 0">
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
          class="text-h6 font-weight-bold cb-link-plain mb-2"
        >
          {{ post.title }}
        </RouterLink>

        <p v-if="post.description" class="ma-0 mb-3 text-body-2 cb-muted" style="line-height: 1.65">
          {{ post.description }}
        </p>

        <div v-if="post.tags.length" class="d-flex flex-wrap ga-1 mt-auto pt-1">
          <v-chip
            v-for="tag in post.tags"
            :key="tag.slug"
            :to="`/archive?tag=${encodeURIComponent(tag.slug)}`"
            size="x-small"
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
.post-card {
  transition: box-shadow 0.2s;
}
.post-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.06);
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
  .post-card-cover {
    width: 15rem;
    height: auto;
    min-height: 11rem;
  }
}
.post-card-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
</style>

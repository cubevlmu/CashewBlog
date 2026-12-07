<script setup lang="ts">
import { computed, ref } from "vue";
import { Icon } from "@iconify/vue";
import { activeToc, bootstrap, formatPublicDate, type TocHeading } from "../state";
import type { SidebarPage, SidebarWidget } from "../../api/types";
import {
  mdiAccountOutline,
  mdiBookOpenPageVariantOutline,
  mdiBullhornOutline,
  mdiChartLine,
  mdiChevronDown,
  mdiFileDocumentEditOutline,
  mdiFolderOutline,
  mdiOpenInNew,
  mdiTagMultipleOutline,
} from "../../shared/icons";

const props = defineProps<{ page: SidebarPage }>();

const settings = computed(() => bootstrap.value?.settings);
const sidebarEnabled = computed(() => settings.value?.sidebar.enable !== false);

const visibleWidgets = computed(() => {
  const list = settings.value?.sidebar.widgets ?? [];
  return list.filter(
    (w) =>
      w.enable &&
      (w.pages.length === 0 || w.pages.includes(props.page)) &&
      !(w.type === "announcement" && !settings.value?.announcement.enable) &&
      !(w.type === "toc" && activeToc.value.length === 0),
  );
});

const expanded = ref<Record<string, boolean>>({});
function toggleExpand(key: string) {
  expanded.value[key] = !expanded.value[key];
}

function visibleItems<T>(items: T[], widget: SidebarWidget, key: string): T[] {
  if (!widget.collapseAfter || expanded.value[key]) return items;
  return items.slice(0, widget.collapseAfter);
}

function scrollToHeading(item: TocHeading) {
  const el = document.getElementById(item.id);
  if (el) el.scrollIntoView({ behavior: "smooth", block: "start" });
}
</script>

<template>
  <aside v-if="sidebarEnabled && bootstrap" class="d-flex flex-column ga-4">
    <template v-for="(widget, idx) in visibleWidgets" :key="`${widget.type}-${idx}`">
      <!-- Profile -->
      <v-card v-if="widget.type === 'profile'" rounded="lg" class="pa-5 text-center">
        <v-avatar size="80" class="mb-3" color="primary" variant="tonal">
          <img
            v-if="settings?.profile.avatar"
            :src="settings.profile.avatar"
            :alt="settings.profile.name"
            style="width: 100%; height: 100%; object-fit: cover"
          />
          <v-icon v-else :icon="mdiAccountOutline" size="40" />
        </v-avatar>
        <div class="text-subtitle-1 font-weight-bold">{{ settings?.profile.name || settings?.general.siteName }}</div>
        <p v-if="settings?.profile.bio" class="ma-0 mt-1 text-body-2 cb-muted">
          {{ settings.profile.bio }}
        </p>
        <div v-if="settings?.profile.links.length" class="d-flex flex-wrap justify-center ga-2 mt-3">
          <v-btn
            v-for="link in settings.profile.links"
            :key="link.url"
            :href="link.url"
            target="_blank"
            rel="noopener"
            variant="tonal"
            color="primary"
            size="small"
            :title="link.name"
          >
            <Icon v-if="link.icon" :icon="link.icon" width="16" height="16" class="mr-1" />
            <span>{{ link.name }}</span>
          </v-btn>
        </div>
      </v-card>

      <!-- Announcement -->
      <v-card v-else-if="widget.type === 'announcement' && settings?.announcement.enable" rounded="lg" class="pa-4">
        <div class="d-flex align-center ga-2 mb-2">
          <v-icon :icon="mdiBullhornOutline" size="18" color="primary" />
          <span class="text-subtitle-2 font-weight-bold">
            {{ settings.announcement.title || "站点公告" }}
          </span>
        </div>
        <p class="ma-0 text-body-2" style="white-space: pre-line">{{ settings.announcement.content }}</p>
        <div v-if="settings.announcement.link.enable && settings.announcement.link.url" class="mt-2">
          <v-btn
            :href="settings.announcement.link.url"
            :target="settings.announcement.link.external ? '_blank' : undefined"
            :rel="settings.announcement.link.external ? 'noopener' : undefined"
            variant="text"
            color="primary"
            size="small"
            class="px-0"
            :append-icon="settings.announcement.link.external ? mdiOpenInNew : undefined"
          >
            {{ settings.announcement.link.text || "了解更多" }}
          </v-btn>
        </div>
      </v-card>

      <!-- TOC -->
      <v-card v-else-if="widget.type === 'toc' && activeToc.length" rounded="lg" class="pa-4">
        <div class="text-subtitle-2 font-weight-bold mb-2">目录</div>
        <nav aria-label="文章目录" class="d-flex flex-column ga-1">
          <a
            v-for="heading in activeToc"
            :key="heading.id"
            :href="`#${heading.id}`"
            class="cb-link-plain text-body-2 py-1 cb-truncate"
            :style="{ paddingLeft: `${(heading.level - 1) * 12}px` }"
            @click.prevent="scrollToHeading(heading)"
          >
            {{ heading.text }}
          </a>
        </nav>
      </v-card>

      <!-- Categories -->
      <v-card v-else-if="widget.type === 'categories' && bootstrap.categories.length" rounded="lg" class="pa-4">
        <div class="d-flex align-center justify-space-between mb-2">
          <span class="d-flex align-center ga-2 text-subtitle-2 font-weight-bold">
            <v-icon :icon="mdiFolderOutline" size="18" color="primary" />
            分类
          </span>
          <RouterLink to="/categories" class="text-caption text-primary cb-link-plain">全部</RouterLink>
        </div>
        <v-list density="compact" class="pa-0 bg-transparent">
          <v-list-item
            v-for="cat in visibleItems(bootstrap.categories, widget, `cat-${idx}`)"
            :key="cat.slug"
            :to="`/archive?category=${encodeURIComponent(cat.slug)}`"
            rounded="lg"
            class="px-2"
          >
            <v-list-item-title class="text-body-2">{{ cat.name }}</v-list-item-title>
            <template #append>
              <v-chip size="x-small" color="secondary" variant="tonal">{{ cat.count }}</v-chip>
            </template>
          </v-list-item>
        </v-list>
        <v-btn
          v-if="widget.collapseAfter && bootstrap.categories.length > widget.collapseAfter"
          variant="text"
          size="small"
          color="secondary"
          block
          :append-icon="mdiChevronDown"
          @click="toggleExpand(`cat-${idx}`)"
        >
          {{ expanded[`cat-${idx}`] ? "收起" : `展开全部 (${bootstrap.categories.length})` }}
        </v-btn>
      </v-card>

      <!-- Tags -->
      <v-card v-else-if="widget.type === 'tags' && bootstrap.tags.length" rounded="lg" class="pa-4">
        <div class="d-flex align-center justify-space-between mb-3">
          <span class="d-flex align-center ga-2 text-subtitle-2 font-weight-bold">
            <v-icon :icon="mdiTagMultipleOutline" size="18" color="primary" />
            标签
          </span>
          <RouterLink to="/tags" class="text-caption text-primary cb-link-plain">全部</RouterLink>
        </div>
        <div class="d-flex flex-wrap ga-2">
          <v-chip
            v-for="tag in visibleItems(bootstrap.tags, widget, `tag-${idx}`)"
            :key="tag.slug"
            :to="`/archive?tag=${encodeURIComponent(tag.slug)}`"
            size="small"
            color="primary"
            variant="tonal"
          >
            {{ tag.name }}
            <span class="ml-1 text-caption" style="opacity: 0.75">{{ tag.count }}</span>
          </v-chip>
        </div>
        <v-btn
          v-if="widget.collapseAfter && bootstrap.tags.length > widget.collapseAfter"
          variant="text"
          size="small"
          color="secondary"
          block
          class="mt-2"
          @click="toggleExpand(`tag-${idx}`)"
        >
          {{ expanded[`tag-${idx}`] ? "收起" : `展开全部 (${bootstrap.tags.length})` }}
        </v-btn>
      </v-card>

      <!-- Series -->
      <v-card v-else-if="widget.type === 'series' && bootstrap.series.length" rounded="lg" class="pa-4">
        <div class="d-flex align-center justify-space-between mb-2">
          <span class="d-flex align-center ga-2 text-subtitle-2 font-weight-bold">
            <v-icon :icon="mdiBookOpenPageVariantOutline" size="18" color="primary" />
            系列
          </span>
          <RouterLink to="/series" class="text-caption text-primary cb-link-plain">全部</RouterLink>
        </div>
        <v-list density="compact" class="pa-0 bg-transparent">
          <v-list-item
            v-for="s in visibleItems(bootstrap.series.filter((item) => item.count > 0), widget, `series-${idx}`)"
            :key="s.slug"
            :to="`/series/${encodeURIComponent(s.slug)}`"
            rounded="lg"
            class="px-2"
          >
            <v-list-item-title class="text-body-2">{{ s.title }}</v-list-item-title>
            <template #append>
              <v-chip size="x-small" color="secondary" variant="tonal">{{ s.count }}</v-chip>
            </template>
          </v-list-item>
        </v-list>
      </v-card>

      <!-- Recent Posts -->
      <v-card v-else-if="widget.type === 'recentPosts' && bootstrap.recentPosts.length" rounded="lg" class="pa-4">
        <div class="d-flex align-center ga-2 mb-2">
          <v-icon :icon="mdiFileDocumentEditOutline" size="18" color="primary" />
          <span class="text-subtitle-2 font-weight-bold">近期文章</span>
        </div>
        <v-list density="compact" class="pa-0 bg-transparent">
          <v-list-item
            v-for="rp in bootstrap.recentPosts"
            :key="rp.slug"
            :to="`/posts/${encodeURIComponent(rp.slug)}`"
            rounded="lg"
            class="px-2"
          >
            <v-list-item-title class="text-body-2">{{ rp.title }}</v-list-item-title>
            <v-list-item-subtitle class="text-caption">
              {{ formatPublicDate(rp.publishedAt) }}
            </v-list-item-subtitle>
          </v-list-item>
        </v-list>
      </v-card>

      <!-- Site Stats -->
      <v-card v-else-if="widget.type === 'stats'" rounded="lg" class="pa-4">
        <div class="d-flex align-center ga-2 mb-3">
          <v-icon :icon="mdiChartLine" size="18" color="primary" />
          <span class="text-subtitle-2 font-weight-bold">站点统计</span>
        </div>
        <div class="d-flex flex-column ga-2 text-body-2">
          <div class="d-flex justify-space-between">
            <span class="cb-muted">文章数量</span>
            <span class="font-weight-bold">{{ bootstrap.stats.postCount }}</span>
          </div>
          <div class="d-flex justify-space-between">
            <span class="cb-muted">总字数</span>
            <span class="font-weight-bold">{{ bootstrap.stats.totalWords.toLocaleString("zh-CN") }}</span>
          </div>
          <div class="d-flex justify-space-between">
            <span class="cb-muted">总阅读</span>
            <span class="font-weight-bold">{{ bootstrap.stats.totalViews.toLocaleString("zh-CN") }}</span>
          </div>
          <div v-if="bootstrap.stats.siteAgeDays !== null" class="d-flex justify-space-between">
            <span class="cb-muted">已运行</span>
            <span class="font-weight-bold">{{ bootstrap.stats.siteAgeDays }} 天</span>
          </div>
        </div>
      </v-card>
    </template>
  </aside>
</template>

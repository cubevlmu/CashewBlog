<script setup lang="ts">
import { computed, ref } from "vue";
import { Icon } from "@iconify/vue";
import {
  activeHeadingId,
  activeToc,
  announcementDismissed,
  bootstrap,
  dismissAnnouncement,
  formatPublicDate,
  type TocHeading,
} from "../state";
import type { SidebarPage, SidebarWidget } from "../../api/types";
import {
  mdiAccountOutline,
  mdiBookOpenPageVariantOutline,
  mdiBullhornOutline,
  mdiChartLine,
  mdiChevronDown,
  mdiClose,
  mdiFileDocumentEditOutline,
  mdiFolderOutline,
  mdiFormatListBulleted,
  mdiOpenInNew,
  mdiTagMultipleOutline,
} from "../../shared/icons";

const props = withDefaults(
  defineProps<{
    page: SidebarPage;
    column?: "primary" | "secondary" | "all";
  }>(),
  { column: "all" },
);

const settings = computed(() => bootstrap.value?.settings);
const sidebarEnabled = computed(() => settings.value?.sidebar.enable !== false);

const announcementSig = computed(() => {
  const ann = settings.value?.announcement;
  return ann ? `${ann.title}::${ann.content}` : "";
});

function isWidgetVisible(w: SidebarWidget): boolean {
  if (!w.enable) return false;
  if (props.column !== "all" && (w.column ?? "primary") !== props.column) return false;
  if (w.pages.length > 0 && !w.pages.includes(props.page)) return false;
  if (w.type === "announcement") {
    if (!settings.value?.announcement.enable || announcementDismissed.value) return false;
  }
  if (w.type === "toc" && activeToc.value.length === 0) return false;
  return true;
}

const topWidgets = computed(() =>
  (settings.value?.sidebar.widgets ?? []).filter(
    (w) => w.slot === "top" && isWidgetVisible(w),
  ),
);

const stickyWidgets = computed(() =>
  (settings.value?.sidebar.widgets ?? []).filter(
    (w) => w.slot !== "top" && isWidgetVisible(w),
  ),
);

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
  <aside
    v-if="sidebarEnabled && bootstrap && (topWidgets.length > 0 || stickyWidgets.length > 0)"
    class="d-flex flex-column ga-4 fill-height"
  >
    <div v-if="topWidgets.length" class="d-flex flex-column ga-4">
      <template v-for="(widget, idx) in topWidgets" :key="`top-${widget.type}-${idx}`">
        <!-- Profile -->
        <v-card
          v-if="widget.type === 'profile'"
          rounded="lg"
          class="pa-5 text-center cb-reveal"
          :style="{ '--cb-delay': `${idx * 55}ms` }"
        >
          <v-avatar size="84" class="mb-3 cb-profile-avatar" color="primary" variant="tonal">
            <img
              v-if="settings?.profile.avatar"
              :src="settings.profile.avatar"
              :alt="settings.profile.name"
              style="width: 100%; height: 100%; object-fit: cover"
            />
            <v-icon v-else :icon="mdiAccountOutline" size="40" />
          </v-avatar>
          <div class="text-subtitle-1 font-weight-bold">
            {{ settings?.profile.name || settings?.general.siteName }}
          </div>
          <div class="cb-profile-accent mx-auto my-2" />
          <p v-if="settings?.profile.bio" class="ma-0 text-body-2 cb-muted" style="line-height: 1.55">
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
        <v-card
          v-else-if="widget.type === 'announcement' && settings?.announcement.enable"
          rounded="lg"
          class="pa-4 cb-reveal"
          :style="{ '--cb-delay': `${idx * 55}ms` }"
        >
          <div class="d-flex align-center justify-space-between ga-2 mb-2">
            <div class="d-flex align-center ga-2">
              <v-icon :icon="mdiBullhornOutline" size="18" color="primary" />
              <span class="text-subtitle-2 font-weight-bold">
                {{ settings.announcement.title || "站点公告" }}
              </span>
            </div>
            <v-btn
              v-if="settings.announcement.closable"
              :icon="mdiClose"
              variant="text"
              size="x-small"
              color="secondary"
              aria-label="关闭公告"
              @click="dismissAnnouncement(announcementSig)"
            />
          </div>
          <p class="ma-0 text-body-2" style="white-space: pre-line; line-height: 1.6">{{ settings.announcement.content }}</p>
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

        <!-- Stats -->
        <v-card
          v-else-if="widget.type === 'stats'"
          rounded="lg"
          class="pa-4 cb-reveal"
          :style="{ '--cb-delay': `${idx * 55}ms` }"
        >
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
    </div>

    <div v-if="stickyWidgets.length" class="d-flex flex-column ga-4 cb-sidebar-sticky">
      <template v-for="(widget, idx) in stickyWidgets" :key="`sticky-${widget.type}-${idx}`">
        <!-- TOC -->
        <v-card
          v-if="widget.type === 'toc' && activeToc.length"
          rounded="lg"
          class="pa-4 cb-reveal"
          :style="{ '--cb-delay': `${(topWidgets.length + idx) * 55}ms` }"
        >
          <div class="d-flex align-center ga-2 mb-2">
            <v-icon :icon="mdiFormatListBulleted" size="18" color="primary" />
            <span class="text-subtitle-2 font-weight-bold">文章目录</span>
          </div>
          <nav aria-label="文章目录" class="cb-toc-scroll">
            <v-list density="compact" class="pa-0 bg-transparent">
              <v-list-item
                v-for="heading in activeToc"
                :key="heading.id"
                rounded="lg"
                :active="activeHeadingId === heading.id"
                color="primary"
                class="cb-toc-item"
                :style="{ paddingLeft: `${8 + (heading.level - 1) * 12}px` }"
                @click="scrollToHeading(heading)"
              >
                <v-list-item-title class="text-body-2">{{ heading.text }}</v-list-item-title>
              </v-list-item>
            </v-list>
          </nav>
        </v-card>

        <!-- Categories -->
        <v-card
          v-else-if="widget.type === 'categories' && bootstrap.categories.length"
          rounded="lg"
          class="pa-4 cb-reveal"
          :style="{ '--cb-delay': `${(topWidgets.length + idx) * 55}ms` }"
        >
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
        <v-card
          v-else-if="widget.type === 'tags' && bootstrap.tags.length"
          rounded="lg"
          class="pa-4 cb-reveal"
          :style="{ '--cb-delay': `${(topWidgets.length + idx) * 55}ms` }"
        >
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
        <v-card
          v-else-if="widget.type === 'series' && bootstrap.series.filter((s) => s.count > 0).length"
          rounded="lg"
          class="pa-4 cb-reveal"
          :style="{ '--cb-delay': `${(topWidgets.length + idx) * 55}ms` }"
        >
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
          <v-btn
            v-if="widget.collapseAfter && bootstrap.series.filter((item) => item.count > 0).length > widget.collapseAfter"
            variant="text"
            size="small"
            color="secondary"
            block
            :append-icon="mdiChevronDown"
            @click="toggleExpand(`series-${idx}`)"
          >
            {{ expanded[`series-${idx}`] ? "收起" : `展开全部 (${bootstrap.series.filter((item) => item.count > 0).length})` }}
          </v-btn>
        </v-card>

        <!-- Recent Posts -->
        <v-card
          v-else-if="widget.type === 'recentPosts' && bootstrap.recentPosts.length"
          rounded="lg"
          class="pa-4 cb-reveal"
          :style="{ '--cb-delay': `${(topWidgets.length + idx) * 55}ms` }"
        >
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

        <!-- Fallback Profile / Announcement / Stats if assigned to sticky slot -->
        <v-card
          v-else-if="widget.type === 'profile'"
          rounded="lg"
          class="pa-5 text-center cb-reveal"
          :style="{ '--cb-delay': `${(topWidgets.length + idx) * 55}ms` }"
        >
          <v-avatar size="72" class="mb-3" color="primary" variant="tonal">
            <img
              v-if="settings?.profile.avatar"
              :src="settings.profile.avatar"
              :alt="settings.profile.name"
              style="width: 100%; height: 100%; object-fit: cover"
            />
            <v-icon v-else :icon="mdiAccountOutline" size="36" />
          </v-avatar>
          <div class="text-subtitle-1 font-weight-bold">
            {{ settings?.profile.name || settings?.general.siteName }}
          </div>
        </v-card>

        <v-card
          v-else-if="widget.type === 'stats'"
          rounded="lg"
          class="pa-4 cb-reveal"
          :style="{ '--cb-delay': `${(topWidgets.length + idx) * 55}ms` }"
        >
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
          </div>
        </v-card>
      </template>
    </div>
  </aside>
</template>

<style scoped>
.cb-profile-avatar {
  transition: transform 0.25s cubic-bezier(0.2, 0, 0, 1);
}
.cb-profile-avatar:hover {
  transform: scale(1.05);
}
.cb-profile-accent {
  width: 1.5rem;
  height: 0.25rem;
  border-radius: 999px;
  background: var(--cb-primary);
}
@media (min-width: 1280px) {
  .cb-sidebar-sticky {
    position: sticky;
    top: 80px;
  }
}
.cb-toc-scroll {
  max-height: min(60vh, 26rem);
  overflow-y: auto;
}
.cb-toc-item {
  transition: background-color 0.16s ease, color 0.16s ease;
}
</style>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import DashboardWidget from "../components/DashboardWidget.vue";
import { GridLayout, GridItem } from "grid-layout-plus";
import { http } from "../api/http";
import type {
  AnalyticsOverviewDto,
  SiteSettings,
  SystemInfoDto,
} from "../api/types";
import { attempt } from "../state";
import { requestConfirm } from "../shared/confirm";
import {
  mdiCheck,
  mdiEyeOffOutline,
  mdiEyeOutline,
  mdiRefresh,
  mdiRestore,
  mdiViewGridOutline,
} from "../shared/icons";

const mobileQuery = window.matchMedia("(max-width: 767px)");
const isMobile = ref(mobileQuery.matches);
const updateMobile = (event: MediaQueryListEvent) => {
  isMobile.value = event.matches;
};
mobileQuery.addEventListener("change", updateMobile);
onBeforeUnmount(() => mobileQuery.removeEventListener("change", updateMobile));

const overview = ref<AnalyticsOverviewDto>();
const info = ref<SystemInfoDto>();
type Placement = { i: string; x: number; y: number; w: number; h: number };
const layout = ref<Placement[]>([]);
const hidden = ref<string[]>([]);
const edit = ref(false);
const saved = ref(false);
let snapshot = "";

const names: Record<string, string> = {
  totalPosts: "文章总数",
  drafts: "草稿",
  trash: "回收站",
  totalViews: "总访问量",
  todayViews: "今日访问量",
  viewsTrend: "访问趋势",
  popularPosts: "热门文章",
  recentPosts: "最近文章",
  runtime: "运行环境",
  cpu: "CPU",
  memory: "内存",
  disk: "磁盘",
  database: "数据库",
  mediaStorage: "媒体存储",
};
const allIds = Object.keys(names);
const visibleLayout = computed(() =>
  [...layout.value]
    .filter((w) => !hidden.value.includes(w.i))
    .sort((a, b) => a.y - b.y || a.x - b.x),
);
const loading = ref(false);

async function refresh() {
  loading.value = true;
  await attempt(async () => {
    [overview.value, info.value] = await Promise.all([
      http.get<AnalyticsOverviewDto>("/api/admin/analytics/overview", {
        range: "30d",
      }),
      http.get<SystemInfoDto>("/api/admin/system/info"),
    ]);
  });
  loading.value = false;
}

function applySettings(settings: SiteSettings) {
  layout.value = settings.dashboard.widgets.map((w) => ({
    i: w.id,
    x: w.x,
    y: w.y,
    w: w.w,
    h: w.h,
  }));
  for (const [index, id] of allIds.entries())
    if (!layout.value.some((w) => w.i === id))
      layout.value.push({
        i: id,
        x: (index % 3) * 4,
        y: Math.floor(index / 3) * 3,
        w: 4,
        h: 3,
      });
  hidden.value = settings.dashboard.widgets
    .filter((w) => !w.visible)
    .map((w) => w.id);
}

function startEdit() {
  snapshot = JSON.stringify({ layout: layout.value, hidden: hidden.value });
  saved.value = false;
  edit.value = true;
}
function cancelEdit() {
  const previous = JSON.parse(snapshot) as { layout: Placement[]; hidden: string[] };
  layout.value = previous.layout;
  hidden.value = previous.hidden;
  edit.value = false;
}
function toggleWidget(id: string) {
  hidden.value = hidden.value.includes(id)
    ? hidden.value.filter((item) => item !== id)
    : [...hidden.value, id];
}
function resetLayout() {
  requestConfirm({
    header: "恢复默认布局",
    message: "仪表盘将恢复默认的组件、位置与大小，确定继续？",
    acceptLabel: "恢复默认",
    rejectLabel: "取消",
    accept: () =>
      attempt(async () => {
        applySettings(
          await http.post<SiteSettings>("/api/admin/settings/reset/dashboard"),
        );
        saved.value = true;
        edit.value = false;
      }),
  });
}
async function save() {
  await attempt(async () => {
    await http.put("/api/admin/settings", {
      dashboard: {
        widgets: layout.value.map((w) => ({
          id: w.i,
          x: w.x,
          y: w.y,
          w: w.w,
          h: w.h,
          visible: !hidden.value.includes(w.i),
        })),
      },
    });
    saved.value = true;
    edit.value = false;
  });
}

onMounted(async () => {
  await refresh();
  await attempt(async () =>
    applySettings(await http.get<SiteSettings>("/api/admin/settings")),
  );
});
</script>

<template>
  <div class="d-flex flex-column ga-4">
    <div class="d-flex flex-wrap align-center justify-space-between ga-3">
      <p class="ma-0 text-body-2 cb-muted">过去 30 天的站点概览</p>
      <div v-if="!edit" class="d-flex align-center ga-2">
        <v-btn
          size="small"
          variant="outlined"
          color="secondary"
          :prepend-icon="mdiRefresh"
          :loading="loading"
          @click="refresh"
        >
          刷新
        </v-btn>
        <v-btn
          size="small"
          variant="text"
          color="secondary"
          :prepend-icon="mdiViewGridOutline"
          class="d-none d-md-inline-flex"
          @click="startEdit"
        >
          调整布局
        </v-btn>
      </div>
    </div>

    <v-alert v-if="saved" type="success" variant="tonal" closable @click:close="saved = false">
      布局已保存
    </v-alert>

    <v-card
      v-if="edit && !isMobile"
      rounded="lg"
      class="pa-4"
      style="position: sticky; top: 0; z-index: 20; border: 1px dashed var(--cb-primary)"
      role="region"
      aria-label="布局编辑"
    >
      <div class="d-flex flex-wrap align-center justify-space-between ga-3">
        <div class="d-flex align-center ga-3" style="min-width: 0">
          <v-avatar color="primary" size="36" rounded="lg">
            <v-icon :icon="mdiViewGridOutline" />
          </v-avatar>
          <div style="min-width: 0">
            <div class="text-body-2 font-weight-bold">正在调整仪表盘布局</div>
            <div class="text-caption cb-muted">
              拖动组件移动位置，拖动右下角调整大小，点击眼睛图标隐藏或显示组件。
            </div>
          </div>
        </div>
        <div class="d-flex ga-2" style="flex-shrink: 0">
          <v-btn variant="text" color="secondary" size="small" :prepend-icon="mdiRestore" @click="resetLayout">
            恢复默认
          </v-btn>
          <v-btn variant="outlined" color="secondary" size="small" @click="cancelEdit">
            取消
          </v-btn>
          <v-btn color="primary" size="small" :prepend-icon="mdiCheck" @click="save">
            保存布局
          </v-btn>
        </div>
      </div>

      <div v-if="hidden.length" class="d-flex flex-wrap align-center ga-2 mt-3 pt-3" style="border-top: 1px solid var(--cb-border)">
        <span class="text-caption cb-muted">已隐藏 {{ hidden.length }} 个组件，点击恢复显示：</span>
        <v-btn
          v-for="id in hidden"
          :key="id"
          size="x-small"
          variant="outlined"
          color="secondary"
          rounded="pill"
          :prepend-icon="mdiEyeOutline"
          @click="toggleWidget(id)"
        >
          {{ names[id] ?? id }}
        </v-btn>
      </div>
    </v-card>

    <div v-if="!isMobile">
      <GridLayout
        v-if="layout.length"
        v-model:layout="layout"
        :col-num="12"
        :row-height="70"
        :margin="[16, 16]"
        :is-draggable="edit"
        :is-resizable="edit"
        :responsive="false"
        :class="{ 'dashboard-editing': edit }"
      >
        <GridItem
          v-for="widget in layout"
          v-show="edit || !hidden.includes(widget.i)"
          :key="widget.i"
          v-bind="widget"
        >
          <div class="position-relative fill-height" :style="edit ? 'cursor: move' : ''">
            <DashboardWidget
              :id="widget.i"
              :title="names[widget.i] ?? widget.i"
              :overview="overview"
              :info="info"
              :style="edit && hidden.includes(widget.i) ? 'opacity: 0.4; filter: grayscale(1)' : ''"
            />
            <div v-if="edit" class="position-absolute d-flex align-center ga-1" style="top: -14px; right: 16px; z-index: 10">
              <v-chip v-if="hidden.includes(widget.i)" size="x-small" color="secondary">已隐藏</v-chip>
              <v-btn
                :icon="hidden.includes(widget.i) ? mdiEyeOffOutline : mdiEyeOutline"
                size="x-small"
                :variant="hidden.includes(widget.i) ? 'outlined' : 'flat'"
                :color="hidden.includes(widget.i) ? 'secondary' : 'primary'"
                :aria-label="`${hidden.includes(widget.i) ? '显示' : '隐藏'}${names[widget.i] ?? widget.i}`"
                :title="hidden.includes(widget.i) ? '显示组件' : '隐藏组件'"
                @click="toggleWidget(widget.i)"
              />
            </div>
          </div>
        </GridItem>
      </GridLayout>
    </div>

    <v-row v-else>
      <v-col
        v-for="widget in visibleLayout"
        :key="widget.i"
        cols="12"
        :sm="['viewsTrend', 'popularPosts', 'recentPosts'].includes(widget.i) ? 12 : 6"
      >
        <DashboardWidget
          :id="widget.i"
          :title="names[widget.i] ?? widget.i"
          :overview="overview"
          :info="info"
        />
      </v-col>
    </v-row>
  </div>
</template>

<style scoped>
.dashboard-editing :deep(.vgl-item:not(.vgl-item--placeholder)) {
  border-radius: 12px;
  outline: 2px dashed var(--cb-border);
  outline-offset: 2px;
}
.dashboard-editing :deep(.vgl-item--placeholder) {
  border-radius: 12px;
  background: var(--cb-primary-soft);
  opacity: 1;
}
</style>

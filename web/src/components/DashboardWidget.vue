<script setup lang="ts">
import { computed } from "vue";
import ChartCanvas from "./ChartCanvas.vue";
import type { AnalyticsOverviewDto, SystemInfoDto } from "../api/types";
import {
  bytesLabel,
  dateLabel,
  statusLabel,
  statusSeverity,
} from "../state";
import { dark } from "../theme";
import {
  mdiChartLine,
  mdiDatabaseOutline,
  mdiEyeOutline,
  mdiFileDocumentEditOutline,
  mdiImageMultipleOutline,
  mdiPencilOutline,
  mdiTrashCanOutline,
} from "../shared/icons";

const props = defineProps<{
  id: string;
  title: string;
  overview?: AnalyticsOverviewDto;
  info?: SystemInfoDto;
}>();

const icons: Record<string, string> = {
  totalPosts: mdiFileDocumentEditOutline,
  drafts: mdiPencilOutline,
  trash: mdiTrashCanOutline,
  totalViews: mdiEyeOutline,
  todayViews: mdiChartLine,
  viewsTrend: mdiChartLine,
  popularPosts: mdiEyeOutline,
  recentPosts: mdiFileDocumentEditOutline,
  runtime: mdiDatabaseOutline,
  cpu: mdiChartLine,
  memory: mdiDatabaseOutline,
  disk: mdiDatabaseOutline,
  database: mdiDatabaseOutline,
  mediaStorage: mdiImageMultipleOutline,
};

const metric = computed(() =>
  ["totalPosts", "drafts", "trash", "totalViews", "todayViews"].includes(props.id),
);
const value = computed(() => {
  const info = props.info;
  const overview = props.overview;
  if (!info || !overview) return "—";
  if (metric.value)
    return overview[props.id as "totalPosts"].toLocaleString("zh-CN");
  switch (props.id) {
    case "cpu":
      return info.cpuUsagePercent === null
        ? "—"
        : `${info.cpuUsagePercent.toFixed(1)}%`;
    case "memory":
      return bytesLabel(info.processMemoryBytes);
    case "disk":
      return bytesLabel(info.uploadsDisk.freeBytes);
    case "database":
      return info.database.healthy ? "运行正常" : "连接异常";
    case "mediaStorage":
      return `${info.mediaCount} 个文件`;
    case "runtime":
      return `CashewBlog ${info.version}`;
    default:
      return "—";
  }
});
const detail = computed(() => {
  const info = props.info;
  const overview = props.overview;
  if (!info || !overview) return "";
  switch (props.id) {
    case "totalPosts":
      return `已发布 ${overview.publishedPosts} · 私密 ${overview.privatePosts}`;
    case "drafts":
      return "等待下一次灵感，继续创作";
    case "trash":
      return "30 天内可以恢复";
    case "totalViews":
      return "公开文章累计阅读量";
    case "todayViews":
      return `统计时区 ${overview.timezone}`;
    case "cpu":
      return `${info.processorCount} 核 · 应用进程使用率`;
    case "memory":
      return `系统内存 ${bytesLabel(info.systemMemoryTotalBytes)}`;
    case "disk":
      return `媒体磁盘可用 / 总计 ${bytesLabel(info.uploadsDisk.totalBytes)}`;
    case "database":
      return `PostgreSQL ${info.database.serverVersion ?? "—"} · ${info.database.latencyMs ?? "—"} ms`;
    case "mediaStorage":
      return `占用 ${bytesLabel(info.uploadsUsageBytes)}`;
    case "runtime":
      return `${info.dotnetVersion} · 已运行 ${Math.floor(info.uptimeSeconds / 60)} 分钟`;
    default:
      return "";
  }
});
const chart = computed(() => ({
  labels: props.overview?.daily.map((d) => d.date.slice(5)) ?? [],
  datasets: [
    {
      label: "阅读量",
      data: props.overview?.daily.map((d) => d.views) ?? [],
      borderColor: "#ea580c",
      backgroundColor: dark.value ? "rgba(234, 88, 12, 0.16)" : "rgba(255, 247, 237, 0.8)",
      fill: true,
      tension: 0.35,
      pointRadius: 0,
      borderWidth: 2,
    },
  ],
}));
const chartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: false as const,
  plugins: { legend: { display: false } },
  scales: {
    x: {
      grid: { display: false },
      ticks: { maxTicksLimit: 8, color: dark.value ? "#a1a1aa" : "#64748b" },
    },
    y: {
      beginAtZero: true,
      ticks: { precision: 0, color: dark.value ? "#a1a1aa" : "#64748b" },
      grid: { color: dark.value ? "#27272a" : "#f1f5f9" },
    },
  },
}));
</script>

<template>
  <v-card class="d-flex flex-column fill-height pa-5" rounded="lg" style="overflow: hidden">
    <div class="d-flex align-center justify-space-between ga-3 mb-3">
      <span class="text-body-2 font-weight-medium cb-muted">{{ title }}</span>
      <v-avatar color="primary" variant="tonal" size="32" rounded="lg">
        <v-icon :icon="icons[id] ?? mdiChartLine" size="16" />
      </v-avatar>
    </div>

    <div class="flex-grow-1" style="min-height: 0">
      <v-skeleton-loader v-if="!overview || !info" type="text@2" />

      <div v-else-if="id === 'viewsTrend'" style="height: 100%; min-height: 9rem">
        <ChartCanvas type="line" :data="chart" :options="chartOptions" />
      </div>

      <div v-else-if="id === 'popularPosts'" class="cb-scrollbar" style="max-height: 16rem; overflow-y: auto">
        <div v-if="!overview.topPosts.length" class="text-body-2 cb-muted py-4">
          发布第一篇文章后，这里会显示阅读排行。
        </div>
        <template v-else>
          <v-table class="d-none d-md-block" density="compact">
            <thead>
              <tr>
                <th>文章</th>
                <th class="text-right">阅读</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in overview.topPosts" :key="item.id">
                <td>
                  <RouterLink :to="`/admin/posts/${item.id}`" class="cb-link-plain font-weight-medium">
                    {{ item.title }}
                  </RouterLink>
                </td>
                <td class="text-right font-weight-bold">{{ item.viewCount }}</td>
              </tr>
            </tbody>
          </v-table>
          <div class="d-md-none d-flex flex-column">
            <div
              v-for="item in overview.topPosts"
              :key="item.id"
              class="d-flex align-center justify-space-between ga-3 py-2"
              style="border-bottom: 1px solid var(--cb-border)"
            >
              <RouterLink :to="`/admin/posts/${item.id}`" class="cb-link-plain font-weight-medium cb-truncate" style="min-width: 0">
                {{ item.title }}
              </RouterLink>
              <span class="text-body-2 font-weight-bold flex-shrink-0">{{ item.viewCount }}</span>
            </div>
          </div>
        </template>
      </div>

      <div v-else-if="id === 'recentPosts'" class="cb-scrollbar" style="max-height: 16rem; overflow-y: auto">
        <div v-if="!overview.recentPosts.length" class="text-body-2 cb-muted py-4">
          还没有文章，开始写下第一篇内容吧。
        </div>
        <template v-else>
          <v-table class="d-none d-md-block" density="compact">
            <thead>
              <tr>
                <th>文章</th>
                <th>状态</th>
                <th>更新</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in overview.recentPosts" :key="item.id">
                <td>
                  <RouterLink :to="`/admin/posts/${item.id}`" class="cb-link-plain font-weight-medium">
                    {{ item.title }}
                  </RouterLink>
                </td>
                <td>
                  <v-chip size="x-small" :color="statusSeverity(item.status)" variant="tonal">
                    {{ statusLabel(item.status) }}
                  </v-chip>
                </td>
                <td class="text-caption cb-muted">{{ dateLabel(item.updatedAt) }}</td>
              </tr>
            </tbody>
          </v-table>
          <div class="d-md-none d-flex flex-column">
            <div
              v-for="item in overview.recentPosts"
              :key="item.id"
              class="d-flex flex-column ga-1 py-2"
              style="border-bottom: 1px solid var(--cb-border)"
            >
              <RouterLink :to="`/admin/posts/${item.id}`" class="cb-link-plain font-weight-medium cb-truncate">
                {{ item.title }}
              </RouterLink>
              <div class="d-flex align-center justify-space-between ga-2">
                <v-chip size="x-small" :color="statusSeverity(item.status)" variant="tonal">
                  {{ statusLabel(item.status) }}
                </v-chip>
                <span class="text-caption cb-muted">{{ dateLabel(item.updatedAt) }}</span>
              </div>
            </div>
          </div>
        </template>
      </div>

      <div v-else>
        <p :class="metric ? 'text-h4 font-weight-bold ma-0' : 'text-h6 font-weight-bold ma-0'">
          {{ value }}
        </p>
        <p class="mt-2 mb-0 text-caption cb-muted">{{ detail }}</p>
      </div>
    </div>
  </v-card>
</template>

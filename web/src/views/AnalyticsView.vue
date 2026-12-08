<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import ChartCanvas from "../components/ChartCanvas.vue";
import ResponsiveDataTable, { type PageChangeEvent } from "../components/ResponsiveDataTable.vue";
import type {
  AnalyticsOverviewDto,
  PostAnalyticsDto,
  Paged,
} from "../api/types";
import { http } from "../api/http";
import { attempt, statusLabel, statusSeverity, dateLabel } from "../state";

const overview = ref<AnalyticsOverviewDto>();
const posts = ref<Paged<PostAnalyticsDto>>();
const range = ref("30d");
const sort = ref("views");
const page = ref(1);
const busy = ref(false);

const chart = computed(() => ({
  labels: overview.value?.daily.map((d) => d.date) ?? [],
  datasets: [
    {
      label: "阅读量",
      data: overview.value?.daily.map((d) => d.views) ?? [],
      borderColor: "#10b981",
      tension: 0.3,
    },
  ],
}));

async function load(reset = false) {
  if (reset) page.value = 1;
  busy.value = true;
  await attempt(async () => {
    [overview.value, posts.value] = await Promise.all([
      http.get<AnalyticsOverviewDto>("/api/admin/analytics/overview", {
        range: range.value,
      }),
      http.get<Paged<PostAnalyticsDto>>("/api/admin/analytics/posts", {
        page: page.value,
        pageSize: 20,
        sort: sort.value,
      }),
    ]);
  });
  busy.value = false;
}
function paginate(event: PageChangeEvent) {
  page.value = event.page + 1;
  void load();
}
onMounted(() => load());
</script>

<template>
  <ResponsiveDataTable
    :value="posts?.items ?? []"
    :loading="busy"
    empty-text="暂无数据"
    table-style="min-width: 64rem"
    :page="page"
    :total-records="posts?.totalItems ?? 0"
    @page="paginate"
  >
    <template #filters>
      <v-btn-toggle
        v-model="range"
        mandatory
        color="primary"
        variant="outlined"
        density="compact"
        @update:model-value="load(true)"
      >
        <v-btn value="7d" size="small">7 天</v-btn>
        <v-btn value="30d" size="small">30 天</v-btn>
      </v-btn-toggle>
      <v-select
        v-model="sort"
        :items="[
          { label: '总阅读', value: 'views' },
          { label: '今日', value: 'today' },
          { label: '7 天', value: 'views7d' },
          { label: '30 天', value: 'views30d' },
        ]"
        item-title="label"
        item-value="value"
        density="compact"
        style="max-width: 9rem"
        @update:model-value="load(true)"
      />
    </template>

    <template #before>
      <div class="pa-4 d-flex flex-column ga-3" style="border-bottom: 1px solid var(--cb-border)">
        <p class="ma-0 text-body-2 cb-muted">
          总阅读 {{ overview?.totalViews ?? "—" }} · 今日
          {{ overview?.todayViews ?? "—" }} · 时区 {{ overview?.timezone }}
        </p>
        <div style="height: 16rem">
          <ChartCanvas type="line" :data="chart" :options="{ responsive: true, maintainAspectRatio: false, animation: false }" />
        </div>
      </div>
    </template>

    <template #default="{ rows }">
      <thead>
        <tr>
          <th>文章</th>
          <th>状态</th>
          <th>总阅读</th>
          <th>今日</th>
          <th>7 天</th>
          <th>30 天</th>
          <th>发布时间</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in (rows as PostAnalyticsDto[])" :key="item.id">
          <td>
            <div class="d-flex flex-column ga-0.5 py-2" style="min-width: 0">
              <span class="font-weight-medium cb-truncate">{{ item.title }}</span>
              <span class="cb-mono text-caption cb-muted cb-truncate">{{ item.slug }}</span>
            </div>
          </td>
          <td>
            <v-chip size="small" :color="statusSeverity(item.status)" variant="tonal">{{ statusLabel(item.status) }}</v-chip>
          </td>
          <td class="font-weight-bold">{{ item.viewCount }}</td>
          <td>{{ item.todayViews }}</td>
          <td>{{ item.views7d }}</td>
          <td>{{ item.views30d }}</td>
          <td class="text-body-2 cb-muted">{{ dateLabel(item.publishedAt) }}</td>
        </tr>
      </tbody>
    </template>

    <template #item="{ item: post }">
      <article class="d-flex flex-column ga-2 pa-4">
        <div class="d-flex align-start justify-space-between ga-2">
          <span class="font-weight-medium flex-grow-1" style="min-width: 0">{{ post.title }}</span>
          <v-chip size="x-small" :color="statusSeverity(post.status)" variant="tonal">{{ statusLabel(post.status) }}</v-chip>
        </div>
        <p class="ma-0 cb-mono text-caption cb-muted cb-truncate">{{ post.slug }}</p>
        <div class="text-caption" style="display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px">
          <div>
            <div class="cb-muted">总阅读</div>
            <div class="font-weight-bold">{{ post.viewCount }}</div>
          </div>
          <div>
            <div class="cb-muted">今日</div>
            <div>{{ post.todayViews }}</div>
          </div>
          <div>
            <div class="cb-muted">7 天</div>
            <div>{{ post.views7d }}</div>
          </div>
          <div>
            <div class="cb-muted">30 天</div>
            <div>{{ post.views30d }}</div>
          </div>
        </div>
        <p class="ma-0 text-caption cb-muted">{{ dateLabel(post.publishedAt) }}</p>
      </article>
    </template>
  </ResponsiveDataTable>
</template>

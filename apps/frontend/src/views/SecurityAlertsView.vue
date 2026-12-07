<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import SettingsGroup from "../components/SettingsGroup.vue";
import ResponsiveDataTable, { type PageChangeEvent } from "../components/ResponsiveDataTable.vue";
import { http } from "../api/http";
import type { SecurityAlertDto, SecurityAlertPageDto } from "../api/types";
import { errorMessage } from "../state";
import {
  mdiCheck,
  mdiCheckCircleOutline,
  mdiEyeOutline,
  mdiHistory,
  mdiRefresh,
  mdiTrashCanOutline,
} from "../shared/icons";

const alerts = ref<SecurityAlertDto[]>([]);
const selected = ref<SecurityAlertDto | null>(null);
const detailVisible = ref(false);
const loading = ref(true);
const operating = ref<number | "all" | null>(null);
const error = ref("");
const includeAcknowledged = ref(false);
const severity = ref("");
const category = ref("");
const offset = ref(0);
const limit = 20;
const total = ref(0);
const activeCount = ref(0);

const categories = [
  { label: "全部类型", value: "" },
  { label: "账户安全 · 登录爆破", value: "LoginBruteForce" },
  { label: "流量控制 · 请求限流", value: "RateLimitExceeded" },
  { label: "路由探测 · 无效接口", value: "RouteProbe" },
  { label: "流量攻击 · 超大请求", value: "OversizedRequest" },
  { label: "协议异常 · 请求格式", value: "InvalidContentType" },
  { label: "历史 · 被拒请求", value: "RejectedRequest" },
];
const severities = [
  { label: "全部级别", value: "" },
  { label: "严重", value: "Critical" },
  { label: "警告", value: "Warning" },
];
const categoryLabels = Object.fromEntries(categories.map((item) => [item.value, item.label]));
function categoryLabel(value: string) { return categoryLabels[value] ?? value; }
function severityLabel(value: string) { return value === "Critical" ? "严重" : "警告"; }
function severityStyle(value: string) { return value === "Critical" ? "error" : "warning"; }
function dateLabel(value: string | null) { return value ? new Date(value).toLocaleString("zh-CN") : "—"; }

async function load(nextOffset = offset.value) {
  loading.value = true;
  error.value = "";
  try {
    const page = await http.get<SecurityAlertPageDto>("/api/admin/security-alerts", {
      includeAcknowledged: includeAcknowledged.value,
      severity: severity.value || undefined,
      category: category.value || undefined,
      offset: nextOffset,
      limit,
    });
    alerts.value = page.items;
    offset.value = page.offset;
    total.value = page.totalCount;
    activeCount.value = page.activeCount;
  } catch (reason) {
    error.value = errorMessage(reason);
  } finally {
    loading.value = false;
  }
}
async function acknowledge(alert: SecurityAlertDto) {
  operating.value = alert.id;
  try { await http.post(`/api/admin/security-alerts/${alert.id}/acknowledge`); await load(); }
  catch (reason) { error.value = errorMessage(reason); }
  finally { operating.value = null; }
}
async function acknowledgeAll() {
  operating.value = "all";
  try { await http.post("/api/admin/security-alerts/acknowledge-all"); await load(0); }
  catch (reason) { error.value = errorMessage(reason); }
  finally { operating.value = null; }
}
async function remove(alert: SecurityAlertDto) {
  operating.value = alert.id;
  try {
    await http.del(`/api/admin/security-alerts/${alert.id}`);
    selected.value = null;
    detailVisible.value = false;
    await load(alerts.value.length === 1 ? Math.max(0, offset.value - limit) : offset.value);
  } catch (reason) { error.value = errorMessage(reason); }
  finally { operating.value = null; }
}
function paginate(event: PageChangeEvent) {
  void load(event.page * limit);
}
watch([includeAcknowledged, severity, category], () => void load(0));
onMounted(() => void load(0));
</script>

<template>
  <div class="d-flex flex-column ga-5">
    <SettingsGroup title="安全事件" :hint="`${activeCount} 条未处理事件；重复事件会按来源和路径聚合。`" root>
      <v-alert v-if="error" type="error" variant="tonal" class="mb-4">{{ error }}</v-alert>
      <ResponsiveDataTable
        :value="alerts"
        :loading="loading"
        data-key="id"
        empty-text="当前没有安全警报"
        :page="Math.floor(offset / limit) + 1"
        :total-records="total"
        @page="paginate"
      >
        <template #filters>
          <v-select v-model="severity" :items="severities" item-title="label" item-value="value" density="compact" style="min-width: 8rem" />
          <v-select v-model="category" :items="categories" item-title="label" item-value="value" density="compact" style="min-width: 14rem" />
        </template>
        <template #actions>
          <v-btn
            variant="outlined"
            color="secondary"
            :prepend-icon="mdiHistory"
            :disabled="loading"
            @click="includeAcknowledged = !includeAcknowledged"
          >
            {{ includeAcknowledged ? "仅看未处理" : "查看历史" }}
          </v-btn>
          <v-btn variant="outlined" color="secondary" :prepend-icon="mdiRefresh" :loading="loading" @click="load()">
            刷新
          </v-btn>
          <v-btn
            v-if="activeCount"
            variant="outlined"
            color="error"
            :prepend-icon="mdiCheckCircleOutline"
            :loading="operating === 'all'"
            :disabled="operating !== null"
            @click="acknowledgeAll"
          >
            全部确认
          </v-btn>
        </template>

        <template #default="{ rows }">
          <thead>
            <tr>
              <th>级别</th>
              <th>警报类型</th>
              <th>来源 IP</th>
              <th>次数</th>
              <th>最后发生</th>
              <th class="text-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in (rows as SecurityAlertDto[])" :key="item.id">
              <td>
                <v-chip size="small" :color="severityStyle(item.severity)" variant="tonal">{{ severityLabel(item.severity) }}</v-chip>
              </td>
              <td>
                <span class="font-weight-medium">{{ categoryLabel(item.category) }}</span>
                <small v-if="item.acknowledgedAt" class="ml-2 cb-muted">已确认</small>
              </td>
              <td><code>{{ item.sourceIp }}</code></td>
              <td>{{ item.count }}</td>
              <td class="text-body-2">{{ dateLabel(item.lastSeenAt) }}</td>
              <td>
                <div class="d-flex justify-end ga-2 flex-wrap">
                  <v-btn size="small" variant="outlined" color="secondary" :prepend-icon="mdiEyeOutline" @click="selected = item; detailVisible = true">详情</v-btn>
                  <v-btn v-if="!item.acknowledgedAt" size="small" variant="outlined" color="primary" :prepend-icon="mdiCheck" :loading="operating === item.id" :disabled="operating !== null" @click="acknowledge(item)">确认</v-btn>
                  <v-btn size="small" variant="outlined" color="error" :prepend-icon="mdiTrashCanOutline" :loading="operating === item.id" :disabled="operating !== null" @click="remove(item)">删除</v-btn>
                </div>
              </td>
            </tr>
          </tbody>
        </template>

        <template #item="{ item }">
          <article class="d-flex flex-column ga-3 pa-4" :style="item.acknowledgedAt ? 'opacity: 0.65' : ''">
            <div class="d-flex align-start ga-3">
              <div class="flex-grow-1" style="min-width: 0">
                <div class="d-flex flex-wrap align-center ga-2">
                  <v-chip size="x-small" :color="severityStyle(item.severity)" variant="tonal">{{ severityLabel(item.severity) }}</v-chip>
                  <span class="font-weight-medium">{{ categoryLabel(item.category) }}</span>
                </div>
                <p class="ma-0 mt-2 cb-mono text-caption cb-muted cb-truncate">{{ item.sourceIp }} · {{ dateLabel(item.lastSeenAt) }}</p>
              </div>
              <v-chip size="x-small" color="secondary" variant="tonal">{{ item.count }} 次</v-chip>
            </div>
            <p class="ma-0 text-body-2 cb-muted">{{ item.message }}</p>
            <div class="d-flex flex-wrap ga-2 pt-3" style="border-top: 1px solid var(--cb-border)">
              <v-btn size="small" variant="outlined" color="secondary" :prepend-icon="mdiEyeOutline" @click="selected = item; detailVisible = true">详情</v-btn>
              <v-btn v-if="!item.acknowledgedAt" size="small" variant="outlined" color="primary" :prepend-icon="mdiCheck" :loading="operating === item.id" :disabled="operating !== null" @click="acknowledge(item)">确认</v-btn>
              <v-btn size="small" variant="outlined" color="error" :prepend-icon="mdiTrashCanOutline" :loading="operating === item.id" :disabled="operating !== null" @click="remove(item)">删除</v-btn>
            </div>
          </article>
        </template>
      </ResponsiveDataTable>
    </SettingsGroup>

    <v-dialog v-model="detailVisible" max-width="672">
      <v-card v-if="selected">
        <v-card-title class="text-h6 pt-5 px-6">安全警报详情</v-card-title>
        <v-card-text class="px-6 py-3 d-flex flex-column ga-4">
          <div class="d-flex flex-wrap align-center ga-2">
            <v-chip size="small" :color="severityStyle(selected.severity)" variant="tonal">{{ severityLabel(selected.severity) }}</v-chip>
            <v-chip size="small" color="secondary" variant="tonal">{{ categoryLabel(selected.category) }}</v-chip>
            <span class="cb-mono text-body-2">聚合 {{ selected.count }} 次</span>
          </div>
          <v-sheet border rounded="lg" class="pa-4 text-body-2" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 12px">
            <div>
              <div class="text-caption cb-muted">来源 IP</div>
              <div class="mt-1 cb-mono" style="word-break: break-all">{{ selected.sourceIp }}</div>
            </div>
            <div>
              <div class="text-caption cb-muted">状态</div>
              <div class="mt-1">{{ selected.acknowledgedAt ? `${dateLabel(selected.acknowledgedAt)} 已确认` : "未处理" }}</div>
            </div>
            <div>
              <div class="text-caption cb-muted">首次发生</div>
              <div class="mt-1">{{ dateLabel(selected.firstSeenAt) }}</div>
            </div>
            <div>
              <div class="text-caption cb-muted">最后发生</div>
              <div class="mt-1">{{ dateLabel(selected.lastSeenAt) }}</div>
            </div>
          </v-sheet>
          <div>
            <div class="text-caption cb-muted">详细信息</div>
            <p class="ma-0 mt-1 text-body-2" style="white-space: pre-wrap; word-break: break-word">{{ selected.message }}</p>
          </div>
          <div>
            <div class="text-caption cb-muted">请求路径</div>
            <code class="d-block mt-1 pa-3 rounded-lg cb-mono text-caption" style="background: var(--cb-soft); word-break: break-all">
              {{ selected.path || "—" }}
            </code>
          </div>
        </v-card-text>
        <v-card-actions class="px-6 pb-5 pt-2">
          <v-spacer />
          <v-btn variant="outlined" color="secondary" @click="detailVisible = false">关闭</v-btn>
          <v-btn
            v-if="!selected.acknowledgedAt"
            variant="outlined"
            color="primary"
            :prepend-icon="mdiCheck"
            :loading="operating === selected.id"
            @click="acknowledge(selected); detailVisible = false"
          >
            确认处理
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

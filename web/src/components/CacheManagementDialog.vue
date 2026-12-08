<script setup lang="ts">
import { onMounted, ref } from "vue";
import {
  cacheReport,
  clearCache,
  formatBytes,
  persistCache,
  type CacheBucket,
  type CacheReport,
} from "../browser-cache";
import { mdiTrashCanOutline } from "../shared/icons";

defineProps<{ visible: boolean }>();
const emit = defineEmits<{ "update:visible": [value: boolean] }>();
const report = ref<CacheReport | null>(null);
const busy = ref(false);
const message = ref("");
const labels: Record<CacheBucket, { title: string; detail: string }> = {
  static: { title: "程序资源", detail: "CSS、JavaScript、字体与图标" },
  images: { title: "图片资源", detail: "公开图片与站点图像" },
  pages: { title: "页面校验缓存", detail: "公开 HTML 的本地副本" },
};

async function refresh() {
  report.value = await cacheReport();
}
async function clear(bucket?: CacheBucket) {
  busy.value = true;
  message.value = "";
  try {
    await clearCache(bucket);
    message.value = bucket ? "已清理该缓存。" : "已清理全部浏览器缓存。";
    await refresh();
  } catch {
    message.value = "缓存清理失败，请稍后重试。";
  } finally {
    busy.value = false;
  }
}
async function makePersistent() {
  const ok = await persistCache();
  message.value = ok ? "浏览器已允许保留缓存。" : "浏览器未授予持久化存储权限。";
  await refresh();
}
onMounted(() => void refresh());
</script>

<template>
  <v-dialog
    :model-value="visible"
    max-width="580"
    @update:model-value="emit('update:visible', $event)"
  >
    <v-card>
      <v-card-title class="text-h6 pt-5 px-6">浏览器缓存管理</v-card-title>
      <v-card-text class="px-6 py-3">
        <div class="d-flex flex-column ga-4">
          <v-alert type="info" variant="tonal" density="compact">
            基础 CSS、JavaScript 和字体会优先从本机复用；页面内容仍会在线校验，登录信息不会写入缓存。
          </v-alert>
          <v-alert v-if="message" type="success" variant="tonal" density="compact">
            {{ message }}
          </v-alert>
          <div v-if="report?.available" class="d-flex flex-column ga-2">
            <v-sheet
              v-for="bucket in report.buckets"
              :key="bucket.bucket"
              border
              rounded="lg"
              class="d-flex align-center ga-3 pa-3"
            >
              <div class="flex-grow-1" style="min-width: 0">
                <div class="text-body-2 font-weight-medium">{{ labels[bucket.bucket].title }}</div>
                <div class="text-caption cb-muted">{{ labels[bucket.bucket].detail }}</div>
              </div>
              <div class="text-right text-body-2" style="flex-shrink: 0">
                <div>{{ bucket.entries }} 项</div>
                <div class="text-caption cb-muted">{{ formatBytes(bucket.bytes) }}</div>
              </div>
              <v-btn
                :icon="mdiTrashCanOutline"
                variant="text"
                color="error"
                size="small"
                :disabled="busy || bucket.entries === 0"
                :aria-label="`清理${labels[bucket.bucket].title}`"
                @click="clear(bucket.bucket)"
              />
            </v-sheet>
            <div class="text-body-2 cb-muted">
              浏览器总占用：{{ formatBytes(report.usage) }}
              <span v-if="report.quota"> / {{ formatBytes(report.quota) }}</span>
              · {{ report.persisted ? "已持久化" : "可能被浏览器回收" }}
            </div>
          </div>
          <v-alert v-else type="warning" variant="tonal" density="compact">
            当前浏览器不支持持久缓存，仍会使用普通 HTTP 缓存。
          </v-alert>
        </div>
      </v-card-text>
      <v-card-actions class="px-6 pb-5 pt-2 flex-wrap ga-2">
        <v-spacer />
        <v-btn
          variant="outlined"
          color="secondary"
          :disabled="busy || !report?.available"
          @click="makePersistent"
        >
          请求保留缓存
        </v-btn>
        <v-btn
          variant="outlined"
          color="error"
          :loading="busy"
          :disabled="!report?.available"
          @click="clear()"
        >
          清理全部
        </v-btn>
        <v-btn color="primary" @click="emit('update:visible', false)">关闭</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { useRouter } from "vue-router";
import { mdiAlertCircleOutline, mdiHome, mdiRefresh } from "../../shared/icons";

withDefaults(defineProps<{ code?: 404 | 500; message?: string }>(), {
  code: 404,
  message: undefined,
});
const router = useRouter();

function reload() {
  window.location.reload();
}
</script>

<template>
  <v-card rounded="xl" class="pa-10 text-center">
    <v-avatar color="primary" variant="tonal" size="64" class="mb-4">
      <v-icon :icon="mdiAlertCircleOutline" size="34" />
    </v-avatar>
    <h1 class="text-h3 font-weight-bold mb-2">{{ code }}</h1>
    <p class="ma-0 mb-6 text-body-1 cb-muted">
      {{
        message ??
        (code === 404
          ? "你访问的页面不存在，或已被移动。"
          : "服务器开小差了，请稍后再试。")
      }}
    </p>
    <div class="d-flex justify-center ga-3">
      <v-btn color="primary" :prepend-icon="mdiHome" @click="router.push('/')">
        返回首页
      </v-btn>
      <v-btn v-if="code >= 500" variant="outlined" color="secondary" :prepend-icon="mdiRefresh" @click="reload">
        刷新页面
      </v-btn>
    </div>
  </v-card>
</template>

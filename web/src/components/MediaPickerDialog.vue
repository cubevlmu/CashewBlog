<script setup lang="ts">
import { defineAsyncComponent } from "vue";
import type { MediaAssetDto } from "../api/types";
import { mdiClose, mdiImageMultipleOutline, mdiImageOutline } from "../shared/icons";

const MediaView = defineAsyncComponent(() => import("../views/MediaView.vue"));
const visible = defineModel<boolean>("visible", { required: true });
defineProps<{ header: string; imagesOnly?: boolean }>();
const emit = defineEmits<{ select: [asset: MediaAssetDto]; hide: [] }>();
function select(asset: MediaAssetDto) {
  visible.value = false;
  emit("select", asset);
}
function onUpdate(val: boolean) {
  visible.value = val;
  if (!val) emit("hide");
}
</script>

<template>
  <v-dialog
    :model-value="visible"
    max-width="1152"
    @update:model-value="onUpdate"
  >
    <v-card>
      <v-card-title class="d-flex align-center justify-space-between ga-3 pt-4 px-6">
        <div class="d-flex align-center ga-3" style="min-width: 0">
          <v-avatar color="primary" size="36" rounded="lg">
            <v-icon :icon="imagesOnly ? mdiImageOutline : mdiImageMultipleOutline" />
          </v-avatar>
          <div style="min-width: 0">
            <div class="text-subtitle-1 font-weight-bold cb-truncate">{{ header }}</div>
            <div class="text-caption cb-muted cb-truncate">
              点击{{ imagesOnly ? "图片" : "文件" }}即可选择，也可以直接拖入新文件上传。
            </div>
          </div>
        </div>
        <v-btn :icon="mdiClose" variant="text" size="small" aria-label="关闭" @click="onUpdate(false)" />
      </v-card-title>
      <v-card-text class="px-6 pb-6 pt-2" style="min-height: min(34rem, 70dvh)">
        <MediaView v-if="visible" picker :images-only="imagesOnly" @select="select" />
      </v-card-text>
    </v-card>
  </v-dialog>
</template>

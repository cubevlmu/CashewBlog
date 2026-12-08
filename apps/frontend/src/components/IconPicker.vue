<script setup lang="ts">
import { computed, ref } from "vue";
import { Icon } from "@iconify/vue";
import { iconOptions } from "./icon-picker";
import { mdiChevronDown, mdiClose, mdiImageMultipleOutline } from "../shared/icons";

const props = defineProps<{ modelValue: string | null }>();
const emit = defineEmits<{ "update:modelValue": [value: string] }>();
const visible = ref(false);
const query = ref("");
const selectedGroup = ref("全部");
const groups = ["全部", ...new Set(iconOptions.map((item) => item.group))];
const filtered = computed(() => {
  const text = query.value.trim().toLocaleLowerCase();
  return iconOptions.filter(
    (item) =>
      (selectedGroup.value === "全部" || item.group === selectedGroup.value) &&
      (!text || `${item.label} ${item.id}`.toLocaleLowerCase().includes(text)),
  );
});
function choose(icon: string) {
  emit("update:modelValue", icon);
  visible.value = false;
}
</script>

<template>
  <div class="d-flex align-center ga-2" style="min-width: 0">
    <v-btn variant="outlined" color="secondary" @click="visible = true">
      <Icon v-if="modelValue" :icon="modelValue" width="20" height="20" class="mr-2" />
      <v-icon v-else :icon="mdiImageMultipleOutline" class="mr-2" />
      <span class="cb-truncate" style="max-width: 14rem">{{ modelValue || "选择图标" }}</span>
      <v-icon :icon="mdiChevronDown" size="16" class="ml-1" />
    </v-btn>
    <v-btn
      v-if="modelValue"
      :icon="mdiClose"
      variant="text"
      size="small"
      color="secondary"
      aria-label="清除图标"
      @click="emit('update:modelValue', '')"
    />

    <v-dialog v-model="visible" max-width="896">
      <v-card>
        <v-card-title class="text-h6 pt-5 px-6">选择图标</v-card-title>
        <v-card-text class="px-6 py-3">
          <div class="d-flex flex-column flex-sm-row ga-3 mb-4">
            <v-text-field
              v-model="query"
              autofocus
              placeholder="搜索图标名称或关键词"
              density="compact"
              class="flex-grow-1"
            />
            <v-btn-toggle v-model="selectedGroup" mandatory density="compact" color="primary" variant="outlined">
              <v-btn v-for="g in groups" :key="g" :value="g" size="small">{{ g }}</v-btn>
            </v-btn-toggle>
          </div>
          <div class="icon-grid">
            <v-card
              v-for="item in filtered"
              :key="item.id"
              link
              rounded="lg"
              variant="outlined"
              class="icon-item d-flex flex-column align-center justify-center ga-2 pa-2 text-center"
              :color="modelValue === item.id ? 'primary' : undefined"
              :class="{ 'is-selected': modelValue === item.id }"
              :title="`${item.label} (${item.id})`"
              @click="choose(item.id)"
            >
              <Icon :icon="item.id" width="24" height="24" />
              <span class="text-caption cb-truncate" style="max-width: 100%">{{ item.label }}</span>
            </v-card>
            <div v-if="filtered.length === 0" class="py-12 text-center text-body-2 cb-muted" style="grid-column: 1 / -1">
              没有匹配的图标
            </div>
          </div>
        </v-card-text>
        <v-card-actions class="px-6 pb-5 pt-2">
          <span class="text-caption cb-muted cb-truncate">
            {{ modelValue ? `当前：${modelValue}` : "选择后会保存到设置中" }}
          </span>
          <v-spacer />
          <v-btn variant="text" color="secondary" @click="visible = false">关闭</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

<style scoped>
.icon-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
  gap: 8px;
  max-height: 55vh;
  overflow-y: auto;
}
.icon-item {
  min-height: 76px;
  transition: transform 0.16s cubic-bezier(0.2, 0, 0, 1), background-color 0.16s ease, border-color 0.16s ease;
}
.icon-item:hover {
  transform: translateY(-1px);
}
.icon-item.is-selected {
  background: var(--cb-primary-soft);
  border-color: var(--cb-primary);
}
</style>

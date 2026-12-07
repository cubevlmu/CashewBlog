<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { hueFromHex, normalizeHue, seedHex, themeSwatches, type ThemeSpec, type ThemeStyle } from "../theme-colors";

const props = defineProps<{ modelValue: number; themeStyle: ThemeStyle; themeSpec: ThemeSpec }>();
const emit = defineEmits<{ "update:modelValue": [hue: number] }>();

const hue = computed(() => normalizeHue(props.modelValue ?? 0));
const seed = computed(() => seedHex(hue.value));
const presets = Array.from({ length: 12 }, (_, index) => index * 30);
const track = `linear-gradient(to right, ${Array.from({ length: 13 }, (_, index) => seedHex(index * 30)).join(", ")})`;
const palettes = computed(() => [
  { label: "浅色", colors: themeSwatches(hue.value, props.themeStyle, props.themeSpec, false) },
  { label: "深色", colors: themeSwatches(hue.value, props.themeStyle, props.themeSpec, true) },
]);
const roles = [
  { key: "primary", label: "主色" },
  { key: "secondary", label: "辅助色" },
  { key: "tertiary", label: "第三色" },
  { key: "primaryContainer", label: "主色容器" },
  { key: "surface", label: "表面" },
] as const;

const pickerOpen = ref(false);
const picker = ref(seed.value);
watch(seed, (value) => {
  if (!pickerOpen.value) picker.value = value;
});

function set(value: number | string | null | undefined) {
  const num = typeof value === "string" ? Number(value) : value;
  if (typeof num === "number" && Number.isFinite(num)) emit("update:modelValue", normalizeHue(num));
}
function pick(hex: string) {
  if (!/^#?[0-9a-f]{6}$/i.test(hex)) return;
  picker.value = hex.startsWith("#") ? hex : `#${hex}`;
  set(hueFromHex(picker.value));
}
function onPickerClose(open: boolean) {
  pickerOpen.value = open;
  if (!open) picker.value = seed.value;
}
</script>

<template>
  <div class="d-flex flex-column ga-4">
    <div class="d-flex flex-wrap align-center ga-4">
      <v-menu v-model="pickerOpen" :close-on-content-click="false" @update:model-value="onPickerClose">
        <template #activator="{ props: menuProps }">
          <button
            v-bind="menuProps"
            type="button"
            aria-label="选择主题色"
            class="hue-swatch-btn"
            :style="{ background: seed }"
          />
        </template>
        <v-card class="pa-2">
          <v-color-picker
            :model-value="picker"
            mode="hex"
            :modes="['hex']"
            @update:model-value="pick"
          />
        </v-card>
      </v-menu>

      <div class="flex-grow-1" style="min-width: 12rem">
        <div class="d-flex justify-space-between align-baseline mb-1 text-body-2">
          <span class="d-none d-sm-inline cb-muted">拖动选择色相，或点击左侧色块取色</span>
          <span class="ml-auto cb-mono">{{ seed }}</span>
        </div>
        <div class="hue-slider-wrap">
          <div class="hue-track" :style="{ background: track }" />
          <v-slider
            :model-value="hue"
            :min="0"
            :max="359"
            :step="1"
            hide-details
            thumb-color="white"
            track-color="transparent"
            track-fill-color="transparent"
            aria-label="主题色相"
            @update:model-value="set"
          />
        </div>
      </div>

      <v-text-field
        :model-value="hue"
        type="number"
        min="0"
        max="359"
        suffix="°"
        aria-label="色相角度"
        density="compact"
        style="max-width: 6.5rem"
        @update:model-value="set"
      />
    </div>

    <div class="d-flex flex-wrap ga-2" role="group" aria-label="常用色相">
      <button
        v-for="preset in presets"
        :key="preset"
        type="button"
        class="preset-dot"
        :class="{ 'is-active': preset === hue }"
        :style="{ background: seedHex(preset) }"
        :aria-label="`色相 ${preset}°`"
        :aria-pressed="preset === hue"
        :title="`${preset}°`"
        @click="set(preset)"
      />
    </div>

    <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 8px">
      <v-sheet v-for="palette in palettes" :key="palette.label" border rounded="lg" class="pa-3">
        <div class="mb-2 text-caption cb-muted">{{ palette.label }}模式配色</div>
        <div class="d-flex ga-2">
          <div v-for="role in roles" :key="role.key" class="d-flex flex-column align-center ga-1 flex-grow-1" style="min-width: 0">
            <span
              style="height: 2rem; width: 100%; border-radius: 6px; border: 1px solid rgba(0, 0, 0, 0.1)"
              :style="{ background: palette.colors[role.key] }"
              :title="palette.colors[role.key]"
            />
            <span class="text-caption cb-muted cb-truncate" style="font-size: 0.7rem">{{ role.label }}</span>
          </div>
        </div>
      </v-sheet>
    </div>

    <div class="text-caption cb-muted">
      只保存所选颜色的色相；饱和度与明度由 Material 3 规范自动生成，色块即站点上实际使用的颜色。
    </div>
  </div>
</template>

<style scoped>
.hue-swatch-btn {
  width: 3rem;
  height: 3rem;
  border-radius: 9999px;
  border: 2px solid var(--cb-border);
  cursor: pointer;
}
.hue-slider-wrap {
  position: relative;
}
.hue-track {
  position: absolute;
  left: 8px;
  right: 8px;
  top: 50%;
  height: 8px;
  transform: translateY(-50%);
  border-radius: 9999px;
  pointer-events: none;
}
.preset-dot {
  width: 2rem;
  height: 2rem;
  border-radius: 9999px;
  border: 2px solid transparent;
  cursor: pointer;
  transition: transform 0.15s;
}
.preset-dot:hover {
  transform: scale(1.1);
}
.preset-dot.is-active {
  border-color: var(--cb-text);
}
</style>

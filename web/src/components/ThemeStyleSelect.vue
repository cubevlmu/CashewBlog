<script setup lang="ts">
import { computed } from "vue";
import { themeSwatches, type ThemeSpec, type ThemeStyle } from "../theme-colors";

const props = defineProps<{ modelValue: ThemeStyle; hue: number; themeSpec: ThemeSpec; labels: Record<string, string> }>();
const emit = defineEmits<{ "update:modelValue": [style: ThemeStyle] }>();

const styles: ThemeStyle[] = ["tonalSpot", "vibrant", "content", "expressive", "rainbow", "fruitSalad", "monochrome", "neutral", "fidelity"];
const options = computed(() =>
  styles.map((value) => {
    const colors = themeSwatches(props.hue, value, props.themeSpec);
    return { value, label: props.labels[value] ?? value, dots: [colors.primary, colors.secondary, colors.tertiary] };
  }),
);
</script>

<template>
  <v-select
    :model-value="modelValue"
    :items="options"
    item-title="label"
    item-value="value"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <template #selection="{ item }">
      <span class="d-flex align-center ga-2">
        <span class="d-flex align-center">
          <span
            v-for="(dot, index) in item.raw.dots"
            :key="index"
            style="width: 14px; height: 14px; border-radius: 9999px; border: 1px solid rgba(255,255,255,0.6); margin-left: -3px"
            :style="{ background: dot }"
          />
        </span>
        {{ item.raw.label }}
      </span>
    </template>
    <template #item="{ item, props: itemProps }">
      <v-list-item v-bind="itemProps" title="">
        <span class="d-flex align-center ga-2">
          <span class="d-flex align-center">
            <span
              v-for="(dot, index) in item.raw.dots"
              :key="index"
              style="width: 14px; height: 14px; border-radius: 9999px; border: 1px solid rgba(255,255,255,0.6); margin-left: -3px"
              :style="{ background: dot }"
            />
          </span>
          {{ item.raw.label }}
        </span>
      </v-list-item>
    </template>
  </v-select>
</template>

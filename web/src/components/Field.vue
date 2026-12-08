<script setup lang="ts">
import { onMounted, ref, useId } from "vue";
defineProps<{ label: string; hint?: string }>();
const root = ref<HTMLElement>();
const id = useId();
const target = ref(id);
onMounted(() => {
  const input = root.value?.querySelector<HTMLInputElement>(
    "input,textarea,select,[role=combobox]",
  );
  if (input) {
    input.id ||= id;
    target.value = input.id;
  }
});
</script>

<template>
  <div ref="root" class="mb-4">
    <label :for="target" class="d-block text-body-2 font-weight-medium mb-1">{{ label }}</label>
    <slot />
    <div v-if="hint" class="text-caption cb-muted mt-1">{{ hint }}</div>
  </div>
</template>

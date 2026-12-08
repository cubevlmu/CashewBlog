<script setup lang="ts">
import type { InsertItem } from "../editor/editor-commands";
import { EDITOR_ITEM_ICONS, resolveMdiIcon } from "../shared/icons";

defineProps<{ items: InsertItem[]; highlighted?: number }>();
const emit = defineEmits<{ select: [key: string] }>();

function iconFor(item: InsertItem) {
  return EDITOR_ITEM_ICONS[item.key] ?? resolveMdiIcon(item.icon);
}
</script>

<template>
  <v-list
    role="listbox"
    aria-label="插入内容"
    density="compact"
    max-height="350"
    class="overflow-y-auto cb-scrollbar pa-1"
  >
    <v-list-item
      v-for="(item, index) in items"
      :key="item.key"
      role="option"
      :aria-selected="index === highlighted"
      :active="index === highlighted"
      :prepend-icon="iconFor(item)"
      :title="item.label"
      color="primary"
      rounded="lg"
      @mousedown.prevent
      @click="emit('select', item.key)"
    />
    <div v-if="!items.length" class="pa-3 text-body-2 cb-muted">没有匹配的内容类型</div>
  </v-list>
</template>

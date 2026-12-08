<script setup lang="ts">
import { computed, useSlots } from "vue";
import { PAGE_SIZE } from "../pagination";

export interface PageChangeEvent {
  page: number; // 0-based for drop-in compatibility
}

const props = withDefaults(
  defineProps<{
    value?: any[];
    loading?: boolean;
    emptyText?: string;
    dataKey?: string;
    page?: number;
    totalRecords?: number;
    paginator?: boolean;
    tableStyle?: string;
    lazy?: boolean;
    title?: string;
    hint?: string;
  }>(),
  {
    value: () => [],
    loading: false,
    emptyText: "暂无内容",
    dataKey: "id",
    page: 1,
    totalRecords: 0,
    paginator: true,
    tableStyle: undefined,
    lazy: true,
    title: undefined,
    hint: undefined,
  },
);

const emit = defineEmits<{
  page: [event: PageChangeEvent];
}>();

const slots = useSlots();
const hasToolbar = computed(() =>
  Boolean(slots.filters || slots.search || slots.actions),
);
const first = computed(() => (props.page - 1) * PAGE_SIZE);
const visible = computed(() =>
  props.lazy
    ? props.value
    : props.value.slice(first.value, first.value + PAGE_SIZE),
);
const pageCount = computed(() =>
  Math.max(1, Math.ceil((props.totalRecords || 0) / PAGE_SIZE)),
);

function onPageUpdate(nextPage: number) {
  emit("page", { page: nextPage - 1 });
}
</script>

<template>
  <v-card rounded="lg" style="overflow: hidden">
    <div
      v-if="title || hint"
      class="px-4 py-3"
      style="border-bottom: 1px solid var(--cb-border)"
    >
      <div v-if="title" class="text-subtitle-1 font-weight-bold">{{ title }}</div>
      <p v-if="hint" class="ma-0 mt-1 text-body-2 cb-muted">{{ hint }}</p>
    </div>

    <div
      v-if="hasToolbar"
      class="d-flex flex-wrap align-center justify-space-between ga-2 pa-3"
      style="border-bottom: 1px solid var(--cb-border)"
    >
      <div class="d-flex flex-wrap align-center ga-2" style="min-width: 0; flex: 1 1 auto">
        <slot name="filters" />
      </div>
      <div class="d-flex flex-wrap align-center justify-end ga-2" style="min-width: 0">
        <slot name="search" />
        <slot name="actions" />
      </div>
    </div>

    <v-progress-linear v-if="loading" indeterminate color="primary" height="2" />

    <slot name="before" />

    <div class="d-none d-md-block overflow-x-auto cb-scrollbar">
      <div v-if="!visible.length" class="px-4 py-12 text-center text-body-2 cb-muted">
        {{ emptyText }}
      </div>
      <v-table v-else :style="tableStyle">
        <slot :rows="visible" />
      </v-table>
    </div>

    <div class="d-md-none">
      <p v-if="!visible.length" class="px-4 py-12 text-center text-body-2 cb-muted ma-0">
        {{ emptyText }}
      </p>
      <div v-else>
        <div
          v-for="(item, index) in visible"
          :key="dataKey ? item[dataKey] : index"
          style="border-bottom: 1px solid var(--cb-border)"
        >
          <slot name="item" :item="item" :index="index" />
        </div>
      </div>
    </div>

    <div
      v-if="paginator && pageCount > 1"
      class="d-flex justify-center py-2"
      style="border-top: 1px solid var(--cb-border)"
    >
      <v-pagination
        :model-value="page"
        :length="pageCount"
        :total-visible="7"
        density="comfortable"
        :disabled="loading"
        @update:model-value="onPageUpdate"
      />
    </div>
  </v-card>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { mdiClose, mdiTune } from "../shared/icons";

const props = defineProps<{
  modelValue: string[];
  groups: { label: string; items: { label: string; value: string }[] }[];
  label: string;
  placeholder?: string;
}>();
const emit = defineEmits<{
  "update:modelValue": [value: string[]];
  change: [];
}>();

const menuOpen = ref(false);
const search = ref("");

const allOptions = computed(() => props.groups.flatMap((group) => group.items));
const summary = computed(() => {
  const labels = props.modelValue.map(
    (value) =>
      allOptions.value.find((item) => item.value === value)?.label ?? value,
  );
  return labels.length > 1
    ? `${labels[0]} +${labels.length - 1}`
    : (labels[0] ?? "");
});

const filteredGroups = computed(() => {
  const needle = search.value.trim().toLowerCase();
  if (!needle) return props.groups;
  return props.groups
    .map((group) => ({
      ...group,
      items: group.items.filter((item) =>
        item.label.toLowerCase().includes(needle),
      ),
    }))
    .filter((group) => group.items.length);
});

function toggleValue(value: string) {
  const groupPrefix = value.slice(0, value.indexOf(":") + 1);
  const exists = props.modelValue.includes(value);
  const next = exists
    ? props.modelValue.filter((v) => v !== value)
    : [...props.modelValue.filter((v) => !v.startsWith(groupPrefix)), value];
  emit("update:modelValue", next);
  emit("change");
}

function clearSelection() {
  emit("update:modelValue", []);
  emit("change");
}
</script>

<template>
  <v-menu v-model="menuOpen" :close-on-content-click="false" location="bottom start">
    <template #activator="{ props: activatorProps }">
      <v-btn
        v-bind="activatorProps"
        variant="outlined"
        :color="modelValue.length ? 'primary' : 'secondary'"
        :prepend-icon="mdiTune"
        :aria-label="label"
      >
        {{ modelValue.length ? summary : (placeholder ?? "筛选") }}
      </v-btn>
    </template>
    <v-card min-width="260" max-width="340" elevation="4">
      <div class="pa-2 d-flex align-center ga-2">
        <v-text-field
          v-model="search"
          placeholder="搜索筛选条件"
          density="compact"
          hide-details
          variant="outlined"
        />
        <v-btn
          v-if="modelValue.length"
          variant="text"
          size="small"
          color="secondary"
          :icon="mdiClose"
          aria-label="清空"
          title="清空"
          @click="clearSelection"
        />
      </div>
      <v-divider />
      <v-list density="compact" max-height="320" class="overflow-y-auto cb-scrollbar">
        <template v-for="group in filteredGroups" :key="group.label">
          <v-list-subheader>{{ group.label }}</v-list-subheader>
          <v-list-item
            v-for="item in group.items"
            :key="item.value"
            @click="toggleValue(item.value)"
          >
            <template #prepend>
              <v-checkbox-btn
                :model-value="modelValue.includes(item.value)"
                density="compact"
              />
            </template>
            <v-list-item-title>{{ item.label }}</v-list-item-title>
          </v-list-item>
        </template>
      </v-list>
    </v-card>
  </v-menu>
</template>

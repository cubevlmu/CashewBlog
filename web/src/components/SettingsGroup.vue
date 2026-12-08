<script setup lang="ts">
import { useId } from "vue";

withDefaults(defineProps<{ title: string; hint?: string; root: boolean; toggle?: boolean }>(), {
  hint: undefined,
  toggle: undefined,
});
const emit = defineEmits<{ toggle: [value: boolean] }>();
const id = useId();
</script>

<template>
  <v-card v-if="root" rounded="xl" class="pa-5">
    <div class="d-flex align-start justify-space-between ga-4 mb-4">
      <div style="min-width: 0">
        <label :for="toggle === undefined ? undefined : id" class="text-subtitle-1 font-weight-bold">{{ title }}</label>
        <p v-if="hint" class="ma-0 mt-1 text-body-2 cb-muted">{{ hint }}</p>
      </div>
      <v-switch
        v-if="toggle !== undefined"
        :id="id"
        :model-value="toggle"
        color="primary"
        hide-details
        density="compact"
        @update:model-value="emit('toggle', Boolean($event))"
      />
    </div>
    <slot />
  </v-card>

  <section v-else class="pt-2" :style="title ? 'border-top: 1px solid var(--cb-border); padding-top: 1.25rem' : ''">
    <div v-if="title" class="d-flex align-start justify-space-between ga-4 mb-4">
      <div style="min-width: 0">
        <label :for="toggle === undefined ? undefined : id" class="text-body-2 font-weight-bold">{{ title }}</label>
        <p v-if="hint" class="ma-0 mt-1 text-caption cb-muted">{{ hint }}</p>
      </div>
      <v-switch
        v-if="toggle !== undefined"
        :id="id"
        :model-value="toggle"
        color="primary"
        hide-details
        density="compact"
        @update:model-value="emit('toggle', Boolean($event))"
      />
    </div>
    <slot />
  </section>
</template>

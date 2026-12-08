<script setup lang="ts">
import { mdiImageOutline, mdiTrashCanOutline } from "../shared/icons";

defineProps<{ src: string }>();
defineEmits<{ choose: []; remove: [] }>();
</script>

<template>
  <div v-if="src" class="cover-box mb-3">
    <img :src="src" alt="文章封面" class="cover-img" />
    <div class="cover-overlay">
      <v-btn color="surface" size="small" :prepend-icon="mdiImageOutline" @click="$emit('choose')">
        更换封面
      </v-btn>
      <v-btn color="error" size="small" :prepend-icon="mdiTrashCanOutline" @click="$emit('remove')">
        删除
      </v-btn>
    </div>
  </div>
  <v-btn
    v-else
    variant="outlined"
    color="secondary"
    block
    :prepend-icon="mdiImageOutline"
    class="mb-3"
    @click="$emit('choose')"
  >
    选择封面
  </v-btn>
</template>

<style scoped>
.cover-box {
  position: relative;
  overflow: hidden;
  border-radius: 12px;
  border: 1px solid var(--cb-border);
  background: var(--cb-soft);
}
.cover-img {
  display: block;
  width: 100%;
  max-height: 14rem;
  object-fit: cover;
}
.cover-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  background: rgba(0, 0, 0, 0.45);
}
</style>

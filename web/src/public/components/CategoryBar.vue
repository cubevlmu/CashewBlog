<script setup lang="ts">
import { computed } from "vue";
import { useRoute } from "vue-router";
import { bootstrap, customLayoutOverride } from "../state";
import { mdiArchiveOutline, mdiHomeOutline } from "../../shared/icons";

const route = useRoute();

const categories = computed(() => bootstrap.value?.categories.filter((c) => c.count > 0) ?? []);
const hidden = computed(() => {
  const path = route.path;
  return (
    route.meta.fullWidth === true ||
    customLayoutOverride.value === "fullWidth" ||
    path.startsWith("/categories") ||
    path.startsWith("/tags") ||
    !bootstrap.value
  );
});

const isHome = computed(() => route.path === "/" || route.path.startsWith("/page/"));
const activeCategory = computed(() =>
  typeof route.query.category === "string" ? route.query.category : "",
);
const isArchive = computed(
  () => route.path === "/archive" && !activeCategory.value && !route.query.tag,
);
</script>

<template>
  <nav v-if="!hidden" aria-label="分类快捷导航" class="mb-4">
    <v-card rounded="xl" class="pa-2">
      <div class="d-flex align-center ga-2 overflow-x-auto cb-category-scroll">
        <v-chip
          to="/"
          rounded="pill"
          :color="isHome ? 'primary' : 'secondary'"
          :variant="isHome ? 'flat' : 'tonal'"
          size="small"
          :prepend-icon="mdiHomeOutline"
          class="flex-shrink-0"
        >
          首页
        </v-chip>
        <v-chip
          to="/archive"
          rounded="pill"
          :color="isArchive ? 'primary' : 'secondary'"
          :variant="isArchive ? 'flat' : 'tonal'"
          size="small"
          :prepend-icon="mdiArchiveOutline"
          class="flex-shrink-0"
        >
          归档
        </v-chip>
        <v-chip
          v-for="cat in categories"
          :key="cat.slug"
          :to="`/archive?category=${encodeURIComponent(cat.slug)}`"
          rounded="pill"
          :color="activeCategory === cat.slug ? 'primary' : 'secondary'"
          :variant="activeCategory === cat.slug ? 'flat' : 'tonal'"
          size="small"
          class="flex-shrink-0"
        >
          <span>{{ cat.name }}</span>
          <span class="ml-1 text-caption" style="opacity: 0.78">{{ cat.count }}</span>
        </v-chip>
      </div>
    </v-card>
  </nav>
</template>

<style scoped>
.cb-category-scroll {
  scrollbar-width: none;
  -ms-overflow-style: none;
}
.cb-category-scroll::-webkit-scrollbar {
  display: none;
}
</style>

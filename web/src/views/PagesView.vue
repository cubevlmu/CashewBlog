<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import ResponsiveDataTable from "../components/ResponsiveDataTable.vue";
import type { CustomPageDto } from "../api/types";
import { http } from "../api/http";
import { attempt, dateLabel } from "../state";
import { mdiCodeTags, mdiPencilOutline, mdiPlus } from "../shared/icons";

const pages = ref<
  Array<
    Pick<
      CustomPageDto,
      "id" | "title" | "slug" | "layout" | "createdAt" | "updatedAt"
    >
  >
>([]);
const router = useRouter();
onMounted(async () => {
  await attempt(async () => {
    pages.value = await http.get<typeof pages.value>("/api/admin/pages");
  });
});
</script>

<template>
  <ResponsiveDataTable
    :value="pages"
    empty-text="暂无页面"
    table-style="min-width: 48rem"
    :paginator="false"
  >
    <template #actions>
      <v-btn :icon="mdiPlus" color="primary" aria-label="新建页面" title="新建页面" @click="router.push('/admin/pages/new')" />
    </template>

    <template #default="{ rows }">
      <thead>
        <tr>
          <th>页面</th>
          <th>布局</th>
          <th>更新时间</th>
          <th class="text-right">操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in (rows as typeof pages)" :key="item.id">
          <td>
            <div class="d-flex align-center ga-3 py-2">
              <v-avatar color="primary" variant="tonal" size="40" rounded="lg">
                <v-icon :icon="mdiCodeTags" />
              </v-avatar>
              <div class="d-flex flex-column ga-1" style="min-width: 0">
                <RouterLink :to="`/admin/pages/${item.id}`" class="cb-link-plain font-weight-medium cb-truncate">
                  {{ item.title }}
                </RouterLink>
                <span class="cb-mono text-caption cb-muted cb-truncate">{{ item.slug }}</span>
              </div>
            </div>
          </td>
          <td>
            <v-chip size="small" color="secondary" variant="tonal">{{ item.layout }}</v-chip>
          </td>
          <td class="text-body-2 cb-muted">{{ dateLabel(item.updatedAt) }}</td>
          <td class="text-right">
            <v-btn :icon="mdiPencilOutline" variant="text" size="small" aria-label="编辑" title="编辑" @click="router.push(`/admin/pages/${item.id}`)" />
          </td>
        </tr>
      </tbody>
    </template>

    <template #item="{ item }">
      <article class="d-flex align-start ga-3 pa-4">
        <v-avatar color="primary" variant="tonal" size="40" rounded="lg">
          <v-icon :icon="mdiCodeTags" />
        </v-avatar>
        <div class="flex-grow-1" style="min-width: 0">
          <div class="d-flex align-start justify-space-between ga-2">
            <RouterLink :to="`/admin/pages/${item.id}`" class="cb-link-plain font-weight-medium flex-grow-1" style="min-width: 0">
              {{ item.title }}
            </RouterLink>
            <v-chip size="x-small" color="secondary" variant="tonal">{{ item.layout }}</v-chip>
          </div>
          <div class="cb-mono text-caption cb-muted cb-truncate mt-1">{{ item.slug }}</div>
          <div class="d-flex align-center justify-space-between ga-2 mt-1">
            <span class="text-caption cb-muted">{{ dateLabel(item.updatedAt) }}</span>
            <v-btn :icon="mdiPencilOutline" variant="text" size="small" aria-label="编辑" title="编辑" @click="router.push(`/admin/pages/${item.id}`)" />
          </div>
        </div>
      </article>
    </template>
  </ResponsiveDataTable>
</template>

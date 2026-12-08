<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import GroupedFilterSelect from "../components/GroupedFilterSelect.vue";
import ResponsiveDataTable, { type PageChangeEvent } from "../components/ResponsiveDataTable.vue";
import { PAGE_SIZE } from "../pagination";
import type {
  AdminPostListItemDto,
  AdminCategoryDto,
  AdminTagDto,
  Paged,
} from "../api/types";
import { http } from "../api/http";
import {
  attempt,
  statuses,
  statusLabel,
  statusSeverity,
  dateLabel,
} from "../state";
import { requestConfirm } from "../shared/confirm";
import {
  mdiFileDocumentEditOutline,
  mdiOpenInNew,
  mdiPlus,
  mdiRestore,
  mdiTrashCanOutline,
} from "../shared/icons";

const props = defineProps<{ trash?: boolean }>();
const router = useRouter();
const data = ref<Paged<AdminPostListItemDto>>();
const selectedIds = ref<string[]>([]);
const categories = ref<AdminCategoryDto[]>([]);
const tags = ref<AdminTagDto[]>([]);
const q = ref("");
const filters = ref<string[]>([]);
const page = ref(1);
const busy = ref(false);

const filterGroups = computed(() =>
  [
    {
      label: "状态",
      items: statuses.map((item) => ({
        label: item.label,
        value: `status:${item.value}`,
      })),
    },
    {
      label: "分类",
      items: categories.value.map((item) => ({
        label: item.name,
        value: `category:${item.id}`,
      })),
    },
    {
      label: "标签",
      items: tags.value.map((item) => ({
        label: item.name,
        value: `tag:${item.id}`,
      })),
    },
  ].filter((group) => group.items.length),
);

const filterValue = (group: string) =>
  filters.value.find((value) => value.startsWith(`${group}:`))?.slice(group.length + 1) ?? "";

const allSelected = computed(
  () =>
    !!data.value?.items.length &&
    data.value.items.every((item) => selectedIds.value.includes(item.id)),
);

function toggleAll(checked: boolean) {
  selectedIds.value = checked ? (data.value?.items.map((item) => item.id) ?? []) : [];
}
function toggleOne(id: string) {
  selectedIds.value = selectedIds.value.includes(id)
    ? selectedIds.value.filter((v) => v !== id)
    : [...selectedIds.value, id];
}

async function load(reset = false) {
  if (reset) page.value = 1;
  busy.value = true;
  await attempt(async () => {
    data.value = await http.get("/api/admin/posts", {
      page: page.value,
      pageSize: PAGE_SIZE,
      q: q.value,
      status: filterValue("status"),
      categoryId: filterValue("category"),
      tagId: filterValue("tag"),
      trash: props.trash,
    });
    selectedIds.value = [];
  });
  busy.value = false;
}

function paginate(event: PageChangeEvent) {
  page.value = event.page + 1;
  void load();
}

function remove(post?: AdminPostListItemDto) {
  requestConfirm({
    header: props.trash ? "永久删除" : "移入回收站",
    message: props.trash
      ? "永久删除后无法恢复，确定继续？"
      : "文章将保留在回收站 30 天，确定继续？",
    acceptLabel: "确认删除",
    rejectLabel: "取消",
    danger: true,
    accept: () =>
      attempt(async () => {
        if (post)
          await http.del(
            `/api/admin/posts/${post.id}${props.trash ? "/permanent" : ""}`,
          );
        else
          await http.post("/api/admin/posts/bulk-delete", {
            ids: selectedIds.value,
          });
        await load();
      }),
  });
}

async function restore(id: string) {
  await attempt(async () => {
    await http.post(`/api/admin/posts/${id}/restore`);
    await load();
  });
}

onMounted(async () => {
  await load();
  await attempt(async () => {
    [categories.value, tags.value] = await Promise.all([
      http.get<AdminCategoryDto[]>("/api/admin/categories"),
      http.get<AdminTagDto[]>("/api/admin/tags"),
    ]);
  });
});
</script>

<template>
  <ResponsiveDataTable
    :value="data?.items ?? []"
    :loading="busy"
    data-key="id"
    :empty-text="trash ? '回收站是空的' : '暂无文章'"
    table-style="min-width: 68rem"
    :page="page"
    :total-records="data?.totalItems ?? 0"
    @page="paginate"
  >
    <template #filters>
      <GroupedFilterSelect
        v-model="filters"
        :groups="filterGroups"
        label="筛选文章"
        placeholder="筛选"
        @change="load(true)"
      />
    </template>
    <template #search>
      <form @submit.prevent="load(true)">
        <v-text-field
          v-model="q"
          placeholder="搜索标题或 slug"
          aria-label="搜索文章"
          density="compact"
          style="min-width: 14rem"
        />
      </form>
    </template>
    <template #actions>
      <v-btn
        v-if="!trash"
        :icon="mdiPlus"
        color="primary"
        aria-label="新建文章"
        title="新建文章"
        @click="router.push('/admin/posts/new')"
      />
      <v-btn
        v-if="!trash"
        :icon="mdiTrashCanOutline"
        color="error"
        variant="text"
        :disabled="!selectedIds.length"
        aria-label="批量删除"
        title="批量删除"
        class="d-none d-md-inline-flex"
        @click="remove()"
      />
    </template>

    <template #default="{ rows }">
      <thead>
        <tr>
          <th v-if="!trash" style="width: 48px">
            <v-checkbox-btn
              :model-value="allSelected"
              aria-label="全选"
              @update:model-value="toggleAll(Boolean($event))"
            />
          </th>
          <th>文章</th>
          <th>状态</th>
          <th>分类</th>
          <th>标签</th>
          <th>发布时间</th>
          <th>更新时间</th>
          <th>阅读</th>
          <th class="text-right">操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="post in (rows as AdminPostListItemDto[])" :key="post.id">
          <td v-if="!trash">
            <v-checkbox-btn
              :model-value="selectedIds.includes(post.id)"
              :aria-label="`选择 ${post.title}`"
              @update:model-value="toggleOne(post.id)"
            />
          </td>
          <td>
            <div class="d-flex align-center ga-3 py-2">
              <span
                class="d-flex align-center justify-center"
                style="width: 48px; height: 48px; border-radius: 8px; overflow: hidden; border: 1px solid var(--cb-border); background: var(--cb-soft); flex-shrink: 0"
              >
                <img
                  v-if="post.cover"
                  :src="post.cover.thumbUrl ?? post.cover.url"
                  alt=""
                  style="width: 48px; height: 48px; object-fit: cover"
                />
                <v-icon v-else :icon="mdiFileDocumentEditOutline" size="20" class="cb-muted" />
              </span>
              <div class="d-flex flex-column ga-1" style="min-width: 0">
                <RouterLink
                  v-if="!trash"
                  :to="`/admin/posts/${post.id}`"
                  class="cb-link-plain font-weight-medium cb-truncate"
                >
                  {{ post.title }}
                </RouterLink>
                <span v-else class="font-weight-medium cb-truncate">{{ post.title }}</span>
                <span class="cb-mono text-caption cb-muted cb-truncate">{{ post.slug }}</span>
                <v-chip
                  v-if="post.hasWorkingCopy"
                  size="x-small"
                  color="warning"
                  variant="tonal"
                  style="width: fit-content"
                >
                  有未发布修改
                </v-chip>
              </div>
            </div>
          </td>
          <td>
            <v-chip size="small" :color="statusSeverity(post.status)" variant="tonal">
              {{ statusLabel(post.status) }}
            </v-chip>
          </td>
          <td>
            <v-chip v-if="post.category" size="small" color="secondary" variant="tonal">
              {{ post.category.name }}
            </v-chip>
            <span v-else class="cb-muted">—</span>
          </td>
          <td>
            <div v-if="post.tags.length" class="d-flex flex-wrap ga-1">
              <v-chip v-for="tag in post.tags" :key="tag.id" size="x-small" color="secondary" variant="tonal">
                {{ tag.name }}
              </v-chip>
            </div>
            <span v-else class="cb-muted">—</span>
          </td>
          <td class="text-body-2">{{ dateLabel(post.publishedAt) }}</td>
          <td class="text-body-2">{{ dateLabel(post.updatedAt) }}</td>
          <td class="font-weight-bold">{{ post.viewCount }}</td>
          <td>
            <div class="d-flex justify-end ga-1">
              <v-btn
                v-if="trash"
                :icon="mdiRestore"
                variant="text"
                size="small"
                aria-label="恢复"
                title="恢复"
                @click="restore(post.id)"
              />
              <v-btn
                v-else
                :href="`/posts/${encodeURIComponent(post.slug)}?preview=true`"
                target="_blank"
                rel="noopener"
                :icon="mdiOpenInNew"
                variant="text"
                size="small"
                aria-label="预览"
                title="预览"
              />
              <v-btn
                :icon="mdiTrashCanOutline"
                variant="text"
                size="small"
                color="error"
                :aria-label="trash ? '永久删除' : '删除'"
                :title="trash ? '永久删除' : '删除'"
                @click="remove(post)"
              />
            </div>
          </td>
        </tr>
      </tbody>
    </template>

    <template #item="{ item: post }">
      <article class="d-flex align-start ga-3 pa-4">
        <span
          class="d-flex align-center justify-center"
          style="width: 48px; height: 48px; border-radius: 8px; overflow: hidden; border: 1px solid var(--cb-border); background: var(--cb-soft); flex-shrink: 0"
        >
          <img
            v-if="post.cover"
            :src="post.cover.thumbUrl ?? post.cover.url"
            alt=""
            style="width: 48px; height: 48px; object-fit: cover"
          />
          <v-icon v-else :icon="mdiFileDocumentEditOutline" size="20" class="cb-muted" />
        </span>
        <div class="flex-grow-1 d-flex flex-column ga-1" style="min-width: 0">
          <div class="d-flex align-start justify-space-between ga-2">
            <RouterLink
              v-if="!trash"
              :to="`/admin/posts/${post.id}`"
              class="cb-link-plain font-weight-medium flex-grow-1"
              style="min-width: 0"
            >
              {{ post.title }}
            </RouterLink>
            <span v-else class="font-weight-medium flex-grow-1" style="min-width: 0">{{ post.title }}</span>
            <v-chip size="x-small" :color="statusSeverity(post.status)" variant="tonal">
              {{ statusLabel(post.status) }}
            </v-chip>
          </div>
          <p class="ma-0 cb-mono text-caption cb-muted cb-truncate">{{ post.slug }}</p>
          <div class="d-flex flex-wrap ga-1">
            <v-chip v-if="post.category" size="x-small" color="secondary" variant="tonal">{{ post.category.name }}</v-chip>
            <v-chip v-for="tag in post.tags" :key="tag.id" size="x-small" color="secondary" variant="tonal">{{ tag.name }}</v-chip>
            <v-chip v-if="post.hasWorkingCopy" size="x-small" color="warning" variant="tonal">有未发布修改</v-chip>
          </div>
          <p class="ma-0 text-caption cb-muted">{{ dateLabel(post.publishedAt) }} · 阅读 {{ post.viewCount }}</p>
          <div class="d-flex justify-end ga-1">
            <v-btn v-if="trash" :icon="mdiRestore" variant="text" size="small" aria-label="恢复" title="恢复" @click="restore(post.id)" />
            <v-btn
              v-else
              :href="`/posts/${encodeURIComponent(post.slug)}?preview=true`"
              target="_blank"
              rel="noopener"
              :icon="mdiOpenInNew"
              variant="text"
              size="small"
              aria-label="预览"
              title="预览"
            />
            <v-btn
              :icon="mdiTrashCanOutline"
              variant="text"
              size="small"
              color="error"
              :aria-label="trash ? '永久删除' : '删除'"
              :title="trash ? '永久删除' : '删除'"
              @click="remove(post)"
            />
          </div>
        </div>
      </article>
    </template>
  </ResponsiveDataTable>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { useRoute } from "vue-router";
import { VueDraggable } from "vue-draggable-plus";
import ResponsiveDataTable, { type PageChangeEvent } from "../components/ResponsiveDataTable.vue";
import type {
  AdminCategoryDto,
  AdminTagDto,
  AdminSeriesDto,
  AdminSeriesDetailDto,
} from "../api/types";
import { http } from "../api/http";
import { attempt } from "../state";
import { requestConfirm } from "../shared/confirm";
import {
  mdiCheck,
  mdiDrag,
  mdiPencilOutline,
  mdiPlus,
  mdiSort,
  mdiTrashCanOutline,
} from "../shared/icons";

const route = useRoute();
const kind = computed(() => String(route.params.kind));
const termLabel = computed(() =>
  kind.value === "categories" ? "分类" : kind.value === "tags" ? "标签" : "系列",
);
type Term = AdminCategoryDto | AdminTagDto | AdminSeriesDto;
const termName = (item: Term) => ("title" in item ? item.title : item.name);

const items = ref<Term[]>([]);
const categories = ref<AdminCategoryDto[]>([]);
const busy = ref(false);
const visible = ref(false);
const editing = ref<string>();
const page = ref(1);

function paginate(event: PageChangeEvent) {
  page.value = event.page + 1;
}

const model = reactive({
  name: "",
  title: "",
  slug: "",
  description: "",
  status: "ongoing",
  defaultCategoryId: null as string | null,
});
const ordered = ref<AdminSeriesDetailDto["posts"]>([]);
const orderVisible = ref(false);
const orderId = ref("");

async function load() {
  busy.value = true;
  await attempt(async () => {
    items.value = await http.get<Term[]>(`/api/admin/${kind.value}`);
  });
  busy.value = false;
}

function edit(item?: Term) {
  editing.value = item?.id;
  Object.assign(
    model,
    {
      name: "",
      title: "",
      slug: "",
      description: "",
      status: "ongoing",
      defaultCategoryId: null,
    },
    item ?? {},
  );
  visible.value = true;
}

async function save() {
  busy.value = true;
  await attempt(async () => {
    const body =
      kind.value === "series"
        ? {
            title: model.title,
            slug: model.slug,
            description: model.description,
            status: model.status,
            defaultCategoryId: model.defaultCategoryId,
          }
        : {
            name: model.name,
            slug: model.slug,
            ...(kind.value === "categories"
              ? { description: model.description }
              : {}),
          };
    if (editing.value)
      await http.put(`/api/admin/${kind.value}/${editing.value}`, body);
    else await http.post(`/api/admin/${kind.value}`, body);
    visible.value = false;
    await load();
  });
  busy.value = false;
}

function remove(item: Term) {
  requestConfirm({
    header: "删除",
    message: "删除此分类、标签或系列后，文章仍会保留。确定删除？",
    acceptLabel: "删除",
    rejectLabel: "取消",
    danger: true,
    accept: () =>
      attempt(async () => {
        await http.del(`/api/admin/${kind.value}/${item.id}`);
        await load();
      }),
  });
}

async function reorder(item: Term) {
  await attempt(async () => {
    ordered.value = (
      await http.get<AdminSeriesDetailDto>(`/api/admin/series/${item.id}`)
    ).posts;
    orderId.value = item.id;
    orderVisible.value = true;
  });
}

async function saveOrder() {
  await attempt(async () => {
    await http.put(`/api/admin/series/${orderId.value}/order`, {
      postIds: ordered.value.map((p) => p.id),
    });
    orderVisible.value = false;
  });
}

onMounted(async () => {
  await load();
  if (kind.value === "series")
    await attempt(async () => {
      categories.value = await http.get<AdminCategoryDto[]>(
        "/api/admin/categories",
      );
    });
});
</script>

<template>
  <div class="flex flex-col gap-4">
  <ResponsiveDataTable
    :value="items"
    :loading="busy"
    :lazy="false"
    :empty-text="`暂无${termLabel}`"
    table-style="min-width: 44rem"
    :page="page"
    :total-records="items.length"
    @page="paginate"
  >
    <template #actions>
      <v-btn :icon="mdiPlus" color="primary" aria-label="新建" title="新建" @click="edit()" />
    </template>

    <template #default="{ rows }">
      <thead>
        <tr>
          <th>名称</th>
          <th>Slug</th>
          <th>文章数</th>
          <th class="text-right">操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in (rows as Term[])" :key="item.id">
          <td class="font-weight-medium">{{ termName(item) }}</td>
          <td class="cb-mono text-caption cb-muted">{{ item.slug }}</td>
          <td>
            <v-chip size="small" color="secondary" variant="tonal">{{ item.postCount }} 篇</v-chip>
          </td>
          <td>
            <div class="d-flex justify-end ga-1">
              <v-btn :icon="mdiPencilOutline" variant="text" size="small" aria-label="编辑" title="编辑" @click="edit(item)" />
              <v-btn v-if="kind === 'series'" :icon="mdiSort" variant="text" size="small" aria-label="文章排序" title="文章排序" @click="reorder(item)" />
              <v-btn :icon="mdiTrashCanOutline" variant="text" size="small" color="error" aria-label="删除" title="删除" @click="remove(item)" />
            </div>
          </td>
        </tr>
      </tbody>
    </template>

    <template #item="{ item }">
      <article class="d-flex align-start justify-space-between ga-3 pa-4">
        <div style="min-width: 0">
          <p class="ma-0 font-weight-medium">{{ termName(item) }}</p>
          <p class="ma-0 mt-1 cb-mono text-caption cb-muted cb-truncate">{{ item.slug }}</p>
          <v-chip size="x-small" color="secondary" variant="tonal" class="mt-2">{{ item.postCount }} 篇</v-chip>
        </div>
        <div class="d-flex ga-1" style="flex-shrink: 0">
          <v-btn :icon="mdiPencilOutline" variant="text" size="small" aria-label="编辑" title="编辑" @click="edit(item)" />
          <v-btn v-if="kind === 'series'" :icon="mdiSort" variant="text" size="small" aria-label="文章排序" title="文章排序" @click="reorder(item)" />
          <v-btn :icon="mdiTrashCanOutline" variant="text" size="small" color="error" aria-label="删除" title="删除" @click="remove(item)" />
        </div>
      </article>
    </template>
  </ResponsiveDataTable>

  <v-dialog v-model="visible" max-width="576">
    <v-card>
      <v-card-title class="text-h6 pt-5 px-6">{{ editing ? "编辑" : "新建" }}{{ termLabel }}</v-card-title>
      <v-card-text class="px-6 py-3">
        <v-form id="term-form" class="d-flex flex-column ga-4" @submit.prevent="save">
          <div>
            <v-text-field
              v-if="kind === 'series'"
              id="term-name"
              v-model="model.title"
              label="标题"
              required
              autofocus
            />
            <v-text-field
              v-else
              id="term-name"
              v-model="model.name"
              label="名称"
              required
              autofocus
            />
          </div>
          <div>
            <v-text-field
              id="term-slug"
              v-model="model.slug"
              label="Slug"
              class="cb-mono"
              placeholder="留空自动生成"
            />
            <small class="text-caption cb-muted">
              用于页面地址；留空时根据{{ kind === "series" ? "标题" : "名称" }}自动生成。
            </small>
          </div>
          <v-textarea
            v-if="kind !== 'tags'"
            id="term-description"
            v-model="model.description"
            label="描述"
            auto-grow
            rows="4"
            placeholder="可选"
          />
          <v-row v-if="kind === 'series'">
            <v-col cols="12" sm="6">
              <div class="text-body-2 font-weight-medium mb-2">状态</div>
              <v-btn-toggle v-model="model.status" mandatory color="primary" variant="outlined" density="compact">
                <v-btn value="ongoing" size="small">连载中</v-btn>
                <v-btn value="completed" size="small">已完结</v-btn>
              </v-btn-toggle>
            </v-col>
            <v-col cols="12" sm="6">
              <v-select
                id="series-category"
                v-model="model.defaultCategoryId"
                label="默认分类"
                :items="categories"
                item-title="name"
                item-value="id"
                placeholder="不指定"
                clearable
              />
              <small class="text-caption cb-muted">系列中没有自己分类的文章使用该分类。</small>
            </v-col>
          </v-row>
        </v-form>
      </v-card-text>
      <v-card-actions class="px-6 pb-5 pt-2">
        <v-spacer />
        <v-btn variant="text" color="secondary" @click="visible = false">取消</v-btn>
        <v-btn type="submit" form="term-form" color="primary" :prepend-icon="mdiCheck" :loading="busy">保存</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <v-dialog v-model="orderVisible" max-width="640">
    <v-card>
      <v-card-title class="text-h6 pt-5 px-6">系列文章顺序</v-card-title>
      <v-card-text class="px-6 py-3">
        <p class="mt-0 mb-3 text-body-2 cb-muted">拖动调整文章在系列中的阅读顺序。</p>
        <v-sheet v-if="ordered.length" border rounded="lg" class="cb-scrollbar" style="max-height: 60dvh; overflow-y: auto">
          <VueDraggable v-model="ordered" handle=".drag-handle">
            <div
              v-for="(post, index) in ordered"
              :key="post.id"
              class="d-flex align-center ga-3 px-3 py-2"
              :style="index > 0 ? 'border-top: 1px solid var(--cb-border)' : ''"
            >
              <v-btn class="drag-handle" :icon="mdiDrag" variant="text" size="small" color="secondary" aria-label="拖动排序" title="拖动排序" />
              <span class="cb-mono text-body-2 cb-muted text-right" style="width: 1.5rem">{{ index + 1 }}</span>
              <span class="flex-grow-1 text-body-2 cb-truncate">{{ post.title }}</span>
            </div>
          </VueDraggable>
        </v-sheet>
        <p v-else class="ma-0 pa-6 text-center text-body-2 cb-muted" style="border: 1px dashed var(--cb-border); border-radius: 8px">
          该系列还没有文章。
        </p>
      </v-card-text>
      <v-card-actions class="px-6 pb-5 pt-2">
        <v-spacer />
        <v-btn variant="text" color="secondary" @click="orderVisible = false">取消</v-btn>
        <v-btn color="primary" :prepend-icon="mdiCheck" :disabled="!ordered.length" @click="saveOrder">保存顺序</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
  </div>
</template>

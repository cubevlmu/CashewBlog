<script setup lang="ts">
import { onMounted, onBeforeUnmount, reactive, ref, computed, watch } from "vue";
import { onBeforeRouteLeave, useRoute, useRouter } from "vue-router";
import MarkdownEditor from "../components/MarkdownEditor.vue";
import MediaPickerDialog from "../components/MediaPickerDialog.vue";
import PostCoverField from "../components/PostCoverField.vue";
import { markdownExcerpt } from "../editor/markdown-document";
import type {
  AdminPostDto,
  UpsertPostRequest,
  AdminCategoryDto,
  AdminTagDto,
  AdminSeriesDto,
  MediaAssetDto,
} from "../api/types";
import { http, request } from "../api/http";
import { attempt, statusLabel, statusSeverity, dateLabel, failure, errorMessage } from "../state";
import { askConfirm } from "../shared/confirm";
import {
  mdiArrowLeft,
  mdiCheck,
  mdiLockOutline,
  mdiOpenInNew,
  mdiPencilOutline,
  mdiSend,
  mdiTune,
} from "../shared/icons";

const route = useRoute();
const router = useRouter();
const id = ref(route.params.id === "new" ? null : String(route.params.id));
const post = ref<AdminPostDto>();
const busy = ref(false);
const ready = ref(false);
const autosaveState = ref("未保存");
const categories = ref<AdminCategoryDto[]>([]);
const tags = ref<string[]>([]);
const series = ref<AdminSeriesDto[]>([]);

const model = reactive<UpsertPostRequest>({
  title: "",
  slug: "",
  description: "",
  contentMarkdown: "",
  coverMediaId: null,
  categoryId: null,
  seriesId: null,
  seriesOrder: null,
  tags: [],
  isPinned: false,
  seoTitle: "",
  seoDescription: "",
});
const coverVisible = ref(false);
const settingsVisible = ref(false);
const coverUrl = ref("");
const descriptionEdited = ref(false);
const siteOrigin = window.location.origin;
const savedBody = ref("");
const savedContent = ref("");
const savedTitle = ref("");

const dirty = computed(
  () => ready.value && JSON.stringify(model) !== savedBody.value,
);
const contentDirty = computed(
  () =>
    model.contentMarkdown !== savedContent.value ||
    (post.value?.status === "draft" && model.title !== savedTitle.value),
);

let timer: ReturnType<typeof setInterval> | undefined;
let saving: Promise<void> | null = null;
let allowLeave = false;

function applyDto(dto: AdminPostDto) {
  post.value = dto;
  autosaveState.value = dto.hasWorkingCopy
    ? "已恢复自动保存的工作副本"
    : "已保存";
  Object.assign(model, {
    title: dto.title,
    slug: dto.slug,
    description: dto.description,
    contentMarkdown: dto.editingContentMarkdown ?? dto.contentMarkdown,
    coverMediaId: dto.coverMediaId,
    categoryId: dto.categoryId,
    seriesId: dto.seriesId,
    seriesOrder: dto.seriesOrder,
    tags: dto.tags.map((t) => t.name),
    isPinned: dto.isPinned,
    seoTitle: dto.seoTitle,
    seoDescription: dto.seoDescription,
  });
  coverUrl.value = dto.cover?.url ?? "";
  descriptionEdited.value = Boolean(dto.description?.trim());
  savedBody.value = JSON.stringify(model);
  savedContent.value = model.contentMarkdown;
  savedTitle.value = model.title;
}

async function save(action?: "publish" | "private" | "draft") {
  if (busy.value) return;
  if (!model.title.trim()) {
    failure.value = "请输入文章标题（最多 200 个字符）";
    return;
  }
  busy.value = true;
  await attempt(async () => {
    await saving;
    const body = JSON.parse(JSON.stringify(model)) as UpsertPostRequest;
    body.slug = null;
    let dto: AdminPostDto;
    if (!id.value) {
      dto = await http.post<AdminPostDto>("/api/admin/posts", body);
      id.value = dto.id;
      post.value = dto;
      if (action)
        dto = await http.post<AdminPostDto>(
          `/api/admin/posts/${id.value}/${action}`,
          body,
        );
    } else
      dto = action
        ? await http.post<AdminPostDto>(
            `/api/admin/posts/${id.value}/${action}`,
            body,
          )
        : await http.put<AdminPostDto>(`/api/admin/posts/${id.value}`, body);
    applyDto(dto);
    autosaveState.value = "已保存";
    if (route.params.id === "new") {
      allowLeave = true;
      await router.replace(`/admin/posts/${dto.id}`);
    }
  });
  busy.value = false;
}

async function autosave(keepalive = false) {
  if (!id.value || !contentDirty.value || busy.value) return;
  if (saving) return saving;
  const body = { contentMarkdown: model.contentMarkdown, title: model.title };
  autosaveState.value = "自动保存中…";
  saving = (async () => {
    try {
      await request("POST", `/api/admin/posts/${id.value}/autosave`, {
        body,
        keepalive,
      });
      savedContent.value = body.contentMarkdown;
      savedTitle.value = body.title;
      autosaveState.value = "正文已自动保存；元数据需点击保存";
    } catch (error) {
      autosaveState.value = "自动保存失败";
      failure.value = errorMessage(error);
    } finally {
      saving = null;
    }
  })();
  return saving;
}

async function preview() {
  if (!id.value) {
    failure.value = "请先保存草稿后预览";
    return;
  }
  const target = window.open("about:blank", "_blank");
  if (target) target.opener = null;
  await autosave();
  if (contentDirty.value) {
    target?.close();
    return;
  }
  if (target)
    target.location.href = `/posts/${encodeURIComponent(post.value!.slug)}?preview=true`;
}

function updateTags(next: unknown) {
  const list = Array.isArray(next) ? next : [];
  const normalized: string[] = [];
  for (const raw of list) {
    const typed = String(raw).trim();
    if (!typed) continue;
    const match =
      tags.value.find((t) => t.toLocaleLowerCase() === typed.toLocaleLowerCase()) ?? typed;
    if (!normalized.some((t) => t.toLocaleLowerCase() === match.toLocaleLowerCase()))
      normalized.push(match);
    if (!tags.value.some((t) => t.toLocaleLowerCase() === match.toLocaleLowerCase()))
      tags.value.push(match);
  }
  model.tags = normalized;
}

watch(
  () => model.contentMarkdown,
  (markdown) => {
    if (!descriptionEdited.value) model.description = markdownExcerpt(markdown);
  },
);

function selectCover(asset: MediaAssetDto) {
  model.coverMediaId = asset.id;
  coverUrl.value = asset.url;
  coverVisible.value = false;
}

async function confirmPublish() {
  await save("publish");
  if (post.value?.status === "published") settingsVisible.value = false;
}

function goBackToPosts() {
  settingsVisible.value = false;
  coverVisible.value = false;
  void router.push("/admin/posts");
}

function beforeUnload(event: BeforeUnloadEvent) {
  if (dirty.value) {
    void autosave(true);
    event.preventDefault();
    event.returnValue = "";
  }
}

function blur() {
  void autosave(true);
}

onBeforeRouteLeave(async () => {
  if (allowLeave || !dirty.value) return true;
  await autosave();
  return askConfirm({
    header: "离开编辑器",
    message: "正文已尝试自动保存。尚未明确保存的元数据会丢失，确定离开？",
    acceptLabel: "离开",
    rejectLabel: "继续编辑",
  });
});

onMounted(async () => {
  await attempt(async () => {
    const [cats, tagList, seriesList] = await Promise.all([
      http.get<AdminCategoryDto[]>("/api/admin/categories"),
      http.get<AdminTagDto[]>("/api/admin/tags"),
      http.get<AdminSeriesDto[]>("/api/admin/series"),
    ]);
    categories.value = cats;
    tags.value = tagList.map((t) => t.name);
    series.value = seriesList;
    if (id.value)
      applyDto(await http.get<AdminPostDto>(`/api/admin/posts/${id.value}`));
    else savedBody.value = JSON.stringify(model);
    ready.value = true;
  });
  timer = setInterval(() => void autosave(), 30000);
  window.addEventListener("beforeunload", beforeUnload);
  window.addEventListener("blur", blur);
});

onBeforeUnmount(() => {
  clearInterval(timer);
  window.removeEventListener("beforeunload", beforeUnload);
  window.removeEventListener("blur", blur);
});
</script>

<template>
  <div class="flex flex-col gap-4">
  <v-card rounded="lg" class="pa-2 d-flex align-center ga-2">
    <div class="d-flex align-center ga-1" style="flex-shrink: 0">
      <v-btn
        :icon="mdiArrowLeft"
        variant="text"
        color="secondary"
        aria-label="返回文章列表"
        title="返回文章列表"
        @click="goBackToPosts"
      />
      <v-btn
        :icon="mdiOpenInNew"
        variant="text"
        color="secondary"
        :disabled="!id"
        aria-label="预览"
        title="预览"
        class="d-none d-sm-inline-flex"
        @click="preview"
      />
      <v-btn
        :icon="mdiTune"
        variant="text"
        :color="settingsVisible ? 'primary' : 'secondary'"
        aria-label="文章设置"
        title="文章设置"
        @click="settingsVisible = true"
      />
    </div>

    <input
      v-model="model.title"
      maxlength="200"
      placeholder="文章标题"
      aria-label="标题"
      class="flex-grow-1 text-subtitle-1 font-weight-bold px-2 py-1"
      style="min-width: 0; border: 0; background: transparent; color: inherit; outline: none"
    />

    <div class="d-flex align-center ga-2" style="flex-shrink: 0">
      <v-chip size="small" :color="post ? statusSeverity(post.status) : 'secondary'" variant="tonal" class="d-none d-sm-inline-flex">
        {{ post ? statusLabel(post.status) : "新草稿" }}
      </v-chip>
      <span class="d-none d-xl-inline text-caption cb-muted" role="status">{{ autosaveState }}</span>
      <v-btn
        color="primary"
        size="small"
        :icon="mdiCheck"
        :loading="busy"
        aria-label="保存"
        title="保存"
        @click="save()"
      />
    </div>
  </v-card>

  <MarkdownEditor
    v-if="ready"
    v-model="model.contentMarkdown"
    @error="failure = $event"
  />

  <v-navigation-drawer
    v-model="settingsVisible"
    location="right"
    temporary
    width="448"
  >
    <div class="d-flex flex-column fill-height">
      <div class="d-flex align-center ga-2 pa-4" style="border-bottom: 1px solid var(--cb-border)">
        <v-icon :icon="mdiTune" color="primary" />
        <span class="text-subtitle-1 font-weight-bold">文章设置</span>
        <v-chip
          size="small"
          :color="post ? statusSeverity(post.status) : 'secondary'"
          variant="tonal"
        >
          {{ post ? statusLabel(post.status) : "新草稿" }}
        </v-chip>
      </div>

      <div class="flex-grow-1 overflow-y-auto cb-scrollbar pa-4 d-flex flex-column ga-4">
        <v-sheet v-if="post" rounded="lg" color="surface-variant" class="pa-4 text-body-2">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px">
            <div>
              <div class="text-caption cb-muted">首次发布</div>
              <div>{{ dateLabel(post.publishedAt) }}</div>
            </div>
            <div>
              <div class="text-caption cb-muted">最后更新</div>
              <div>{{ dateLabel(post.updatedAt) }}</div>
            </div>
            <div>
              <div class="text-caption cb-muted">字数</div>
              <div>{{ post.wordCount.toLocaleString("zh-CN") }}</div>
            </div>
            <div>
              <div class="text-caption cb-muted">浏览</div>
              <div>{{ post.viewCount.toLocaleString("zh-CN") }}</div>
            </div>
            <div style="grid-column: 1 / -1">
              <div class="text-caption cb-muted">固定链接</div>
              <div class="cb-mono text-caption" style="word-break: break-all">/posts/{{ post.slug }}</div>
            </div>
          </div>
        </v-sheet>

        <v-alert v-if="post?.hasWorkingCopy && post.status !== 'draft'" type="info" variant="tonal" density="compact">
          正文有尚未公开的修改，点击「更新发布」后生效。
        </v-alert>

        <v-card rounded="lg" class="pa-4">
          <div class="text-subtitle-2 font-weight-bold mb-3">封面</div>
          <PostCoverField
            :src="coverUrl"
            @choose="coverVisible = true"
            @remove="model.coverMediaId = null; coverUrl = ''"
          />
        </v-card>

        <v-card rounded="lg" class="pa-4">
          <div class="text-subtitle-2 font-weight-bold mb-3">内容信息</div>
          <div class="d-flex flex-column ga-4">
            <div>
              <div class="d-flex justify-space-between text-body-2 mb-1">
                <label for="post-description" class="font-weight-medium">摘要</label>
                <small class="text-caption cb-muted">{{ model.description?.length ?? 0 }}/1000</small>
              </div>
              <v-textarea
                id="post-description"
                v-model="model.description"
                auto-grow
                rows="3"
                maxlength="1000"
                @update:model-value="descriptionEdited = true"
              />
              <small class="text-caption cb-muted">首次根据正文生成；手动编辑后将保留你的内容。</small>
            </div>
            <div>
              <v-select
                id="post-category"
                v-model="model.categoryId"
                label="分类"
                :items="categories"
                item-title="name"
                item-value="id"
                placeholder="未分类"
                clearable
              />
            </div>
            <div>
              <v-combobox
                id="post-tags"
                :model-value="model.tags"
                label="标签"
                :items="tags"
                multiple
                chips
                closable-chips
                placeholder="搜索或输入新标签"
                @update:model-value="updateTags"
              />
              <small class="text-caption cb-muted">输入后回车添加；新标签会自动创建。</small>
            </div>
          </div>
        </v-card>

        <v-card rounded="lg" class="pa-4">
          <div class="text-subtitle-2 font-weight-bold mb-3">系列与展示</div>
          <div class="d-flex flex-column ga-4">
            <div class="d-flex ga-3">
              <v-select
                id="post-series"
                v-model="model.seriesId"
                label="系列"
                :items="series"
                item-title="title"
                item-value="id"
                placeholder="不属于系列"
                clearable
                class="flex-grow-1"
              />
              <v-text-field
                id="post-series-order"
                :model-value="model.seriesOrder"
                label="顺序"
                type="number"
                min="1"
                :disabled="!model.seriesId"
                placeholder="—"
                style="max-width: 6.5rem"
                @update:model-value="model.seriesOrder = $event ? Number($event) : null"
              />
            </div>
            <div class="d-flex align-center justify-space-between ga-4">
              <div>
                <label for="post-pinned" class="text-body-2 font-weight-medium">置顶</label>
                <p class="ma-0 text-caption cb-muted">在首页和文章列表中优先展示</p>
              </div>
              <v-switch id="post-pinned" v-model="model.isPinned" color="primary" hide-details density="compact" />
            </div>
          </div>
        </v-card>

        <v-expansion-panels variant="accordion">
          <v-expansion-panel title="搜索引擎优化">
            <v-expansion-panel-text>
              <div class="d-flex flex-column ga-4 pt-2">
                <div>
                  <div class="d-flex justify-space-between text-body-2 mb-1">
                    <label for="post-seo-title" class="font-weight-medium">SEO 标题</label>
                    <small class="text-caption cb-muted">{{ model.seoTitle?.length ?? 0 }}/200</small>
                  </div>
                  <v-text-field
                    id="post-seo-title"
                    v-model="model.seoTitle"
                    maxlength="200"
                    :placeholder="model.title || '默认使用文章标题'"
                  />
                </div>
                <div>
                  <div class="d-flex justify-space-between text-body-2 mb-1">
                    <label for="post-seo-description" class="font-weight-medium">SEO 描述</label>
                    <small class="text-caption cb-muted">{{ model.seoDescription?.length ?? 0 }}/500</small>
                  </div>
                  <v-textarea
                    id="post-seo-description"
                    v-model="model.seoDescription"
                    maxlength="500"
                    rows="3"
                    auto-grow
                    placeholder="默认使用摘要"
                  />
                </div>
                <v-sheet border rounded="lg" class="pa-3" aria-label="搜索结果预览">
                  <div class="text-caption cb-muted mb-1">搜索结果预览</div>
                  <div class="font-weight-medium text-primary cb-truncate">{{ model.seoTitle || model.title || "文章标题" }}</div>
                  <div class="cb-mono text-caption cb-muted cb-truncate">{{ siteOrigin }}/posts/{{ post?.slug ?? "…" }}</div>
                  <p class="ma-0 mt-1 text-body-2 cb-muted">
                    {{ model.seoDescription || model.description || post?.excerpt || "尚无描述" }}
                  </p>
                </v-sheet>
              </div>
            </v-expansion-panel-text>
          </v-expansion-panel>
        </v-expansion-panels>
      </div>

      <div class="pa-4 d-flex flex-column ga-2" style="border-top: 1px solid var(--cb-border)">
        <v-btn
          color="success"
          block
          :prepend-icon="mdiSend"
          :loading="busy"
          @click="confirmPublish"
        >
          {{ post?.status === "published" ? "更新发布" : "发布" }}
        </v-btn>
        <div class="d-flex ga-2">
          <v-btn variant="outlined" color="primary" :prepend-icon="mdiCheck" class="flex-grow-1" :disabled="busy" @click="save()">
            保存
          </v-btn>
          <v-btn
            v-if="post?.status !== 'private'"
            variant="outlined"
            color="secondary"
            :prepend-icon="mdiLockOutline"
            class="flex-grow-1"
            :disabled="busy"
            @click="save('private')"
          >
            设为私密
          </v-btn>
          <v-btn
            v-if="post && post.status !== 'draft'"
            variant="outlined"
            color="secondary"
            :prepend-icon="mdiPencilOutline"
            class="flex-grow-1"
            :disabled="busy"
            @click="save('draft')"
          >
            转为草稿
          </v-btn>
        </div>
      </div>
    </div>
  </v-navigation-drawer>

  <MediaPickerDialog v-model:visible="coverVisible" header="选择封面" images-only @select="selectCover" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import type { PageChangeEvent } from "../components/ResponsiveDataTable.vue";
import { PAGE_SIZE } from "../pagination";
import type { MediaAssetDto, MediaReferenceDto, Paged } from "../api/types";
import { http } from "../api/http";
import { attempt, bytesLabel, dateLabel, upload } from "../state";
import { requestConfirm } from "../shared/confirm";
import {
  mdiArchiveOutline,
  mdiCheck,
  mdiClose,
  mdiContentCopy,
  mdiFileOutline,
  mdiFilePdfBox,
  mdiImageMultipleOutline,
  mdiImageOutline,
  mdiMagnify,
  mdiOpenInNew,
  mdiTrashCanOutline,
  mdiUpload,
  mdiVideoOutline,
  mdiVolumeHigh,
} from "../shared/icons";

const props = defineProps<{ picker?: boolean; imagesOnly?: boolean }>();
const emit = defineEmits<{ select: [asset: MediaAssetDto] }>();

const data = ref<Paged<MediaAssetDto>>();
const busy = ref(false);
const uploading = ref(0);
const dragging = ref(false);
const q = ref("");
const kind = ref<"" | "image" | "attachment">("");
const page = ref(1);
const fileInput = ref<HTMLInputElement>();

const kinds = [
  { label: "全部", value: "" },
  { label: "图片", value: "image" },
  { label: "附件", value: "attachment" },
];

const pageCount = computed(() =>
  Math.max(1, Math.ceil((data.value?.totalItems ?? 0) / PAGE_SIZE)),
);

async function load(reset = false) {
  if (reset) page.value = 1;
  busy.value = true;
  await attempt(async () => {
    data.value = await http.get<Paged<MediaAssetDto>>("/api/admin/media", {
      q: q.value,
      kind: props.imagesOnly ? "image" : kind.value,
      page: page.value,
      pageSize: PAGE_SIZE,
    });
  });
  busy.value = false;
}

async function uploadFiles(files: File[]) {
  if (!files.length) return;
  uploading.value = files.length;
  await attempt(async () => {
    for (const file of files) {
      await upload(file);
      uploading.value--;
    }
  });
  uploading.value = 0;
  await load(true);
}

function onFilesPicked() {
  void uploadFiles(Array.from(fileInput.value?.files ?? []));
  if (fileInput.value) fileInput.value.value = "";
}
function onDrop(event: DragEvent) {
  dragging.value = false;
  void uploadFiles(Array.from(event.dataTransfer?.files ?? []));
}
function onDragOver(event: DragEvent) {
  if (!event.dataTransfer?.types.includes("Files")) return;
  event.preventDefault();
  dragging.value = true;
}
function paginate(nextPage: number | PageChangeEvent) {
  page.value = typeof nextPage === "number" ? nextPage : nextPage.page + 1;
  void load();
}

function extension(asset: MediaAssetDto) {
  return asset.originalFileName.includes(".")
    ? asset.originalFileName.split(".").at(-1)!.toUpperCase().slice(0, 4)
    : "FILE";
}
function fileIcon(asset: MediaAssetDto) {
  const mime = asset.mimeType;
  if (mime.startsWith("video/")) return mdiVideoOutline;
  if (mime.startsWith("audio/")) return mdiVolumeHigh;
  if (mime === "application/pdf") return mdiFilePdfBox;
  if (/zip|rar|7z|tar|gzip/.test(mime)) return mdiArchiveOutline;
  return mdiFileOutline;
}

const selected = ref<MediaAssetDto | null>(null);
const alt = ref("");
const references = ref<MediaReferenceDto[]>([]);
const referencesLoading = ref(false);
const copied = ref("");

const detailsVisible = computed({
  get: () => !!selected.value,
  set: (open) => {
    if (!open) selected.value = null;
  },
});

const ownerLabel: Record<MediaReferenceDto["ownerType"], string> = {
  post: "文章",
  customPage: "页面",
  siteSettings: "站点设置",
};
const fieldLabel: Record<string, string> = {
  cover: "封面",
  body: "正文",
  workingCopy: "工作副本",
  html: "HTML",
  css: "CSS",
  avatar: "头像",
  favicon: "网站图标",
  ogImage: "分享图片",
  banner: "横幅",
  bannerMobile: "手机横幅",
};

async function openDetails(asset: MediaAssetDto) {
  if (props.picker) {
    emit("select", asset);
    return;
  }
  selected.value = asset;
  alt.value = asset.altText ?? "";
  copied.value = "";
  references.value = [];
  referencesLoading.value = true;
  await attempt(async () => {
    references.value = await http.get<MediaReferenceDto[]>(`/api/admin/media/${asset.id}/references`);
  });
  referencesLoading.value = false;
}

async function saveAlt() {
  const asset = selected.value;
  if (!asset) return;
  await attempt(async () => {
    await http.patch(`/api/admin/media/${asset.id}`, { altText: alt.value });
    asset.altText = alt.value || null;
  });
}

async function copyUrl(url: string) {
  await attempt(async () => {
    await navigator.clipboard.writeText(new URL(url, location.origin).href);
    copied.value = url;
  });
}

function remove(asset: MediaAssetDto) {
  requestConfirm({
    header: "删除媒体",
    message: `永久删除 ${asset.originalFileName}？此操作无法撤销。`,
    acceptLabel: "删除",
    rejectLabel: "取消",
    danger: true,
    accept: () =>
      attempt(async () => {
        await http.del(`/api/admin/media/${asset.id}`);
        selected.value = null;
        await load();
      }),
  });
}

const searchInput = ref<{ focus?: () => void }>();
onMounted(async () => {
  await load();
  if (props.picker) searchInput.value?.focus?.();
});
</script>

<template>
  <div
    class="position-relative d-flex flex-column ga-4"
    style="min-width: 0"
    @dragover="onDragOver"
    @dragleave.self="dragging = false"
    @drop.prevent="onDrop"
  >
    <div class="d-flex flex-wrap align-center ga-3">
      <v-btn-toggle
        v-if="!imagesOnly"
        v-model="kind"
        mandatory
        color="primary"
        variant="outlined"
        density="compact"
        aria-label="媒体类型"
        @update:model-value="load(true)"
      >
        <v-btn v-for="k in kinds" :key="k.value" :value="k.value" size="small">{{ k.label }}</v-btn>
      </v-btn-toggle>

      <form class="flex-grow-1" style="min-width: 12rem" @submit.prevent="load(true)">
        <v-text-field
          ref="searchInput"
          v-model="q"
          :prepend-inner-icon="mdiMagnify"
          placeholder="搜索文件名或替代文本"
          aria-label="搜索媒体"
          density="compact"
          :autofocus="picker"
        />
      </form>

      <v-btn
        color="primary"
        :prepend-icon="mdiUpload"
        :loading="uploading > 0"
        :disabled="uploading > 0"
        @click="fileInput?.click()"
      >
        上传文件
      </v-btn>
      <input
        ref="fileInput"
        type="file"
        multiple
        style="display: none"
        :accept="imagesOnly ? 'image/*' : undefined"
        @change="onFilesPicked"
      />
    </div>

    <v-alert v-if="uploading" type="info" variant="tonal" density="compact">
      正在上传，剩余 {{ uploading }} 个文件…
    </v-alert>

    <div
      v-if="data?.items.length"
      class="media-grid"
      :style="{ opacity: busy ? 0.6 : 1 }"
    >
      <button
        v-for="asset in data.items"
        :key="asset.id"
        type="button"
        class="media-card"
        :aria-label="`${picker ? '选择' : '查看'} ${asset.originalFileName}`"
        @click="openDetails(asset)"
      >
        <span class="media-thumb">
          <img
            v-if="asset.kind === 'image'"
            :src="asset.thumbUrl ?? asset.url"
            :alt="asset.altText ?? ''"
            loading="lazy"
          />
          <span v-else class="d-flex flex-column align-center ga-2 cb-muted">
            <v-icon :icon="fileIcon(asset)" size="36" />
            <span class="cb-mono text-caption font-weight-bold px-2 py-0.5 rounded" style="background: var(--cb-surface)">
              {{ extension(asset) }}
            </span>
          </span>
          <span v-if="asset.referenceCount" class="media-ref-badge" :title="`被引用 ${asset.referenceCount} 次`">
            {{ asset.referenceCount }} 处引用
          </span>
        </span>
        <span class="d-flex flex-column ga-0.5 px-3 py-2 text-left" style="min-width: 0">
          <span class="text-body-2 font-weight-medium cb-truncate">{{ asset.originalFileName }}</span>
          <span class="text-caption cb-muted cb-truncate">
            {{ bytesLabel(asset.sizeBytes) }}
            <template v-if="asset.width"> · {{ asset.width }}×{{ asset.height }}</template>
          </span>
        </span>
      </button>
    </div>

    <div
      v-else-if="!busy"
      class="d-flex flex-column align-center ga-3 px-6 py-14 text-center"
      style="border: 2px dashed var(--cb-border); border-radius: 12px"
    >
      <v-icon :icon="mdiImageMultipleOutline" size="40" class="cb-muted" />
      <div class="text-body-2 font-weight-medium">{{ q ? "没有匹配的媒体" : "还没有媒体文件" }}</div>
      <div class="text-caption cb-muted">把文件拖到这里，或点击“上传文件”。</div>
    </div>

    <div v-else class="media-grid" aria-hidden="true">
      <v-skeleton-loader v-for="index in 10" :key="index" type="image" height="176" />
    </div>

    <div v-if="(data?.totalItems ?? 0) > PAGE_SIZE" class="d-flex justify-center">
      <v-pagination :model-value="page" :length="pageCount" :total-visible="7" @update:model-value="paginate" />
    </div>

    <div
      v-if="dragging"
      class="position-absolute d-flex align-center justify-center"
      style="inset: 0; z-index: 10; border: 2px dashed var(--cb-primary); border-radius: 12px; background: rgba(255,255,255,0.88); pointer-events: none"
    >
      <span class="d-flex align-center ga-2 text-body-2 font-weight-medium text-primary">
        <v-icon :icon="mdiUpload" /> 松开鼠标上传文件
      </span>
    </div>
  </div>

  <v-navigation-drawer v-model="detailsVisible" location="right" temporary width="448">
    <div v-if="selected" class="d-flex flex-column fill-height">
      <div class="d-flex align-center justify-space-between ga-2 pa-4" style="border-bottom: 1px solid var(--cb-border)">
        <div class="d-flex align-center ga-2" style="min-width: 0">
          <v-icon :icon="selected.kind === 'image' ? mdiImageOutline : mdiFileOutline" color="primary" />
          <span class="text-subtitle-1 font-weight-bold cb-truncate">媒体详情</span>
        </div>
        <v-btn :icon="mdiClose" variant="text" size="small" @click="detailsVisible = false" />
      </div>

      <div class="flex-grow-1 overflow-y-auto pa-4 d-flex flex-column ga-5">
        <div
          class="d-flex align-center justify-center"
          style="max-height: 18rem; overflow: hidden; border-radius: 12px; border: 1px solid var(--cb-border); background: var(--cb-soft)"
        >
          <img
            v-if="selected.kind === 'image'"
            :src="selected.displayUrl ?? selected.url"
            :alt="selected.altText ?? ''"
            style="max-height: 18rem; max-width: 100%; object-fit: contain"
          />
          <span v-else class="d-flex flex-column align-center ga-2 py-10 cb-muted">
            <v-icon :icon="fileIcon(selected)" size="48" />
            <span class="cb-mono text-caption font-weight-bold">{{ extension(selected) }}</span>
          </span>
        </div>

        <div>
          <div class="text-subtitle-1 font-weight-bold" style="word-break: break-all">
            {{ selected.originalFileName }}
          </div>
          <div class="mt-3 text-body-2" style="display: grid; grid-template-columns: 1fr 1fr; gap: 12px">
            <div>
              <div class="text-caption cb-muted">类型</div>
              <div style="word-break: break-all">{{ selected.mimeType }}</div>
            </div>
            <div>
              <div class="text-caption cb-muted">大小</div>
              <div>{{ bytesLabel(selected.sizeBytes) }}</div>
            </div>
            <div v-if="selected.width">
              <div class="text-caption cb-muted">尺寸</div>
              <div>{{ selected.width }} × {{ selected.height }}</div>
            </div>
            <div>
              <div class="text-caption cb-muted">上传时间</div>
              <div>{{ dateLabel(selected.createdAt) }}</div>
            </div>
          </div>
        </div>

        <form v-if="selected.kind === 'image'" class="d-flex flex-column ga-1" @submit.prevent="saveAlt">
          <label for="media-alt" class="text-body-2 font-weight-medium">替代文本</label>
          <div class="d-flex align-center ga-2">
            <v-text-field
              id="media-alt"
              v-model="alt"
              placeholder="描述图片内容，便于无障碍阅读"
              density="compact"
              class="flex-grow-1"
            />
            <v-btn
              type="submit"
              color="primary"
              :icon="mdiCheck"
              size="small"
              aria-label="保存替代文本"
              title="保存替代文本"
              :disabled="alt === (selected.altText ?? '')"
            />
          </div>
          <small class="text-caption cb-muted">插入文章时作为图片的默认说明。</small>
        </form>

        <div class="d-flex flex-column ga-2">
          <span class="text-body-2 font-weight-medium">链接</span>
          <div
            v-for="link in selected.kind === 'image' ? [{ label: '展示图', url: selected.url }, { label: '原图', url: selected.originalUrl }] : [{ label: '文件', url: selected.url }]"
            :key="link.label"
            class="d-flex align-center ga-2"
          >
            <v-text-field
              :model-value="link.url"
              :label="link.label"
              readonly
              density="compact"
              class="cb-mono flex-grow-1"
            />
            <v-btn
              :icon="copied === link.url ? mdiCheck : mdiContentCopy"
              variant="outlined"
              color="secondary"
              size="small"
              :aria-label="`复制${link.label}地址`"
              :title="copied === link.url ? '已复制' : '复制地址'"
              @click="copyUrl(link.url)"
            />
          </div>
        </div>

        <div class="d-flex flex-column ga-2">
          <span class="text-body-2 font-weight-medium">引用</span>
          <div v-if="referencesLoading" class="text-body-2 cb-muted">正在加载…</div>
          <p v-else-if="!references.length" class="ma-0 pa-3 text-body-2 cb-muted" style="border: 1px dashed var(--cb-border); border-radius: 8px">
            没有内容引用此文件，可以安全删除。
          </p>
          <v-sheet v-else border rounded="lg">
            <div
              v-for="(reference, index) in references"
              :key="index"
              class="d-flex align-center justify-space-between ga-3 px-3 py-2 text-body-2"
              :style="index > 0 ? 'border-top: 1px solid var(--cb-border)' : ''"
            >
              <div style="min-width: 0">
                <div class="font-weight-medium cb-truncate">{{ reference.title }}</div>
                <div class="text-caption cb-muted">
                  {{ ownerLabel[reference.ownerType] }} · {{ fieldLabel[reference.fieldKey] ?? reference.fieldKey }}
                </div>
              </div>
              <v-chip v-if="reference.inTrash" size="x-small" color="warning" variant="tonal">回收站</v-chip>
            </div>
          </v-sheet>
        </div>
      </div>

      <div class="pa-4 d-flex flex-column ga-2" style="border-top: 1px solid var(--cb-border)">
        <v-alert v-if="references.length" type="warning" variant="tonal" density="compact">
          仍被 {{ references.length }} 处内容引用，移除引用后才能删除（回收站中的文章也算）。
        </v-alert>
        <div class="d-flex ga-2">
          <v-btn
            :href="selected.url"
            target="_blank"
            rel="noopener"
            variant="outlined"
            color="secondary"
            :prepend-icon="mdiOpenInNew"
            class="flex-grow-1"
          >
            打开
          </v-btn>
          <v-btn
            variant="outlined"
            color="error"
            :prepend-icon="mdiTrashCanOutline"
            class="flex-grow-1"
            :disabled="referencesLoading || references.length > 0"
            @click="remove(selected)"
          >
            删除
          </v-btn>
        </div>
      </div>
    </div>
  </v-navigation-drawer>
</template>

<style scoped>
.media-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}
@media (min-width: 600px) {
  .media-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@media (min-width: 960px) {
  .media-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}
@media (min-width: 1280px) {
  .media-grid {
    grid-template-columns: repeat(5, minmax(0, 1fr));
  }
}
.media-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  padding: 0;
  overflow: hidden;
  border-radius: 12px;
  border: 1px solid var(--cb-border);
  background: var(--cb-surface);
  color: inherit;
  cursor: pointer;
  transition: box-shadow 0.15s;
}
.media-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}
.media-thumb {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  aspect-ratio: 4 / 3;
  overflow: hidden;
  background: var(--cb-soft);
}
.media-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.media-ref-badge {
  position: absolute;
  top: 8px;
  left: 8px;
  padding: 2px 8px;
  border-radius: 9999px;
  background: rgba(0, 0, 0, 0.65);
  color: #ffffff;
  font-size: 0.7rem;
  font-weight: 500;
}
</style>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { onBeforeRouteLeave, useRoute, useRouter } from "vue-router";
import CodeEditor from "../components/CodeEditor.vue";
import { joinPageSource, splitPageSource } from "../custom-page-source";
import type { CustomPageDto, PageLayout } from "../api/types";
import { http } from "../api/http";
import { attempt } from "../state";
import { askConfirm, requestConfirm } from "../shared/confirm";
import {
  mdiArrowLeft,
  mdiCheck,
  mdiEyeOffOutline,
  mdiEyeOutline,
  mdiOpenInNew,
  mdiTrashCanOutline,
} from "../shared/icons";

const route = useRoute();
const router = useRouter();
const id = computed(() =>
  route.params.id === "new" ? null : String(route.params.id),
);
const busy = ref(false);
const preview = ref(false);
const saved = ref("");
const layouts: { label: string; value: PageLayout }[] = [
  { label: "标准", value: "default" },
  { label: "加宽", value: "wide" },
  { label: "全宽", value: "fullWidth" },
];
const model = reactive<{ title: string; slug: string; layout: PageLayout }>({
  title: "",
  slug: "",
  layout: "default",
});
const source = ref("<h1>新页面</h1>");
const snapshot = () => JSON.stringify([model.title, model.layout, source.value]);
const dirty = computed(() => snapshot() !== saved.value);

function apply(page: CustomPageDto) {
  Object.assign(model, { title: page.title, slug: page.slug, layout: page.layout });
  source.value = joinPageSource(page.contentHtml, page.customCss);
  saved.value = snapshot();
}
async function load() {
  await attempt(async () => {
    if (id.value) apply(await http.get<CustomPageDto>(`/api/admin/pages/${id.value}`));
    else saved.value = snapshot();
  });
}
async function save() {
  busy.value = true;
  await attempt(async () => {
    const body = {
      title: model.title,
      slug: id.value ? model.slug : null,
      layout: model.layout,
      ...splitPageSource(source.value),
    };
    const page = id.value
      ? await http.put<CustomPageDto>(`/api/admin/pages/${id.value}`, body)
      : await http.post<CustomPageDto>("/api/admin/pages", body);
    apply(page);
    await router.replace(`/admin/pages/${page.id}`);
  });
  busy.value = false;
}
function remove() {
  requestConfirm({
    header: "删除页面",
    message: "确定永久删除此页面？",
    acceptLabel: "删除",
    rejectLabel: "取消",
    danger: true,
    accept: () =>
      attempt(async () => {
        await http.del(`/api/admin/pages/${id.value}`);
        saved.value = snapshot();
        await router.replace("/admin/pages");
      }),
  });
}
const previewHtml = computed(() => {
  const { contentHtml, customCss } = splitPageSource(source.value);
  return `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src http: https: data:; style-src 'unsafe-inline'; font-src http: https: data:"><style>${(customCss ?? "").replace(/<\/style/gi, "")}</style>${contentHtml}`;
});
onBeforeRouteLeave(() => {
  if (!dirty.value) return true;
  return askConfirm({
    header: "未保存修改",
    message: "离开会丢失修改，确定继续？",
    acceptLabel: "离开",
    rejectLabel: "继续编辑",
  });
});
onMounted(load);
</script>

<template>
  <div class="flex flex-col gap-4">
  <v-card rounded="lg" class="pa-2 d-flex align-center ga-2">
    <div class="d-flex align-center ga-1" style="flex-shrink: 0">
      <v-btn
        :icon="mdiArrowLeft"
        variant="text"
        color="secondary"
        aria-label="返回页面列表"
        title="返回页面列表"
        @click="router.push('/admin/pages')"
      />
      <v-btn
        :icon="preview ? mdiEyeOffOutline : mdiEyeOutline"
        variant="text"
        :color="preview ? 'primary' : 'secondary'"
        :aria-label="preview ? '关闭预览' : '预览'"
        :title="preview ? '关闭预览' : '预览'"
        @click="preview = !preview"
      />
    </div>

    <input
      v-model="model.title"
      maxlength="200"
      placeholder="页面标题"
      aria-label="标题"
      class="flex-grow-1 text-subtitle-1 font-weight-bold px-2 py-1"
      style="min-width: 0; border: 0; background: transparent; color: inherit; outline: none"
    />

    <div class="d-flex align-center ga-2" style="flex-shrink: 0">
      <span class="d-none d-sm-inline text-caption cb-muted" role="status">
        {{ dirty ? "有未保存的修改" : "已保存" }}
      </span>
      <v-btn
        v-if="id"
        :icon="mdiTrashCanOutline"
        variant="text"
        color="error"
        aria-label="删除页面"
        title="删除页面"
        :disabled="busy"
        @click="remove"
      />
      <v-btn color="primary" size="small" :prepend-icon="mdiCheck" :loading="busy" @click="save">
        保存
      </v-btn>
    </div>
  </v-card>

  <div class="mt-4 d-flex flex-column ga-4">
    <v-card rounded="lg" class="px-4 py-3 d-flex flex-wrap align-center ga-6">
      <div class="d-flex align-center ga-3">
        <span id="page-layout-label" class="text-body-2 font-weight-medium">布局</span>
        <v-btn-toggle
          v-model="model.layout"
          mandatory
          color="primary"
          variant="outlined"
          density="compact"
          aria-labelledby="page-layout-label"
        >
          <v-btn v-for="l in layouts" :key="l.value" :value="l.value" size="small">{{ l.label }}</v-btn>
        </v-btn-toggle>
      </div>
      <div class="d-flex align-center ga-3 text-body-2" style="min-width: 0">
        <span class="font-weight-medium" style="flex-shrink: 0">页面地址</span>
        <a
          v-if="id && model.slug"
          :href="`/${model.slug}/`"
          target="_blank"
          rel="noopener"
          class="d-flex align-center ga-1 cb-mono text-primary cb-link-plain"
          style="min-width: 0"
        >
          <span class="cb-truncate">/{{ model.slug }}/</span>
          <v-icon :icon="mdiOpenInNew" size="14" />
        </a>
        <span v-else class="cb-muted">保存后根据标题自动生成</span>
      </div>
    </v-card>

    <p class="ma-0 text-body-2 cb-muted">
      在同一文档中编写 HTML 与 <code>&lt;style&gt;</code>：样式只作用于本页面；脚本、iframe 和表单会在保存时被移除。
    </p>

    <v-row>
      <v-col cols="12" :lg="preview ? 6 : 12">
        <v-card rounded="lg" style="height: max(28rem, calc(100dvh - 22rem)); overflow: hidden">
          <CodeEditor v-model="source" label="页面 HTML 与 CSS" />
        </v-card>
      </v-col>
      <v-col v-if="preview" cols="12" lg="6">
        <v-card rounded="lg" style="height: max(28rem, calc(100dvh - 22rem)); overflow: hidden; background: #ffffff">
          <iframe
            title="页面预览"
            sandbox=""
            :srcdoc="previewHtml"
            style="width: 100%; height: 100%; border: 0; display: block"
          />
        </v-card>
      </v-col>
    </v-row>
  </div>
  </div>
</template>

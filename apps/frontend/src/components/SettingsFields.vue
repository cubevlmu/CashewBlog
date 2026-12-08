<script setup lang="ts">
import { computed, ref, shallowRef } from "vue";
import { VueDraggable } from "vue-draggable-plus";
import IconPicker from "./IconPicker.vue";
import MediaPickerDialog from "./MediaPickerDialog.vue";
import SettingsGroup from "./SettingsGroup.vue";
import ThemeHueField from "./ThemeHueField.vue";
import ThemeStyleSelect from "./ThemeStyleSelect.vue";
import {
  choices,
  fieldLabels,
  groupFields,
  hints,
  isCardCollection,
  isChipList,
  isDateField,
  isWideField,
  labels,
  normalizePath,
  ranges,
  summarizeValue,
  template,
  sidebarPages,
  type FieldGroup,
  type Value,
} from "./settings-fields";
import type { ThemeSpec, ThemeStyle } from "../theme-colors";
import {
  mdiCheck,
  mdiClose,
  mdiDrag,
  mdiImageMultipleOutline,
  mdiImageOutline,
  mdiPencilOutline,
  mdiPlus,
  mdiTrashCanOutline,
} from "../shared/icons";

const props = withDefaults(
  defineProps<{
    modelValue: Value;
    path: string;
    hidden?: string[];
    embedded?: boolean;
    inputId?: string;
  }>(),
  { hidden: () => [], embedded: false, inputId: undefined },
);
const emit = defineEmits<{ "update:modelValue": [value: Value] }>();
const key = computed(() => props.path.split(".").at(-1)!);
const pattern = computed(() => normalizePath(props.path));
const root = computed(() => !props.path.includes(".") && !props.embedded);
const mediaVisible = ref(false);
const itemVisible = ref(false);
const selectedIndex = ref(-1);
const itemDraft = shallowRef<Value>("");

const isImage = computed(
  () =>
    ["profile.avatar", "general.favicon", "seo.ogImage"].includes(props.path) ||
    /^banner\.(desktop|mobile)\.\d+$/.test(props.path),
);
const imageCollection = computed(() => /^banner\.(desktop|mobile)$/.test(props.path));
const range = computed(() => ranges[pattern.value]);
const options = computed(() =>
  key.value === "type"
    ? props.path.startsWith("sidebar")
      ? ["profile", "announcement", "categories", "tags", "series", "recentPosts", "stats", "toc"]
      : ["home", "archive", "categories", "tags", "series", "rss", "page", "url"]
    : choices[key.value],
);
const record = computed(() =>
  props.modelValue && typeof props.modelValue === "object" && !Array.isArray(props.modelValue)
    ? (props.modelValue as Record<string, Value>)
    : null,
);
const groups = computed(() => (record.value ? groupFields(props.path, record.value, props.hidden) : []));
const collection = computed(() => Array.isArray(props.modelValue) && isCardCollection(props.path));
const languageOptions = [
  { label: "中文（简体）", value: "zh-CN", flag: "🇨🇳" },
  { label: "English", value: "en", flag: "🇺🇸" },
  { label: "Deutsch", value: "de", flag: "🇩🇪" },
  { label: "Español", value: "es", flag: "🇪🇸" },
  { label: "Français", value: "fr", flag: "🇫🇷" },
  { label: "Italiano", value: "it", flag: "🇮🇹" },
  { label: "Português", value: "pt", flag: "🇵🇹" },
  { label: "日本語", value: "ja", flag: "🇯🇵" },
  { label: "한국어", value: "ko", flag: "🇰🇷" },
  { label: "Русский", value: "ru", flag: "🇷🇺" },
];
const timezoneOptions =
  (Intl as typeof Intl & { supportedValuesOf?: (key: "timeZone") => string[] })
    .supportedValuesOf?.("timeZone")
    .map((value) => ({ value, label: value.replaceAll("_", " ") })) ??
  [
    "Asia/Shanghai",
    "Asia/Tokyo",
    "Asia/Seoul",
    "Europe/London",
    "Europe/Paris",
    "America/New_York",
    "America/Los_Angeles",
    "UTC",
  ].map((value) => ({ value, label: value }));

const choiceLabels: Record<string, Record<string, string>> = {
  themeStyle: { tonalSpot: "柔和", vibrant: "鲜明", content: "内容自适应", expressive: "表现力", rainbow: "彩虹", fruitSalad: "缤纷", monochrome: "单色", neutral: "中性", fidelity: "忠实原色" },
  themeSpec: { "2021": "Material 3（2021）", "2025": "Material 3 Expressive（2025）" },
  defaultMode: { light: "浅色", dark: "深色", system: "跟随系统" },
  backgroundMode: { banner: "横幅背景", none: "无背景" },
  preset: { none: "无", starlight: "星光", cyberDots: "赛博圆点", topography: "等高线", geometric: "几何", sakura: "樱花" },
  topAppBarAlign: { left: "左侧", center: "居中" },
  progressIndicatorStyle: { dual: "双层", single: "单层" },
  layout: { list: "列表", grid: "网格" },
  cover: { left: "左侧", right: "右侧" },
  cardWidth: { compact: "紧凑", regular: "标准", relaxed: "宽松" },
  position: { top: "顶部", center: "居中", bottom: "底部" },
  height: { short: "较矮", default: "标准", tall: "较高" },
  animation: { kenBurns: "缓慢缩放", zoomIn: "放大", zoomOut: "缩小", panLeft: "向左平移", panRight: "向右平移", none: "无动画" },
  arrangement: { single: "单列", dual: "双列" },
  side: { left: "左侧", right: "右侧" },
  slot: { top: "顶部", sticky: "悬浮" },
  column: { primary: "主列", secondary: "次列" },
  seriesCardPosition: { top: "顶部", bottom: "底部" },
  type: { home: "首页", archive: "归档", categories: "分类", tags: "标签", series: "系列", rss: "订阅源", page: "页面", url: "自定义链接", profile: "个人资料", announcement: "公告", recentPosts: "近期文章", stats: "站点统计", toc: "文章目录" },
  target: { _blank: "新窗口打开", _self: "当前窗口打开" },
  pages: { home: "首页", archive: "归档", categories: "分类", tags: "标签", series: "系列", post: "文章", page: "独立页面", search: "搜索", rss: "订阅源", notFound: "未找到页面" },
};
const sidebarWidgetLabels: Record<string, string> = {
  profile: "个人资料",
  announcement: "公告",
  categories: "分类",
  tags: "标签",
  series: "系列",
  recentPosts: "近期文章",
  stats: "站点统计",
  toc: "文章目录",
};
const cardTitle = (item: Value, index: number) => {
  if (props.path === "sidebar.widgets" && item && typeof item === "object" && !Array.isArray(item)) {
    const type = item.type;
    return typeof type === "string" ? sidebarWidgetLabels[type] ?? "未知组件" : `组件 ${index + 1}`;
  }
  if (imageCollection.value && typeof item === "string") return item ? item.split("/").at(-1)! : `图片 ${index + 1}`;
  const summary = summarizeValue(item);
  return summary === "未填写" ? `项目 ${index + 1}` : summary;
};
const cardDetail = (item: Value): string => {
  if (!item || typeof item !== "object" || Array.isArray(item)) return summarizeValue(item);
  const rec = item as Record<string, Value>;
  if (props.path === "sidebar.widgets") {
    const details: string[] = [];
    details.push(rec.enable === false ? "已停用" : "已启用");
    if (typeof rec.column === "string") details.push(rec.column === "primary" ? "主栏" : "次栏");
    if (typeof rec.slot === "string") details.push(rec.slot === "top" ? "顶部" : "固定区域");
    if (Array.isArray(rec.pages) && rec.pages.length > 0) {
      const pageNames = rec.pages.map((page) => choiceLabels.pages[String(page)] ?? String(page));
      details.push(`仅显示：${pageNames.join("、")}`);
    } else details.push("全部页面");
    if (typeof rec.collapseAfter === "number") details.push(`折叠 ${rec.collapseAfter} 项`);
    return details.join(" · ");
  }
  if (props.path === "navigation" || props.path.endsWith(".children")) {
    const details: string[] = [];
    if (typeof rec.type === "string") details.push(choiceLabels.type[rec.type] ?? rec.type);
    if (rec.openInNewTab === true) details.push("新窗口打开");
    if (Array.isArray(rec.children) && rec.children.length > 0) details.push(`${rec.children.length} 个子菜单`);
    return details.join(" · ") || "未填写";
  }
  return summarizeValue(item);
};
const displayChoices = computed(() =>
  (options.value ?? []).map((value) => ({ value, label: choiceLabels[key.value]?.[value] ?? value })),
);

function fieldId(name: string) {
  return `setting-${props.path}.${name}`.replace(/[^\w-]/g, "-");
}
function hintFor(name: string) {
  return hints[normalizePath(`${props.path}.${name}`)];
}
function labelFor(name: string) {
  return fieldLabels[normalizePath(`${props.path}.${name}`)] ?? labels[name] ?? name;
}
function showsLabel(group: FieldGroup, name: string) {
  return !(group.fields.length === 1 && group.title === (labels[name] ?? name) && Array.isArray(record.value?.[name]));
}
function updateField(name: string, value: Value) {
  emit("update:modelValue", { ...(props.modelValue as Record<string, Value>), [name]: value });
}
function setEnable(name: string, value: boolean) {
  const child = record.value?.[name] as Record<string, Value>;
  updateField(name, { ...child, enable: value });
}
function groupEnabled(group: FieldGroup) {
  return group.object ? (record.value?.[group.object] as Record<string, Value>)?.enable !== false : true;
}
function updateItem(index: number, value: Value) {
  const items = [...(props.modelValue as Value[])];
  items[index] = value;
  emit("update:modelValue", items);
}
function remove(index: number) {
  const items = [...(props.modelValue as Value[])];
  items.splice(index, 1);
  emit("update:modelValue", items);
}
function add() {
  if (imageCollection.value) {
    mediaVisible.value = true;
    return;
  }
  emit("update:modelValue", [...(props.modelValue as Value[]), template(props.path)]);
}
function onMediaSelect(url: string) {
  mediaVisible.value = false;
  if (imageCollection.value) emit("update:modelValue", [...(props.modelValue as Value[]), url]);
  else emit("update:modelValue", url);
}
function editItem(index: number) {
  selectedIndex.value = index;
  itemDraft.value = JSON.parse(JSON.stringify((props.modelValue as Value[])[index])) as Value;
  itemVisible.value = true;
}
function saveItem() {
  updateItem(selectedIndex.value, itemDraft.value);
  itemVisible.value = false;
}
function updateNumber(val: unknown) {
  if (val === "" || val === null || val === undefined) {
    emit("update:modelValue", null);
    return;
  }
  const num = Number(val);
  if (Number.isFinite(num)) emit("update:modelValue", num);
}
const canAdd = computed(() => key.value !== "children" || props.path.split(".").filter((k) => k === "children").length < 2);
const sliderValue = computed(() => (typeof props.modelValue === "number" ? props.modelValue : range.value?.min ?? 0));
</script>

<template>
  <div v-if="record" class="d-flex flex-column ga-5" style="min-width: 0">
    <SettingsGroup
      v-for="group in groups"
      :key="group.id"
      :title="group.title"
      :hint="group.hint"
      :root="root"
      :toggle="group.toggle && group.object ? groupEnabled(group) : undefined"
      @toggle="group.object && setEnable(group.object, $event)"
    >
      <div v-if="group.object" :style="{ opacity: groupEnabled(group) ? 1 : 0.6 }">
        <SettingsFields
          :model-value="record[group.object]"
          :path="`${path}.${group.object}`"
          :hidden="group.toggle ? ['enable'] : []"
          @update:model-value="updateField(group.object, $event)"
        />
      </div>
      <v-row v-else>
        <template v-for="name in group.fields" :key="name">
          <v-col v-if="typeof record[name] === 'boolean'" cols="12" md="6">
            <v-sheet border rounded="lg" class="d-flex align-center justify-space-between ga-4 px-4 py-3">
              <div style="min-width: 0">
                <label :for="fieldId(name)" class="text-body-2 font-weight-medium">{{ labelFor(name) }}</label>
                <p v-if="hintFor(name)" class="ma-0 mt-1 text-caption cb-muted">{{ hintFor(name) }}</p>
              </div>
              <v-switch
                :id="fieldId(name)"
                :model-value="record[name] as boolean"
                color="primary"
                hide-details
                density="compact"
                @update:model-value="updateField(name, Boolean($event))"
              />
            </v-sheet>
          </v-col>

          <v-col
            v-else
            cols="12"
            :md="isWideField(`${path}.${name}`) || Array.isArray(record[name]) ? 12 : 6"
          >
            <div class="d-flex flex-column ga-1">
              <label v-if="showsLabel(group, name)" :for="fieldId(name)" class="text-body-2 font-weight-medium">{{ labelFor(name) }}</label>
              <ThemeHueField
                v-if="path === 'appearance' && name === 'themeHue'"
                :model-value="record.themeHue as number"
                :theme-style="record.themeStyle as ThemeStyle"
                :theme-spec="record.themeSpec as ThemeSpec"
                @update:model-value="updateField(name, $event)"
              />
              <ThemeStyleSelect
                v-else-if="path === 'appearance' && name === 'themeStyle'"
                :model-value="record.themeStyle as ThemeStyle"
                :hue="record.themeHue as number"
                :theme-spec="record.themeSpec as ThemeSpec"
                :labels="choiceLabels.themeStyle"
                @update:model-value="updateField(name, $event)"
              />
              <SettingsFields
                v-else
                :model-value="record[name]"
                :path="`${path}.${name}`"
                :input-id="fieldId(name)"
                embedded
                @update:model-value="updateField(name, $event)"
              />
              <small v-if="hintFor(name) && showsLabel(group, name)" class="text-caption cb-muted">{{ hintFor(name) }}</small>
            </div>
          </v-col>
        </template>
      </v-row>
    </SettingsGroup>
  </div>

  <SettingsGroup v-else-if="root && Array.isArray(modelValue)" :title="fieldLabels[path] ?? labels[path] ?? path" :hint="hints[path]" root>
    <SettingsFields :model-value="modelValue" :path="path" embedded @update:model-value="emit('update:modelValue', $event)" />
  </SettingsGroup>

  <v-select
    v-else-if="key === 'pages'"
    :id="inputId"
    :model-value="(modelValue as string[])"
    :items="sidebarPages.map((value) => ({ value, label: choiceLabels.pages[value] ?? value }))"
    item-title="label"
    item-value="value"
    multiple
    chips
    closable-chips
    placeholder="所有页面"
    @update:model-value="emit('update:modelValue', $event)"
  />

  <v-combobox
    v-else-if="isChipList(path)"
    :id="inputId"
    :model-value="(modelValue as string[])"
    multiple
    chips
    closable-chips
    placeholder="输入后按回车添加"
    @update:model-value="emit('update:modelValue', $event)"
  />

  <div v-else-if="Array.isArray(modelValue) && collection" class="d-flex flex-column ga-2">
    <v-sheet v-if="modelValue.length" border rounded="lg" style="overflow: hidden">
      <VueDraggable
        :model-value="modelValue"
        handle=".drag-handle"
        @update:model-value="emit('update:modelValue', $event)"
      >
        <v-list-item
          v-for="(item, index) in modelValue"
          :key="index"
          :link="!imageCollection"
          density="compact"
          class="px-2 py-1"
          :style="index > 0 ? 'border-top: 1px solid var(--cb-border)' : ''"
          @click="imageCollection ? undefined : editItem(index)"
        >
          <template #prepend>
            <v-btn
              class="drag-handle mr-1"
              :icon="mdiDrag"
              variant="text"
              size="small"
              color="secondary"
              aria-label="拖动排序"
              title="拖动排序"
              @click.stop
            />
            <img
              v-if="imageCollection && typeof item === 'string' && item"
              :src="item"
              alt=""
              class="mr-3"
              style="height: 2.5rem; width: 4rem; border-radius: 4px; object-fit: cover; flex-shrink: 0"
            />
          </template>
          <v-list-item-title class="text-body-2 font-weight-medium">{{ cardTitle(item, index) }}</v-list-item-title>
          <v-list-item-subtitle v-if="!imageCollection" class="text-caption">{{ cardDetail(item) }}</v-list-item-subtitle>
          <template #append>
            <v-btn v-if="!imageCollection" :icon="mdiPencilOutline" variant="text" size="small" color="secondary" aria-label="编辑" title="编辑" @click.stop="editItem(index)" />
            <v-btn :icon="mdiTrashCanOutline" variant="text" size="small" color="error" aria-label="移除" title="移除" @click.stop="remove(index)" />
          </template>
        </v-list-item>
      </VueDraggable>
    </v-sheet>
    <p v-else class="ma-0 pa-5 text-center text-body-2 cb-muted" style="border: 1px dashed var(--cb-border); border-radius: 8px">
      暂无{{ labels[key] ?? "项目" }}
    </p>
    <div>
      <v-btn
        v-if="canAdd"
        variant="outlined"
        color="primary"
        size="small"
        :prepend-icon="imageCollection ? mdiImageMultipleOutline : mdiPlus"
        @click="add"
      >
        {{ imageCollection ? "从媒体库添加" : "添加" }}
      </v-btn>
    </div>

    <v-dialog v-model="itemVisible" max-width="672">
      <v-card>
        <v-card-title class="text-h6 pt-5 px-6">编辑{{ labels[key] ?? "项目" }}</v-card-title>
        <v-card-text class="px-6 py-3">
          <SettingsFields v-model="itemDraft" :path="`${path}.${selectedIndex}`" />
        </v-card-text>
        <v-card-actions class="px-6 pb-5 pt-2">
          <v-spacer />
          <v-btn variant="text" color="secondary" @click="itemVisible = false">取消</v-btn>
          <v-btn color="primary" :prepend-icon="mdiCheck" @click="saveItem">完成</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>

  <div v-else-if="Array.isArray(modelValue)" class="d-flex flex-column ga-2">
    <VueDraggable :model-value="modelValue" handle=".drag-handle" class="d-flex flex-column ga-2" @update:model-value="emit('update:modelValue', $event)">
      <div v-for="(item, index) in modelValue" :key="index" class="d-flex align-center ga-2">
        <v-btn class="drag-handle" :icon="mdiDrag" variant="text" size="small" color="secondary" aria-label="拖动排序" title="拖动排序" />
        <div class="flex-grow-1" style="min-width: 0">
          <SettingsFields :model-value="item" :path="`${path}.${index}`" @update:model-value="updateItem(index, $event)" />
        </div>
        <v-btn :icon="mdiTrashCanOutline" variant="text" size="small" color="error" aria-label="移除" title="移除" @click="remove(index)" />
      </div>
    </VueDraggable>
    <div>
      <v-btn v-if="canAdd" variant="outlined" color="primary" size="small" :prepend-icon="mdiPlus" @click="add">
        添加
      </v-btn>
    </div>
  </div>

  <v-sheet v-else-if="isImage" border rounded="lg" class="d-flex flex-wrap align-center ga-4 pa-3">
    <div
      v-if="modelValue"
      style="width: 5rem; height: 5rem; border-radius: 8px; overflow: hidden; border: 1px solid var(--cb-border); flex-shrink: 0"
    >
      <img :src="String(modelValue)" alt="图片预览" style="width: 100%; height: 100%; object-fit: cover" />
    </div>
    <span
      v-else
      class="d-flex align-center justify-center cb-muted"
      style="width: 5rem; height: 5rem; border-radius: 8px; border: 2px dashed var(--cb-border); flex-shrink: 0"
    >
      <v-icon :icon="mdiImageOutline" size="28" />
    </span>
    <div class="flex-grow-1" style="min-width: 0">
      <div class="text-body-2 font-weight-medium cb-truncate">{{ modelValue ? String(modelValue).split("/").at(-1) : "尚未选择图片" }}</div>
      <div class="d-flex flex-wrap ga-2 mt-2">
        <v-btn variant="outlined" color="secondary" size="small" :prepend-icon="mdiImageMultipleOutline" @click="mediaVisible = true">
          {{ modelValue ? "更换图片" : "选择图片" }}
        </v-btn>
        <v-btn v-if="modelValue" variant="text" color="error" size="small" :prepend-icon="mdiClose" @click="emit('update:modelValue', null)">
          移除
        </v-btn>
      </div>
    </div>
  </v-sheet>

  <v-text-field
    v-else-if="isDateField(path)"
    :id="inputId"
    type="date"
    :model-value="typeof modelValue === 'string' ? modelValue : ''"
    @update:model-value="emit('update:modelValue', $event || null)"
  />

  <v-autocomplete
    v-else-if="key === 'language'"
    :id="inputId"
    :model-value="(modelValue as string)"
    :items="languageOptions"
    item-title="label"
    item-value="value"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <template #item="{ item, props: itemProps }">
      <v-list-item v-bind="itemProps">
        <template #prepend><span class="mr-2">{{ item.raw.flag }}</span></template>
      </v-list-item>
    </template>
  </v-autocomplete>

  <v-autocomplete
    v-else-if="key === 'timezone'"
    :id="inputId"
    :model-value="(modelValue as string)"
    :items="timezoneOptions"
    item-title="label"
    item-value="value"
    @update:model-value="emit('update:modelValue', $event)"
  />

  <v-btn-toggle
    v-else-if="options && displayChoices.length <= 3"
    :model-value="modelValue"
    mandatory
    color="primary"
    variant="outlined"
    density="compact"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <v-btn v-for="opt in displayChoices" :key="opt.value" :value="opt.value" size="small">
      {{ opt.label }}
    </v-btn>
  </v-btn-toggle>

  <v-select
    v-else-if="options"
    :id="inputId"
    :model-value="modelValue"
    :items="displayChoices"
    item-title="label"
    item-value="value"
    @update:model-value="emit('update:modelValue', $event)"
  />

  <v-switch
    v-else-if="typeof modelValue === 'boolean'"
    :id="inputId"
    :model-value="modelValue"
    color="primary"
    hide-details
    density="compact"
    @update:model-value="emit('update:modelValue', Boolean($event))"
  />

  <div v-else-if="range?.slider" class="d-flex align-center ga-4 pt-1">
    <v-slider
      :model-value="sliderValue"
      :min="range.min"
      :max="range.max"
      :step="range.step"
      color="primary"
      hide-details
      class="flex-grow-1"
      :aria-label="labels[key] ?? key"
      @update:model-value="emit('update:modelValue', Number($event))"
    />
    <span class="cb-mono text-body-2 text-right" style="width: 3rem; flex-shrink: 0">
      {{ range.percent ? `${Math.round(sliderValue * 100)}%` : sliderValue }}
    </span>
  </div>

  <v-text-field
    v-else-if="typeof modelValue === 'number' || key === 'collapseAfter'"
    :id="inputId"
    type="number"
    :model-value="modelValue"
    :min="range?.min"
    :max="range?.max"
    :step="range?.step ?? 1"
    :suffix="range?.suffix"
    :placeholder="key === 'collapseAfter' ? '不折叠' : undefined"
    @update:model-value="updateNumber"
  />

  <v-textarea
    v-else-if="['html', 'content', 'description', 'bio', 'extraRobots', 'defaultDescription'].includes(key)"
    :id="inputId"
    :model-value="modelValue as string | null"
    auto-grow
    :rows="key === 'html' || key === 'extraRobots' ? 6 : 3"
    :class="{ 'cb-mono text-body-2': key === 'html' || key === 'extraRobots' }"
    @update:model-value="emit('update:modelValue', $event ?? '')"
  />

  <IconPicker
    v-else-if="key === 'icon'"
    :model-value="typeof modelValue === 'string' ? modelValue : ''"
    @update:model-value="emit('update:modelValue', $event)"
  />

  <v-text-field
    v-else
    :id="inputId"
    :type="key === 'email' ? 'email' : 'text'"
    :model-value="modelValue as string | null"
    :error="key === 'email' && !!modelValue && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(String(modelValue))"
    @update:model-value="emit('update:modelValue', $event ?? '')"
  />

  <MediaPickerDialog
    v-if="isImage || imageCollection"
    v-model:visible="mediaVisible"
    header="选择图片"
    images-only
    @select="onMediaSelect($event.url)"
  />
</template>

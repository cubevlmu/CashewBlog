<script setup lang="ts">
import { computed, reactive, watch } from "vue";
import { BLOCK_TYPES, blockType, type BlockType } from "../editor/editor-commands";
import { parseImage, type ImageModel } from "../editor/markdown-blocks";
import { rawLabel, type MarkdownBlock } from "../editor/markdown-document";
import {
  mdiArrowDown,
  mdiArrowUp,
  mdiCheck,
  mdiContentCopy,
  mdiFileDocumentEditOutline,
  mdiPlus,
  mdiTrashCanOutline,
  mdiUpload,
} from "../shared/icons";

const props = defineProps<{ block: MarkdownBlock; index: number; count: number; uploading: boolean }>();
const emit = defineEmits<{
  convert: [type: BlockType];
  move: [delta: -1 | 1];
  duplicate: [];
  remove: [];
  insert: [];
  source: [];
  image: [model: ImageModel];
  replace: [];
}>();

const type = computed(() => blockType(props.block));
const image = reactive<ImageModel>({ alt: "", url: "", title: "" });
watch(
  () => props.block.source,
  () => Object.assign(image, parseImage(props.block.source) ?? { alt: "", url: "", title: "" }),
  { immediate: true },
);
const kindLabel = computed(() => {
  switch (props.block.kind) {
    case "image":
      return "图片";
    case "table":
      return "表格";
    case "thematic-break":
      return "分割线";
    case "raw":
      return rawLabel(props.block.source);
    default:
      return BLOCK_TYPES.find((item) => item.value === type.value)?.label ?? "内容块";
  }
});
</script>

<template>
  <div class="d-flex flex-column ga-2 pa-2" style="width: 100%; max-width: 20rem">
    <div class="text-body-2 font-weight-bold">{{ kindLabel }}</div>

    <template v-if="type">
      <div class="text-caption cb-muted">转换为</div>
      <div style="display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 4px">
        <v-btn
          v-for="item in BLOCK_TYPES"
          :key="item.value"
          size="small"
          :variant="item.value === type ? 'flat' : 'outlined'"
          :color="item.value === type ? 'primary' : 'secondary'"
          @click="emit('convert', item.value)"
        >
          {{ item.label }}
        </v-btn>
      </div>
    </template>

    <v-form v-if="block.kind === 'image'" class="d-flex flex-column ga-2" @submit.prevent="emit('image', { ...image })">
      <v-text-field
        v-model="image.alt"
        label="替代文本（可含宽度令牌，如 w-60%）"
        density="compact"
      />
      <v-text-field
        v-model="image.url"
        label="图片地址"
        density="compact"
      />
      <v-text-field
        v-model="image.title"
        label="标题（可选）"
        density="compact"
      />
      <div class="d-flex ga-2">
        <v-btn type="submit" color="primary" size="small" :prepend-icon="mdiCheck">应用</v-btn>
        <v-btn
          variant="outlined"
          color="secondary"
          size="small"
          :prepend-icon="mdiUpload"
          :loading="uploading"
          :disabled="uploading"
          @click="emit('replace')"
        >
          替换图片
        </v-btn>
      </div>
    </v-form>

    <v-btn
      v-if="block.kind === 'raw'"
      variant="outlined"
      color="primary"
      size="small"
      :prepend-icon="mdiFileDocumentEditOutline"
      @click="emit('source')"
    >
      编辑源码
    </v-btn>

    <v-divider class="my-1" />
    <div style="display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 4px">
      <v-btn variant="text" color="secondary" size="small" :prepend-icon="mdiArrowUp" :disabled="index === 0" class="justify-start" @click="emit('move', -1)">上移</v-btn>
      <v-btn variant="text" color="secondary" size="small" :prepend-icon="mdiArrowDown" :disabled="index >= count - 1" class="justify-start" @click="emit('move', 1)">下移</v-btn>
      <v-btn variant="text" color="secondary" size="small" :prepend-icon="mdiPlus" class="justify-start" @click="emit('insert')">在下方插入</v-btn>
      <v-btn variant="text" color="secondary" size="small" :prepend-icon="mdiContentCopy" class="justify-start" @click="emit('duplicate')">复制</v-btn>
      <v-btn variant="text" color="error" size="small" :prepend-icon="mdiTrashCanOutline" class="justify-start" @click="emit('remove')">删除</v-btn>
    </div>
  </div>
</template>

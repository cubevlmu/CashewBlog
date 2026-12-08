<script setup lang="ts">
import { computed, ref } from "vue";
import { BLOCK_TYPES, type BlockType, type MarkCommand } from "../editor/editor-commands";
import {
  mdiCodeTags,
  mdiDotsHorizontal,
  mdiImageMultipleOutline,
  mdiImageOutline,
  mdiLinkVariant,
  mdiMinus,
  mdiPaperclip,
  mdiPlus,
  mdiRedo,
  mdiTune,
  mdiUndo,
} from "../shared/icons";

const props = defineProps<{
  type: BlockType | null;
  canUndo: boolean;
  canRedo: boolean;
  uploading: boolean;
  compact: boolean;
}>();
const emit = defineEmits<{
  undo: [];
  redo: [];
  type: [value: BlockType];
  mark: [command: MarkCommand];
  link: [];
  insert: [event: MouseEvent];
  actions: [anchor: HTMLElement | undefined];
  upload: [kind: "image" | "file"];
  library: [];
}>();

const marks: { command: MarkCommand; glyph: string; style: string; label: string; essential: boolean }[] = [
  { command: "bold", glyph: "B", style: "font-weight: 700", label: "加粗 (Ctrl+B)", essential: true },
  { command: "italic", glyph: "I", style: "font-family: Georgia, serif; font-style: italic", label: "斜体 (Ctrl+I)", essential: true },
  { command: "strike", glyph: "S", style: "text-decoration: line-through", label: "删除线 (Ctrl+Shift+X)", essential: false },
  { command: "code", glyph: "</>", style: "font-family: monospace; font-size: 0.75rem", label: "行内代码 (Ctrl+E)", essential: false },
];
const visibleMarks = computed(() => marks.filter((mark) => mark.essential || !props.compact));

const moreButton = ref<{ $el: HTMLElement }>();
const moreOpen = ref(false);
</script>

<template>
  <v-sheet
    border="b"
    color="surface"
    rounded="0"
    class="md-toolbar d-flex align-center justify-space-between ga-1 px-2 py-1"
  >
    <div class="d-flex align-center ga-1 flex-wrap" style="min-width: 0">
      <template v-if="!compact">
        <v-btn
          :icon="mdiUndo"
          variant="text"
          size="small"
          color="secondary"
          :disabled="!canUndo"
          aria-label="撤销 (Ctrl+Z)"
          title="撤销 (Ctrl+Z)"
          @mousedown.prevent
          @click="emit('undo')"
        />
        <v-btn
          :icon="mdiRedo"
          variant="text"
          size="small"
          color="secondary"
          :disabled="!canRedo"
          aria-label="重做 (Ctrl+Shift+Z)"
          title="重做 (Ctrl+Shift+Z)"
          @mousedown.prevent
          @click="emit('redo')"
        />
      </template>

      <v-select
        :model-value="type"
        :items="BLOCK_TYPES"
        item-title="label"
        item-value="value"
        :disabled="!type"
        :placeholder="compact ? '类型' : '块类型'"
        aria-label="块类型"
        density="compact"
        variant="outlined"
        hide-details
        :style="{ width: compact ? '6.5rem' : '7.75rem' }"
        @update:model-value="emit('type', $event)"
      />

      <v-btn
        v-for="mark in visibleMarks"
        :key="mark.command"
        variant="text"
        size="small"
        color="secondary"
        min-width="36"
        :aria-label="mark.label"
        :title="mark.label"
        @mousedown.prevent
        @click="emit('mark', mark.command)"
      >
        <span :style="mark.style" aria-hidden="true">{{ mark.glyph }}</span>
      </v-btn>

      <v-btn
        v-if="!compact"
        :icon="mdiLinkVariant"
        variant="text"
        size="small"
        color="secondary"
        aria-label="链接 (Ctrl+K)"
        title="链接 (Ctrl+K)"
        @mousedown.prevent
        @click="emit('link')"
      />

      <template v-if="!compact">
        <v-btn
          :icon="mdiImageOutline"
          variant="text"
          size="small"
          color="secondary"
          :loading="uploading"
          :disabled="uploading"
          aria-label="上传图片"
          title="上传图片"
          @mousedown.prevent
          @click="emit('upload', 'image')"
        />
        <v-btn
          :icon="mdiPaperclip"
          variant="text"
          size="small"
          color="secondary"
          :disabled="uploading"
          aria-label="上传附件"
          title="上传附件"
          @mousedown.prevent
          @click="emit('upload', 'file')"
        />
        <v-btn
          :icon="mdiImageMultipleOutline"
          variant="text"
          size="small"
          color="secondary"
          aria-label="从媒体库插入"
          title="从媒体库插入"
          @mousedown.prevent
          @click="emit('library')"
        />
      </template>

      <v-btn
        variant="text"
        size="small"
        color="secondary"
        :prepend-icon="compact ? undefined : mdiPlus"
        :icon="compact ? mdiPlus : undefined"
        aria-label="插入内容块"
        title="插入内容块 (输入 / 也可打开)"
        @mousedown.prevent
        @click="emit('insert', $event)"
      >
        <template v-if="!compact">插入</template>
      </v-btn>
    </div>

    <v-menu v-model="moreOpen" location="bottom end">
      <template #activator="{ props: menuProps }">
        <v-btn
          ref="moreButton"
          v-bind="menuProps"
          :icon="mdiDotsHorizontal"
          variant="text"
          size="small"
          color="secondary"
          aria-label="更多操作"
          title="更多操作"
          @mousedown.prevent
        />
      </template>
      <v-list density="compact" min-width="180">
        <template v-if="compact">
          <v-list-item :prepend-icon="mdiUndo" title="撤销" :disabled="!canUndo" @click="emit('undo')" />
          <v-list-item :prepend-icon="mdiRedo" title="重做" :disabled="!canRedo" @click="emit('redo')" />
          <v-divider />
          <v-list-item :prepend-icon="mdiMinus" title="删除线" @click="emit('mark', 'strike')" />
          <v-list-item :prepend-icon="mdiCodeTags" title="行内代码" @click="emit('mark', 'code')" />
          <v-list-item :prepend-icon="mdiLinkVariant" title="链接…" @click="emit('link')" />
          <v-divider />
          <v-list-item :prepend-icon="mdiImageOutline" title="上传图片" :disabled="uploading" @click="emit('upload', 'image')" />
          <v-list-item :prepend-icon="mdiPaperclip" title="上传附件" :disabled="uploading" @click="emit('upload', 'file')" />
          <v-list-item :prepend-icon="mdiImageMultipleOutline" title="从媒体库插入" @click="emit('library')" />
          <v-divider />
        </template>
        <v-list-item
          :prepend-icon="mdiTune"
          title="当前块操作…"
          @click="emit('actions', moreButton?.$el)"
        />
      </v-list>
    </v-menu>
  </v-sheet>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { parseCode, serializeCode } from "../editor/markdown-blocks";

const props = defineProps<{ source: string }>();
const emit = defineEmits<{
  change: [source: string];
  exit: [];
  remove: [];
  navigate: [direction: "up" | "down"];
}>();

const LANGUAGES = [
  "text", "bash", "powershell", "shell", "c", "cpp", "csharp", "css", "diff", "dockerfile",
  "go", "html", "ini", "java", "javascript", "json", "kotlin", "markdown", "mermaid", "php",
  "python", "ruby", "rust", "scss", "sql", "swift", "toml", "typescript", "vue", "xml", "yaml",
];

const model = computed(() => parseCode(props.source) ?? { fence: "```", language: "", code: "" });
const textarea = ref<HTMLTextAreaElement>();

function update(patch: { language?: string; code?: string }) {
  emit("change", serializeCode({ ...model.value, ...patch }));
}
function onLanguage(value: unknown) {
  update({ language: typeof value === "string" ? value : "" });
}
function onCodeInput(event: Event) {
  const target = event.target as HTMLTextAreaElement;
  update({ code: target.value });
}
function onKeydown(event: KeyboardEvent) {
  if (event.isComposing) return;
  const target = event.target as HTMLTextAreaElement;
  const atStart = target.selectionStart === 0 && target.selectionEnd === 0;
  const atEnd = target.selectionStart === target.value.length;
  if (event.key === "Tab" && !event.shiftKey) {
    event.preventDefault();
    target.setRangeText("  ", target.selectionStart, target.selectionEnd, "end");
    update({ code: target.value });
  } else if (event.key === "Escape" || (event.key === "Enter" && (event.ctrlKey || event.metaKey))) {
    event.preventDefault();
    emit("exit");
  } else if (event.key === "Backspace" && !target.value) {
    event.preventDefault();
    emit("remove");
  } else if (event.key === "ArrowUp" && atStart) {
    event.preventDefault();
    emit("navigate", "up");
  } else if (event.key === "ArrowDown" && atEnd) {
    event.preventDefault();
    emit("navigate", "down");
  }
}
function focus(position: "start" | "end" = "end") {
  const element = textarea.value;
  if (!element) return;
  element.focus({ preventScroll: true });
  const offset = position === "start" ? 0 : element.value.length;
  element.setSelectionRange(offset, offset);
}
defineExpose({ focus });
</script>

<template>
  <v-sheet border rounded="lg" color="surface-light" class="md-code overflow-hidden">
    <div
      class="d-flex align-center justify-space-between ga-2 px-3 py-2"
      style="border-bottom: 1px solid var(--cb-border)"
    >
      <v-combobox
        :model-value="model.language"
        :items="LANGUAGES"
        placeholder="语言"
        aria-label="代码语言"
        density="compact"
        variant="outlined"
        hide-details
        style="max-width: 11rem"
        @update:model-value="onLanguage"
      />
      <span class="d-none d-sm-inline text-caption cb-muted">Esc 或 Ctrl+Enter 退出代码块</span>
    </div>
    <textarea
      ref="textarea"
      :value="model.code"
      rows="3"
      spellcheck="false"
      aria-label="代码内容"
      class="md-code-input"
      @input="onCodeInput"
      @keydown="onKeydown"
    />
  </v-sheet>
</template>

<script setup lang="ts">
import { reactive, watch } from "vue";
import type { LinkValue } from "../editor/editor-commands";
import { mdiCheck, mdiTrashCanOutline } from "../shared/icons";

const visible = defineModel<boolean>("visible", { required: true });
const props = defineProps<{ value: LinkValue; editing: boolean }>();
const emit = defineEmits<{ submit: [value: LinkValue]; remove: []; close: [] }>();

const form = reactive<LinkValue>({ text: "", href: "", title: "" });
watch(visible, (open) => {
  if (open) Object.assign(form, props.value);
});
function submit() {
  if (!form.href.trim()) return;
  emit("submit", { text: form.text, href: form.href.trim(), title: form.title.trim() });
  visible.value = false;
}
function onDialogUpdate(val: boolean) {
  visible.value = val;
  if (!val) emit("close");
}
</script>

<template>
  <v-dialog
    :model-value="visible"
    max-width="448"
    @update:model-value="onDialogUpdate"
  >
    <v-card>
      <v-card-title class="text-h6 pt-5 px-6">{{ editing ? "编辑链接" : "插入链接" }}</v-card-title>
      <v-card-text class="px-6 py-3">
        <v-form id="md-link-form" class="d-flex flex-column ga-3" @submit.prevent="submit">
          <v-text-field
            v-model="form.href"
            label="链接地址"
            autofocus
            placeholder="https:// 或 /posts/..."
            aria-label="链接地址"
          />
          <v-text-field
            v-model="form.text"
            label="显示文本"
            placeholder="留空则使用链接地址"
            aria-label="显示文本"
          />
          <v-text-field
            v-model="form.title"
            label="标题（可选）"
            aria-label="链接标题"
          />
        </v-form>
      </v-card-text>
      <v-card-actions class="px-6 pb-5 pt-2">
        <v-btn
          v-if="editing"
          variant="text"
          color="error"
          :prepend-icon="mdiTrashCanOutline"
          @click="emit('remove'); onDialogUpdate(false)"
        >
          移除链接
        </v-btn>
        <v-spacer />
        <v-btn variant="text" color="secondary" @click="onDialogUpdate(false)">取消</v-btn>
        <v-btn
          type="submit"
          form="md-link-form"
          color="primary"
          :prepend-icon="mdiCheck"
          :disabled="!form.href.trim()"
        >
          确定
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

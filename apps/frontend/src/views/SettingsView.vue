<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef, watch } from "vue";
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute } from "vue-router";
import SettingsFields from "../components/SettingsFields.vue";
import { type Value } from "../components/settings-fields";
import { settingsSection } from "../settings-sections";
import type { SiteSettings } from "../api/types";
import { http } from "../api/http";
import { attempt } from "../state";
import { askConfirm, requestConfirm } from "../shared/confirm";
import { mdiCheck, mdiCheckCircleOutline, mdiRestore, mdiUndo } from "../shared/icons";

const route = useRoute();
const settings = ref<SiteSettings>();
const section = computed(() => settingsSection(route.params.section));
const busy = ref(false);
const saved = ref(false);
const draft = shallowRef<Value>({});
const baseline = ref("");
const dirty = computed(() => !!settings.value && JSON.stringify(draft.value) !== baseline.value);

async function load() {
  await attempt(async () => {
    settings.value = await http.get<SiteSettings>("/api/admin/settings");
    changeSection();
  });
}
function changeSection() {
  if (!settings.value) return;
  const value = JSON.stringify(settings.value[section.value]);
  draft.value = JSON.parse(value) as Value;
  baseline.value = value;
  saved.value = false;
}
watch(section, changeSection);

async function save() {
  busy.value = true;
  await attempt(async () => {
    settings.value = await http.put<SiteSettings>("/api/admin/settings", {
      [section.value]: draft.value,
    });
    changeSection();
    saved.value = true;
  });
  busy.value = false;
}
function discard() {
  changeSection();
}
function reset() {
  requestConfirm({
    header: "恢复默认",
    message: "仅重置当前设置区，确定继续？",
    acceptLabel: "重置",
    rejectLabel: "取消",
    danger: true,
    accept: () =>
      attempt(async () => {
        settings.value = await http.post<SiteSettings>(
          `/api/admin/settings/reset/${section.value}`,
        );
        changeSection();
      }),
  });
}
function confirmLeave() {
  if (!dirty.value) return true;
  return askConfirm({
    header: "放弃未保存的更改",
    message: "当前设置区有未保存的更改，离开后将丢失，确定离开？",
    acceptLabel: "离开",
    rejectLabel: "继续编辑",
  });
}
onBeforeRouteLeave(confirmLeave);
onBeforeRouteUpdate(confirmLeave);
function beforeUnload(event: BeforeUnloadEvent) {
  if (!dirty.value) return;
  event.preventDefault();
  event.returnValue = "";
}
onMounted(() => {
  void load();
  window.addEventListener("beforeunload", beforeUnload);
});
onBeforeUnmount(() => window.removeEventListener("beforeunload", beforeUnload));
</script>

<template>
  <div class="d-flex flex-column ga-5">
    <v-alert v-if="section === 'footer'" type="warning" variant="tonal" density="compact">
      页脚 HTML 中的脚本会在公开页面执行，请仅使用你信任的代码。
    </v-alert>

    <SettingsFields v-if="settings" v-model="draft" :path="section" />

    <v-card
      v-if="settings"
      rounded="lg"
      elevation="4"
      class="d-flex align-center justify-space-between ga-3 px-4 py-3"
      style="position: sticky; bottom: 1rem; z-index: 10"
      role="region"
      aria-label="保存设置"
    >
      <span class="d-flex align-center ga-2 text-body-2 cb-truncate" role="status">
        <v-icon
          :icon="mdiCheckCircleOutline"
          size="18"
          :color="dirty ? 'warning' : 'success'"
        />
        {{ dirty ? "有未保存的更改" : saved ? "设置已保存" : "所有更改已保存" }}
      </span>
      <div class="d-flex ga-2" style="flex-shrink: 0">
        <v-btn variant="text" color="secondary" :prepend-icon="mdiRestore" aria-label="恢复默认" title="恢复默认" @click="reset">
          <span class="d-none d-sm-inline">恢复默认</span>
        </v-btn>
        <v-btn variant="outlined" color="secondary" :prepend-icon="mdiUndo" aria-label="撤销更改" title="撤销更改" :disabled="!dirty" @click="discard">
          <span class="d-none d-sm-inline">撤销更改</span>
        </v-btn>
        <v-btn color="primary" :prepend-icon="mdiCheck" :disabled="!dirty" :loading="busy" @click="save">
          保存设置
        </v-btn>
      </div>
    </v-card>
  </div>
</template>

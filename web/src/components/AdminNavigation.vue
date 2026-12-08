<script setup lang="ts">
import { ref } from "vue";
import { useRoute } from "vue-router";
import { groups, currentNavigation, firstPage } from "../navigation";
import type { NavigationItem } from "../navigation";
import {
  mdiAccountOutline,
  mdiChevronDown,
  mdiCogOutline,
  mdiLockOutline,
} from "../shared/icons";

const props = defineProps<{ collapsed: boolean }>();
const emit = defineEmits<{ navigate: [path: string]; logout: [] }>();
const route = useRoute();
const logoSrc = `${import.meta.env.BASE_URL}cashew_logo.png`;
const openMenus = ref<string[]>(
  groups
    .flatMap((g) => g.items)
    .filter((item) => item.children?.some((c) => c.path === route.path))
    .map((item) => item.path),
);

const isActive = (item: NavigationItem) =>
  (props.collapsed || !item.children?.length) &&
  currentNavigation(route.path).path === item.path;

function select(item: NavigationItem) {
  if (!item.children?.length) emit("navigate", item.path);
  else if (props.collapsed) emit("navigate", firstPage(item));
}
</script>

<template>
  <div class="d-flex flex-column fill-height">
    <div class="d-flex align-center ga-3 px-4 py-3">
      <img
        :src="logoSrc"
        alt=""
        width="32"
        height="32"
        style="border-radius: 8px; object-fit: contain; flex-shrink: 0"
      />
      <div class="flex-grow-1" style="min-width: 0; line-height: 1.25">
        <div class="text-body-2 font-weight-bold cb-truncate">CashewBlog</div>
        <div class="text-caption cb-muted cb-truncate">内容管理工作台</div>
      </div>
    </div>

    <v-divider />

    <div class="flex-grow-1 overflow-y-auto py-2 cb-scrollbar">
      <v-list v-model:opened="openMenus" density="compact" nav color="primary">
        <template v-for="group in groups" :key="group.label">
          <v-list-subheader class="text-uppercase">{{ group.label }}</v-list-subheader>
          <template v-for="item in group.items" :key="item.path">
            <v-list-group v-if="item.children?.length" :value="item.path">
              <template #activator="{ props: activatorProps }">
                <v-list-item
                  v-bind="activatorProps"
                  :prepend-icon="item.icon"
                  :title="item.label"
                  rounded="lg"
                  @click="select(item)"
                />
              </template>
              <v-list-item
                v-for="child in item.children"
                :key="child.path"
                :prepend-icon="child.icon"
                :title="child.label"
                :active="route.path === child.path"
                rounded="lg"
                @click="emit('navigate', child.path)"
              />
            </v-list-group>
            <v-list-item
              v-else
              :prepend-icon="item.icon"
              :title="item.label"
              :active="isActive(item)"
              rounded="lg"
              @click="select(item)"
            />
          </template>
        </template>
      </v-list>
    </div>

    <v-divider />

    <div class="pa-2">
      <v-menu location="top">
        <template #activator="{ props: menuProps }">
          <v-list-item
            v-bind="menuProps"
            rounded="lg"
            density="compact"
            aria-haspopup="true"
          >
            <template #prepend>
              <v-avatar color="primary" variant="tonal" size="28" class="mr-2">
                <v-icon :icon="mdiAccountOutline" size="16" />
              </v-avatar>
            </template>
            <v-list-item-title class="text-body-2 font-weight-medium">管理员</v-list-item-title>
            <v-list-item-subtitle class="text-caption">个人站点</v-list-item-subtitle>
            <template #append>
              <v-icon :icon="mdiChevronDown" size="16" />
            </template>
          </v-list-item>
        </template>
        <v-list density="compact" min-width="180">
          <v-list-item
            :prepend-icon="mdiCogOutline"
            title="站点设置"
            @click="emit('navigate', '/admin/settings/general')"
          />
          <v-divider />
          <v-list-item
            :prepend-icon="mdiLockOutline"
            title="退出登录"
            @click="emit('logout')"
          />
        </v-list>
      </v-menu>
    </div>
  </div>
</template>

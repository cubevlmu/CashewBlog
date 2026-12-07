<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
import SettingsGroup from "../components/SettingsGroup.vue";
import { http } from "../api/http";
import type { SecuritySettingsDto } from "../api/types";
import TurnstileWidget from "../components/TurnstileWidget.vue";
import { rememberEntrance } from "../entrance";
import { attempt } from "../state";
import {
  mdiDownload,
  mdiEyeOffOutline,
  mdiEyeOutline,
  mdiLockOutline,
  mdiShieldOutline,
} from "../shared/icons";

const currentPassword = ref("");
const newPassword = ref("");
const showCurrentSec = ref(false);
const showCurrentPwd = ref(false);
const showNewPwd = ref(false);
const showTurnstileSecret = ref(false);
const busy = ref(false);
const saved = ref(false);
const settings = ref<SecuritySettingsDto | null>(null);
const loginPath = ref("");
const turnstileEnabled = ref(false);
const siteKey = ref("");
const secretKey = ref("");
const token = ref<string | null>(null);
const challenge = ref<InstanceType<typeof TurnstileWidget> | null>(null);
const loading = ref(true);

const turnstileChanged = computed(
  () =>
    turnstileEnabled.value &&
    (siteKey.value !== settings.value?.turnstileSiteKey || !!secretKey.value),
);
const securityReady = computed(
  () =>
    !turnstileChanged.value ||
    (!!siteKey.value.trim() && !!secretKey.value.trim() && !!token.value),
);

onMounted(async () => {
  await attempt(async () => {
    settings.value = await http.get<SecuritySettingsDto>("/api/admin/security");
    loginPath.value = settings.value.loginPath;
    turnstileEnabled.value = settings.value.hasTurnstileSecret;
    siteKey.value = settings.value.turnstileSiteKey ?? "";
  });
  loading.value = false;
});

watch(
  () => [turnstileEnabled.value, siteKey.value, secretKey.value],
  () => {
    token.value = null;
    challenge.value?.reset();
  },
);

async function changePassword() {
  busy.value = true;
  saved.value = false;
  await attempt(async () => {
    await http.post("/api/admin/password", {
      currentPassword: currentPassword.value,
      newPassword: newPassword.value,
    });
    currentPassword.value = "";
    newPassword.value = "";
    saved.value = true;
  });
  busy.value = false;
}

async function saveSecurity() {
  if (!securityReady.value) return;
  busy.value = true;
  saved.value = false;
  await attempt(async () => {
    const next = await http.put<SecuritySettingsDto>("/api/admin/security", {
      currentPassword: currentPassword.value,
      loginPath: loginPath.value,
      turnstileEnabled: turnstileEnabled.value,
      turnstileSiteKey: siteKey.value || null,
      turnstileSecretKey: secretKey.value || null,
      turnstileToken: token.value,
    });
    settings.value = next;
    loginPath.value = next.loginPath;
    siteKey.value = next.turnstileSiteKey ?? "";
    secretKey.value = "";
    currentPassword.value = "";
    token.value = null;
    rememberEntrance(next.loginPath);
    saved.value = true;
  });
  busy.value = false;
}
</script>

<template>
  <div class="d-flex flex-column ga-5">
    <SettingsGroup title="登录防护" hint="修改登录入口可以减少公开扫描命中；请把新地址保存到密码管理器。" root>
      <v-alert v-if="saved" type="success" variant="tonal" density="compact" class="mb-4">
        安全设置已更新
      </v-alert>
      <v-form class="d-flex flex-column ga-5" @submit.prevent="saveSecurity">
        <v-row>
          <v-col cols="12" md="6">
            <v-text-field
              id="login-path"
              v-model="loginPath"
              label="登录入口"
              maxlength="65"
              placeholder="/cashew-door"
              required
              :disabled="loading"
              hint="4–64 位字母、数字、下划线或短横线的单一路径段。"
              persistent-hint
            />
          </v-col>
          <v-col cols="12" md="6">
            <div class="text-body-2 font-weight-medium mb-1">Cloudflare Turnstile</div>
            <v-switch v-model="turnstileEnabled" color="primary" :disabled="loading" hide-details density="compact" />
            <div class="text-caption cb-muted">启用后登录必须通过 Cloudflare 人机验证。</div>
          </v-col>
          <template v-if="turnstileEnabled">
            <v-col cols="12" md="6">
              <v-text-field id="turnstile-site" v-model="siteKey" label="Site Key" maxlength="200" required />
            </v-col>
            <v-col cols="12" md="6">
              <v-text-field
                id="turnstile-secret"
                v-model="secretKey"
                label="Secret Key"
                :type="showTurnstileSecret ? 'text' : 'password'"
                :append-inner-icon="showTurnstileSecret ? mdiEyeOffOutline : mdiEyeOutline"
                :placeholder="settings?.hasTurnstileSecret ? '留空以保留当前密钥' : ''"
                maxlength="200"
                autocomplete="off"
                @click:append-inner="showTurnstileSecret = !showTurnstileSecret"
              />
            </v-col>
            <v-col v-if="turnstileChanged" cols="12">
              <TurnstileWidget ref="challenge" :site-key="siteKey.trim()" @token="token = $event" />
            </v-col>
          </template>
        </v-row>
        <div style="max-width: 24rem">
          <v-text-field
            id="security-current-password"
            v-model="currentPassword"
            label="当前密码"
            :type="showCurrentSec ? 'text' : 'password'"
            :append-inner-icon="showCurrentSec ? mdiEyeOffOutline : mdiEyeOutline"
            required
            autocomplete="current-password"
            @click:append-inner="showCurrentSec = !showCurrentSec"
          />
        </div>
        <div>
          <v-btn color="primary" :prepend-icon="mdiShieldOutline" type="submit" :loading="busy" :disabled="loading || !securityReady">
            保存安全设置
          </v-btn>
        </div>
      </v-form>
    </SettingsGroup>

    <SettingsGroup title="修改密码" hint="修改后当前会话保持登录，其他设备需要重新登录。" root>
      <v-alert v-if="saved" type="success" variant="tonal" density="compact" class="mb-4">
        密码已更新
      </v-alert>
      <v-form class="d-flex flex-column ga-5" @submit.prevent="changePassword">
        <v-row>
          <v-col cols="12" md="6">
            <v-text-field
              id="current-password"
              v-model="currentPassword"
              label="当前密码"
              :type="showCurrentPwd ? 'text' : 'password'"
              :append-inner-icon="showCurrentPwd ? mdiEyeOffOutline : mdiEyeOutline"
              required
              autocomplete="current-password"
              @click:append-inner="showCurrentPwd = !showCurrentPwd"
            />
          </v-col>
          <v-col cols="12" md="6">
            <v-text-field
              id="new-password"
              v-model="newPassword"
              label="新密码"
              :type="showNewPwd ? 'text' : 'password'"
              :append-inner-icon="showNewPwd ? mdiEyeOffOutline : mdiEyeOutline"
              required
              minlength="8"
              autocomplete="new-password"
              hint="至少 8 位。"
              persistent-hint
              @click:append-inner="showNewPwd = !showNewPwd"
            />
          </v-col>
        </v-row>
        <div>
          <v-btn color="primary" :prepend-icon="mdiLockOutline" type="submit" :loading="busy">
            修改密码
          </v-btn>
        </div>
      </v-form>
    </SettingsGroup>

    <SettingsGroup
      title="导出"
      hint="导出设置 JSON 或文章 Markdown ZIP；媒体文件不包含在导出中，完整数据库备份请使用 pg_dump。"
      root
    >
      <div class="d-flex flex-wrap ga-2">
        <v-btn href="/api/admin/export/settings" variant="outlined" color="secondary" :prepend-icon="mdiDownload">
          导出设置 JSON
        </v-btn>
        <v-btn href="/api/admin/export/posts" variant="outlined" color="secondary" :prepend-icon="mdiDownload">
          导出文章 ZIP
        </v-btn>
      </div>
    </SettingsGroup>
  </div>
</template>

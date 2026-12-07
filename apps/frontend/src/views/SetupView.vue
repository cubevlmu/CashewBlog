<script setup lang="ts">
import { computed, reactive, ref, watch } from "vue";
import { http } from "../api/http";
import { attempt, setup } from "../state";
import type { InitializeRequest, InitializeResult, DatabaseTestResult } from "../api/types";
import TurnstileWidget from "../components/TurnstileWidget.vue";
import { rememberEntrance } from "../entrance";
import { mdiCheck, mdiEyeOffOutline, mdiEyeOutline } from "../shared/icons";

const defaults = setup.value!.defaults;
const defaultSqlitePath = defaults.sqlitePath || "cashewblog.db";
const form = reactive<InitializeRequest>({
  siteName: "我的博客",
  siteUrl: location.origin,
  adminName: "博主",
  timezone: defaults.timezone,
  password: "",
  security: { loginPath: "", turnstileSiteKey: "", turnstileSecretKey: "", turnstileToken: null },
  database: {
    provider: "sqlite",
    host: "127.0.0.1",
    port: defaults.databasePort,
    database: defaultSqlitePath,
    username: "postgres",
    password: "",
    sslMode: defaults.sslMode as "Prefer",
  },
  storage: {
    root: defaults.storageRoot,
    maxUploadBytes: defaults.maxUploadBytes,
  },
});

const isSqlite = computed(() => form.database.provider === "sqlite");

function setDbProvider(provider: "sqlite" | "postgres") {
  form.database.provider = provider;
  if (provider === "sqlite") {
    if (!form.database.database || form.database.database === "cashewblog") {
      form.database.database = defaultSqlitePath;
    }
  } else if (!form.database.database || form.database.database === defaultSqlitePath) {
    form.database.database = "cashewblog";
  }
}

const step = ref(0);
const confirmation = ref("");
const busy = ref(false);
const test = ref<DatabaseTestResult | null>(null);
const showPwd = ref(false);
const showConfirmPwd = ref(false);
const showDbPwd = ref(false);
const showTurnstileSecret = ref(false);

const stepLabels = ["站点", "管理员", "数据库", "存储", "初始化"];
const turnstileEnabled = ref(false);
const challenge = ref<InstanceType<typeof TurnstileWidget> | null>(null);
const needsChallenge = computed(
  () => turnstileEnabled.value && !!form.security!.turnstileSiteKey?.trim(),
);
const securityReady = computed(
  () =>
    !turnstileEnabled.value ||
    !!(
      form.security!.turnstileSiteKey?.trim() &&
      form.security!.turnstileSecretKey?.trim() &&
      form.security!.turnstileToken
    ),
);

watch(
  () => [turnstileEnabled.value, form.security!.turnstileSiteKey, form.security!.turnstileSecretKey],
  () => {
    form.security!.turnstileToken = null;
    challenge.value?.reset();
  },
);
watch(
  () => form.database,
  () => {
    test.value = null;
  },
  { deep: true },
);

async function testDatabase() {
  busy.value = true;
  await attempt(async () => {
    test.value = await http.post<DatabaseTestResult>(
      "/api/setup/database/test",
      form.database,
    );
  });
  busy.value = false;
}

function next() {
  if (
    step.value === 1 &&
    (form.password.length < 8 || form.password !== confirmation.value)
  )
    return;
  if (step.value === 2 && !test.value?.ok) return;
  step.value++;
}

async function initialize() {
  if (busy.value || !securityReady.value) return;
  busy.value = true;
  await attempt(async () => {
    const result = await http.post<InitializeResult>("/api/setup/initialize", {
      ...form,
      security: {
        ...form.security,
        ...(!turnstileEnabled.value
          ? { turnstileSiteKey: null, turnstileSecretKey: null, turnstileToken: null }
          : {}),
      },
    });
    form.password = "";
    confirmation.value = "";
    form.database.password = "";
    form.security!.turnstileSecretKey = "";
    rememberEntrance(result.redirectTo);
    setup.value = null;
    window.location.assign(result.redirectTo);
  });
  form.security!.turnstileToken = null;
  challenge.value?.reset();
  busy.value = false;
}
</script>

<template>
  <v-card rounded="lg" class="pa-2">
    <v-card-title class="text-h5 font-weight-bold pt-4 px-5">初始化 CashewBlog</v-card-title>
    <v-card-text class="px-5 pb-5">
      <v-form @submit.prevent="step === 4 ? initialize() : next()">
        <div class="mb-5">
          <div class="d-flex d-sm-none align-center justify-space-between text-body-2 mb-2">
            <span class="font-weight-medium">{{ step + 1 }}. {{ stepLabels[step] }}</span>
            <span class="text-medium-emphasis">{{ step + 1 }} / {{ stepLabels.length }}</span>
          </div>
          <v-progress-linear
            class="d-sm-none mb-2"
            :model-value="((step + 1) / stepLabels.length) * 100"
            color="primary"
            height="6"
            rounded
          />
          <div class="d-none d-sm-flex align-center justify-space-between ga-2">
            <template v-for="(label, index) in stepLabels" :key="label">
              <button
                type="button"
                class="cb-step-pill"
                :class="{
                  'is-active': step === index,
                  'is-done': step > index,
                }"
                :disabled="index > step"
                @click="index < step && (step = index)"
              >
                <span class="cb-step-num">
                  <v-icon v-if="step > index" :icon="mdiCheck" size="14" />
                  <span v-else>{{ index + 1 }}</span>
                </span>
                <span>{{ label }}</span>
              </button>
              <v-divider v-if="index < stepLabels.length - 1" class="flex-grow-1" />
            </template>
          </div>
        </div>

        <v-window v-model="step" :touch="false">
          <v-window-item :value="0">
              <div class="pt-2">
                <Field label="站点名称">
                  <v-text-field v-model="form.siteName" :required="step === 0" maxlength="100" />
                </Field>
                <Field label="站点网址">
                  <v-text-field v-model="form.siteUrl" type="url" :required="step === 0" />
                </Field>
                <Field label="管理员昵称">
                  <v-text-field v-model="form.adminName" :required="step === 0" />
                </Field>
                <Field label="时区">
                  <v-text-field v-model="form.timezone" :required="step === 0" />
                </Field>
              </div>
          </v-window-item>

          <v-window-item :value="1">
              <div class="pt-2">
                <Field label="密码（至少 8 位）">
                  <v-text-field
                    v-model="form.password"
                    :type="showPwd ? 'text' : 'password'"
                    :append-inner-icon="showPwd ? mdiEyeOffOutline : mdiEyeOutline"
                    :required="step === 1"
                    minlength="8"
                    autocomplete="new-password"
                    @click:append-inner="showPwd = !showPwd"
                  />
                </Field>
                <Field label="确认密码">
                  <v-text-field
                    v-model="confirmation"
                    :type="showConfirmPwd ? 'text' : 'password'"
                    :append-inner-icon="showConfirmPwd ? mdiEyeOffOutline : mdiEyeOutline"
                    :required="step === 1"
                    @click:append-inner="showConfirmPwd = !showConfirmPwd"
                  />
                </Field>
                <v-alert
                  v-if="confirmation && confirmation !== form.password"
                  type="error"
                  variant="tonal"
                  density="compact"
                >
                  两次密码不一致
                </v-alert>
              </div>
          </v-window-item>

          <v-window-item :value="2">
              <div class="pt-2">
                <Field label="数据库类型">
                  <v-btn-toggle
                    :model-value="form.database.provider"
                    mandatory
                    color="primary"
                    variant="outlined"
                    density="comfortable"
                    @update:model-value="setDbProvider($event)"
                  >
                    <v-btn value="sqlite">SQLite（本地单文件）</v-btn>
                    <v-btn value="postgres">PostgreSQL</v-btn>
                  </v-btn-toggle>
                </Field>

                <template v-if="isSqlite">
                  <v-alert type="info" variant="tonal" density="compact" class="mb-4">
                    无需外部数据库服务，初始化时将自动创建 SQLite 数据库文件与表结构（WAL 模式）。
                  </v-alert>
                  <Field label="数据库文件路径" hint="支持绝对路径，或相对于数据目录的相对路径（默认保存在数据目录下）。">
                    <v-text-field v-model="form.database.database" :required="step === 2" />
                  </Field>
                </template>

                <template v-else>
                  <v-alert type="info" variant="tonal" density="compact" class="mb-4">
                    请先创建 PostgreSQL 数据库，初始化会自动创建表结构。
                  </v-alert>
                  <Field label="主机">
                    <v-text-field v-model="form.database.host" :required="step === 2 && !isSqlite" />
                  </Field>
                  <Field label="数据库名">
                    <v-text-field v-model="form.database.database" :required="step === 2" />
                  </Field>
                  <Field label="用户名">
                    <v-text-field v-model="form.database.username" :required="step === 2 && !isSqlite" />
                  </Field>
                  <Field label="端口">
                    <v-text-field
                      :model-value="form.database.port"
                      type="number"
                      min="1"
                      max="65535"
                      @update:model-value="form.database.port = Number($event)"
                    />
                  </Field>
                  <Field label="数据库密码">
                    <v-text-field
                      v-model="form.database.password"
                      :type="showDbPwd ? 'text' : 'password'"
                      :append-inner-icon="showDbPwd ? mdiEyeOffOutline : mdiEyeOutline"
                      @click:append-inner="showDbPwd = !showDbPwd"
                    />
                  </Field>
                  <Field label="SSL 模式">
                    <v-select
                      v-model="form.database.sslMode"
                      :items="['Disable', 'Allow', 'Prefer', 'Require', 'VerifyCA', 'VerifyFull']"
                    />
                  </Field>
                </template>

                <div class="d-flex align-center ga-3 mb-3">
                  <v-btn color="secondary" variant="outlined" :loading="busy" @click="testDatabase">
                    测试连接
                  </v-btn>
                </div>
                <v-alert v-if="test" :type="test.ok ? 'success' : 'error'" variant="tonal" density="compact">
                  {{ test.message }}
                </v-alert>
              </div>
          </v-window-item>

          <v-window-item :value="3">
              <div class="pt-2">
                <Field label="上传目录">
                  <v-text-field v-model="form.storage!.root" :required="step === 3" />
                </Field>
                <Field label="最大上传大小（字节）">
                  <v-text-field
                    :model-value="form.storage!.maxUploadBytes"
                    type="number"
                    min="1"
                    @update:model-value="form.storage!.maxUploadBytes = Number($event)"
                  />
                </Field>
              </div>
          </v-window-item>

          <v-window-item :value="4">
              <div class="pt-2">
                <Field label="登录入口" hint="使用 /xxxx 格式：4–64 位字母、数字、下划线或短横线。初始化后请保存登录地址。">
                  <v-text-field
                    v-model="form.security!.loginPath"
                    placeholder="留空自动生成，如 /cashew-door"
                    maxlength="65"
                  />
                </Field>
                <Field label="启用 Cloudflare Turnstile 人机验证">
                  <v-switch v-model="turnstileEnabled" color="primary" hide-details />
                </Field>
                <template v-if="turnstileEnabled">
                  <Field label="Turnstile Site Key">
                    <v-text-field v-model="form.security!.turnstileSiteKey" maxlength="200" :required="step === 4" />
                  </Field>
                  <Field label="Turnstile Secret Key">
                    <v-text-field
                      v-model="form.security!.turnstileSecretKey"
                      :type="showTurnstileSecret ? 'text' : 'password'"
                      :append-inner-icon="showTurnstileSecret ? mdiEyeOffOutline : mdiEyeOutline"
                      maxlength="200"
                      autocomplete="off"
                      :required="step === 4"
                      @click:append-inner="showTurnstileSecret = !showTurnstileSecret"
                    />
                  </Field>
                  <v-alert type="info" variant="tonal" density="compact" class="mb-3">
                    请在 Cloudflare 为本站域名创建 Turnstile 小组件，并完成验证以确认密钥可用。
                  </v-alert>
                  <TurnstileWidget
                    v-if="needsChallenge"
                    ref="challenge"
                    :site-key="form.security!.turnstileSiteKey!.trim()"
                    @token="form.security!.turnstileToken = $event"
                  />
                </template>
                <v-alert type="info" variant="tonal" density="compact" class="mt-2">
                  即将为 {{ form.siteName }} 初始化数据库并保存配置。
                </v-alert>
              </div>
          </v-window-item>
        </v-window>

        <div class="d-flex justify-space-between align-center pt-4">
          <v-btn v-if="step > 0" variant="text" color="secondary" :disabled="busy" @click="step--">
            上一步
          </v-btn>
          <span v-else />
          <v-btn
            type="submit"
            color="primary"
            :loading="busy"
            :disabled="(step === 2 && !test?.ok) || (step === 4 && !securityReady)"
          >
            {{ step === 4 ? "开始初始化" : "下一步" }}
          </v-btn>
        </div>
      </v-form>
    </v-card-text>
  </v-card>
</template>

<style scoped>
.cb-step-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  border-radius: 999px;
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity));
  background: transparent;
  color: rgba(var(--v-theme-on-surface), 0.68);
  font-size: 0.875rem;
  font-weight: 500;
  white-space: nowrap;
  cursor: default;
  transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}

.cb-step-pill.is-done {
  cursor: pointer;
  color: rgb(var(--v-theme-primary));
  border-color: rgba(var(--v-theme-primary), 0.35);
}

.cb-step-pill.is-active {
  color: rgb(var(--v-theme-on-primary));
  background: rgb(var(--v-theme-primary));
  border-color: rgb(var(--v-theme-primary));
}

.cb-step-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border-radius: 999px;
  font-size: 0.75rem;
  font-weight: 700;
  background: rgba(var(--v-theme-on-surface), 0.08);
}

.cb-step-pill.is-active .cb-step-num {
  background: rgba(var(--v-theme-on-primary), 0.22);
}

.cb-step-pill.is-done .cb-step-num {
  background: rgba(var(--v-theme-primary), 0.14);
}
</style>

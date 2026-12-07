<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ApiError, http } from "../api/http";
import type { BootstrapDto, LoginOptionsDto, SessionDto } from "../api/types";
import TurnstileWidget from "../components/TurnstileWidget.vue";
import { rememberEntrance, safeNext } from "../entrance";
import { useAuthQuote } from "../auth-quote";
import { errorMessage, failure, session } from "../state";
import { dark, toggleTheme } from "../theme";
import {
  mdiArrowRight,
  mdiEyeOffOutline,
  mdiEyeOutline,
  mdiKeyOutline,
  mdiLockOutline,
  mdiWeatherNight,
  mdiWeatherSunny,
} from "../shared/icons";

const FALLBACK_HERO = "https://t.alcy.cc/fj";
const logoSrc = `${import.meta.env.BASE_URL}cashew_logo.png`;
const password = ref("");
const showPassword = ref(false);
const busy = ref(false);
const siteName = ref("CashewBlog");
const banner = ref<string | null>(null);
const heroFailed = ref(false);
const route = useRoute();
const router = useRouter();
const { quote, source } = useAuthQuote();
const hero = computed(() => banner.value ?? FALLBACK_HERO);
const year = new Date().getFullYear();
const options = ref<LoginOptionsDto | null>(null);
const token = ref<string | null>(null);
const challenge = ref<InstanceType<typeof TurnstileWidget> | null>(null);
const retryAt = ref(0);
const canLogin = computed(
  () => options.value !== null && (!options.value.turnstileSiteKey || !!token.value),
);

onMounted(async () => {
  failure.value = "";
  try {
    options.value = await http.get<LoginOptionsDto>("/api/admin/login/options");
  } catch {
    failure.value = "登录入口已失效，请从当前登录地址重新打开页面。";
  }
  try {
    const { settings } = await http.get<BootstrapDto>("/api/site/bootstrap");
    siteName.value = settings.general.siteName || siteName.value;
    const images = settings.banner.desktop;
    if (images.length)
      banner.value = images[Math.floor(Math.random() * images.length)]!;
  } catch {
    // Branding is decorative.
  }
});

function onHeroError() {
  if (banner.value) banner.value = null;
  else heroFailed.value = true;
}

async function login() {
  if (busy.value || !canLogin.value) return;
  if (Date.now() < retryAt.value) {
    failure.value = `请在 ${Math.ceil((retryAt.value - Date.now()) / 60000)} 分钟后重试。`;
    return;
  }
  busy.value = true;
  failure.value = "";
  try {
    session.value = await http.post<SessionDto>(
      "/api/admin/login",
      { password: password.value, turnstileToken: token.value },
      { skipAuthRedirect: true },
    );
    password.value = "";
    rememberEntrance(route.path.replace(/\/$/, ""));
    await router.replace(safeNext(route.query.next));
  } catch (error) {
    if (error instanceof ApiError && error.code === "login_locked") {
      const seconds =
        typeof error.body.retryAfterSeconds === "number"
          ? error.body.retryAfterSeconds
          : 60;
      retryAt.value = Date.now() + seconds * 1000;
      failure.value = `密码错误次数过多，请在 ${Math.ceil(seconds / 60)} 分钟后重试。`;
    } else {
      const messages: Record<string, string> = {
        invalid_password: "密码不正确。",
        turnstile_failed: "人机验证失败，请重新完成验证。",
        rate_limited: "请求过于频繁，请稍后重试。",
        not_found: "登录入口已失效，请从当前登录地址重新打开页面。",
      };
      failure.value =
        error instanceof ApiError
          ? messages[error.code] ?? errorMessage(error)
          : errorMessage(error);
    }
  } finally {
    token.value = null;
    challenge.value?.reset();
    busy.value = false;
  }
}
</script>

<template>
  <main class="login-layout">
    <section class="login-hero d-none d-lg-flex">
      <img
        v-if="!heroFailed"
        :key="hero"
        :src="hero"
        alt=""
        class="login-hero-img"
        fetchpriority="high"
        referrerpolicy="no-referrer"
        @error="onHeroError"
      />
      <div class="login-hero-scrim" />
      <div class="login-hero-content">
        <div class="d-flex align-center ga-3">
          <img :src="logoSrc" alt="" width="36" height="36" style="border-radius: 8px" />
          <div>
            <div class="font-weight-bold">{{ siteName }}</div>
            <div class="text-caption" style="opacity: 0.75">管理后台</div>
          </div>
        </div>
        <figure class="ma-0 mt-auto pb-6" style="max-width: 36rem">
          <figcaption class="text-body-2 font-weight-medium" style="opacity: 0.75">
            一言 · {{ source }}
          </figcaption>
          <blockquote class="ma-0 mt-3 text-h4 font-weight-bold" style="line-height: 1.3">
            {{ quote }}
          </blockquote>
        </figure>
      </div>
    </section>

    <section class="login-panel d-flex flex-column px-5 py-6 px-sm-10 px-lg-14">
      <div class="d-flex align-center justify-space-between ga-3">
        <div class="d-flex align-center ga-2 d-lg-none">
          <img :src="logoSrc" alt="" width="32" height="32" style="border-radius: 8px" />
          <span class="font-weight-bold">{{ siteName }}</span>
        </div>
        <v-spacer class="d-none d-lg-block" />
        <v-btn
          :icon="dark ? mdiWeatherSunny : mdiWeatherNight"
          variant="text"
          color="secondary"
          aria-label="切换后台明暗模式"
          title="切换明暗模式"
          @click="toggleTheme"
        />
      </div>

      <div class="mx-auto my-auto py-10" style="width: 100%; max-width: 24rem">
        <v-avatar color="primary" size="40" rounded="md" class="mb-4">
          <v-icon :icon="mdiLockOutline" />
        </v-avatar>
        <h1 class="text-h5 font-weight-bold ma-0">登录</h1>
        <p class="mt-2 mb-7 text-body-2 cb-muted">输入管理员密码以继续管理 {{ siteName }}。</p>

        <v-form class="d-flex flex-column ga-5" @submit.prevent="login">
          <div>
            <label for="password" class="d-block text-body-2 font-weight-medium mb-2">管理员密码</label>
            <v-text-field
              id="password"
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              :prepend-inner-icon="mdiKeyOutline"
              :append-inner-icon="showPassword ? mdiEyeOffOutline : mdiEyeOutline"
              autocomplete="current-password"
              placeholder="输入密码"
              required
              autofocus
              @click:append-inner="showPassword = !showPassword"
            />
          </div>

          <TurnstileWidget
            v-if="options?.turnstileSiteKey"
            ref="challenge"
            :site-key="options.turnstileSiteKey"
            @token="token = $event"
          />

          <v-alert v-if="failure" type="error" variant="tonal" density="compact">
            {{ failure }}
          </v-alert>

          <v-btn
            type="submit"
            color="primary"
            size="large"
            block
            :append-icon="mdiArrowRight"
            :loading="busy"
            :disabled="!canLogin"
          >
            登录
          </v-btn>
        </v-form>
      </div>

      <p class="ma-0 pb-1 text-center text-caption cb-muted">
        © {{ year }} {{ siteName }} · Powered by CashewBlog
      </p>
    </section>
  </main>
</template>

<style scoped>
.login-layout {
  min-height: 100dvh;
  display: grid;
  grid-template-columns: 1fr;
}
@media (min-width: 1280px) {
  .login-layout {
    height: 100dvh;
    grid-template-columns: minmax(0, 1fr) minmax(420px, 520px);
  }
}
.login-hero {
  position: relative;
  overflow: hidden;
  background: linear-gradient(135deg, #fb923c, #e11d48, #18181b);
  color: #ffffff;
}
.login-hero-img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.login-hero-scrim {
  position: absolute;
  inset: 0;
  background: linear-gradient(to top, rgba(0, 0, 0, 0.7), rgba(0, 0, 0, 0.25), rgba(0, 0, 0, 0.3));
}
.login-hero-content {
  position: relative;
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  padding: 2.5rem 3rem;
}
.login-panel {
  min-height: 100dvh;
  overflow-y: auto;
}
@media (min-width: 1280px) {
  .login-panel {
    height: 100dvh;
    min-height: 0;
  }
}
</style>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useDisplay } from "vuetify";
import { bannerContext, bootstrap } from "../state";
import { mdiCalendarOutline } from "../../shared/icons";

const props = defineProps<{
  isHome: boolean;
}>();

const { smAndDown } = useDisplay();
const banner = computed(() => bootstrap.value?.settings.banner);
const appearance = computed(() => bootstrap.value?.settings.appearance);
const enabled = computed(() => appearance.value?.backgroundMode !== "none" && !!banner.value);

const images = computed(() => {
  if (!banner.value) return [];
  if (smAndDown.value && banner.value.mobile.length) return banner.value.mobile;
  return banner.value.desktop.length ? banner.value.desktop : banner.value.mobile;
});

const currentIndex = ref(0);
const previousIndex = ref<number | null>(null);
const crossfading = ref(false);
let carouselTimer: number | null = null;
let fadeTimer: number | null = null;

// Typewriter state
const displayedSubtitle = ref("");
const isTypingDone = ref(false);
let typewriterTimer: number | null = null;

function prefersReduced(): boolean {
  return typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

const activeImage = computed(() => images.value[currentIndex.value] ?? null);
const prevImage = computed(() =>
  previousIndex.value !== null ? (images.value[previousIndex.value] ?? null) : null,
);

const fadeDurationMs = computed(() =>
  Math.min(Math.max(banner.value?.carousel.fadeDuration ?? 1200, 300), 3000),
);

const heightClass = computed(() => {
  if (!props.isHome) return "banner-stage--sub";
  switch (banner.value?.height) {
    case "short":
      return "banner-stage--short";
    case "tall":
      return "banner-stage--tall";
    default:
      return "banner-stage--default";
  }
});

const motionPreset = computed(() => {
  const preset = banner.value?.carousel.animation ?? "kenBurns";
  if (preset === "none" || prefersReduced()) return "none";
  if (preset === "kenBurns") {
    const seq = ["zoomIn", "panRight", "zoomOut", "panLeft"] as const;
    return seq[currentIndex.value % seq.length];
  }
  return preset;
});

function buildWavePath(amplitude: number, baseline: number, inverted = false): string {
  const direction = inverted ? -1 : 1;
  const start = -768;
  const end = 1024;
  const period = 128;
  const bottom = 60;
  let path = `M ${start} ${baseline}`;
  for (let x = start; x < end; x += period) {
    path += ` C ${x + period / 8} ${baseline - amplitude * direction}`;
    path += ` ${x + (period * 3) / 8} ${baseline - amplitude * direction}`;
    path += ` ${x + period / 2} ${baseline}`;
    path += ` C ${x + (period * 5) / 8} ${baseline + amplitude * direction}`;
    path += ` ${x + (period * 7) / 8} ${baseline + amplitude * direction}`;
    path += ` ${x + period} ${baseline}`;
  }
  return `${path} V ${bottom} H ${start} Z`;
}

const wavePathA = buildWavePath(14, 18, false);
const wavePathB = buildWavePath(12, 20, true);

function stopCarousel() {
  if (carouselTimer !== null) {
    window.clearInterval(carouselTimer);
    carouselTimer = null;
  }
  if (fadeTimer !== null) {
    window.clearTimeout(fadeTimer);
    fadeTimer = null;
  }
}

function startCarousel() {
  stopCarousel();
  if (!enabled.value || images.value.length <= 1 || !banner.value?.carousel.enable) return;
  const interval = Math.max(banner.value.carousel.interval || 6000, 3000);
  carouselTimer = window.setInterval(() => {
    const nextIdx = (currentIndex.value + 1) % images.value.length;
    previousIndex.value = currentIndex.value;
    currentIndex.value = nextIdx;
    crossfading.value = true;
    if (fadeTimer !== null) window.clearTimeout(fadeTimer);
    fadeTimer = window.setTimeout(() => {
      crossfading.value = false;
      previousIndex.value = null;
    }, fadeDurationMs.value);
  }, interval);
}

function stopTypewriter() {
  if (typewriterTimer !== null) {
    window.clearTimeout(typewriterTimer);
    typewriterTimer = null;
  }
}

function startTypewriter() {
  stopTypewriter();
  const homeText = banner.value?.homeText;
  if (!props.isHome || !homeText?.enable) {
    displayedSubtitle.value = "";
    return;
  }
  const rawSubs = homeText.subtitles?.length
    ? homeText.subtitles
    : bootstrap.value?.settings.general.subtitle
      ? [bootstrap.value.settings.general.subtitle]
      : [];
  const subs = rawSubs.map((s) => s.trim()).filter(Boolean);
  if (subs.length === 0) {
    displayedSubtitle.value = "";
    return;
  }

  const tw = homeText.typewriter;
  if (!tw.enable || prefersReduced()) {
    displayedSubtitle.value = subs[0];
    isTypingDone.value = true;
    return;
  }

  let subIdx = 0;
  let charIdx = 0;
  let deleting = false;
  isTypingDone.value = false;
  displayedSubtitle.value = "";

  const tick = () => {
    const full = subs[subIdx] ?? "";
    if (!deleting) {
      charIdx = Math.min(charIdx + 1, full.length);
      displayedSubtitle.value = full.slice(0, charIdx);
      if (charIdx >= full.length) {
        if (subs.length === 1 && !tw.loop) {
          isTypingDone.value = true;
          return;
        }
        deleting = true;
        typewriterTimer = window.setTimeout(tick, Math.max(tw.pauseTime || 2000, 400));
        return;
      }
      typewriterTimer = window.setTimeout(tick, Math.max(tw.speed || 100, 20));
    } else {
      charIdx = Math.max(charIdx - 1, 0);
      displayedSubtitle.value = full.slice(0, charIdx);
      if (charIdx === 0) {
        deleting = false;
        subIdx = (subIdx + 1) % subs.length;
        typewriterTimer = window.setTimeout(tick, 320);
        return;
      }
      typewriterTimer = window.setTimeout(tick, Math.max(tw.deleteSpeed || 50, 15));
    }
  };

  typewriterTimer = window.setTimeout(tick, 260);
}

watch(
  [images, () => banner.value?.carousel.enable, () => banner.value?.carousel.interval],
  () => {
    if (currentIndex.value >= images.value.length) currentIndex.value = 0;
    startCarousel();
  },
  { immediate: true },
);

watch(
  [() => props.isHome, () => banner.value?.homeText, () => bootstrap.value?.settings.general.subtitle],
  () => startTypewriter(),
  { deep: true, immediate: true },
);

onMounted(() => {
  startCarousel();
  startTypewriter();
});

onBeforeUnmount(() => {
  stopCarousel();
  stopTypewriter();
});

const hasContextCopy = computed(
  () => !props.isHome && !!bannerContext.value.title?.trim(),
);
</script>

<template>
  <section
    v-if="enabled && (images.length > 0 || (isHome && banner?.homeText.enable) || hasContextCopy)"
    class="banner-stage"
    :class="[heightClass, { 'banner-stage--solid': images.length === 0 }]"
    :style="{ '--banner-fade-duration': `${fadeDurationMs}ms` }"
  >
    <div v-if="images.length > 0" class="banner-stage__media" aria-hidden="true">
      <img
        v-if="prevImage && crossfading"
        :src="prevImage"
        alt=""
        class="banner-stage__img banner-stage__img--back"
        :style="{ objectPosition: banner?.position || 'center' }"
      />
      <img
        v-if="activeImage"
        :key="activeImage"
        :src="activeImage"
        alt=""
        class="banner-stage__img banner-stage__img--front"
        :class="[
          crossfading ? 'is-crossfade' : '',
          motionPreset !== 'none' ? `banner-motion--${motionPreset}` : '',
        ]"
        :style="{ objectPosition: banner?.position || 'center' }"
      />
    </div>

    <div
      v-if="banner?.dim.enable !== false"
      class="banner-stage__scrim"
      :style="{
        opacity: images.length > 0 ? Math.min(Math.max(banner?.dim.opacity ?? 0.36, 0.15), 0.92) : 0.88,
      }"
    />

    <!-- Home copy -->
    <div
      v-if="isHome && banner?.homeText.enable"
      class="banner-stage__copy banner-stage__copy--home"
    >
      <h1 class="banner-stage__title">
        {{ banner.homeText.title || bootstrap?.settings.general.siteName || "CashewBlog" }}
      </h1>
      <p v-if="displayedSubtitle || banner.homeText.subtitles.length" class="banner-stage__subtitle">
        <span>{{ displayedSubtitle }}</span>
        <span
          v-if="banner.homeText.typewriter.enable && !isTypingDone"
          class="banner-stage__cursor"
          aria-hidden="true"
        />
      </p>
    </div>

    <!-- Context copy for subpages -->
    <Transition name="cb-banner-ctx" mode="out-in">
      <div
        v-if="hasContextCopy"
        :key="bannerContext.title"
        class="banner-stage__copy banner-stage__copy--context"
      >
        <h1 class="banner-stage__context-title">{{ bannerContext.title }}</h1>
        <p v-if="bannerContext.subtitle" class="banner-stage__context-desc">
          {{ bannerContext.subtitle }}
        </p>
        <div v-if="bannerContext.date" class="banner-stage__context-meta">
          <v-icon :icon="mdiCalendarOutline" size="14" />
          <span>{{ bannerContext.date }}</span>
        </div>
      </div>
    </Transition>

    <!-- Layered SVG Waves -->
    <div v-if="banner?.waves !== false" class="banner-waves" aria-hidden="true">
      <svg viewBox="0 0 240 42" preserveAspectRatio="none" focusable="false">
        <defs>
          <path id="cb-banner-wave-a" :d="wavePathA" />
          <path id="cb-banner-wave-b" :d="wavePathB" />
        </defs>
        <g>
          <use href="#cb-banner-wave-a" class="banner-waves__layer banner-waves__layer--haze" />
          <use href="#cb-banner-wave-b" class="banner-waves__layer banner-waves__layer--far" />
          <use href="#cb-banner-wave-a" class="banner-waves__layer banner-waves__layer--middle" />
          <use href="#cb-banner-wave-b" class="banner-waves__layer banner-waves__layer--near" />
        </g>
      </svg>
    </div>
  </section>
</template>

<style scoped>
.banner-stage {
  position: relative;
  width: 100%;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #1e293b;
  color: #ffffff;
}

.banner-stage--solid {
  background: linear-gradient(135deg, #0f172a 0%, #1e293b 50%, #334155 100%);
}

.banner-stage--short {
  min-height: 240px;
}
.banner-stage--default {
  min-height: 320px;
}
.banner-stage--tall {
  min-height: 430px;
}
.banner-stage--sub {
  min-height: 220px;
}

@media (min-width: 960px) {
  .banner-stage--short {
    min-height: 300px;
  }
  .banner-stage--default {
    min-height: 390px;
  }
  .banner-stage--tall {
    min-height: 520px;
  }
  .banner-stage--sub {
    min-height: 250px;
  }
}

.banner-stage__media {
  position: absolute;
  inset: 0;
  z-index: 0;
}

.banner-stage__img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.banner-stage__img--back {
  z-index: 1;
}

.banner-stage__img--front {
  z-index: 2;
}

.banner-stage__img--front.is-crossfade {
  animation: cb-banner-fade var(--banner-fade-duration, 1200ms) ease-out forwards;
}

@keyframes cb-banner-fade {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

.banner-motion--zoomIn {
  animation: cb-motion-zoom-in 10s ease-out forwards;
}
.banner-motion--zoomOut {
  animation: cb-motion-zoom-out 10s ease-out forwards;
}
.banner-motion--panLeft {
  animation: cb-motion-pan-left 10s ease-out forwards;
}
.banner-motion--panRight {
  animation: cb-motion-pan-right 10s ease-out forwards;
}

@keyframes cb-motion-zoom-in {
  from {
    transform: scale(1.02);
  }
  to {
    transform: scale(1.1);
  }
}
@keyframes cb-motion-zoom-out {
  from {
    transform: scale(1.1);
  }
  to {
    transform: scale(1.02);
  }
}
@keyframes cb-motion-pan-left {
  from {
    transform: scale(1.06) translate(1.5%, 0);
  }
  to {
    transform: scale(1.06) translate(-1.5%, 0);
  }
}
@keyframes cb-motion-pan-right {
  from {
    transform: scale(1.06) translate(-1.5%, 0);
  }
  to {
    transform: scale(1.06) translate(1.5%, 0);
  }
}

.banner-stage__scrim {
  position: absolute;
  inset: 0;
  z-index: 2;
  background: linear-gradient(
    180deg,
    rgba(15, 23, 42, 0.56) 0%,
    rgba(15, 23, 42, 0.42) 55%,
    rgba(15, 23, 42, 0.68) 100%
  );
  pointer-events: none;
}

.banner-stage__copy {
  position: relative;
  z-index: 4;
  width: 100%;
  max-width: 960px;
  padding: 5.5rem 1.25rem 3.75rem;
  text-align: center;
  text-shadow: 0 2px 14px rgba(0, 0, 0, 0.38);
}

.banner-stage__title {
  margin: 0;
  font-size: clamp(1.75rem, 3.6vw, 2.75rem);
  font-weight: 800;
  line-height: 1.2;
  letter-spacing: -0.01em;
}

.banner-stage__subtitle {
  margin: 0.75rem auto 0;
  max-width: 42rem;
  min-height: 1.6em;
  font-size: clamp(1rem, 1.8vw, 1.2rem);
  color: rgba(255, 255, 255, 0.92);
}

.banner-stage__cursor {
  display: inline-block;
  width: 2px;
  height: 1.05em;
  margin-left: 3px;
  vertical-align: -0.15em;
  background: rgba(255, 255, 255, 0.92);
  animation: cb-cursor-blink 0.9s steps(2, start) infinite;
}

@keyframes cb-cursor-blink {
  to {
    opacity: 0;
  }
}

.banner-stage__copy--context {
  padding-top: 5rem;
  padding-bottom: 3.5rem;
}

.banner-stage__context-title {
  margin: 0;
  font-size: clamp(1.5rem, 3vw, 2.25rem);
  font-weight: 800;
  line-height: 1.25;
}

.banner-stage__context-desc {
  margin: 0.5rem auto 0;
  max-width: 40rem;
  font-size: 0.95rem;
  color: rgba(255, 255, 255, 0.88);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.banner-stage__context-meta {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 0.65rem;
  padding: 2px 10px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.16);
  font-size: 0.78rem;
}

.cb-banner-ctx-enter-active,
.cb-banner-ctx-leave-active {
  transition: opacity 0.24s cubic-bezier(0.2, 0, 0, 1), transform 0.24s cubic-bezier(0.2, 0, 0, 1);
}
.cb-banner-ctx-enter-from {
  opacity: 0;
  transform: translateY(8px);
}
.cb-banner-ctx-leave-to {
  opacity: 0;
  transform: translateY(-6px);
}

/* Wave SVG layers */
.banner-waves {
  position: absolute;
  z-index: 3;
  inset: auto 0 0;
  height: clamp(36px, 7vh, 72px);
  overflow: hidden;
  color: var(--cb-bg);
  pointer-events: none;
  transition: color 0.24s cubic-bezier(0.2, 0, 0, 1);
}

.banner-waves svg {
  display: block;
  width: 112%;
  height: 100%;
  margin-left: -6%;
  overflow: visible;
}

.banner-waves__layer {
  fill: currentColor;
  transform-box: view-box;
  transform-origin: 50% 100%;
  animation-timing-function: linear;
  animation-iteration-count: infinite;
}

.banner-waves__layer--haze {
  opacity: 0.24;
  animation-name: cb-wave-right;
  animation-duration: 18s;
}

.banner-waves__layer--far {
  opacity: 0.46;
  animation-name: cb-wave-left;
  animation-duration: 24s;
}

.banner-waves__layer--middle {
  opacity: 0.72;
  animation-name: cb-wave-right;
  animation-duration: 30s;
}

.banner-waves__layer--near {
  opacity: 1;
  animation-name: cb-wave-left;
  animation-duration: 36s;
}

@keyframes cb-wave-right {
  from {
    transform: translate3d(-53.333333%, 2px, 0);
  }
  to {
    transform: translate3d(0, 2px, 0);
  }
}

@keyframes cb-wave-left {
  from {
    transform: translate3d(0, 4px, 0);
  }
  to {
    transform: translate3d(-53.333333%, 4px, 0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .banner-stage__img--front,
  .banner-waves__layer,
  .banner-stage__cursor {
    animation: none !important;
  }
  .cb-banner-ctx-enter-active,
  .cb-banner-ctx-leave-active {
    transition: none !important;
  }
}
</style>

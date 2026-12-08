<script setup lang="ts">
import { computed } from "vue";
import { bootstrap } from "../state";

const texture = computed(() => bootstrap.value?.settings.appearance.texture);
const active = computed(() => !!texture.value && texture.value.preset !== "none");
const opacity = computed(() => Math.min(Math.max(texture.value?.opacity ?? 0.12, 0.03), 0.35));
</script>

<template>
  <div
    v-if="active"
    aria-hidden="true"
    class="cb-texture-canvas"
    :class="[
      `cb-texture--${texture!.preset}`,
      texture!.allowMotion ? 'cb-texture--animated' : '',
    ]"
    :style="{ opacity: String(opacity) }"
  />
</template>

<style scoped>
.cb-texture-canvas {
  position: fixed;
  inset: 0;
  z-index: 0;
  pointer-events: none;
  background: var(--cb-primary);
  -webkit-mask-repeat: repeat;
  mask-repeat: repeat;
}

.cb-texture--starlight {
  -webkit-mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160' viewBox='0 0 160 160'%3E%3Ccircle cx='28' cy='34' r='1.6' fill='black' opacity='0.85'/%3E%3Ccircle cx='120' cy='24' r='1.2' fill='black' opacity='0.65'/%3E%3Ccircle cx='80' cy='86' r='2' fill='black' opacity='0.9'/%3E%3Ccircle cx='140' cy='128' r='1.4' fill='black' opacity='0.7'/%3E%3Ccircle cx='44' cy='132' r='1.1' fill='black' opacity='0.6'/%3E%3C/svg%3E");
  mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160' viewBox='0 0 160 160'%3E%3Ccircle cx='28' cy='34' r='1.6' fill='black' opacity='0.85'/%3E%3Ccircle cx='120' cy='24' r='1.2' fill='black' opacity='0.65'/%3E%3Ccircle cx='80' cy='86' r='2' fill='black' opacity='0.9'/%3E%3Ccircle cx='140' cy='128' r='1.4' fill='black' opacity='0.7'/%3E%3Ccircle cx='44' cy='132' r='1.1' fill='black' opacity='0.6'/%3E%3C/svg%3E");
  -webkit-mask-size: 160px 160px;
  mask-size: 160px 160px;
}

.cb-texture--starlight.cb-texture--animated {
  animation: cb-tex-float 24s ease-in-out infinite;
}

.cb-texture--cyberDots {
  -webkit-mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24'%3E%3Ccircle cx='12' cy='12' r='1.6' fill='black'/%3E%3C/svg%3E");
  mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24'%3E%3Ccircle cx='12' cy='12' r='1.6' fill='black'/%3E%3C/svg%3E");
  -webkit-mask-size: 24px 24px;
  mask-size: 24px 24px;
}

.cb-texture--topography {
  -webkit-mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='240' height='120' viewBox='0 0 240 120'%3E%3Cpath d='M0 40 Q 60 10 120 40 T 240 40' fill='none' stroke='black' stroke-width='1.5'/%3E%3Cpath d='M0 80 Q 60 110 120 80 T 240 80' fill='none' stroke='black' stroke-width='1.2' opacity='0.65'/%3E%3C/svg%3E");
  mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='240' height='120' viewBox='0 0 240 120'%3E%3Cpath d='M0 40 Q 60 10 120 40 T 240 40' fill='none' stroke='black' stroke-width='1.5'/%3E%3Cpath d='M0 80 Q 60 110 120 80 T 240 80' fill='none' stroke='black' stroke-width='1.2' opacity='0.65'/%3E%3C/svg%3E");
  -webkit-mask-size: 240px 120px;
  mask-size: 240px 120px;
}

.cb-texture--topography.cb-texture--animated {
  animation: cb-tex-topo 32s linear infinite;
}

.cb-texture--geometric {
  -webkit-mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160' viewBox='0 0 160 160'%3E%3Cpolygon points='80,10 150,80 80,150 10,80' fill='none' stroke='black' stroke-width='1.5' opacity='0.85'/%3E%3Ccircle cx='80' cy='80' r='24' fill='black' opacity='0.35'/%3E%3C/svg%3E");
  mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='160' height='160' viewBox='0 0 160 160'%3E%3Cpolygon points='80,10 150,80 80,150 10,80' fill='none' stroke='black' stroke-width='1.5' opacity='0.85'/%3E%3Ccircle cx='80' cy='80' r='24' fill='black' opacity='0.35'/%3E%3C/svg%3E");
  -webkit-mask-size: 160px 160px;
  mask-size: 160px 160px;
}

.cb-texture--sakura {
  -webkit-mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='180' height='180' viewBox='0 0 180 180'%3E%3Cg transform='translate(35, 30) rotate(25)'%3E%3Cpath d='M0 0 C-5 -8 -8 -16 -3 -22 C-1 -24 0 -22.5 0 -21 C0 -22.5 1 -24 3 -22 C8 -16 5 -8 0 0Z' fill='black' opacity='0.85'/%3E%3C/g%3E%3Cg transform='translate(130, 50) rotate(-40) scale(0.75)'%3E%3Cpath d='M0 0 C-5 -8 -8 -16 -3 -22 C-1 -24 0 -22.5 0 -21 C0 -22.5 1 -24 3 -22 C8 -16 5 -8 0 0Z' fill='black' opacity='0.7'/%3E%3C/g%3E%3Cg transform='translate(85, 120) rotate(70) scale(0.9)'%3E%3Cpath d='M0 0 C-5 -8 -8 -16 -3 -22 C-1 -24 0 -22.5 0 -21 C0 -22.5 1 -24 3 -22 C8 -16 5 -8 0 0Z' fill='black' opacity='0.9'/%3E%3C/g%3E%3C/svg%3E");
  mask-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='180' height='180' viewBox='0 0 180 180'%3E%3Cg transform='translate(35, 30) rotate(25)'%3E%3Cpath d='M0 0 C-5 -8 -8 -16 -3 -22 C-1 -24 0 -22.5 0 -21 C0 -22.5 1 -24 3 -22 C8 -16 5 -8 0 0Z' fill='black' opacity='0.85'/%3E%3C/g%3E%3Cg transform='translate(130, 50) rotate(-40) scale(0.75)'%3E%3Cpath d='M0 0 C-5 -8 -8 -16 -3 -22 C-1 -24 0 -22.5 0 -21 C0 -22.5 1 -24 3 -22 C8 -16 5 -8 0 0Z' fill='black' opacity='0.7'/%3E%3C/g%3E%3Cg transform='translate(85, 120) rotate(70) scale(0.9)'%3E%3Cpath d='M0 0 C-5 -8 -8 -16 -3 -22 C-1 -24 0 -22.5 0 -21 C0 -22.5 1 -24 3 -22 C8 -16 5 -8 0 0Z' fill='black' opacity='0.9'/%3E%3C/g%3E%3C/svg%3E");
  -webkit-mask-size: 180px 180px;
  mask-size: 180px 180px;
}

.cb-texture--sakura.cb-texture--animated {
  animation: cb-tex-sakura 28s linear infinite;
}

@keyframes cb-tex-float {
  0%, 100% {
    -webkit-mask-position: 0px 0px;
    mask-position: 0px 0px;
  }
  50% {
    -webkit-mask-position: 14px -18px;
    mask-position: 14px -18px;
  }
}

@keyframes cb-tex-topo {
  from {
    -webkit-mask-position: 0px 0px;
    mask-position: 0px 0px;
  }
  to {
    -webkit-mask-position: 240px 0px;
    mask-position: 240px 0px;
  }
}

@keyframes cb-tex-sakura {
  from {
    -webkit-mask-position: 0px 0px;
    mask-position: 0px 0px;
  }
  to {
    -webkit-mask-position: 180px 180px;
    mask-position: 180px 180px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .cb-texture-canvas {
    animation: none !important;
  }
}
</style>

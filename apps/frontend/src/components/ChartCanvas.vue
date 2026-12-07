<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import {
  Chart,
  type ChartConfiguration,
  type ChartData,
  type ChartOptions,
  registerables,
} from "chart.js";

Chart.register(...registerables);

const props = withDefaults(
  defineProps<{
    type?: ChartConfiguration["type"];
    data: ChartData;
    options?: ChartOptions;
  }>(),
  { type: "line", options: () => ({}) },
);

const canvas = ref<HTMLCanvasElement>();
let instance: Chart | null = null;

function render() {
  if (!canvas.value) return;
  instance?.destroy();
  instance = new Chart(canvas.value, {
    type: props.type,
    data: props.data,
    options: props.options,
  });
}

onMounted(render);
watch(() => [props.type, props.data, props.options], render, { deep: true });
onBeforeUnmount(() => {
  instance?.destroy();
  instance = null;
});
</script>

<template>
  <div class="chart-wrap">
    <canvas ref="canvas" />
  </div>
</template>

<style scoped>
.chart-wrap {
  position: relative;
  width: 100%;
  height: 100%;
  min-height: 9rem;
}
</style>

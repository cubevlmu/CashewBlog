<script setup lang="ts">
import {
  confirmState,
  handleConfirmAccept,
  handleConfirmHide,
  handleConfirmReject,
} from "./confirm";
</script>

<template>
  <v-dialog
    :model-value="confirmState.visible"
    max-width="440"
    persistent
    @update:model-value="!$event && handleConfirmHide()"
  >
    <v-card>
      <v-card-title class="text-h6 pt-5 px-6">{{ confirmState.header }}</v-card-title>
      <v-card-text class="px-6 py-3 text-body-2">{{ confirmState.message }}</v-card-text>
      <v-card-actions class="px-6 pb-5 pt-2">
        <v-spacer />
        <v-btn
          variant="text"
          color="secondary"
          :disabled="confirmState.busy"
          @click="handleConfirmReject"
        >
          {{ confirmState.rejectLabel }}
        </v-btn>
        <v-btn
          :color="confirmState.danger ? 'error' : 'primary'"
          variant="flat"
          :loading="confirmState.busy"
          @click="handleConfirmAccept"
        >
          {{ confirmState.acceptLabel }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

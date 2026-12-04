<script lang="ts" setup>
/**
 * Kotak input scanner barcode (keyboard wedge).
 * Perangkat PDA mengirim kode + Enter; komponen ini meneruskan nilai ke parent
 * lewat event `scan` lalu mengosongkan input dan fokus kembali.
 */
import { nextTick, onActivated, onMounted, ref } from 'vue';

import { IconifyIcon } from '@vben/icons';

const props = withDefaults(
  defineProps<{
    autofocus?: boolean;
    buttonText?: string;
    disabled?: boolean;
    modelValue: string;
    placeholder?: string;
  }>(),
  {
    autofocus: true,
    buttonText: 'Scan',
    disabled: false,
    placeholder: 'Scan barcode / ketik kode lalu Enter',
  },
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
  scan: [value: string];
}>();

const inputRef = ref<any>(null);

function focus() {
  nextTick(() => {
    try {
      inputRef.value?.focus?.();
    } catch {
      // Abaikan bila komponen belum siap.
    }
  });
}

function submit() {
  if (props.disabled) return;
  const value = String(props.modelValue ?? '').trim();
  if (!value) return;
  emit('scan', value);
  focus();
}

function onInput(value: string) {
  emit('update:modelValue', value);
}

onMounted(() => {
  if (props.autofocus) focus();
});

onActivated(() => {
  if (props.autofocus) focus();
});

defineExpose({ focus });
</script>

<template>
  <div class="pda-scan">
    <a-input
      ref="inputRef"
      :disabled="disabled"
      :placeholder="placeholder"
      :value="modelValue"
      allow-clear
      class="pda-scan-input"
      size="large"
      @keydown.enter.prevent="submit"
      @update:value="onInput"
    >
      <template #prefix>
        <IconifyIcon class="pda-scan-icon" icon="lucide:scan-barcode" />
      </template>
    </a-input>
    <a-button
      :disabled="disabled"
      class="pda-scan-btn"
      size="large"
      type="primary"
      @click="submit"
    >
      {{ buttonText }}
    </a-button>
  </div>
</template>

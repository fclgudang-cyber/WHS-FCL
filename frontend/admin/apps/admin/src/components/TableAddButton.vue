<script lang="ts" setup>
import { LucidePlus } from '@vben/icons';

/**
 * Table toolbar "Add" button (paired with TableExportButton).
 * Icon↔text spacing and vertical centering are handled globally by the .ant-btn flex base
 * (framework/styles/antd/index.css); here we only keep toolbar spacing and no-wrap;
 * default text ui.button.add with a plus icon; attributes like @click and disabled are passed through to the inner
 * a-button; `text` supplies the final label (translation is the caller's responsibility).
 */
defineProps<{ text?: string }>();
</script>

<template>
  <a-button type="primary" ghost class="mr-2 whitespace-nowrap">
    <template #icon>
      <LucidePlus />
    </template>
    {{ text ?? $t('ui.button.add') }}
  </a-button>
</template>

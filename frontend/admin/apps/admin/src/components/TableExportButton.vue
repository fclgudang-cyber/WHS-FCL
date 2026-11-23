<script lang="ts" setup>
import { ref } from 'vue';

import { $t } from '@vben/locales';

import { message } from 'ant-design-vue';

import { downloadTableFile, type TableExportFormat } from '#/utils/csv';

/**
 * Table export button (CSV / Excel dropdown): built-in pagination aggregation (default cap of 10,000 rows),
 * generates a file from the column definitions (title/field) and triggers the download.
 * fetcher contract: (page, pageSize) => Promise<{ items, total }>;
 * the page side assembles the PaginationQuery in a one-line arrow function (include formValues in the closure if needed).
 */
const props = withDefaults(
  defineProps<{
    columns?: any[];
    fetcher: (
      page: number,
      pageSize: number,
    ) => Promise<{ items?: any[]; total?: number }>;
    filename?: string;
    maxRows?: number;
  }>(),
  { filename: 'export', maxRows: 10_000 },
);

const emit = defineEmits<{
  exported: [count: number];
}>();

const exporting = ref(false);

function exportColumns() {
  return (props.columns || [])
    .filter((c) => c.field && c.title)
    .map((c) => ({ title: c.title as string, key: c.field as string }));
}

async function handleMenuClick(info: { key: string | number }) {
  const format = String(info.key) as TableExportFormat;
  if (format !== 'csv' && format !== 'xlsx') return;

  const cols = exportColumns();
  if (cols.length === 0) {
    message.error($t('ui.export.noColumns'));
    return;
  }

  exporting.value = true;
  try {
    const rows: any[] = [];
    const pageSize = 1000;
    for (let p = 1; rows.length < props.maxRows; p++) {
      const resp = await props.fetcher(p, pageSize);
      const items = resp.items ?? [];
      rows.push(...items);
      if (items.length < pageSize) break;
    }
    const sliced = rows.slice(0, props.maxRows);
    await downloadTableFile(
      format,
      `${props.filename}-${Date.now()}`,
      cols,
      sliced,
    );
    message.success($t('ui.export.success', { count: sliced.length }));
    emit('exported', sliced.length);
  } catch (err: any) {
    message.error(`${$t('ui.export.failed')}：${err?.message ?? ''}`);
  } finally {
    exporting.value = false;
  }
}
</script>

<template>
  <a-dropdown>
    <a-button class="mr-2" :loading="exporting">
      {{ $t('ui.button.exportAll') }}
    </a-button>
    <template #overlay>
      <a-menu @click="handleMenuClick">
        <a-menu-item key="csv">{{ $t('ui.export.csv') }}</a-menu-item>
        <a-menu-item key="xlsx">{{ $t('ui.export.xlsx') }}</a-menu-item>
      </a-menu>
    </template>
  </a-dropdown>
</template>

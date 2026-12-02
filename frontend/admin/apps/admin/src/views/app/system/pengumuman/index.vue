<script lang="ts" setup>
/** Pengumuman — kelola teks berjalan (marquee) yang tampil di aplikasi. */
import { Page } from '@vben/common-ui';

import FclCrud from '#/components/warehouse/warehouse-crud.vue';

const columns: any[] = [
  { key: 'text', title: 'Pengumuman', ellipsis: true },
  { key: 'aktif', title: 'Aktif', width: 90 },
  { key: 'mulai', title: 'Mulai', width: 160 },
  { key: 'selesai', title: 'Selesai', width: 160 },
];
const fields: any[] = [
  { name: 'text', label: 'Teks Pengumuman (berjalan)', type: 'textarea', required: true },
  { name: 'aktif', label: 'Aktif', type: 'select', options: ['Ya', 'Tidak'] },
  { name: 'mulai', label: 'Mulai (YYYY-MM-DD HH:mm)', type: 'input', placeholder: '2026-12-02 07:00' },
  { name: 'selesai', label: 'Selesai (YYYY-MM-DD HH:mm)', type: 'input', placeholder: '2026-12-07 11:30' },
];
</script>

<template>
  <Page auto-content-height>
    <FclCrud
      embedded
      title="Pengumuman Text Berjalan"
      table="pengumuman"
      :columns="columns"
      :fields="fields"
      :search-keys="['text']"
      search-placeholder="Cari pengumuman..."
      csv-name="pengumuman.csv"
      form-title-create="Tambah Pengumuman"
      form-title-edit="Edit Pengumuman"
    />
  </Page>
</template>

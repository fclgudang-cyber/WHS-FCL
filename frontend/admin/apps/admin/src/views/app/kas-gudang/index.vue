<script lang="ts" setup>
import KasTransaksi from '#/components/warehouse/kas-transaksi.vue';

const tipeOptions = [
  { label: 'Masuk', value: 'IN' },
  { label: 'Keluar', value: 'OUT' },
];
</script>

<template>
  <KasTransaksi
    title="Kas Gudang"
    table="kasgudang"
    :tipe-options="tipeOptions"
    default-tipe="OUT"
    has-bukti
    keterangan-placeholder="Contoh: Forklift, uang bensin..."
  />
</template>

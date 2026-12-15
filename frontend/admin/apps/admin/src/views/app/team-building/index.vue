<script lang="ts" setup>
import KasTransaksi from '#/components/warehouse/kas-transaksi.vue';

const tipeOptions = [
  { label: 'Pemasukan', value: 'Pemasukan' },
  { label: 'Pengeluaran', value: 'Pengeluaran' },
];
</script>

<template>
  <KasTransaksi
    title="Team Building"
    table="teambuilding"
    :tipe-options="tipeOptions"
    default-tipe="Pengeluaran"
    keterangan-placeholder="Keperluan dana"
  />
</template>

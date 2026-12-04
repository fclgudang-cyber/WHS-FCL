<script lang="ts" setup>
/**
 * Layout khusus Mode PDA / handheld.
 * Tanpa sidebar, tab admin, atau padding desktop — halaman mengisi seluruh layar
 * supaya nyaman dipakai di perangkat genggam dengan scanner barcode.
 */
</script>

<template>
  <div class="pda-layout-root">
    <RouterView />
  </div>
</template>

<style>
.pda-layout-root {
  min-height: 100vh;
  background: #eef2f7;
}
</style>

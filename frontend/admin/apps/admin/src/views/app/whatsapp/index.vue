<script lang="ts" setup>
/**
 * WhatsApp Gateway (OpenWA hosted API) — pengaturan koneksi & tes kirim.
 * Dipakai untuk notifikasi transaksi Petty Cash baru.
 */
import { onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';

import { message } from 'ant-design-vue';

import {
  defaultWaGatewayConfig,
  loadWaGatewayConfig,
  saveWaGatewayConfig,
  sendWaMessage,
  type WaGatewayConfig,
} from '#/utils/wa-gateway';

const form = reactive<WaGatewayConfig>({ ...defaultWaGatewayConfig });
const testText = ref('Tes koneksi WhatsApp Gateway dari FCL Warehouse.');
const sending = ref(false);

onMounted(() => {
  Object.assign(form, loadWaGatewayConfig());
});

function simpan() {
  saveWaGatewayConfig({ ...form });
  message.success('Pengaturan WhatsApp Gateway disimpan');
}

async function tesKirim() {
  if (!form.endpoint.trim() || !form.token.trim() || !form.phone.trim()) {
    message.warning('Isi Endpoint, Token, dan Nomor tujuan terlebih dahulu');
    return;
  }
  // Simpan dulu agar sendWaMessage membaca konfigurasi terbaru.
  saveWaGatewayConfig({ ...form, enabled: true });
  sending.value = true;
  try {
    await sendWaMessage(testText.value || 'Tes WhatsApp Gateway FCL Warehouse');
    message.success('Tes berhasil dikirim ke WhatsApp');
  } catch (err: any) {
    message.error(`Tes gagal: ${err?.message || 'unknown error'}`);
  } finally {
    sending.value = false;
  }
}

const contohPayload = `POST {endpoint}
Header: {tokenHeader}: {tokenPrefix}{token}
Body: {
  "{phoneField}": "{phone}",
  "{messageField}": "Pesan notifikasi ..."
}`;
</script>

<template>
  <Page auto-content-height>
    <div class="wa-root">
      <div class="wa-card">
        <div class="wa-head">
          <div>
            <div class="wa-title">WhatsApp Gateway — OpenWA</div>
            <div class="wa-sub">Notifikasi otomatis saat transaksi Petty Cash baru ditambahkan.</div>
          </div>
          <span class="wa-badge">ACCESS CONTROL</span>
        </div>

        <div class="wa-grid">
          <label class="wa-field wa-span-2">
            <span>Aktifkan notifikasi</span>
            <input v-model="form.enabled" type="checkbox" class="wa-check" />
          </label>

          <label class="wa-field wa-span-2">
            <span>Endpoint API OpenWA</span>
            <input v-model="form.endpoint" class="wa-input" placeholder="https://api.openwa.../send" />
          </label>

          <label class="wa-field">
            <span>API Token</span>
            <input v-model="form.token" type="password" class="wa-input" placeholder="Token OpenWA" />
          </label>

          <label class="wa-field">
            <span>Nomor tujuan</span>
            <input v-model="form.phone" class="wa-input" placeholder="628xxxxxxxxxx" />
          </label>

          <label class="wa-field">
            <span>Nama header token</span>
            <input v-model="form.tokenHeader" class="wa-input" placeholder="Authorization" />
          </label>

          <label class="wa-field">
            <span>Prefix token</span>
            <input v-model="form.tokenPrefix" class="wa-input" placeholder="Bearer " />
          </label>

          <label class="wa-field">
            <span>Field nomor di body</span>
            <input v-model="form.phoneField" class="wa-input" placeholder="to" />
          </label>

          <label class="wa-field">
            <span>Field pesan di body</span>
            <input v-model="form.messageField" class="wa-input" placeholder="message" />
          </label>
        </div>

        <div class="wa-actions">
          <a-button type="primary" @click="simpan">Simpan Pengaturan</a-button>
        </div>
      </div>

      <div class="wa-card">
        <div class="wa-title">Tes Koneksi</div>
        <div class="wa-test-row">
          <input v-model="testText" class="wa-input" placeholder="Isi pesan tes..." />
          <a-button :loading="sending" @click="tesKirim">Tes Kirim</a-button>
        </div>
        <pre class="wa-code">{{ contohPayload }}</pre>
        <div class="wa-hint">
          Format default di atas cocok untuk sebagian besar gateway (OpenWA). Jika OpenWA Anda
          memakai nama field/header lain, ubah field di atas sesuai dokumentasi OpenWA Anda.
          Token tidak dikirim ke server aplikasi — hanya dipakai browser saat mengirim pesan.
        </div>
      </div>
    </div>
  </Page>
</template>

<style scoped>
.wa-root { display: flex; flex-direction: column; gap: 12px; padding: 12px; }
.wa-card { border: 1px solid hsl(var(--border)); border-radius: 10px; padding: 14px; background: hsl(var(--card)); }
.wa-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; margin-bottom: 14px; }
.wa-title { font-size: 16px; font-weight: 800; }
.wa-sub { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 3px; }
.wa-badge { font-size: 9px; font-weight: 800; padding: 3px 8px; border-radius: 999px; background: hsl(var(--primary) / 0.12); color: hsl(var(--primary)); }
.wa-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; }
.wa-span-2 { grid-column: span 2; }
.wa-field { display: flex; flex-direction: column; gap: 4px; font-size: 11px; font-weight: 700; color: hsl(var(--muted-foreground)); }
.wa-input { height: 32px; padding: 4px 9px; border-radius: 6px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; outline: none; }
.wa-input:focus { border-color: hsl(var(--primary)); }
.wa-check { width: 16px; height: 16px; accent-color: hsl(var(--primary)); }
.wa-actions { display: flex; justify-content: flex-end; margin-top: 12px; }
.wa-test-row { display: flex; gap: 8px; margin: 10px 0; }
.wa-test-row .wa-input { flex: 1; }
.wa-code { margin: 0; padding: 10px; border-radius: 6px; background: hsl(var(--muted)); font-size: 11px; white-space: pre-wrap; }
.wa-hint { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 8px; }
@media (max-width: 900px) {
  .wa-grid { grid-template-columns: 1fr 1fr; }
}
</style>

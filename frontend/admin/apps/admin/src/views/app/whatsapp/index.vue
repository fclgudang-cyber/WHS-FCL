<script lang="ts" setup>
/**
 * WhatsApp Gateway (GoWA hosted API) — daftar koneksi, popup pengisian
 * konfigurasi, dan tes kirim. Dipakai untuk notifikasi Petty Cash.
 */
import { onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { IconifyIcon, LucidePencil, LucidePlus, LucideTrash2 } from '@vben/icons';

import { message } from 'ant-design-vue';

import {
  fetchWaGroups,
  loadWaGateways,
  newWaGateway,
  saveWaGateways,
  sendWaGatewayTest,
  type WaGatewayConfig,
} from '#/utils/wa-gateway';

const list = ref<WaGatewayConfig[]>([]);
const modalOpen = ref(false);
const editingId = ref<string | null>(null);
const form = reactive<WaGatewayConfig>(newWaGateway());
const testText = ref('Tes koneksi WhatsApp Gateway dari FCL Warehouse.');
const testingId = ref<string | null>(null);
const groups = ref<Array<{ id: string; name: string }>>([]);
const loadingGroups = ref(false);

onMounted(async () => {
  list.value = await loadWaGateways();
});

function openTambah() {
  editingId.value = null;
  Object.assign(form, newWaGateway(list.value.length + 1));
  groups.value = [];
  modalOpen.value = true;
}

function openEdit(row: WaGatewayConfig) {
  editingId.value = row.id;
  Object.assign(form, row);
  groups.value = [];
  if (row.targetType === 'group' && row.endpoint && row.token) void ambilGroup();
  modalOpen.value = true;
}

async function ambilGroup() {
  loadingGroups.value = true;
  try {
    groups.value = await fetchWaGroups(form);
    if (!groups.value.length) message.warning('Tidak ada group yang ditemukan');
    else message.success(`Dapat ${groups.value.length} group`);
  } catch (err: any) {
    message.error(`Gagal mengambil group: ${err?.message || 'unknown error'}`);
  } finally {
    loadingGroups.value = false;
  }
}

function filterGroup(input: string, option: any): boolean {
  const q = String(input ?? '').toLowerCase();
  const text = `${option?.label ?? ''} ${option?.value ?? ''}`.toLowerCase();
  return text.includes(q);
}

async function simpan() {
  if (!form.nama.trim()) { message.warning('Nama gateway wajib diisi'); return; }
  if (!form.endpoint.trim() || !form.token.trim() || !form.phone.trim()) {
    message.warning('Endpoint, APP_BASIC_AUTH, dan Nomor tujuan wajib diisi');
    return;
  }
  if (form.authType === 'basic' && !form.deviceId.trim()) {
    message.warning('Device ID wajib diisi untuk GOWA (X-Device-Id)');
    return;
  }
  if (form.targetType === 'group' && !form.phone.trim().endsWith('@g.us')) {
    message.warning('Pilih group dari daftar (JID harus berakhir @g.us)');
    return;
  }
  const item: WaGatewayConfig = { ...form };
  if (editingId.value) {
    list.value = list.value.map((r) => (r.id === editingId.value ? item : r));
  } else {
    list.value = [...list.value, item];
  }
  await saveWaGateways(list.value);
  modalOpen.value = false;
  message.success('WhatsApp Gateway disimpan');
}

async function hapus(row: WaGatewayConfig) {
  list.value = list.value.filter((r) => r.id !== row.id);
  await saveWaGateways(list.value);
  message.success('WhatsApp Gateway dihapus');
}

async function toggle(row: WaGatewayConfig) {
  row.enabled = !row.enabled;
  await saveWaGateways(list.value);
}

async function tes(row: WaGatewayConfig) {
  testingId.value = row.id;
  try {
    await sendWaGatewayTest(row, testText.value || 'Tes WhatsApp Gateway FCL Warehouse');
    message.success(`Tes berhasil dikirim lewat ${row.nama}`);
  } catch (err: any) {
    message.error(`Tes gagal: ${err?.message || 'unknown error'}`);
  } finally {
    testingId.value = null;
  }
}

const contohPayload = `POST https://wa.fcl-whs.web.id/send/message
Authorization: Basic base64(APP_BASIC_AUTH)
X-Device-Id: <ID perangkat di halaman Devices>
Content-Type: application/json

{
  "phone": "628xxxxxxxxxx",
  "message": "Pesan notifikasi ..."
}`;
</script>

<template>
  <Page auto-content-height>
    <div class="wa-root">
      <div class="wa-card">
        <div class="wa-head">
          <div>
            <div class="wa-title">Daftar WhatsApp Gateway</div>
            <div class="wa-sub">Koneksi GoWA untuk notifikasi transaksi Petty Cash.</div>
          </div>
          <a-button type="primary" @click="openTambah"><LucidePlus :size="13" /> Tambah WhatsApp Gateway</a-button>
        </div>

        <div class="wa-test-row">
          <input v-model="testText" class="wa-input" placeholder="Isi pesan untuk tes kirim..." />
        </div>

        <div class="wa-table">
          <div class="wa-row wa-row-head">
            <span>NAMA</span><span>ENDPOINT</span><span>NOMOR</span><span>STATUS</span><span>AKSI</span>
          </div>
          <div v-for="row in list" :key="row.id" class="wa-row">
            <span class="wa-name">{{ row.nama }}</span>
            <span class="wa-mono">{{ row.endpoint || '-' }}</span>
            <span class="wa-mono">{{ row.phone || '-' }}</span>
            <span class="wa-status">
              <IconifyIcon
                :icon="row.enabled ? 'lucide:wifi' : 'lucide:wifi-off'"
                :class="['wa-signal', row.enabled ? 'on' : 'off']"
              />
              <span @click="toggle(row)">{{ row.enabled ? 'AKTIF' : 'NONAKTIF' }}</span>
            </span>
            <span class="wa-actions">
              <a-button size="small" :loading="testingId === row.id" @click="tes(row)">Tes</a-button>
              <a-button size="small" @click="openEdit(row)"><LucidePencil :size="12" /></a-button>
              <a-button size="small" danger @click="hapus(row)"><LucideTrash2 :size="12" /></a-button>
            </span>
          </div>
          <div v-if="!list.length" class="wa-empty">Belum ada WhatsApp Gateway. Klik <b>Tambah WhatsApp Gateway</b>.</div>
        </div>
      </div>
    </div>

    <a-modal
      v-model:open="modalOpen"
      :title="editingId ? 'Edit Konfigurasi GoWA' : 'Tambah WhatsApp Gateway'"
      ok-text="Simpan"
      cancel-text="Batal"
      width="620px"
      @ok="simpan"
    >
      <div class="wa-grid">
        <label class="wa-field wa-span-2">
          <span>Nama gateway</span>
          <input v-model="form.nama" class="wa-input" placeholder="WhatsApp Gateway 1" />
        </label>
        <label class="wa-field wa-span-2">
          <span>Aktifkan notifikasi</span>
          <input v-model="form.enabled" type="checkbox" class="wa-check" />
        </label>
        <label class="wa-field wa-span-2">
          <span>Endpoint API GoWA</span>
          <input v-model="form.endpoint" class="wa-input" placeholder="https://wa.fcl-whs.web.id/send/message" />
        </label>
        <label class="wa-field">
          <span>Tipe autentikasi</span>
          <select v-model="form.authType" class="wa-input">
            <option value="basic">Basic Auth (GOWA)</option>
            <option value="bearer">Bearer Token</option>
          </select>
        </label>
        <label class="wa-field">
          <span>APP_BASIC_AUTH / Token</span>
          <input v-model="form.token" type="password" class="wa-input" placeholder="username:password" />
        </label>
        <label class="wa-field">
          <span>Tipe tujuan</span>
          <select v-model="form.targetType" class="wa-input">
            <option value="personal">Nomor perorangan</option>
            <option value="group">Group WhatsApp</option>
          </select>
        </label>
        <label class="wa-field">
          <span>Device ID (X-Device-Id)</span>
          <input v-model="form.deviceId" class="wa-input" placeholder="ID perangkat di halaman Devices" />
        </label>
        <label v-if="form.targetType === 'personal'" class="wa-field wa-span-2">
          <span>Nomor tujuan</span>
          <input v-model="form.phone" class="wa-input" placeholder="628xxxxxxxxxx" />
        </label>
        <label v-else class="wa-field wa-span-2">
          <span>Pilih group WhatsApp</span>
          <div class="wa-group-row">
            <a-select
              v-model:value="form.phone"
              class="wa-input"
              show-search
              allow-clear
              placeholder="— pilih group (bisa diketik cari) —"
              :filter-option="filterGroup"
            >
              <a-select-option v-for="g in groups" :key="g.id" :value="g.id" :label="`${g.name} (${g.id})`">
                {{ g.name }} ({{ g.id }})
              </a-select-option>
            </a-select>
            <a-button :loading="loadingGroups" @click="ambilGroup">Ambil Group</a-button>
          </div>
        </label>
        <label class="wa-field wa-span-2">
          <span>Petty Cash — di kirim ke group mana</span>
          <a-select v-model:value="form.pettyCashGroup" class="wa-input" show-search allow-clear placeholder="— pilih group (bisa diketik cari) —" :filter-option="filterGroup">
            <a-select-option v-for="g in groups" :key="g.id" :value="g.id" :label="`${g.name} (${g.id})`">{{ g.name }} ({{ g.id }})</a-select-option>
          </a-select>
        </label>
        <label class="wa-field wa-span-2">
          <span>Stock Opname — di kirim ke group mana</span>
          <a-select v-model:value="form.stockOpnameGroup" class="wa-input" show-search allow-clear placeholder="— pilih group (bisa diketik cari) —" :filter-option="filterGroup">
            <a-select-option v-for="g in groups" :key="g.id" :value="g.id" :label="`${g.name} (${g.id})`">{{ g.name }} ({{ g.id }})</a-select-option>
          </a-select>
        </label>
        <label class="wa-field wa-span-2">
          <span>Asset Warehouse — di kirim ke group mana</span>
          <a-select v-model:value="form.assetWarehouseGroup" class="wa-input" show-search allow-clear placeholder="— pilih group (bisa diketik cari) —" :filter-option="filterGroup">
            <a-select-option v-for="g in groups" :key="g.id" :value="g.id" :label="`${g.name} (${g.id})`">{{ g.name }} ({{ g.id }})</a-select-option>
          </a-select>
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
      <pre class="wa-code">{{ contohPayload }}</pre>
      <div class="wa-hint">
        Untuk group, pilih **Group WhatsApp** lalu klik **Ambil Group** — nomor tujuan akan diisi JID group
        (berakhir `@g.us`). Token hanya disimpan di browser.
      </div>
    </a-modal>
  </Page>
</template>

<style scoped>
.wa-root { display: flex; flex-direction: column; gap: 12px; padding: 12px; }
.wa-card { border: 1px solid hsl(var(--border)); border-radius: 10px; padding: 14px; background: hsl(var(--card)); }
.wa-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; margin-bottom: 12px; }
.wa-title { font-size: 16px; font-weight: 800; }
.wa-sub { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 3px; }
.wa-test-row { display: flex; margin-bottom: 10px; }
.wa-test-row .wa-input { flex: 1; }
.wa-table { border: 1px solid hsl(var(--border)); border-radius: 8px; overflow-x: auto; }
.wa-row { display: grid; grid-template-columns: 1.2fr 2fr 1fr 0.9fr 1.2fr; gap: 8px; padding: 8px 10px; font-size: 11px; align-items: center; min-width: 760px; }
.wa-row + .wa-row { border-top: 1px solid hsl(var(--border)); }
.wa-row-head { background: hsl(var(--muted)); font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); text-transform: uppercase; }
.wa-name { font-weight: 700; }
.wa-mono { font-family: monospace; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.wa-status { display: flex; align-items: center; gap: 6px; cursor: pointer; font-weight: 800; }
.wa-signal { width: 16px; height: 16px; }
.wa-signal.on { color: hsl(var(--success)); }
.wa-signal.off { color: hsl(var(--muted-foreground)); }
.wa-actions { display: flex; gap: 5px; }
.wa-empty { padding: 22px; text-align: center; color: hsl(var(--muted-foreground)); font-size: 12px; }
.wa-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.wa-span-2 { grid-column: span 2; }
.wa-field { display: flex; flex-direction: column; gap: 4px; font-size: 11px; font-weight: 700; color: hsl(var(--muted-foreground)); }
.wa-input { height: 32px; padding: 4px 9px; border-radius: 6px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; outline: none; }
.wa-input:focus { border-color: hsl(var(--primary)); }
.wa-check { width: 16px; height: 16px; accent-color: hsl(var(--primary)); }
.wa-group-row { display: flex; gap: 8px; }
.wa-group-row select { flex: 1; }
.wa-code { margin: 12px 0 0; padding: 10px; border-radius: 6px; background: hsl(var(--muted)); font-size: 11px; white-space: pre-wrap; }
.wa-hint { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 6px; }
</style>

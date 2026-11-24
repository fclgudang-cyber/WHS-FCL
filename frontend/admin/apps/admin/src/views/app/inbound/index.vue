<script lang="ts" setup>
/**
 * Inbound (Barang Masuk) — Buat Inbound:
 * 1. Klik + Buat Inbound
 * 2. Tambah SKU (SKU, Nama Barang, Batch, Exp Date, Qty)
 * 3. Klik Selesai -> surat jalan masuk tersimpan & stok masuk ke LOKASI INBOUND
 */
import { ref } from 'vue';

import { Page } from '@vben/common-ui';
import { LucidePlus, LucideTrash2 } from '@vben/icons';

import { message, notification } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclInsert, fclPatch, fclQuery } from '#/api/warehouse';
import FclHeaderDetail from '#/components/warehouse/warehouse-header-detail.vue';

const LOKASI_INBOUND_DEFAULT = 'INBOUND';

interface ItemRow {
  key: string;
  sku: string;
  nama: string;
  batch: string;
  expDate: string;
  qty: number | undefined;
  satuan: string;
}

function num(v: unknown): number {
  const n = Number(v);
  return Number.isFinite(n) ? n : 0;
}

const creating = ref(false);
const saving = ref(false);
const noSJ = ref('');
const tanggal = ref(dayjs().format('YYYY-MM-DD'));
const supplier = ref('');
const keterangan = ref('');
const lokasiInbound = ref(LOKASI_INBOUND_DEFAULT);
const items = ref<ItemRow[]>([]);

function newItem(): ItemRow {
  return {
    key: `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
    sku: '', nama: '', batch: '', expDate: '', qty: undefined, satuan: 'pcs',
  };
}

function bukaForm() {
  noSJ.value = `SJ-${dayjs().format('YYYYMMDD')}-${Math.random().toString(36).slice(2, 6).toUpperCase()}`;
  tanggal.value = dayjs().format('YYYY-MM-DD');
  supplier.value = '';
  keterangan.value = '';
  lokasiInbound.value = LOKASI_INBOUND_DEFAULT;
  items.value = [newItem()];
  creating.value = true;
}

// ── Selesai: simpan inbound + masukkan stok ke lokasi inbound ────────────────
async function selesai() {
  const valid = items.value.filter((i) => i.sku.trim() && num(i.qty) > 0);
  if (!valid.length) { message.warning('Isi minimal satu SKU dengan Qty > 0'); return; }
  if (!noSJ.value.trim()) { message.warning('No. SJ wajib diisi'); return; }
  const lokasi = lokasiInbound.value.trim() || LOKASI_INBOUND_DEFAULT;

  saving.value = true;
  try {
    const sjId = `${Date.now()}`;
    const now = dayjs().format('YYYY-MM-DD HH:mm:ss');

    await fclInsert('suratjalanmasuk', [{
      id: sjId,
      tanggal: tanggal.value,
      noSJ: noSJ.value.trim(),
      supplier: supplier.value.trim() || '-',
      status: 'Diterima',
      keterangan: keterangan.value.trim(),
      createdAt: now,
    }]);

    await fclInsert('suratjalanmasukdetail', valid.map((i) => ({
      sjId,
      noSJ: noSJ.value.trim(),
      sku: i.sku.trim(),
      nama: i.nama.trim(),
      satuan: i.satuan.trim() || 'pcs',
      batch: i.batch.trim(),
      qty: String(num(i.qty)),
      expDate: i.expDate || '',
      lokasi,
      createdAt: now,
    })));

    let updated = 0;
    let dibuat = 0;
    for (const i of valid) {
      const rows = await fclQuery<any>('stock', {
        filters: [
          { col: 'sku', value: i.sku.trim() },
          { col: 'batch', value: i.batch.trim() },
          { col: 'lokasi', value: lokasi },
        ],
        limit: 1,
      });
      if (rows[0]) {
        await fclPatch('stock', rows[0].id, { stok: String(num(rows[0].stok) + num(i.qty)) });
        updated++;
      } else {
        await fclInsert('stock', [{
          sku: i.sku.trim(),
          nama: i.nama.trim(),
          satuan: i.satuan.trim() || 'pcs',
          batch: i.batch.trim(),
          expDate: i.expDate || '',
          lokasi,
          stok: String(num(i.qty)),
          stokAwal: num(i.qty),
          gudang: '',
          createdAt: now,
          createdBy: 'inbound',
        }]);
        dibuat++;
      }
    }

    notification.success({
      message: 'Inbound selesai',
      description: `${noSJ.value.trim()} · ${valid.length} SKU masuk ke ${lokasi} (${updated} stok diupdate, ${dibuat} dibuat)`,
    });
    creating.value = false;
  } catch (err: any) {
    notification.error({ message: 'Selesai Inbound', description: err?.message || 'Gagal menyimpan inbound' });
  } finally {
    saving.value = false;
  }
}

// ── Daftar inbound ──────────────────────────────────────────────────────────
const masterColumns: any[] = [
  { key: 'noSJ', title: 'No. SJ', width: 150 },
  { key: 'tanggal', title: 'Tanggal', width: 110, fmt: 'date' },
  { key: 'supplier', title: 'Supplier', width: 180, ellipsis: true },
  { key: 'status', title: 'Status', width: 120 },
  { key: 'keterangan', title: 'Keterangan', ellipsis: true },
];
const masterFields: any[] = [
  { name: 'tanggal', label: 'Tanggal', type: 'date', required: true },
  { name: 'noSJ', label: 'No. SJ', type: 'input', required: true, placeholder: 'SJ-2026-0001' },
  { name: 'supplier', label: 'Supplier', type: 'input', required: true },
  { name: 'status', label: 'Status', type: 'input', placeholder: 'Menunggu / Diterima' },
  { name: 'keterangan', label: 'Keterangan', type: 'textarea', rows: 2 },
];
const childColumns: any[] = [
  { key: 'sku', title: 'SKU', width: 130 },
  { key: 'nama', title: 'Nama', ellipsis: true },
  { key: 'qty', title: 'Qty', width: 80, align: 'right' },
  { key: 'satuan', title: 'Satuan', width: 80 },
  { key: 'batch', title: 'Batch', width: 120 },
  { key: 'expDate', title: 'Exp', width: 110, fmt: 'date' },
  { key: 'lokasi', title: 'Lokasi', width: 130 },
];
const childFields: any[] = [
  { name: 'sku', label: 'SKU', type: 'input', required: true },
  { name: 'nama', label: 'Nama Barang', type: 'input', required: true },
  { name: 'qty', label: 'Qty', type: 'number', required: true, min: 0 },
  { name: 'satuan', label: 'Satuan', type: 'input' },
  { name: 'batch', label: 'Batch', type: 'input' },
  { name: 'expDate', label: 'Exp Date', type: 'date' },
  { name: 'lokasi', label: 'Lokasi', type: 'input' },
];
</script>

<template>
  <Page auto-content-height>
    <div class="inb-page">
      <div class="inb-head">
        <div>
          <div class="inb-title">Inbound (Barang Masuk)</div>
          <div class="inb-sub">Buat inbound, isi SKU yang masuk, lalu klik Selesai — stok otomatis masuk ke lokasi inbound.</div>
        </div>
        <button class="inb-btn inb-btn-primary" @click="bukaForm"><LucidePlus :size="13" /> Buat Inbound</button>
      </div>

      <FclHeaderDetail
        title="Daftar Inbound"
        table="suratjalanmasuk"
        :columns="masterColumns"
        :fields="masterFields"
        :master-search-keys="['noSJ', 'supplier', 'keterangan']"
        search-placeholder="Cari no SJ / supplier..."
        csv-name="inbound.csv"
        create-label="+ Inbound Manual"
        parent-key="sjId"
        child-title="Barang Masuk"
        child-table="suratjalanmasukdetail"
        :child-columns="childColumns"
        :child-fields="childFields"
        child-csv-name="inbound-detail.csv"
        :child-extra="(m: any) => ({ noSJ: m.noSJ })"
      />

      <a-modal v-model:open="creating" title="Buat Inbound" :footer="null" width="900px" destroy-on-close>
        <div class="inb-form">
          <div class="inb-row">
            <label class="inb-field">No. SJ<input v-model="noSJ" class="inb-input" /></label>
            <label class="inb-field">Tanggal<input v-model="tanggal" type="date" class="inb-input" /></label>
            <label class="inb-field">Supplier<input v-model="supplier" class="inb-input" placeholder="Nama supplier" /></label>
            <label class="inb-field">Lokasi Inbound<input v-model="lokasiInbound" class="inb-input" placeholder="INBOUND" /></label>
          </div>
          <label class="inb-field">Keterangan<input v-model="keterangan" class="inb-input" placeholder="Opsional" /></label>
        </div>

        <div class="inb-toolbar">
          <div class="inb-section">Daftar SKU Masuk <b>({{ items.length }})</b></div>
          <button class="inb-btn inb-btn-ghost" @click="items.push(newItem())"><LucidePlus :size="12" /> Tambah SKU</button>
        </div>

        <div class="inb-table-wrap">
          <table class="inb-table">
            <thead>
              <tr>
                <th style="width:140px">SKU *</th>
                <th>Nama Barang *</th>
                <th style="width:130px">Batch</th>
                <th style="width:140px">Exp Date</th>
                <th style="width:90px">Qty *</th>
                <th style="width:90px">Satuan</th>
                <th style="width:36px"></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(it, ix) in items" :key="it.key">
                <td><input v-model="it.sku" class="inb-input" placeholder="SKU-001" /></td>
                <td><input v-model="it.nama" class="inb-input" placeholder="Nama barang" /></td>
                <td><input v-model="it.batch" class="inb-input" placeholder="BATCH-01" /></td>
                <td><input v-model="it.expDate" type="date" class="inb-input" /></td>
                <td><input v-model.number="it.qty" type="number" min="0" class="inb-input" /></td>
                <td><input v-model="it.satuan" class="inb-input" /></td>
                <td><button class="inb-icon" @click="items.splice(ix, 1)"><LucideTrash2 :size="12" /></button></td>
              </tr>
              <tr v-if="!items.length">
                <td colspan="7" class="inb-empty">Belum ada SKU. Klik <b>Tambah SKU</b>.</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="inb-footer">
          <div>Total: <b>{{ items.filter((i) => num(i.qty) > 0).length }} SKU / {{ items.reduce((s, i) => s + num(i.qty), 0) }} pcs</b> → {{ lokasiInbound || 'INBOUND' }}</div>
          <div class="inb-row">
            <button class="inb-btn inb-btn-ghost" @click="creating = false">Batal</button>
            <button class="inb-btn inb-btn-primary" :loading="saving" @click="selesai">Selesai</button>
          </div>
        </div>
      </a-modal>
    </div>
  </Page>
</template>

<style scoped>
.inb-page { display: flex; flex-direction: column; gap: 10px; padding: 12px; }
.inb-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.inb-title { font-size: 18px; font-weight: 800; }
.inb-sub { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 2px; }
.inb-form { display: flex; flex-direction: column; gap: 8px; }
.inb-row { display: flex; gap: 8px; flex-wrap: wrap; }
.inb-field { display: flex; flex-direction: column; gap: 4px; flex: 1; min-width: 140px; font-size: 11px; font-weight: 700; }
.inb-input { height: 32px; padding: 4px 8px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; width: 100%; }
.inb-toolbar { display: flex; align-items: center; justify-content: space-between; margin: 14px 0 6px; }
.inb-section { font-size: 12px; font-weight: 800; }
.inb-btn { height: 30px; padding: 0 12px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--muted)); color: hsl(var(--foreground)); font-size: 12px; font-weight: 700; cursor: pointer; }
.inb-btn-primary { background: hsl(var(--primary)); border-color: hsl(var(--primary)); color: hsl(var(--primary-foreground)); }
.inb-btn-ghost { background: transparent; }
.inb-table-wrap { max-height: 340px; overflow: auto; }
.inb-table { width: 100%; border-collapse: collapse; font-size: 11px; }
.inb-table th { position: sticky; top: 0; background: hsl(var(--muted)); text-align: left; padding: 7px 8px; font-size: 10px; font-weight: 800; }
.inb-table td { padding: 5px 6px; border-bottom: 1px solid hsl(var(--border)); }
.inb-icon { border: none; background: transparent; color: hsl(var(--destructive)); cursor: pointer; }
.inb-empty { text-align: center; color: hsl(var(--muted-foreground)); padding: 18px; }
.inb-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-top: 12px; padding-top: 10px; border-top: 1px solid hsl(var(--border)); font-size: 12px; }
</style>

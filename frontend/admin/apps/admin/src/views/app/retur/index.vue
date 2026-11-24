<script lang="ts" setup>
/**
 * Retur — Buat Return dengan alur scan:
 * 1. Scan / ketik No Resi atau No Order -> order & barangnya langsung muncul
 * 2. Scan barcode barang (atau pilih dari daftar) -> masuk ke daftar retur
 * 3. Input jumlah tiap barang
 * 4. Simpan -> retur tercatat & stok dikembalikan ke LOKASI AWAL (dari orderdetail)
 */
import { computed, onBeforeUnmount, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { LucidePlus, LucideTrash2 } from '@vben/icons';

import { message, notification } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclInsert, fclPatch, fclQuery } from '#/api/warehouse';
import FclHeaderDetail from '#/components/warehouse/warehouse-header-detail.vue';

interface OrderRow {
  id: string;
  noOrder?: string;
  noResi?: string;
  noresi?: string;
  tanggal?: string;
  pelanggan?: string;
  kategori?: string;
  status?: string;
}

interface ItemRow {
  id: string;
  orderId?: string;
  noOrder?: string;
  sku?: string;
  barcode?: string;
  nama?: string;
  satuan?: string;
  batch?: string;
  expDate?: string;
  lokasi?: string;
  qty?: string | number;
  returnQty?: number;
}

function num(v: unknown): number {
  const n = Number(v);
  return Number.isFinite(n) ? n : 0;
}
function norm(v: unknown): string {
  return String(v ?? '').trim().toLowerCase();
}

const creating = ref(false);
const modalTab = ref<'manual' | 'order'>('manual');
const listKey = ref(0);
const manualForm = ref({
  tanggal: dayjs().format('YYYY-MM-DD'), noRetur: '', sumber: '', alasan: '', keterangan: '',
});

function bukaReturn() {
  modalTab.value = 'manual';
  manualForm.value = {
    tanggal: dayjs().format('YYYY-MM-DD'),
    noRetur: `RT-${dayjs().format('YYYYMMDD')}-${Math.random().toString(36).slice(2, 6).toUpperCase()}`,
    sumber: '', alasan: '', keterangan: '',
  };
  creating.value = true;
}

async function simpanManual() {
  if (!manualForm.value.alasan.trim()) { message.warning('Alasan wajib diisi'); return; }
  saving.value = true;
  try {
    await fclInsert('retur', [{
      ...manualForm.value,
      noRetur: manualForm.value.noRetur.trim(),
      alasan: manualForm.value.alasan.trim(),
      createdAt: dayjs().format('YYYY-MM-DD HH:mm:ss'),
    }]);
    notification.success({
      message: 'Return Manual',
      description: 'Retur tersimpan. Tambahkan barang lewat tombol + pada baris daftar.',
    });
    creating.value = false;
    listKey.value++;
  } catch (err: any) {
    notification.error({ message: 'Return Manual', description: err?.message || 'Gagal menyimpan' });
  } finally {
    saving.value = false;
  }
}

const searchBusy = ref(false);
const saving = ref(false);
const orderTerm = ref('');
const foundOrders = ref<OrderRow[]>([]);
const order = ref<OrderRow | null>(null);
const items = ref<ItemRow[]>([]);
const alasan = ref('');
const keterangan = ref('');
const scanTarget = ref<'order' | 'item'>('order');
const itemScan = ref('');

const totalReturn = computed(() => items.value.reduce((s, i) => s + Math.max(0, num(i.returnQty)), 0));

// ── Kamera / barcode ────────────────────────────────────────────────────────
const videoRef = ref<HTMLVideoElement | null>(null);
const cameraStream = ref<MediaStream | null>(null);
let scanTimer: ReturnType<typeof setInterval> | null = null;

function stopCamera() {
  if (scanTimer) { clearInterval(scanTimer); scanTimer = null; }
  cameraStream.value?.getTracks().forEach((t) => t.stop());
  cameraStream.value = null;
}

async function startScan(target: 'order' | 'item') {
  stopCamera();
  scanTarget.value = target;
  try {
    cameraStream.value = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } });
    if (videoRef.value) {
      videoRef.value.srcObject = cameraStream.value;
      await videoRef.value.play();
    }
    const Detector = (window as any).BarcodeDetector;
    if (Detector && !scanTimer) {
      const detector = new Detector({ formats: ['code_128', 'code_39', 'ean_13', 'qr_code'] });
      scanTimer = setInterval(async () => {
        if (!videoRef.value || videoRef.value.readyState < 2) return;
        try {
          const found = await detector.detect(videoRef.value);
          if (!found.length) return;
          const code = String(found[0].rawValue ?? '').trim();
          if (!code) return;
          const targetNow = scanTarget.value;
          stopCamera();
          if (targetNow === 'order') {
            orderTerm.value = code;
            await cariOrder();
          } else {
            await scanBarang(code);
          }
        } catch { /* abaikan frame gagal */ }
      }, 800);
    }
  } catch {
    message.warning('Kamera tidak tersedia — gunakan input manual');
  }
}

// ── Cari order ──────────────────────────────────────────────────────────────
async function cariOrder() {
  const term = orderTerm.value.trim();
  if (!term) { message.warning('Masukkan No Resi atau No Order'); return; }
  searchBusy.value = true;
  try {
    const like = `%${term}%`;
    const [byResi, byNo, byResiLower] = await Promise.all([
      fclQuery<OrderRow>('order', { filters: [{ col: 'noResi', op: 'ilike', value: like }], limit: 20 }),
      fclQuery<OrderRow>('order', { filters: [{ col: 'noOrder', op: 'ilike', value: like }], limit: 20 }),
      fclQuery<OrderRow>('order', { filters: [{ col: 'noresi', op: 'ilike', value: like }], limit: 20 }),
    ]);
    const uniq = new Map<string, OrderRow>();
    [...byResi, ...byNo, ...byResiLower].forEach((o) => uniq.set(String(o.id), o));
    foundOrders.value = [...uniq.values()];
    if (!foundOrders.value.length) {
      message.warning('Order dengan nomor tersebut tidak ditemukan');
    } else if (foundOrders.value.length === 1) {
      await pilihOrder(foundOrders.value[0]!);
    }
  } catch (err: any) {
    notification.error({ message: 'Cari Order', description: err?.message || 'Gagal mencari order' });
  } finally {
    searchBusy.value = false;
  }
}

async function pilihOrder(o: OrderRow) {
  order.value = o;
  foundOrders.value = [];
  let rows = await fclQuery<ItemRow>('orderdetail', {
    filters: [{ col: 'orderId', value: o.id }], limit: 500,
  });
  if (!rows.length && o.noOrder) {
    rows = await fclQuery<ItemRow>('orderdetail', {
      filters: [{ col: 'noOrder', value: o.noOrder }], limit: 500,
    });
  }
  items.value = rows.map((r) => ({ ...r, returnQty: 0 }));
  if (!items.value.length) message.warning('Order ini belum memiliki barang detail');
  else message.success(`${items.value.length} barang dari order ${o.noOrder || o.noResi || ''} muncul`);
}

// ── Scan barang ─────────────────────────────────────────────────────────────
async function scanBarang(kode: string) {
  const code = kode.trim();
  if (!code) return;
  if (!order.value) { message.warning('Pilih order terlebih dahulu'); return; }
  let line = items.value.find((i) =>
    norm(i.sku) === norm(code) || norm(i.barcode) === norm(code) || norm(i.nama).includes(norm(code)),
  );
  if (!line) {
    const fromStock = await fclQuery<any>('stock', {
      filters: [{ col: 'barcode', value: code }], limit: 1,
    });
    const sku = fromStock[0]?.sku || code;
    line = items.value.find((i) => norm(i.sku) === norm(sku));
  }
  if (!line) { message.warning(`Barang "${code}" tidak ada dalam order ini`); return; }
  line.returnQty = num(line.returnQty) + 1;
  itemScan.value = '';
  message.success(`${line.nama || line.sku} ditambahkan (${line.returnQty})`);
}

function setSemua() {
  items.value.forEach((i) => { i.returnQty = Math.max(0, num(i.qty)); });
}

function resetForm() {
  order.value = null;
  items.value = [];
  orderTerm.value = '';
  foundOrders.value = [];
  alasan.value = '';
  keterangan.value = '';
  itemScan.value = '';
  stopCamera();
}

// ── Simpan return + kembalikan stok ke lokasi awal ───────────────────────────
async function simpanReturn() {
  if (!order.value) { message.warning('Pilih order terlebih dahulu'); return; }
  const lines = items.value.filter((i) => num(i.returnQty) > 0);
  if (!lines.length) { message.warning('Belum ada barang yang akan diretur'); return; }
  if (!alasan.value.trim()) { message.warning('Alasan wajib diisi'); return; }

  saving.value = true;
  try {
    const noRetur = `RT-${dayjs().format('YYYYMMDD')}-${Math.random().toString(36).slice(2, 7).toUpperCase()}`;
    const returId = `${Date.now()}`;
    const now = dayjs().format('YYYY-MM-DD HH:mm:ss');

    await fclInsert('retur', [{
      id: returId,
      tanggal: dayjs().format('YYYY-MM-DD'),
      noRetur,
      sumber: order.value.kategori || order.value.pelanggan || '-',
      alasan: alasan.value.trim(),
      keterangan: keterangan.value.trim(),
      orderId: order.value.id,
      noOrder: order.value.noOrder || '',
      noResi: order.value.noResi || order.value.noresi || '',
      createdAt: now,
    }]);

    await fclInsert('returdetail', lines.map((l) => ({
      returId,
      noRetur,
      sku: l.sku || '',
      nama: l.nama || '',
      qty: String(num(l.returnQty)),
      satuan: l.satuan || '',
      batch: l.batch || '',
      expDate: l.expDate || '',
      lokasi: l.lokasi || '',
      createdAt: now,
    })));

    let updated = 0;
    let dibuat = 0;
    for (const l of lines) {
      const qty = num(l.returnQty);
      const lokasi = l.lokasi || '';
      const filters: any[] = [{ col: 'sku', value: l.sku || '' }];
      if (lokasi) filters.push({ col: 'lokasi', value: lokasi });
      const existing = await fclQuery<any>('stock', { filters, limit: 1 });
      if (existing[0]) {
        await fclPatch('stock', existing[0].id, { stok: String(num(existing[0].stok) + qty) });
        updated++;
      } else {
        await fclInsert('stock', [{
          sku: l.sku || '',
          nama: l.nama || '',
          barcode: l.barcode || '',
          satuan: l.satuan || '',
          batch: l.batch || '',
          expDate: l.expDate || '',
          lokasi,
          stok: String(qty),
          stokAwal: qty,
          gudang: '',
          createdAt: now,
          createdBy: 'retur',
        }]);
        dibuat++;
      }
    }

    notification.success({
      message: 'Return berhasil',
      description: `${noRetur} · ${lines.length} barang · stok kembali ke lokasi awal (${updated} diupdate, ${dibuat} dibuat)`,
    });
    resetForm();
    creating.value = false;
  } catch (err: any) {
    notification.error({ message: 'Simpan Return', description: err?.message || 'Gagal menyimpan return' });
  } finally {
    saving.value = false;
  }
}

// ── Daftar retur (master-detail bawaan) ─────────────────────────────────────
const masterColumns: any[] = [
  { key: 'noRetur', title: 'No. Retur', width: 150 },
  { key: 'tanggal', title: 'Tanggal', width: 110, fmt: 'date' },
  { key: 'noOrder', title: 'No. Order', width: 130 },
  { key: 'noResi', title: 'No. Resi', width: 130 },
  { key: 'sumber', title: 'Sumber', width: 150 },
  { key: 'alasan', title: 'Alasan', width: 180, ellipsis: true },
  { key: 'keterangan', title: 'Keterangan', ellipsis: true },
];
const masterFields: any[] = [
  { name: 'tanggal', label: 'Tanggal', type: 'date', required: true },
  { name: 'noRetur', label: 'No. Retur', type: 'input', required: true, placeholder: 'RT-2026-0001' },
  { name: 'sumber', label: 'Sumber', type: 'input', placeholder: 'Marketplace / Distributor ...' },
  { name: 'alasan', label: 'Alasan', type: 'input', required: true },
  { name: 'keterangan', label: 'Keterangan', type: 'textarea', rows: 2 },
];
const childColumns: any[] = [
  { key: 'sku', title: 'SKU', width: 130 },
  { key: 'nama', title: 'Nama', ellipsis: true },
  { key: 'qty', title: 'Qty', width: 80, align: 'right' },
  { key: 'satuan', title: 'Satuan', width: 80 },
  { key: 'batch', title: 'Batch', width: 120 },
  { key: 'expDate', title: 'Exp', width: 110, fmt: 'date' },
  { key: 'lokasi', title: 'Lokasi Awal', width: 140 },
];
const childFields: any[] = [
  { name: 'sku', label: 'SKU', type: 'input', required: true },
  { name: 'nama', label: 'Nama Barang', type: 'input', required: true },
  { name: 'qty', label: 'Qty', type: 'number', required: true, min: 0 },
  { name: 'satuan', label: 'Satuan', type: 'input' },
  { name: 'batch', label: 'Batch', type: 'input' },
  { name: 'expDate', label: 'Exp Date', type: 'date' },
  { name: 'lokasi', label: 'Lokasi Awal', type: 'input' },
];

onBeforeUnmount(stopCamera);
</script>

<template>
  <Page auto-content-height>
    <div class="rt-page">
      <div class="rt-head">
        <div>
          <div class="rt-title">Retur</div>
          <div class="rt-sub">Buat return dengan scan nomor resi/order, lalu scan barangnya — stok kembali ke lokasi awal.</div>
        </div>
        <button class="rt-btn rt-btn-primary" @click="bukaReturn"><LucidePlus :size="13" /> + Buat Return Manual</button>
      </div>

      <FclHeaderDetail
        :key="listKey"
        title="Daftar Retur"
        :paginate="true"
        table="retur"
        :columns="masterColumns"
        :fields="masterFields"
        :master-search-keys="['noRetur', 'noOrder', 'noResi', 'alasan']"
        search-placeholder="Cari no retur / order / resi..."
        csv-name="retur.csv"
        :hide-create="true"
        parent-key="returId"
        child-title="Barang Retur"
        child-table="returdetail"
        :child-columns="childColumns"
        :child-fields="childFields"
        child-csv-name="retur-detail.csv"
        :child-extra="(m: any) => ({ noRetur: m.noRetur })"
      />

      <!-- ── Modal Buat Return ── -->
      <a-modal v-model:open="creating" title="Buat Return" :footer="null" width="900px" destroy-on-close>
        <a-tabs v-model:activeKey="modalTab">
          <a-tab-pane key="manual" tab="Return Manual">
            <div class="rt-form">
              <div class="rt-row">
                <label class="rt-field">Tanggal<input v-model="manualForm.tanggal" type="date" class="rt-input" /></label>
                <label class="rt-field">No. Retur<input v-model="manualForm.noRetur" class="rt-input" /></label>
                <label class="rt-field">Sumber<input v-model="manualForm.sumber" class="rt-input" placeholder="Marketplace / Distributor" /></label>
              </div>
              <label class="rt-field">Alasan *<input v-model="manualForm.alasan" class="rt-input" placeholder="Contoh: Barang rusak" /></label>
              <label class="rt-field">Keterangan<input v-model="manualForm.keterangan" class="rt-input" placeholder="Opsional" /></label>
            </div>
            <div class="rt-footer">
              <div>Isi barang retur setelah menyimpan, lewat tombol <b>+</b> pada baris daftar.</div>
              <button class="rt-btn rt-btn-primary" :loading="saving" @click="simpanManual">Simpan Manual</button>
            </div>
          </a-tab-pane>
          <a-tab-pane key="order" tab="Return Order">
        <div class="rt-steps">
          <div class="rt-step" :class="{ active: !order }"><b>1</b> Scan No Resi / No Order</div>
          <div class="rt-step" :class="{ active: !!order }"><b>2</b> Scan Barang &amp; Input Jumlah</div>
          <div class="rt-step"><b>3</b> Simpan &amp; Kembalikan Stok</div>
        </div>

        <div class="rt-block">
          <div class="rt-label">No Resi / No Order</div>
          <div class="rt-row">
            <input v-model="orderTerm" class="rt-input" placeholder="Scan atau ketik no resi / no order..." @keyup.enter="cariOrder" />
            <button class="rt-btn" :loading="searchBusy" @click="cariOrder">Cari</button>
            <button class="rt-btn rt-btn-ghost" @click="startScan('order')">Scan Resi</button>
          </div>
          <div v-if="foundOrders.length > 1" class="rt-results">
            <button v-for="o in foundOrders" :key="o.id" class="rt-result" @click="pilihOrder(o)">
              <b>{{ o.noOrder || '-' }}</b> · {{ o.noResi || o.noresi || '-' }} · {{ o.pelanggan || '-' }}
            </button>
          </div>
        </div>

        <template v-if="order">
          <div class="rt-order-card">
            <div><span>ORDER</span><b>{{ order.noOrder || '-' }}</b></div>
            <div><span>RESI</span><b>{{ order.noResi || order.noresi || '-' }}</b></div>
            <div><span>PELANGGAN</span><b>{{ order.pelanggan || '-' }}</b></div>
            <div><span>BARANG</span><b>{{ items.length }} item</b></div>
          </div>

          <div class="rt-block">
            <div class="rt-row">
              <input v-model="itemScan" class="rt-input" placeholder="Scan barcode / ketik SKU barang..." @keyup.enter="scanBarang(itemScan)" />
              <button class="rt-btn" @click="scanBarang(itemScan)">Tambah</button>
              <button class="rt-btn rt-btn-ghost" @click="startScan('item')">Scan Barang</button>
              <button class="rt-btn rt-btn-ghost" @click="setSemua">Semua</button>
            </div>
            <video v-if="cameraStream" ref="videoRef" class="rt-video" autoplay muted playsinline />
            <button v-if="cameraStream" class="rt-btn rt-btn-ghost" @click="stopCamera">Matikan Kamera</button>
          </div>

          <div class="rt-table-wrap">
            <table class="rt-table">
              <thead>
                <tr>
                  <th>SKU</th><th>Nama Barang</th><th>Batch</th><th>Exp</th>
                  <th>Lokasi Awal</th><th>Qty Order</th><th>Jumlah Retur</th><th></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(it, ix) in items" :key="it.id + '-' + ix">
                  <td>{{ it.sku || '-' }}</td>
                  <td>{{ it.nama || '-' }}</td>
                  <td>{{ it.batch || '-' }}</td>
                  <td>{{ it.expDate || '-' }}</td>
                  <td>{{ it.lokasi || '-' }}</td>
                  <td class="rt-right">{{ num(it.qty) }}</td>
                  <td>
                    <input v-model.number="it.returnQty" type="number" min="0" :max="num(it.qty)" class="rt-qty" />
                  </td>
                  <td>
                    <button class="rt-icon" @click="it.returnQty = 0"><LucideTrash2 :size="12" /></button>
                  </td>
                </tr>
                <tr v-if="!items.length">
                  <td colspan="8" class="rt-empty">Belum ada barang. Scan barcode atau ketik SKU di atas.</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="rt-block rt-form">
            <div class="rt-row">
              <label class="rt-field">Alasan<input v-model="alasan" class="rt-input" placeholder="Contoh: Barang rusak / salah kirim" /></label>
              <label class="rt-field">Keterangan<input v-model="keterangan" class="rt-input" placeholder="Opsional" /></label>
            </div>
          </div>

          <div class="rt-footer">
            <div>Total barang diretur: <b>{{ items.filter((i) => num(i.returnQty) > 0).length }} item / {{ totalReturn }} pcs</b></div>
            <div class="rt-row">
              <button class="rt-btn rt-btn-ghost" @click="resetForm">Reset</button>
              <button class="rt-btn rt-btn-primary" :loading="saving" @click="simpanReturn">Simpan Return</button>
            </div>
          </div>
        </template>
          </a-tab-pane>
        </a-tabs>
      </a-modal>
    </div>
  </Page>
</template>

<style scoped>
.rt-page { display: flex; flex-direction: column; gap: 10px; padding: 12px; }
.rt-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.rt-title { font-size: 18px; font-weight: 800; }
.rt-sub { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 2px; }
.rt-steps { display: flex; gap: 8px; margin-bottom: 12px; }
.rt-step { flex: 1; padding: 8px; border: 1px solid hsl(var(--border)); border-radius: 6px; font-size: 11px; color: hsl(var(--muted-foreground)); }
.rt-step.active { border-color: hsl(var(--primary)); color: hsl(var(--primary)); }
.rt-step b { display: inline-grid; place-items: center; width: 18px; height: 18px; border-radius: 50%; background: hsl(var(--muted)); margin-right: 6px; }
.rt-block { margin: 10px 0; }
.rt-label { font-size: 11px; font-weight: 700; margin-bottom: 5px; }
.rt-row { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; }
.rt-input { flex: 1; min-width: 180px; height: 32px; padding: 4px 9px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; }
.rt-btn { height: 32px; padding: 0 12px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--muted)); color: hsl(var(--foreground)); font-size: 12px; font-weight: 700; cursor: pointer; }
.rt-btn-primary { background: hsl(var(--primary)); border-color: hsl(var(--primary)); color: hsl(var(--primary-foreground)); }
.rt-btn-ghost { background: transparent; }
.rt-results { display: flex; flex-direction: column; gap: 4px; margin-top: 6px; }
.rt-result { text-align: left; border: 1px solid hsl(var(--border)); border-radius: 6px; padding: 7px 10px; background: hsl(var(--muted)); cursor: pointer; font-size: 12px; }
.rt-order-card { display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; padding: 10px; border: 1px solid hsl(var(--border)); border-radius: 8px; background: hsl(var(--muted) / 0.5); }
.rt-order-card div { display: flex; flex-direction: column; gap: 3px; }
.rt-order-card span { font-size: 9px; color: hsl(var(--muted-foreground)); font-weight: 800; }
.rt-order-card b { font-size: 12px; }
.rt-video { width: 100%; max-height: 220px; margin-top: 8px; border-radius: 6px; background: #000; object-fit: cover; }
.rt-table-wrap { overflow-x: auto; max-height: 320px; }
.rt-table { width: 100%; border-collapse: collapse; font-size: 11px; }
.rt-table th { position: sticky; top: 0; background: hsl(var(--muted)); text-align: left; padding: 7px 8px; font-size: 10px; font-weight: 800; }
.rt-table td { padding: 6px 8px; border-bottom: 1px solid hsl(var(--border)); }
.rt-right { text-align: right; }
.rt-qty { width: 76px; height: 28px; padding: 2px 6px; border: 1px solid hsl(var(--border)); border-radius: 5px; background: hsl(var(--background)); color: hsl(var(--foreground)); }
.rt-icon { border: none; background: transparent; cursor: pointer; color: hsl(var(--destructive)); }
.rt-empty { text-align: center; color: hsl(var(--muted-foreground)); padding: 18px; }
.rt-form .rt-field { display: flex; flex-direction: column; gap: 4px; flex: 1; font-size: 11px; font-weight: 700; }
.rt-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-top: 12px; padding-top: 10px; border-top: 1px solid hsl(var(--border)); font-size: 12px; }
</style>

<script lang="ts" setup>
/**
 * Stock Opname — alur sesi:
 * + Tambah -> popup pilih "Semua Lokasi" / "Lokasi Tertentu" -> Selesai -> masuk daftar
 * Daftar -> tombol Kerjakan -> hitung per Lokasi / SKU / Batch / Exp Date / Qty (input jumlah fisik)
 * Selesai kerja -> status "Selesai" -> muncul tombol Adjustment (terapkan stok fisik) atau Tolak
 */
import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { LucidePlus, LucideTrash2 } from '@vben/icons';

import { message, notification } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclDelete, fclDeleteWhere, fclInsert, fclPatch, fclQuery } from '#/api/warehouse';
import { sendWaMessages } from '#/utils/wa-gateway';

interface StockRow {
  id: string;
  sku?: string;
  nama?: string;
  lokasi?: string;
  batch?: string;
  expDate?: string;
  stok?: string | number;
  satuan?: string;
}
interface OpnameRow {
  id: string;
  sessionId?: string;
  tanggal?: string;
  sku?: string;
  nama?: string;
  lokasi?: string;
  batch?: string;
  expDate?: string;
  stokSistem?: string | number;
  stokFisik?: string | number;
  selisih?: string | number;
  status?: string;
  jenis?: string;
  lokasiTarget?: string;
  catatan?: string;
  adjustedAt?: string;
}
interface WorkItem extends StockRow {
  fisik: number | undefined;
}

interface SessionView {
  id: string;
  tanggal: string;
  jenis: string;
  lokasi: string;
  status: string;
  rows: OpnameRow[];
}

function num(v: unknown): number {
  const n = Number(v);
  return Number.isFinite(n) ? n : 0;
}

const loading = ref(false);
const rows = ref<OpnameRow[]>([]);
const stocks = ref<StockRow[]>([]);

async function loadAll() {
  loading.value = true;
  try {
    const [o, s] = await Promise.all([
      fclQuery<OpnameRow>('stockopname', { limit: 10000 }),
      fclQuery<StockRow>('stock', { limit: 20000 }),
    ]);
    rows.value = o;
    stocks.value = s;
  } catch (err: any) {
    notification.error({ message: 'Stock Opname', description: err?.message || 'Gagal memuat data' });
  } finally {
    loading.value = false;
  }
}

const lokasiOptions = computed(() =>
  [...new Set(stocks.value.map((s) => String(s.lokasi ?? '').trim()).filter(Boolean))].sort(),
);

const sessions = computed<SessionView[]>(() => {
  const map = new Map<string, OpnameRow[]>();
  for (const r of rows.value) {
    const key = String(r.sessionId || r.id);
    if (!map.has(key)) map.set(key, []);
    map.get(key)!.push(r);
  }
  return [...map.entries()].map(([id, list]) => {
    const marker = list.find((r) => !r.sku) || list[0]!;
    const status = list.every((r) => String(r.status ?? '') === 'Ditolak') ? 'Ditolak'
      : list.every((r) => String(r.status ?? '') === 'Adjusted') ? 'Adjusted'
        : list.some((r) => String(r.status ?? '') === 'Selesai') ? 'Selesai' : 'Menunggu';
    return {
      id,
      tanggal: String(marker.tanggal ?? ''),
      jenis: String(marker.jenis ?? '-'),
      lokasi: String(marker.lokasiTarget ?? 'Semua Lokasi'),
      status,
      rows: list,
    };
  }).sort((a, b) => b.tanggal.localeCompare(a.tanggal));
});

function statusClass(s: string) {
  if (s === 'Selesai') return 'so-st-selesai';
  if (s === 'Adjusted') return 'so-st-adjusted';
  if (s === 'Ditolak') return 'so-st-ditolak';
  return 'so-st-menunggu';
}

function cetakLaporan(s: SessionView) {
  const detail = s.rows.filter((r) => r.sku);
  if (!detail.length) { message.warning('Belum ada hasil hitung untuk dicetak'); return; }
  const totalSelisih = detail.reduce((a, r) => a + num(r.selisih), 0);
  const body = detail.map((r) => `<tr>
    <td>${r.lokasi || '-'}</td><td>${r.sku || '-'}</td><td>${r.nama || '-'}</td>
    <td>${r.batch || '-'}</td><td>${r.expDate || '-'}</td>
    <td class="r">${num(r.stokSistem)}</td><td class="r">${num(r.stokFisik)}</td>
    <td class="r">${num(r.selisih)}</td>
  </tr>`).join('');
  const w = window.open('', '_blank', 'width=900,height=600');
  if (!w) { message.warning('Popup diblokir browser — izinkan popup untuk mencetak'); return; }
  w.document.write(`<!doctype html><html><head><meta charset="utf-8"><title>Laporan Stock Opname ${s.id}</title>
  <style>
    body{font-family:Arial,sans-serif;font-size:12px;color:#222;margin:24px}
    h1{font-size:18px;margin:0 0 4px}h2{font-size:13px;margin:16px 0 6px}
    .meta{color:#555;font-size:11px;margin-bottom:12px}
    table{width:100%;border-collapse:collapse;font-size:11px}
    th{background:#eef2f4;text-align:left;padding:7px;border:1px solid #ccd}
    td{padding:6px 7px;border:1px solid #dde3e6}
    .r{text-align:right}
    .total{font-weight:bold;background:#f7f9fa}
    @media print{body{margin:10mm}}
  </style></head><body>
  <h1>Laporan Hasil Stock Opname</h1>
  <div class="meta">Sesi: <b>${s.id}</b> &nbsp;·&nbsp; Tanggal: <b>${s.tanggal || '-'}</b> &nbsp;·&nbsp;
    Jenis: <b>${s.jenis}</b> &nbsp;·&nbsp; Lokasi: <b>${s.lokasi}</b> &nbsp;·&nbsp; Status: <b>${s.status}</b></div>
  <h2>Detail Hitungan (${detail.length} barang)</h2>
  <table><thead><tr>
    <th>Lokasi</th><th>SKU</th><th>Nama Barang</th><th>Batch</th><th>Exp Date</th>
    <th class="r">Stok Sistem</th><th class="r">Stok Fisik</th><th class="r">Selisih</th>
  </tr></thead><tbody>${body}
  <tr class="total"><td colspan="7">TOTAL SELISIH</td><td class="r">${totalSelisih}</td></tr>
  </tbody></table>
  <p class="meta">Dicetak pada ${dayjs().format('YYYY-MM-DD HH:mm:ss')}</p>
  </body></html>`);
  w.document.close();
  w.focus();
  setTimeout(() => { try { w.print(); } catch { /* abaikan */ } }, 300);
}

// ── + Tambah sesi ───────────────────────────────────────────────────────────
const addOpen = ref(false);
const addTanggal = ref(dayjs().format('YYYY-MM-DD'));
const addJenis = ref<'semua' | 'lokasi'>('semua');
const addLokasi = ref('');
const addCatatan = ref('');

function bukaTambah() {
  addTanggal.value = dayjs().format('YYYY-MM-DD');
  addJenis.value = 'semua';
  addLokasi.value = '';
  addCatatan.value = '';
  addOpen.value = true;
}

async function simpanSesi() {
  if (addJenis.value === 'lokasi' && !addLokasi.value) {
    message.warning('Pilih lokasi terlebih dahulu'); return;
  }
  const sessionId = `SO-${Date.now()}`;
  const now = dayjs().format('YYYY-MM-DD HH:mm:ss');
  try {
    await fclInsert('stockopname', [{
      id: sessionId,
      sessionId,
      tanggal: addTanggal.value,
      jenis: addJenis.value === 'semua' ? 'Semua Lokasi' : 'Lokasi Tertentu',
      lokasiTarget: addJenis.value === 'semua' ? 'Semua Lokasi' : addLokasi.value,
      status: 'Menunggu',
      catatan: addCatatan.value.trim(),
      createdAt: now,
    }]);
    notification.success({ message: 'Sesi dibuat', description: 'Klik Kerjakan pada sesi tersebut untuk mulai menghitung' });
    addOpen.value = false;
    await loadAll();
  } catch (err: any) {
    notification.error({ message: 'Buat Sesi', description: err?.message || 'Gagal membuat sesi' });
  }
}

// ── Kerjakan ────────────────────────────────────────────────────────────────
const workOpen = ref(false);
const workSession = ref<SessionView | null>(null);
const workItems = ref<WorkItem[]>([]);
const workSaving = ref(false);

function kerjakan(s: SessionView) {
  workSession.value = s;
  const lokasi = s.lokasi;
  const scope = s.jenis === 'Lokasi Tertentu'
    ? stocks.value.filter((x) => String(x.lokasi ?? '') === lokasi)
    : stocks.value;
  workItems.value = scope.map((x) => ({ ...x, fisik: num(x.stok) }));
  workOpen.value = true;
}

async function selesaikanKerja() {
  if (!workSession.value) return;
  if (!workItems.value.length) { message.warning('Tidak ada barang untuk dihitung'); return; }
  workSaving.value = true;
  try {
    const s = workSession.value;
    const now = dayjs().format('YYYY-MM-DD HH:mm:ss');
    await fclDeleteWhere('stockopname', [{ col: 'sessionId', value: s.id }]);
    await fclInsert('stockopname', [
      {
        id: s.id, sessionId: s.id, tanggal: s.tanggal, jenis: s.jenis,
        lokasiTarget: s.lokasi, status: 'Selesai', createdAt: now,
      },
      ...workItems.value.map((i) => ({
        sessionId: s.id,
        tanggal: s.tanggal,
        sku: i.sku || '',
        nama: i.nama || '',
        lokasi: i.lokasi || '',
        batch: i.batch || '',
        expDate: i.expDate || '',
        stokSistem: num(i.stok),
        stokFisik: num(i.fisik),
        selisih: num(i.fisik) - num(i.stok),
        status: 'Selesai',
        createdAt: now,
      })),
    ]);
    notification.success({ message: 'Stock opname selesai', description: 'Pilih Adjustment untuk terapkan atau Tolak untuk membatalkan' });
    workOpen.value = false;

    // Kirim laporan lengkap + selisih ke group WhatsApp Stock Opname.
    try {
      const items = workItems.value;
      const totalSelisih = items.reduce((a, i) => a + (num(i.fisik) - num(i.stok)), 0);
      const lines = [
        `*LAPORAN STOCK OPNAME SELESAI*`,
        `Sesi: ${s.id}`,
        `Tanggal: ${s.tanggal || '-'}`,
        `Jenis: ${s.jenis || '-'}`,
        `Lokasi: ${s.lokasi || '-'}`,
        `Item: ${items.length}`,
        '',
        ...items.map((i) => `• ${i.sku || '-'} ${i.nama || ''} (${i.lokasi || '-'})
  Sistem: ${num(i.stok)} | Fisik: ${num(i.fisik)} | *Selisih: ${num(i.fisik) - num(i.stok)}*`),
        '',
        `*TOTAL SELISIH: ${totalSelisih}*`,
      ];
      const wa = await sendWaMessages(lines.join('\n'), 'stockOpnameGroup');
      if (wa.failed.length) notification.warning({ message: 'Notifikasi WhatsApp', description: `${wa.failed.length} gateway gagal` });
    } catch (err: any) {
      notification.warning({ message: 'Notifikasi WhatsApp', description: err?.message || 'Gagal mengirim laporan' });
    }

    await loadAll();
  } catch (err: any) {
    notification.error({ message: 'Selesai Opname', description: err?.message || 'Gagal menyimpan hasil' });
  } finally {
    workSaving.value = false;
  }
}

// ── Adjustment / Tolak ──────────────────────────────────────────────────────
async function adjustment(s: SessionView) {
  const detail = s.rows.filter((r) => r.sku);
  if (!detail.length) { message.warning('Belum ada hasil hitung'); return; }
  try {
    let updated = 0;
    let dibuat = 0;
    for (const r of detail) {
      const found = stocks.value.find((x) =>
        String(x.sku ?? '') === String(r.sku ?? '') &&
        String(x.batch ?? '') === String(r.batch ?? '') &&
        String(x.lokasi ?? '') === String(r.lokasi ?? ''),
      );
      if (found) {
        await fclPatch('stock', found.id, { stok: String(num(r.stokFisik)) });
        updated++;
      } else {
        await fclInsert('stock', [{
          sku: r.sku || '', nama: r.nama || '', batch: r.batch || '', expDate: r.expDate || '',
          lokasi: r.lokasi || '', stok: String(num(r.stokFisik)), stokAwal: num(r.stokFisik),
          satuan: '', createdAt: dayjs().format('YYYY-MM-DD HH:mm:ss'), createdBy: 'opname',
        }]);
        dibuat++;
      }
    }
    const now = dayjs().format('YYYY-MM-DD HH:mm:ss');
    for (const r of s.rows) await fclPatch('stockopname', r.id, { status: 'Adjusted', adjustedAt: now });
    notification.success({ message: 'Adjustment diterapkan', description: `${updated} stok diupdate, ${dibuat} dibuat` });
    await loadAll();
  } catch (err: any) {
    notification.error({ message: 'Adjustment', description: err?.message || 'Gagal menerapkan adjustment' });
  }
}

async function tolak(s: SessionView) {
  try {
    for (const r of s.rows) await fclPatch('stockopname', r.id, { status: 'Ditolak' });
    notification.success({ message: 'Sesi ditolak', description: 'Stok tidak diubah' });
    await loadAll();
  } catch (err: any) {
    notification.error({ message: 'Tolak', description: err?.message || 'Gagal menolak sesi' });
  }
}

async function hapusSesi(s: SessionView) {
  try {
    await fclDeleteWhere('stockopname', [{ col: 'sessionId', value: s.id }]);
    await loadAll();
  } catch (err: any) {
    notification.error({ message: 'Hapus Sesi', description: err?.message || 'Gagal menghapus' });
  }
}

loadAll();
</script>

<template>
  <Page auto-content-height>
    <div class="so-page">
      <div class="so-head">
        <div>
          <div class="so-title">Stock Opname</div>
          <div class="so-sub">Buat sesi per lokasi, kerjakan hitungan fisik, lalu pilih Adjustment atau Tolak.</div>
        </div>
        <button class="so-btn so-btn-primary" @click="bukaTambah"><LucidePlus :size="13" /> Tambah</button>
      </div>

      <div class="so-table-wrap">
        <table class="so-table">
          <thead>
            <tr>
              <th>Tanggal</th><th>Jenis</th><th>Lokasi</th><th>Status</th>
              <th class="so-right">Item</th><th class="so-right">Selisih</th><th>Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in sessions" :key="s.id">
              <td>{{ s.tanggal || '-' }}</td>
              <td>{{ s.jenis }}</td>
              <td>{{ s.lokasi }}</td>
              <td><span class="so-status" :class="statusClass(s.status)">{{ s.status }}</span></td>
              <td class="so-right">{{ s.rows.filter((r) => r.sku).length }}</td>
              <td class="so-right">{{ s.rows.filter((r) => r.sku).reduce((a, r) => a + num(r.selisih), 0) }}</td>
              <td>
                <div class="so-actions">
                  <button v-if="s.status === 'Menunggu'" class="so-btn so-btn-primary so-xs" @click="kerjakan(s)">Kerjakan</button>
                  <template v-if="s.status === 'Selesai'">
                    <button class="so-btn so-btn-success so-xs" @click="adjustment(s)">Adjustment</button>
                    <button class="so-btn so-btn-danger so-xs" @click="tolak(s)">Tolak</button>
                  </template>
                  <button v-if="s.rows.some((r) => r.sku)" class="so-btn so-btn-ghost so-xs" @click="cetakLaporan(s)">Cetak</button>
                  <button class="so-icon" @click="hapusSesi(s)"><LucideTrash2 :size="12" /></button>
                </div>
              </td>
            </tr>
            <tr v-if="!sessions.length">
              <td colspan="7" class="so-empty">Belum ada sesi stock opname. Klik <b>Tambah</b> untuk membuat.</td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Modal Tambah Sesi -->
      <a-modal v-model:open="addOpen" title="Tambah Stock Opname" ok-text="Selesai" cancel-text="Batal" width="480px" @ok="simpanSesi">
        <div class="so-form">
          <label class="so-field">Tanggal<input v-model="addTanggal" type="date" class="so-input" /></label>
          <div class="so-field">
            <div class="so-label">Lokasi</div>
            <label class="so-radio"><input v-model="addJenis" type="radio" value="semua" /> Semua Lokasi</label>
            <label class="so-radio"><input v-model="addJenis" type="radio" value="lokasi" /> Lokasi Tertentu</label>
          </div>
          <label v-if="addJenis === 'lokasi'" class="so-field">
            Pilih Lokasi
            <select v-model="addLokasi" class="so-input">
              <option value="">-- Pilih Lokasi --</option>
              <option v-for="l in lokasiOptions" :key="l" :value="l">{{ l }}</option>
            </select>
          </label>
          <label class="so-field">Catatan<input v-model="addCatatan" class="so-input" placeholder="Opsional" /></label>
        </div>
      </a-modal>

      <!-- Modal Kerjakan -->
      <a-modal v-model:open="workOpen" :title="`Kerjakan Opname — ${workSession?.lokasi || ''}`" :footer="null" width="1000px" destroy-on-close>
        <div class="so-work">
          <div class="so-table-wrap so-work-wrap">
            <table class="so-table">
              <thead>
                <tr>
                  <th>Lokasi</th><th>SKU</th><th>Nama Barang</th><th>Batch</th>
                  <th>Exp Date</th><th class="so-right">Qty Sistem</th><th class="so-right">Jumlah Fisik</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(it, ix) in workItems" :key="it.id + '-' + ix">
                  <td>{{ it.lokasi || '-' }}</td>
                  <td>{{ it.sku || '-' }}</td>
                  <td>{{ it.nama || '-' }}</td>
                  <td>{{ it.batch || '-' }}</td>
                  <td>{{ it.expDate || '-' }}</td>
                  <td class="so-right">{{ num(it.stok) }}</td>
                  <td><input v-model.number="it.fisik" type="number" min="0" class="so-input so-qty" /></td>
                </tr>
                <tr v-if="!workItems.length">
                  <td colspan="7" class="so-empty">Tidak ada stok pada lokasi ini.</td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="so-footer">
            <div>{{ workItems.length }} barang dihitung</div>
            <div class="so-actions">
              <button class="so-btn so-btn-ghost" @click="workOpen = false">Batal</button>
              <button class="so-btn so-btn-primary" :loading="workSaving" @click="selesaikanKerja">Selesai</button>
            </div>
          </div>
        </div>
      </a-modal>
    </div>
  </Page>
</template>

<style scoped>
.so-page { display: flex; flex-direction: column; gap: 10px; padding: 12px; }
.so-head { display: flex; align-items: center; justify-content: space-between; }
.so-title { font-size: 18px; font-weight: 800; }
.so-sub { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 2px; }
.so-btn { height: 30px; padding: 0 12px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--muted)); color: hsl(var(--foreground)); font-size: 12px; font-weight: 700; cursor: pointer; }
.so-btn-primary { background: hsl(var(--primary)); border-color: hsl(var(--primary)); color: hsl(var(--primary-foreground)); }
.so-btn-success { background: hsl(var(--success)); border-color: hsl(var(--success)); color: hsl(var(--success-foreground, #fff)); }
.so-btn-danger { background: hsl(var(--destructive)); border-color: hsl(var(--destructive)); color: hsl(var(--destructive-foreground)); }
.so-btn-ghost { background: transparent; }
.so-xs { height: 24px; padding: 0 8px; font-size: 10px; }
.so-icon { border: none; background: transparent; cursor: pointer; color: hsl(var(--destructive)); }
.so-table-wrap { overflow-x: auto; border: 1px solid hsl(var(--border)); border-radius: 8px; }
.so-work-wrap { max-height: 55vh; overflow: auto; }
.so-table { width: 100%; border-collapse: collapse; font-size: 11px; }
.so-table th { position: sticky; top: 0; background: hsl(var(--muted)); text-align: left; padding: 8px; font-size: 10px; font-weight: 800; }
.so-table td { padding: 7px 8px; border-bottom: 1px solid hsl(var(--border)); }
.so-right { text-align: right; }
.so-actions { display: flex; gap: 5px; align-items: center; flex-wrap: wrap; }
.so-status { padding: 3px 8px; border-radius: 10px; font-size: 10px; font-weight: 800; background: hsl(var(--muted)); }
.so-st-menunggu { background: hsl(var(--warning) / 0.16); color: hsl(var(--warning)); }
.so-st-selesai { background: hsl(var(--primary) / 0.14); color: hsl(var(--primary)); }
.so-st-adjusted { background: hsl(var(--success) / 0.16); color: hsl(var(--success)); }
.so-st-ditolak { background: hsl(var(--destructive) / 0.14); color: hsl(var(--destructive)); }
.so-empty { text-align: center; color: hsl(var(--muted-foreground)); padding: 22px; }
.so-form { display: flex; flex-direction: column; gap: 10px; }
.so-field { display: flex; flex-direction: column; gap: 4px; font-size: 11px; font-weight: 700; }
.so-label { font-size: 11px; font-weight: 700; }
.so-radio { font-size: 12px; font-weight: 400; }
.so-input { height: 32px; padding: 4px 8px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; }
.so-qty { width: 100px; }
.so-footer { display: flex; align-items: center; justify-content: space-between; margin-top: 12px; padding-top: 10px; border-top: 1px solid hsl(var(--border)); font-size: 12px; }
</style>

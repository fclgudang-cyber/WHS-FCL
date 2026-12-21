<script lang="ts" setup>
/**
 * Asset Warehouse (FCL) — layout sesuai referensi:
 * header aksi (Import/Export/Laporan/Print/Tambah Asset), tab Daftar Asset / Stock Opname /
 * Hasil Stock Opname, 6 kartu statistik, filter (search + divisi/kategori/status + chip status),
 * tabel group per kategori dengan baris detail aset. Tema memakai token vben hsl(var(--...)).
 */
import { computed, onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { useUserStore } from '@vben/stores';
import {
  LucideArrowLeftRight,
  LucideChevronDown,
  LucideDownload,
  LucideFilePenLine,
  LucidePencil,
  LucidePlus,
  LucidePrinter,
  LucideTrash2,
} from '@vben/icons';

import { Modal, message, notification } from 'ant-design-vue';
import dayjs from 'dayjs';
import QRCode from 'qrcode';

import { fclDelete, fclInsert, fclPatch, fclQuery } from '#/api/warehouse';
import { sendWaMessages } from '#/utils/wa-gateway';

interface AssetRow {
  id: string;
  kategori?: string;
  code?: string;
  nama?: string;
  divisi?: string;
  qty?: string | number;
  status?: string;
  tanggalMasuk?: string;
  createdBy?: string;
  createdAt?: string;
}
interface OpnameSession {
  id: string;
  tanggal?: string;
  divisi?: string;
  status?: string;
  totalAsset?: string | number;
  terscan?: string | number;
  createdBy?: string;
}
interface OpnameLog {
  id: string;
  sessionId?: string;
  assetId?: string;
  assetCode?: string;
  assetNama?: string;
  divisi?: string;
  qtyFisik?: string | number;
  qtySistem?: string | number;
  kondisi?: string;
  catatan?: string;
  scannedBy?: string;
  scannedAt?: string;
}

const loading = ref(true);
const userStore = useUserStore();
const namaOperator = () => {
  const u: any = userStore.userInfo ?? {};
  return String(u.realname || u.nama || u.username || u.nickname || '').trim();
};
const activeTab = ref<'list' | 'rusak' | 'perbaikan' | 'opname' | 'hasil' | 'tugas'>('list');
const assets = ref<AssetRow[]>([]);
const sessions = ref<OpnameSession[]>([]);
const opnameLogs = ref<OpnameLog[]>([]);

const search = ref('');
const divisiFilter = ref('');
const kategoriFilter = ref('');
const statusFilter = ref('');
const statusChip = ref<'semua' | 'normal' | 'perbaikan' | 'rusak'>('semua');
// Tab Rusak/Perbaikan memakai filter status yang sama dengan chip.
const effectiveStatusChip = computed(() =>
  activeTab.value === 'rusak' || activeTab.value === 'perbaikan' ? activeTab.value : statusChip.value,
);
const expanded = ref<Set<string>>(new Set());

function num(v: unknown): number {
  const n = Number(v);
  return Number.isFinite(n) ? n : 0;
}

function norm(s: unknown): string {
  return String(s ?? '').trim().toLowerCase();
}

function qtyOf(a: AssetRow): number {
  return num(a.qty) > 0 ? num(a.qty) : 1;
}

const stats = computed(() => {
  const data = assets.value;
  return {
    total: data.reduce((s, a) => s + qtyOf(a), 0),
    mp: data.filter((a) => norm(a.divisi) === 'marketplace').reduce((s, a) => s + qtyOf(a), 0),
    dist: data.filter((a) => norm(a.divisi) === 'distributor').reduce((s, a) => s + qtyOf(a), 0),
    kol: data.filter((a) => norm(a.divisi) === 'kol').reduce((s, a) => s + qtyOf(a), 0),
    aktif: data.filter((a) => norm(a.status) === 'aktif').length,
    rusak: data.filter((a) => norm(a.status).includes('rusak')).length,
    perbaikan: data.filter((a) => norm(a.status).includes('perbaikan')).length,
  };
});

const divisiOptions = computed(() => [...new Set(assets.value.map((a) => String(a.divisi ?? '').trim()).filter(Boolean))].sort());
const kategoriOptions = computed(() => [...new Set(assets.value.map((a) => String(a.kategori ?? '').trim()).filter(Boolean))].sort());
const statusOptions = computed(() => [...new Set(assets.value.map((a) => String(a.status ?? '').trim()).filter(Boolean))].sort());

const filteredAssets = computed(() => {
  const q = norm(search.value);
  return assets.value.filter((a) => {
    if (q && ![a.nama, a.code, a.kategori].some((v) => norm(v).includes(q))) return false;
    if (divisiFilter.value && String(a.divisi ?? '') !== divisiFilter.value) return false;
    if (kategoriFilter.value && String(a.kategori ?? '') !== kategoriFilter.value) return false;
    if (statusFilter.value && String(a.status ?? '') !== statusFilter.value) return false;
    if (effectiveStatusChip.value !== 'semua') {
      const s = norm(a.status);
      if (effectiveStatusChip.value === 'rusak' && !s.includes('rusak')) return false;
      if (effectiveStatusChip.value === 'perbaikan' && !s.includes('perbaikan')) return false;
      if (effectiveStatusChip.value === 'normal' && (s.includes('rusak') || s.includes('perbaikan'))) return false;
    }
    return true;
  });
});

interface AssetGroup {
  key: string;
  identity: string;
  kategori: string;
  items: AssetRow[];
  total: number;
  divisi: string[];
}

const groups = computed<AssetGroup[]>(() => {
  const map = new Map<string, AssetGroup>();
  for (const a of filteredAssets.value) {
    const prefix = String(a.code ?? '').split('-')[0].trim();
    const key = String(a.kategori ?? '').trim() || prefix || a.nama || '-';
    if (!map.has(key)) map.set(key, { key, identity: key, kategori: '', items: [], total: 0, divisi: [] });
    const g = map.get(key)!;
    g.items.push(a);
    g.total += qtyOf(a);
    const d = String(a.divisi ?? '').trim();
    if (d && !g.divisi.includes(d)) g.divisi.push(d);
    const k = String(a.kategori ?? '').trim();
    if (!g.kategori) g.kategori = k;
    else if (g.kategori !== k) g.kategori = 'Beragam';
  }
  return [...map.values()].sort((a, b) => a.identity.localeCompare(b.identity));
});

function toggleExpand(key: string) {
  const next = new Set(expanded.value);
  if (next.has(key)) next.delete(key);
  else next.add(key);
  expanded.value = next;
}

function statusColor(s?: string): string {
  const v = norm(s);
  if (v.includes('rusak')) return 'hsl(var(--destructive))';
  if (v.includes('perbaikan')) return 'hsl(var(--warning))';
  return 'hsl(var(--success))';
}

async function loadAll(silent = false) {
  if (!silent) loading.value = true;
  try {
    const [a, s, l] = await Promise.all([
      fclQuery<AssetRow>('assetwarehouse', { select: '*', order: 'createdAt.desc', limit: 10000 }),
      fclQuery<OpnameSession>('assetopnamesession', { select: '*', order: 'createdAt.desc', limit: 1000 }),
      fclQuery<OpnameLog>('assetopnamelog', { select: '*', order: 'scannedAt.desc', limit: 10000 }),
    ]);
    assets.value = a;
    sessions.value = s;
    opnameLogs.value = l;
  } catch (err: any) {
    console.error('[warehouse/asset-warehouse] load gagal', err);
    notification.error({ message: 'Asset Warehouse', description: err?.message || 'Gagal memuat data' });
  } finally {
    if (!silent) loading.value = false;
  }
}

// ── Modal Tambah/Edit asset ──────────────────────────────────────────────────
const assetModalOpen = ref(false);
const assetSaving = ref(false);
const editingAsset = ref<AssetRow | null>(null);
const form = ref({ kategori: '', code: '', nama: '', divisi: '', qty: 1 as number | undefined, status: 'Aktif', tanggalMasuk: dayjs().format('YYYY-MM-DD') });

function openAssetModal(a?: AssetRow | null) {
  editingAsset.value = a ?? null;
  form.value = a
    ? {
        kategori: a.kategori ?? '', code: a.code ?? '', nama: a.nama ?? '', divisi: a.divisi ?? '',
        qty: num(a.qty), status: a.status ?? 'Aktif', tanggalMasuk: (a.tanggalMasuk ?? '').slice(0, 10),
      }
    : { kategori: '', code: '', nama: '', divisi: '', qty: 1, status: 'Aktif', tanggalMasuk: dayjs().format('YYYY-MM-DD') };
  assetModalOpen.value = true;
}

async function saveAsset() {
  if (!form.value.code.trim() || !form.value.nama.trim()) { message.warning('Kode & nama asset wajib diisi'); return; }
  assetSaving.value = true;
  const payload: Record<string, any> = {
    kategori: form.value.kategori.trim(), code: form.value.code.trim(), nama: form.value.nama.trim(),
    divisi: form.value.divisi.trim(), qty: String(num(form.value.qty)),
    status: form.value.status, tanggalMasuk: form.value.tanggalMasuk,
  };
  try {
    if (editingAsset.value) {
      await fclPatch('assetwarehouse', editingAsset.value.id, payload);
      notification.success({ message: 'Asset', description: 'Asset diperbarui' });
    } else {
      await fclInsert('assetwarehouse', [{ ...payload, createdBy: 'admin', createdAt: dayjs().format('YYYY-MM-DD HH:mm:ss') }]);
      notification.success({ message: 'Asset', description: 'Asset ditambahkan' });
    }
    assetModalOpen.value = false;
    await loadAll(true);
  } catch (err: any) {
    notification.error({ message: 'Asset', description: err?.message || 'Gagal menyimpan' });
  } finally {
    assetSaving.value = false;
  }
}

function deleteAsset(a: AssetRow) {
  Modal.confirm({
    title: 'Hapus asset?', content: `${a.code} — ${a.nama}`, okText: 'Hapus', okType: 'danger',
    onOk: async () => { await fclDelete('assetwarehouse', a.id); notification.success({ message: 'Asset dihapus' }); await loadAll(true); },
  });
}

// ── Move / Print ─────────────────────────────────────────────────────────────
const moveOpen = ref(false);
const moveSaving = ref(false);
const moveTarget = ref<AssetRow | null>(null);
const moveForm = ref({ divisi: '' });

function openMove(a: AssetRow) {
  moveTarget.value = a;
  moveForm.value = { divisi: a.divisi ?? '' };
  moveOpen.value = true;
}

async function saveMove() {
  if (!moveTarget.value) return;
  moveSaving.value = true;
  try {
    const target = moveTarget.value;
    const divisi = moveForm.value.divisi.trim();
    await fclPatch('assetwarehouse', target.id, { divisi });

    // Jaga konsistensi: seluruh scan opname untuk aset ini ikut divisinya yang baru.
    const code = norm(target.code);
    const related = opnameLogs.value.filter((l) =>
      (target.id && String(l.assetId ?? '') === String(target.id)) ||
      (code && norm(l.assetCode) === code),
    );
    let synced = 0;
    for (const l of related) {
      if (String(l.divisi ?? '') !== divisi) {
        await fclPatch('assetopnamelog', l.id, { divisi });
        synced++;
      }
    }

    notification.success({
      message: 'Asset dipindahkan',
      description: synced ? `${synced} data opname ikut disinkronkan` : undefined,
    });
    moveOpen.value = false;
    await loadAll(true);
  } catch (err: any) {
    notification.error({ message: 'Pindah Asset', description: err?.message || 'Gagal memindahkan' });
  } finally {
    moveSaving.value = false;
  }
}

// Ubah status langsung dari baris asset (Rusak / Perbaikan / Aktif).
async function setAssetStatus(a: AssetRow, status: string) {
  if (String(a.status ?? '') === status) return;
  try {
    await fclPatch('assetwarehouse', a.id, { status });
    a.status = status;
    notification.success({ message: 'Status Asset', description: `${a.code || a.nama} → ${status}` });
  } catch (err: any) {
    notification.error({ message: 'Status Asset', description: err?.message || 'Gagal mengubah status' });
  }
}

// ── Print label (batch dari daftar kode) ────────────────────────────────────
const printOpen = ref(false);
const printCodes = ref('');
const printFormat = ref<'a4' | 'thermal'>('a4');

function escHtml(v: unknown): string {
  return String(v ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

// Kode asset bisa ditempel banyak sekaligus: pisahkan dengan enter, koma, titik koma, atau spasi.
function parseAssetCodes(raw: string): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const token of String(raw ?? '').split(/[\s,;]+/)) {
    const code = token.trim();
    if (!code) continue;
    const key = code.toLowerCase();
    if (seen.has(key)) continue;
    seen.add(key);
    out.push(code);
  }
  return out;
}

function matchAssetCodes(codes: string[]): { found: AssetRow[]; missing: string[] } {
  const byCode = new Map<string, AssetRow[]>();
  for (const a of assets.value) {
    const key = norm(a.code);
    if (!key) continue;
    const list = byCode.get(key);
    if (list) list.push(a);
    else byCode.set(key, [a]);
  }
  const found: AssetRow[] = [];
  const missing: string[] = [];
  for (const code of codes) {
    const hit = byCode.get(code.toLowerCase());
    if (hit?.length) found.push(...hit);
    else missing.push(code);
  }
  return { found, missing };
}

const printPreview = computed(() => matchAssetCodes(parseAssetCodes(printCodes.value)));

function openPrintModal() {
  printCodes.value = '';
  printOpen.value = true;
}

function formatTanggal(v: unknown): string {
  const s = String(v ?? '').slice(0, 10);
  if (!s) return '-';
  const d = dayjs(s);
  return d.isValid() ? d.format('DD MMM YYYY') : s;
}

async function qrHtml(code: string): Promise<string> {
  try {
    const dataUrl = await QRCode.toDataURL(code, { margin: 1, width: 320, errorCorrectionLevel: 'M' });
    return `<img src="${dataUrl}" alt="${escHtml(code)}" />`;
  } catch {
    return `<span class="qr-fallback">${escHtml(code)}</span>`;
  }
}

function infoRows(a: AssetRow, rowClass = 'row'): string {
  const rows: [string, string][] = [
    ['KODE ASSET', escHtml(a.code ?? '-')],
    ['KATEGORI', escHtml(a.kategori || '-')],
    ['DIVISI', escHtml(a.divisi || '-')],
    ['TANGGAL', escHtml(formatTanggal(a.tanggalMasuk))],
  ];
  return rows
    .map(([k, v]) => `<div class="${rowClass}"><span class="k">${k}</span><span class="sep">:</span><span class="v">${v}</span></div>`)
    .join('');
}

// A4 landscape: label kecil tersusun 5 kolom.
async function a4LabelHtml(a: AssetRow): Promise<string> {
  const nama = escHtml(String(a.nama ?? '').toUpperCase() || '-');
  const code = escHtml(a.code ?? '-');
  return `<div class="label">
    <div class="head">${nama}</div>
    <div class="body">
      <div class="qr">${await qrHtml(String(a.code ?? '-'))}</div>
      <div class="info">${infoRows(a)}</div>
    </div>
    <div class="foot">${code}</div>
  </div>`;
}

// Thermal 100×150 mm: 1 label per halaman, potret. Bagian atas 2 baris
// (nama + kode), lalu QR dan detail asset ke bawah.
async function thermalLabelHtml(a: AssetRow): Promise<string> {
  const nama = escHtml(String(a.nama ?? '').toUpperCase() || '-');
  const code = escHtml(a.code ?? '-');
  return `<div class="t-label">
    <div class="t-head">
      <div class="t-nama">${nama}</div>
      <div class="t-kode">${code}</div>
    </div>
    <div class="t-qr">${await qrHtml(String(a.code ?? '-'))}</div>
    <div class="t-info">${infoRows(a, 't-row')}</div>
  </div>`;
}

const A4_STYLE = `
  *{box-sizing:border-box}
  body{font-family:'Segoe UI',Arial,sans-serif;margin:8px;background:#fff;color:#111}
  /* Tersusun 5 kolom, kertas A4 landscape saat dicetak. */
  .sheet{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:3mm}
  .label{display:flex;flex-direction:column;border:1.5px solid #111;background:#fff;overflow:hidden;page-break-inside:avoid;break-inside:avoid}
  .head{border-bottom:1px solid #111;text-align:center;font-weight:800;font-size:6.5pt;line-height:1.25;padding:1px 3px;text-transform:uppercase;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .body{display:flex;flex:1;min-height:0}
  .qr{flex:0 0 34%;border-right:1px solid #111;display:flex;align-items:center;justify-content:center;padding:2px}
  .qr img{width:100%;height:auto;display:block;image-rendering:pixelated}
  .qr-fallback{font-family:monospace;font-size:5pt;word-break:break-all;text-align:center}
  .info{flex:1;min-width:0;display:flex;flex-direction:column}
  .row{flex:1;display:flex;align-items:center;gap:2px;padding:0 2px;font-size:5.5pt;line-height:1.35;border-bottom:1px solid #111;min-height:9px}
  .row:last-child{border-bottom:none}
  .row .k{flex:0 0 auto;font-weight:800;letter-spacing:.01em}
  .row .sep{flex:0 0 auto;font-weight:800}
  .row .v{flex:1;min-width:0;font-weight:600;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .foot{border-top:1px solid #111;text-align:center;font-weight:800;font-size:6pt;padding:1px 3px;font-family:monospace;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  @media print{
    @page{size:A4 landscape;margin:5mm}
    body{margin:0}
    .sheet{gap:2mm}
    .label{border-width:1px}
  }
  @media screen and (max-width:900px){.sheet{grid-template-columns:repeat(2,minmax(0,1fr))}}
`;

const THERMAL_STYLE = `
  *{box-sizing:border-box}
  html,body{margin:0;padding:0;background:#fff;color:#111;font-family:'Segoe UI',Arial,sans-serif}
  /* Presisi label thermal 100 mm x 150 mm, potret, 1 label per halaman. */
  .t-label{width:100mm;height:150mm;padding:4mm;display:flex;flex-direction:column;gap:2mm;overflow:hidden;page-break-after:always;break-after:page}
  .t-label:last-child{page-break-after:auto;break-after:auto}
  .t-head{border:1.5px solid #111;display:flex;flex-direction:column}
  .t-nama{text-align:center;font-weight:800;font-size:12pt;line-height:1.25;padding:1mm 2mm;border-bottom:1px solid #111;text-transform:uppercase;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .t-kode{text-align:center;font-family:monospace;font-weight:800;font-size:10pt;line-height:1.3;padding:1mm 2mm;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .t-qr{flex:1;min-height:0;border:1.5px solid #111;display:flex;align-items:center;justify-content:center;padding:2mm}
  .t-qr img{max-width:100%;max-height:100%;width:auto;height:auto;display:block;image-rendering:pixelated}
  .qr-fallback{font-family:monospace;font-size:8pt;word-break:break-all;text-align:center}
  .t-info{border:1.5px solid #111;display:flex;flex-direction:column}
  .t-row{display:flex;align-items:center;gap:1mm;padding:1.2mm 2mm;font-size:8.5pt;line-height:1.3;border-bottom:1px solid #111;min-height:7mm}
  .t-row:last-child{border-bottom:none}
  .t-row .k{flex:0 0 26mm;font-weight:800}
  .t-row .sep{font-weight:800}
  .t-row .v{flex:1;min-width:0;font-weight:700;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  @media print{
    @page{size:100mm 150mm;margin:0}
    body{margin:0}
    .t-label{padding:3mm}
  }
`;

async function printLabels(items: AssetRow[]) {
  if (!items.length) return;
  const thermal = printFormat.value === 'thermal';
  // Buka jendela lebih dulu (sinkron di klik) agar tidak diblokir popup blocker;
  // QR code dibuat async setelahnya.
  const w = window.open('', '_blank', thermal ? 'width=520,height=760' : 'width=1280,height=860');
  if (!w) { message.warning('Popup diblokir browser'); return; }
  const title = items.length === 1 ? `Label ${items[0]?.code ?? ''}` : `Label ${items.length} Asset`;
  const labels = (await Promise.all(items.map((a) => (thermal ? thermalLabelHtml(a) : a4LabelHtml(a))))).join('');
  const body = thermal ? `<div class="t-sheet">${labels}</div>` : `<div class="sheet">${labels}</div>`;
  const style = thermal ? THERMAL_STYLE : A4_STYLE;
  w.document.write(`<!doctype html><html><head><meta charset="utf-8"><title>${escHtml(title)}</title><style>${style}</style></head><body>${body}</body></html>`);
  w.document.close();
  w.focus();
  setTimeout(() => { try { w.print(); } catch { /* abaikan */ } }, 300);
}

function printLabel(a: AssetRow) {
  void printLabels([a]);
}

function doPrintFromCodes() {
  const { found, missing } = printPreview.value;
  if (!found.length) {
    message.warning(missing.length
      ? `Kode tidak ditemukan: ${missing.slice(0, 5).join(', ')}${missing.length > 5 ? '…' : ''}`
      : 'Tempel minimal 1 kode asset');
    return;
  }
  void printLabels(found);
  printOpen.value = false;
  if (missing.length) {
    notification.warning({
      message: 'Sebagian kode tidak ditemukan',
      description: `${found.length} label dicetak · ${missing.length} kode dilewati: ${missing.slice(0, 8).join(', ')}${missing.length > 8 ? '…' : ''}`,
    });
  } else {
    notification.success({ message: 'Print Asset', description: `${found.length} label dikirim ke printer` });
  }
}

// ── CSV ──────────────────────────────────────────────────────────────────────
const TEMPLATE_HEADERS = ['Kategori', 'Kode', 'Nama', 'Divisi', 'Qty', 'Status', 'Tanggal Masuk'];

function downloadCsv(filename: string, lines: string[][]) {
  const csv = lines.map((cols) => cols.map((c) => `"${String(c ?? '').replace(/"/g, '""')}"`).join(',')).join('\n');
  const url = URL.createObjectURL(new Blob(['﻿' + csv], { type: 'text/csv;charset=utf-8;' }));
  const a = document.createElement('a'); a.href = url; a.download = filename; a.click(); URL.revokeObjectURL(url);
}

function exportCsv() {
  const lines = [TEMPLATE_HEADERS];
  filteredAssets.value.forEach((a) => lines.push([a.kategori ?? '', a.code ?? '', a.nama ?? '', a.divisi ?? '', String(a.qty ?? ''), a.status ?? '', a.tanggalMasuk ?? '']));
  downloadCsv('asset-warehouse.csv', lines);
}

const importInput = ref<HTMLInputElement | null>(null);
function downloadTemplate() {
  downloadCsv('template-impor-asset-warehouse.csv', [
    TEMPLATE_HEADERS,
    ['Peralatan', 'AST-001', 'Laptop Dell Latitude', 'IT', '1', 'Aktif', dayjs().format('YYYY-MM-DD')],
    ['Kendaraan', 'AST-002', 'Forklift 3 Ton', 'Operasional', '2', 'Aktif', dayjs().format('YYYY-MM-DD')],
  ]);
  message.success('Template diunduh — isi lalu unggah lewat tombol Impor');
}

function parseCsv(text: string): string[][] {
  const lines = text.replace(/^\uFEFF/, '').split(/\r?\n/).filter((l) => l.trim());
  return lines.map((line) => (line.match(/("([^"]|"")*"|[^,])+/g) ?? [])
    .map((c) => c.replace(/^"|"$/g, '').replace(/""/g, '"').trim()));
}

async function handleImport(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0];
  if (!file) return;
  try {
    const parsed = parseCsv(await file.text());
    const header = (parsed[0] ?? []).map((h) => norm(h).replace(/\s+/g, ''));
    const col = (...names: string[]) => {
      for (const n of names) {
        const i = header.indexOf(norm(n).replace(/\s+/g, ''));
        if (i >= 0) return i;
      }
      return -1;
    };
    const iKategori = col('Kategori');
    const iCode = col('Kode', 'Kode Asset');
    const iNama = col('Nama', 'Nama Asset');
    const iDivisi = col('Divisi');
    const iQty = col('Qty');
    const iStatus = col('Status');
    const iTgl = col('Tanggal Masuk', 'TanggalMasuk');
    if (iCode < 0 || iNama < 0) {
      throw new Error('Format tidak dikenali — unduh Template terlebih dahulu');
    }
    const at = (c: string[], i: number) => (i >= 0 ? (c[i] ?? '') : '');
    const existing = new Map(assets.value.map((a) => [norm(a.code), a] as const));
    const rows: any[] = [];
    const updates: Array<{ id: string; patch: Record<string, any> }> = [];
    let invalid = 0;
    let unchanged = 0;
    for (const c of parsed.slice(1)) {
      const code = at(c, iCode);
      const nama = at(c, iNama);
      if (!code || !nama) { if (code || nama) invalid++; continue; }
      const found = existing.get(norm(code));
      if (found) {
        // Kode sudah ada → perbarui field yang diisi di CSV (selain kode).
        const patch: Record<string, any> = {};
        const put = (k: string, v: string) => { const s = v.trim(); if (s) patch[k] = s; };
        put('kategori', at(c, iKategori));
        put('nama', nama);
        put('divisi', at(c, iDivisi));
        const qtyRaw = at(c, iQty).trim();
        if (qtyRaw) patch.qty = String(num(qtyRaw) || 1);
        put('status', at(c, iStatus));
        put('tanggalMasuk', at(c, iTgl));
        if (Object.keys(patch).length) updates.push({ id: found.id, patch });
        else unchanged++;
        continue;
      }
      existing.set(norm(code), { id: '' } as AssetRow); // cegah duplikat dalam 1 file
      rows.push({
        kategori: at(c, iKategori) || '-',
        code, nama,
        divisi: at(c, iDivisi) || '',
        qty: String(num(at(c, iQty)) || 1),
        status: at(c, iStatus) || 'Aktif',
        tanggalMasuk: at(c, iTgl) || dayjs().format('YYYY-MM-DD'),
        createdBy: 'admin', createdAt: dayjs().format('YYYY-MM-DD HH:mm:ss'),
      });
    }
    if (!rows.length && !updates.length) {
      throw new Error('Tidak ada data baru atau perubahan pada file ini');
    }
    if (rows.length) await fclInsert('assetwarehouse', rows);
    for (const u of updates) await fclPatch('assetwarehouse', u.id, u.patch);
    notification.success({
      message: 'Impor Asset',
      description: `${rows.length} ditambahkan, ${updates.length} diperbarui${unchanged ? `, ${unchanged} tidak berubah` : ''}${invalid ? `, ${invalid} baris tidak lengkap` : ''}`,
    });
    await loadAll(true);
  } catch (err: any) {
    notification.error({ message: 'Impor Asset', description: err?.message || 'Gagal membaca CSV' });
  } finally {
    if (importInput.value) importInput.value.value = '';
  }
}

// ── Stock Opname (QR scanner + manual) ─────────────────────────────────────
const soTanggal = ref(dayjs().format('YYYY-MM-DD'));
const soDivisi = ref('');
// ── Daftar Tugas Stock Opname Asset ─────────────────────────────────────────
interface SoTask {
  id: string;
  nama?: string;
  divisi?: string;
  tanggal?: string;
  status?: string;
  operator?: string;
  sessionId?: string;
  createdAt?: string;
}
const tasks = ref<SoTask[]>([]);
const taskModalOpen = ref(false);
const taskDetailOpen = ref(false);
const detailTask = ref<SoTask | null>(null);
const taskForm = reactive({ nama: '', divisi: '', tanggal: dayjs().format('YYYY-MM-DD') });

async function loadTasks() {
  try {
    tasks.value = await fclQuery<SoTask>('assettask', { select: '*', order: 'createdAt.desc', limit: 1000 });
  } catch { tasks.value = []; }
}

function taskSession(t: SoTask): OpnameSession | null {
  const byId = sessions.value.find((x) => String(x.id) === String(t.sessionId ?? ''));
  if (byId) return byId;
  return sessions.value.find((x) => String(x.tanggal) === String(t.tanggal ?? '')
    && normDivisi(x.divisi) === normDivisi(t.divisi ?? '')) ?? null;
}
function taskProgress(t: SoTask): number {
  const sess = taskSession(t);
  const total = num(sess?.totalAsset);
  if (!total) return 0;
  const scanned = num(sess?.terscan) || opnameLogs.value.filter((l) => String(l.sessionId) === String(sess?.id)).length;
  return Math.min(100, Math.round((scanned / total) * 100));
}

function openTaskDetail(t: SoTask) {
  detailTask.value = t;
  taskDetailOpen.value = true;
}

const activeTask = computed(() => {
  const sess = activeSoSession.value;
  if (!sess) return null;
  const bySession = tasks.value.find((t) => String(t.sessionId ?? '') === String(sess.id));
  if (bySession) return bySession;
  return tasks.value.find((t) =>
    String(t.status ?? '') === 'Berjalan'
    && String(t.tanggal ?? '') === String(sess.tanggal ?? '')
    && normDivisi(t.divisi) === normDivisi(sess.divisi),
  ) ?? null;
});

async function selesaikanTugas(t: SoTask) {
  soTanggal.value = String(t.tanggal || dayjs().format('YYYY-MM-DD'));
  soDivisi.value = String(t.divisi || '') === 'Semua Divisi' ? '' : String(t.divisi || '');
  const sess = taskSession(t) ?? activeSoSession.value;
  if (!sess) { message.warning('Tugas ini belum memiliki sesi SO — jalankan tugas dulu'); return; }
  await selesaikanSo(sess as OpnameSession);
  await fclPatch('assettask', t.id, { status: 'Selesai' });
  await loadTasks();
}

async function resetTugas(t: SoTask) {
  soTanggal.value = String(t.tanggal || dayjs().format('YYYY-MM-DD'));
  soDivisi.value = String(t.divisi || '') === 'Semua Divisi' ? '' : String(t.divisi || '');
  if (!taskSession(t)) {
    // Tugas "Berjalan" tanpa sesi (data lama) → kembalikan agar bisa dijalankan ulang.
    await fclPatch('assettask', t.id, { status: 'Menunggu', sessionId: '' });
    await loadTasks();
    message.info('Tugas belum memiliki sesi — status dikembalikan ke Menunggu');
    return;
  }
  resetSo();
}

function openTaskModal() {
  taskForm.nama = '';
  taskForm.divisi = soDivisi.value || '';
  taskForm.tanggal = soTanggal.value || dayjs().format('YYYY-MM-DD');
  taskModalOpen.value = true;
}

async function simpanTask() {
  if (!taskForm.nama.trim()) { message.warning('Nama tugas wajib diisi'); return; }
  await fclInsert('assettask', [{
    nama: taskForm.nama.trim(),
    divisi: taskForm.divisi || 'Semua Divisi',
    tanggal: taskForm.tanggal,
    status: 'Menunggu',
    operator: namaOperator() || '-',
    createdAt: dayjs().format('YYYY-MM-DD HH:mm:ss'),
  }]);
  taskModalOpen.value = false;
  await loadTasks();
  activeTab.value = 'tugas';
  notification.success({ message: 'Tugas dibuat', description: 'Tugas langsung muncul di Daftar Tugas' });
}

async function jalankanTask(t: SoTask) {
  soTanggal.value = String(t.tanggal || dayjs().format('YYYY-MM-DD'));
  soDivisi.value = String(t.divisi || '') === 'Semua Divisi' ? '' : String(t.divisi || '');
  activeTab.value = 'opname';
  taskModalOpen.value = false;
  await fclPatch('assettask', t.id, { status: 'Berjalan', operator: namaOperator() || '-' });
  const sess = await mulaiSesi();
  if (sess) await fclPatch('assettask', t.id, { sessionId: String(sess.id) });
  await loadTasks();
}

// Buka kembali tugas yang sudah berjalan tanpa membuat sesi baru.
function lanjutkanTask(t: SoTask) {
  soTanggal.value = String(t.tanggal || dayjs().format('YYYY-MM-DD'));
  soDivisi.value = String(t.divisi || '') === 'Semua Divisi' ? '' : String(t.divisi || '');
  activeTab.value = 'opname';
}

async function hapusTask(t: SoTask) {
  await fclDelete('assettask', t.id);
  await loadTasks();
}

const manualCode = ref('');

const soDivisiOptions = computed(() =>
  [...new Set(assets.value.map((a) => String(a.divisi ?? '').trim()).filter(Boolean))].sort(),
);
// Progres hanya dihitung dari log milik sesi yang sedang berjalan.
// Tanpa sesi aktif, daftar scan kosong — log dari sesi lama tidak boleh ikut terhitung.
const soScannedCodes = computed(() =>
  new Set(logsOfSession(activeSoSession.value).map((l) => String(l.assetCode ?? '').trim().toLowerCase())),
);
const soAssets = computed(() => {
  // Denominator mengikuti divisi sesi yang berjalan (fallback ke filter halaman).
  const divSesi = String(activeSoSession.value?.divisi ?? '').trim();
  const scope = divSesi && norm(divSesi) !== 'semua divisi' ? divSesi : soDivisi.value;
  return assets.value.filter((a) => !scope || String(a.divisi ?? '') === scope);
});
const soSudah = computed(() => logsOfSession(activeSoSession.value));
const soBelum = computed(() =>
  soAssets.value.filter((a) => !soScannedCodes.value.has(String(a.code ?? '').trim().toLowerCase())),
);
const soProgress = computed(() =>
  soAssets.value.length ? Math.min(100, Math.round((soSudah.value.length / soAssets.value.length) * 100)) : 0,
);

// Sesi SO aktif = sesi berjalan untuk tanggal & divisi tugas yang sedang dibuka.
// Sesi "Berjalan" dari tanggal/divisi lain tidak lagi dianggap aktif, sehingga tidak
// memblokir tugas baru dan tidak menampilkan progres yang salah.
function normDivisi(s: unknown): string {
  const v = norm(s);
  return v === 'semua divisi' ? '' : v;
}

function sesiBerjalan(tanggal: string, divisi: string): OpnameSession | null {
  const tgl = String(tanggal ?? '');
  const div = normDivisi(divisi);
  return sessions.value.find((x) =>
    norm(x.status) === 'berjalan'
    && String(x.tanggal ?? '') === tgl
    && normDivisi(x.divisi) === div,
  ) ?? null;
}

const activeSoSession = computed(() => sesiBerjalan(soTanggal.value, soDivisi.value));

async function mulaiSesi(): Promise<OpnameSession | null> {
  const existing = sesiBerjalan(soTanggal.value, soDivisi.value);
  if (existing) {
    message.info('Sesi SO untuk tugas ini sudah berjalan — langsung scan asetnya');
    return existing;
  }
  const div = normDivisi(soDivisi.value);
  const total = assets.value.filter((a) => !div || norm(a.divisi) === div).length;
  await fclInsert('assetopnamesession', [{
    tanggal: soTanggal.value,
    divisi: soDivisi.value || 'Semua Divisi',
    status: 'Berjalan',
    totalAsset: String(total),
    terscan: '0',
    createdBy: 'admin',
    createdAt: dayjs().format('YYYY-MM-DD HH:mm:ss'),
  }]);
  notification.success({ message: 'Mulai Sesi SO', description: 'Sesi dimulai. Daftar aset siap di-scan.' });
  await loadAll(true);
  return sesiBerjalan(soTanggal.value, soDivisi.value);
}

async function recordScan(code: string, kondisi = 'Baik', qtyFisik?: number) {
  const key = String(code ?? '').trim().toLowerCase();
  if (!key) return false;
  if (soScannedCodes.value.has(key)) { message.info(`Aset ${code} sudah terscan`); return false; }
  const a = assets.value.find((x) => String(x.code ?? '').trim().toLowerCase() === key);
  // Kode yang tidak ada di master DITOLAK — tidak masuk ke Stock Opname.
  if (!a) {
    notification.warning({
      message: 'Kode Asset Ditolak',
      description: `Kode "${String(code).trim()}" tidak ditemukan di master Asset. Pastikan kode sudah terdaftar sebelum di-scan.`,
    });
    return false;
  }
  // Scan hanya boleh masuk ke sesi yang sedang aktif untuk tugas ini.
  const active = activeSoSession.value;
  if (!active) {
    notification.warning({
      message: 'Belum ada Sesi SO',
      description: 'Buka Daftar Tugas lalu klik Jalankan Tugas untuk memulai sesi sebelum scan.',
    });
    return false;
  }
  const sessionId = String(active.id);
  // Notifikasi bila aset yang di-scan bukan milik divisi tugas/sesi aktif.
  const divisiSesi = String(active.divisi ?? '').trim();
  const divisiAset = String(a?.divisi ?? '').trim();
  if (divisiSesi && norm(divisiSesi) !== 'semua divisi' && divisiAset && norm(divisiAset) !== norm(divisiSesi)) {
    notification.warning({
      message: 'Asset Divisi Lain',
      description: `Aset ${a?.code || code} milik divisi ${divisiAset}, sedangkan tugas/sesi ini untuk divisi ${divisiSesi}.`,
    });
  }
  await fclInsert('assetopnamelog', [{
    sessionId, assetId: String(a.id), assetCode: String(a.code ?? '').trim(), assetNama: String(a.nama ?? ''),
    divisi: a.divisi ?? soDivisi.value ?? '-', qtyFisik: String(qtyFisik ?? num(a.qty ?? 1)), qtySistem: String(num(a.qty)),
    kondisi, catatan: '', scannedBy: 'admin', scannedAt: dayjs().format('YYYY-MM-DD HH:mm:ss'),
  }]);
  // Hitung ulang dari log (bukan increment) agar angka terscan selalu akurat.
  const totalScan = opnameLogs.value.filter((l) => String(l.sessionId) === sessionId).length + 1;
  await fclPatch('assetopnamesession', active.id, { terscan: String(totalScan) });
  await loadAll(true);
  return true;
}

async function manualScan() {
  if (await recordScan(manualCode.value)) manualCode.value = '';
}

async function scanRow(a: { code?: string; qty?: string | number }) {
  await recordScan(String(a.code ?? ''), 'Baik', num(a.qty));
}

async function undoScan(logId: string) {
  await fclDelete('assetopnamelog', logId);
  await loadAll(true);
}

async function resetSo() {
  const session = activeSoSession.value;
  if (!session) {
    soTanggal.value = dayjs().format('YYYY-MM-DD');
    soDivisi.value = '';
    manualCode.value = '';
    message.info('Filter & input scan dikembalikan ke awal');
    return;
  }
  Modal.confirm({
    title: 'Reset sesi SO?',
    content: `Sesi ${session.tanggal} (${session.divisi || 'Semua Divisi'}) dan seluruh data scan yang belum diselesaikan akan dihapus. Sesi selesai tidak terpengaruh.`,
    okText: 'Reset',
    okType: 'danger',
    onOk: async () => {
      try {
        const logs = opnameLogs.value.filter((l) => String(l.sessionId) === String(session.id));
        for (const l of logs) await fclDelete('assetopnamelog', l.id);
        await fclDelete('assetopnamesession', session.id);
        // Tugas yang menempel ke sesi ini dikembalikan ke Menunggu agar bisa dijalankan ulang.
        const related = tasks.value.filter((t) => String(t.sessionId ?? '') === String(session.id)
          || (String(t.tanggal ?? '') === String(session.tanggal ?? '')
            && normDivisi(t.divisi) === normDivisi(session.divisi)));
        for (const t of related) await fclPatch('assettask', t.id, { status: 'Menunggu', sessionId: '' });
        manualCode.value = '';
        soTanggal.value = dayjs().format('YYYY-MM-DD');
        soDivisi.value = '';
        notification.success({ message: 'Reset', description: 'Sesi SO direset — siap memulai sesi baru' });
        await loadAll(true);
        await loadTasks();
      } catch (err: any) {
        notification.error({ message: 'Reset', description: err?.message || 'Gagal mereset sesi' });
      }
    },
  });
}

async function selesaikanSo(sesiOverride?: OpnameSession) {
  if (!activeSoSession.value && !sesiOverride) {
    message.warning('Mulai Sesi SO terlebih dahulu');
    return;
  }
  const session = sesiOverride ?? activeSoSession.value;
  if (!session) return;
  const divSesi = String(session.divisi ?? '').trim();
  const totalAsetSesi = divSesi && norm(divSesi) !== 'semua divisi'
    ? assets.value.filter((a) => String(a.divisi ?? '') === divSesi).length
    : assets.value.length;
  const scanned = opnameLogs.value.filter((l) => String(l.sessionId) === String(session.id)).length;
  await fclPatch('assetopnamesession', session.id, {
    status: 'Selesai',
    totalAsset: String(totalAsetSesi),
    terscan: String(scanned || logsOfSession(session).length),
    approvedAt: dayjs().format('YYYY-MM-DD HH:mm:ss'),
  });
  notification.success({ message: 'Selesai', description: 'Sesi SO ditutup — data langsung tampil di Hasil SO' });
  try {
    const totalAsset = num(session.totalAsset);
    const terscan = num(session.terscan);
    const pesan = [
      '*LAPORAN STOCK OPNAME ASSET WAREHOUSE SELESAI*',
      `Tanggal: ${session.tanggal || '-'}`,
      `Divisi: ${session.divisi || 'Semua Divisi'}`,
      `Total Asset: ${totalAsset}`,
      `Terscan: ${terscan}`,
      `*Selisih Sesi: ${totalAsset - terscan}*`,
      ...opnameLogs.value
        .filter((l) => String(l.sessionId) === String(session.id) && selisihFisik(l) !== 0)
        .map((l) => `• ${l.assetCode || l.assetId || '-'} ${l.assetNama || ''}\n  Sistem: ${num(l.qtySistem)} | Fisik: ${num(l.qtyFisik)} | Selisih: ${selisihFisik(l)}`),
      `Status: Selesai`,
      `Ditutup: ${dayjs().format('YYYY-MM-DD HH:mm:ss')}`,
    ].join('\n');
    const wa = await sendWaMessages(pesan, 'assetWarehouseGroup');
    if (wa.failed.length) notification.warning({ message: 'Notifikasi WhatsApp', description: `${wa.failed.length} gateway gagal` });
  } catch (err: any) {
    notification.warning({ message: 'Notifikasi WhatsApp', description: err?.message || 'Gagal mengirim laporan' });
  }
  await loadAll(true);
  hasilFilter.value = 'semua';
  highlightSessionId.value = String(session.id);
  expandedHasil.value = new Set([String(session.id)]);
  activeTab.value = 'hasil';
}

// ── Hasil Stock Opname (riwayat session) ────────────────────────────────────
const hasilFilter = ref<'semua' | 'sesuai' | 'tidak'>('semua');
const hasilDetailOpen = ref(false);
const hasilDetailSession = ref<OpnameSession | null>(null);
const highlightSessionId = ref('');
const expandedHasil = ref<Set<string>>(new Set());

function selisihOf(s: OpnameSession): number {
  return num(s.totalAsset) - num(s.terscan);
}

const hasilSessions = computed(() =>
  sessions.value
    .filter((s) => {
      const d = selisihOf(s);
      if (hasilFilter.value === 'sesuai') return d === 0;
      if (hasilFilter.value === 'tidak') return d !== 0;
      return true;
    })
    .slice()
    .sort((a, b) => String(b.tanggal ?? '').localeCompare(String(a.tanggal ?? ''))),
);

function logsOfSession(s: OpnameSession | null): OpnameLog[] {
  if (!s) return [];
  // Data baru: log tersimpan dengan sessionId. Data lama: sessionId kosong → cocokkan tanggal.
  const direct = opnameLogs.value.filter((l) => String(l.sessionId) === String(s.id));
  if (direct.length) return direct;
  const tanggal = String(s.tanggal ?? '');
  const legacy = opnameLogs.value.filter((l) =>
    (!l.sessionId || String(l.sessionId).trim() === '') && String(l.scannedAt ?? '').slice(0, 10) === tanggal,
  );
  if (legacy.length) return legacy;
  return opnameLogs.value.filter((l) => String(l.scannedAt ?? '').slice(0, 10) === tanggal);
}

const hasilDetailLogs = computed(() => logsOfSession(hasilDetailSession.value));

function missingOfSession(s: OpnameSession | null): AssetRow[] {
  if (!s) return [];
  const div = String(s.divisi ?? '').trim();
  let list = assets.value;
  if (div && norm(div) !== 'semua divisi') list = list.filter((a) => String(a.divisi ?? '').trim() === div);
  const scanned = new Set(logsOfSession(s).map((l) => String(l.assetCode ?? '').trim().toLowerCase()));
  return list.filter((a) => !scanned.has(String(a.code ?? '').trim().toLowerCase()));
}

function toggleHasil(id: string) {
  const next = new Set(expandedHasil.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  expandedHasil.value = next;
}

// ── Checklist & export hasil SO ─────────────────────────────────────────────
const selectedHasilIds = ref<Set<string>>(new Set());

function toggleHasilCheck(id: string) {
  const next = new Set(selectedHasilIds.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  selectedHasilIds.value = next;
}

const allHasilChecked = computed(() =>
  hasilSessions.value.length > 0 && hasilSessions.value.every((s) => selectedHasilIds.value.has(String(s.id))),
);

function toggleAllHasil() {
  selectedHasilIds.value = allHasilChecked.value
    ? new Set()
    : new Set(hasilSessions.value.map((s) => String(s.id)));
}

function exportHasilTerpilih() {
  const chosen = hasilSessions.value.filter((s) => selectedHasilIds.value.has(String(s.id)));
  if (!chosen.length) { message.warning('Centang minimal 1 sesi untuk diekspor'); return; }
  const header = ['TANGGAL', 'DIVISI', 'STATUS SESI', 'TOTAL ASET', 'TER-SCAN', 'SELISIH SESI', 'DIBUAT OLEH',
    'KODE ASET', 'NAMA ASET', 'JENIS DATA', 'QTY SISTEM', 'QTY FISIK', 'SELISIH ASET', 'KONDISI', 'WAKTU SCAN'];
  const lines: string[][] = [header];
  for (const ses of chosen) {
    // Divisi diekspor PER BARIS (dari log aset / master aset), bukan divisi sesi.
    // Sesi bisa berisi aset divisi lain saat scan lintas divisi.
    const base = [
      String(ses.tanggal ?? '').slice(0, 10), ses.status || '',
      String(ses.totalAsset ?? ''), String(ses.terscan ?? ''),
      String(selisihOf(ses) === 0 ? 'Sesuai' : 'Selisih ' + Math.abs(selisihOf(ses))),
      ses.createdBy || '',
    ];
    const sesDivisi = ses.divisi || 'Semua Divisi';
    for (const l of logsOfSession(ses)) {
      const divisi = String(l.divisi ?? '').trim() || sesDivisi;
      lines.push([base[0], divisi, ...base.slice(1), String(l.assetCode ?? ''), String(l.assetNama ?? ''), 'Ter-scan',
        String(l.qtySistem ?? ''), String(l.qtyFisik ?? ''), String(selisihFisik(l)), String(l.kondisi ?? ''), String(l.scannedAt ?? '')]);
    }
    for (const a of missingOfSession(ses)) {
      const divisi = String(a.divisi ?? '').trim() || sesDivisi;
      lines.push([base[0], divisi, ...base.slice(1), String(a.code ?? ''), String(a.nama ?? ''), 'Belum di-scan',
        String(num(a.qty)), '', '', '', '']);
    }
  }
  downloadCsv(`hasil-so-${dayjs().format('YYYYMMDD_HHmm')}.csv`, lines);
  notification.success({ message: 'Export Hasil SO', description: `${chosen.length} sesi diekspor (${lines.length - 1} baris data)` });
}

// Referensi dari data master bila detail scan legacy tidak tersimpan
const hasilDetailReferensi = computed(() => {
  const s = hasilDetailSession.value;
  if (!s || hasilDetailLogs.value.length) return [] as AssetRow[];
  const div = String(s.divisi ?? '');
  let list = assets.value;
  if (div && norm(div) !== 'semua divisi') list = list.filter((a) => String(a.divisi ?? '') === div);
  return list.slice(0, Math.max(1, num(s.terscan)));
});

function selisihFisik(l: OpnameLog): number {
  return num(l.qtyFisik) - num(l.qtySistem);
}

function openHasilDetail(s: OpnameSession) {
  hasilDetailSession.value = s;
  hasilDetailOpen.value = true;
}

function deleteHasil(s: OpnameSession) {
  Modal.confirm({
    title: 'Hapus laporan?',
    content: `Hapus session opname ${s.tanggal} (${s.divisi || 'Semua Divisi'})?`,
    okText: 'Hapus',
    okType: 'danger',
    onOk: async () => {
      await fclDelete('assetopnamesession', s.id);
      notification.success({ message: 'Laporan dihapus' });
      await loadAll(true);
    },
  });
}

onMounted(async () => { await loadAll(); await loadTasks(); });
</script>

<template>
  <Page auto-content-height>
    <div class="aw-panel">
      <!-- ── Header aksi ── -->
      <div class="aw-head">
        <div class="aw-title">Asset Warehouse</div>
        <div class="aw-actions">
          <input ref="importInput" type="file" accept=".csv,text/csv" class="aw-hidden-file" @change="handleImport" />
          <button class="aw-btn aw-btn-ghost" @click="downloadTemplate"><LucideFilePenLine :size="13" /> Template</button>
          <button class="aw-btn aw-btn-ghost" @click="importInput?.click()"><LucidePlus :size="13" /> Impor</button>
          <button class="aw-btn aw-btn-ghost" @click="exportCsv"><LucideDownload :size="13" /> Export</button>
          <button class="aw-btn aw-btn-ghost" @click="reportOpen = true"><LucideFilePenLine :size="13" /> Laporan</button>
          <button class="aw-btn aw-btn-accent" @click="openPrintModal"><LucidePrinter :size="13" /> Print</button>
          <button class="aw-btn aw-btn-primary" @click="openAssetModal()"><LucidePlus :size="13" /> Tambah Asset</button>
        </div>
      </div>

      <!-- ── Tabs ── -->
      <div class="aw-tabs">
        <button class="aw-tab" :class="{ 'aw-tab-active': activeTab === 'list' }" @click="activeTab = 'list'">Daftar Asset</button>
        <button class="aw-tab" :class="{ 'aw-tab-active': activeTab === 'opname' }" @click="activeTab = 'opname'">Stock Opname</button>
        <button class="aw-tab" :class="{ 'aw-tab-active': activeTab === 'hasil' }" @click="activeTab = 'hasil'">Hasil Stock Opname</button>
        <button class="aw-tab" :class="{ 'aw-tab-active': activeTab === 'tugas' }" @click="activeTab = 'tugas'">Daftar Tugas</button>
      </div>

      <!-- ── Daftar Asset ── -->
      <template v-if="activeTab === 'list' || activeTab === 'rusak' || activeTab === 'perbaikan'">
        <div class="aw-section-label">{{ activeTab === 'rusak' ? 'Asset Rusak' : activeTab === 'perbaikan' ? 'Asset Perbaikan' : 'Daftar Asset' }}</div>
        <div class="aw-section-sub">Stock Opname</div>
        <div class="aw-section-sub">Hasil Stock Opname</div>

        <div class="aw-stats">
          <div class="aw-stat"><div class="aw-stat-label">TOTAL</div><div class="aw-stat-value aw-primary">{{ stats.total }}</div></div>
          <div class="aw-stat"><div class="aw-stat-label">MARKETPLACE</div><div class="aw-stat-value">{{ stats.mp }}</div></div>
          <div class="aw-stat"><div class="aw-stat-label">DISTRIBUTOR</div><div class="aw-stat-value aw-orange">{{ stats.dist }}</div></div>
          <div class="aw-stat"><div class="aw-stat-label">KOL</div><div class="aw-stat-value aw-purple">{{ stats.kol }}</div></div>
          <div class="aw-stat"><div class="aw-stat-label">AKTIF</div><div class="aw-stat-value aw-green">{{ stats.aktif }}</div></div>
          <div class="aw-stat"><div class="aw-stat-label">RUSAK / PERBAIKAN</div><div class="aw-stat-value aw-red">{{ stats.rusak }} / {{ stats.perbaikan }}</div></div>
        </div>

        <div class="aw-filters">
          <input v-model="search" type="text" class="aw-search" placeholder="Cari Nama / Kode Asset..." />
          <select v-model="divisiFilter" class="aw-select"><option value="">Semua Divisi</option><option v-for="d in divisiOptions" :key="d" :value="d">{{ d }}</option></select>
          <select v-model="kategoriFilter" class="aw-select"><option value="">-- Kategori --</option><option v-for="k in kategoriOptions" :key="k" :value="k">{{ k }}</option></select>
          <select v-model="statusFilter" class="aw-select"><option value="">-- Status --</option><option v-for="s in statusOptions" :key="s" :value="s">{{ s }}</option></select>
        </div>

        <div class="aw-chips">
          <button class="aw-chip" :class="{ 'aw-chip-active': effectiveStatusChip === 'normal' }" @click="activeTab = 'list'; statusChip = statusChip === 'normal' ? 'semua' : 'normal'">Normal</button>
          <button class="aw-chip" :class="{ 'aw-chip-active': effectiveStatusChip === 'perbaikan' }" @click="activeTab = 'list'; statusChip = statusChip === 'perbaikan' ? 'semua' : 'perbaikan'">Perbaikan</button>
          <button class="aw-chip" :class="{ 'aw-chip-active': effectiveStatusChip === 'rusak' }" @click="activeTab = 'list'; statusChip = statusChip === 'rusak' ? 'semua' : 'rusak'">Rusak</button>
          <button class="aw-chip" :class="{ 'aw-chip-dark': effectiveStatusChip === 'semua' }" @click="activeTab = 'list'; statusChip = 'semua'">Semua</button>
        </div>

        <div class="aw-table-wrap">
          <table class="aw-table">
            <thead><tr><th>DTL</th><th>KATEGORI</th><th>TOTAL UNIT</th><th>DISTRIBUSI DIVISI</th><th class="r">STATUS RECORD</th></tr></thead>
            <tbody>
              <template v-for="g in groups" :key="g.key">
                <tr class="aw-group-row" @click="toggleExpand(g.key)">
                  <td class="c"><button class="aw-expand" @click.stop="toggleExpand(g.key)"><LucideChevronDown :size="14" :class="{ 'aw-rotate': expanded.has(g.key) }" /></button></td>
                  <td>
                    <div class="aw-group-name">{{ g.kategori || g.identity }}</div>
                    <div class="aw-group-sub">{{ g.identity }} — {{ g.items.length }} unit</div>
                  </td>
                  <td><div class="aw-qty">{{ g.total }}</div><div class="aw-unit">UNIT</div></td>
                  <td><div class="aw-sebar">Tersebar di: <b>{{ g.divisi.join(', ') || 'Tanpa Divisi' }}</b></div></td>
                  <td class="r"><span class="aw-records">{{ g.items.length }} RECORDS ›</span></td>
                </tr>
                <tr v-if="expanded.has(g.key)" class="aw-detail-row">
                  <td colspan="5">
                    <div class="aw-detail-title">RINCIAN DISTRIBUSI &amp; LOKASI RACK</div>
                    <div class="aw-detail-list">
                      <div v-for="a in g.items" :key="a.id" class="aw-asset-card" :style="{ borderLeftColor: statusColor(a.status) }">
                        <div class="aw-asset-fields">
                          <div><span class="aw-lbl">TANGGAL</span><span class="aw-val">{{ (a.tanggalMasuk || '').slice(0, 10) || '-' }}</span></div>
                          <div><span class="aw-lbl">KODE ASSET</span><span class="aw-val aw-code">{{ a.code }}</span></div>
                          <div><span class="aw-lbl">KATEGORI</span><span class="aw-val aw-teal">{{ a.kategori || '-' }}</span></div>
                          <div><span class="aw-lbl">NAMA BARANG</span><span class="aw-val">{{ a.nama }}</span></div>
                          <div><span class="aw-lbl">DIVISI</span><span class="aw-val aw-teal">{{ a.divisi || '-' }}</span></div>
                          <div><span class="aw-lbl">STATUS ASSET</span><span class="aw-val" :style="{ color: statusColor(a.status) }">{{ a.status || '-' }}</span></div>
                          <div><span class="aw-lbl">QTY</span><span class="aw-val">{{ num(a.qty) }}</span></div>
                        </div>
                        <div class="aw-asset-actions">
                          <button class="aw-btn aw-btn-danger aw-btn-xs" :disabled="a.status === 'Rusak'" @click="setAssetStatus(a, 'Rusak')">Rusak</button>
                          <button class="aw-btn aw-btn-accent aw-btn-xs" :disabled="a.status === 'Perbaikan'" @click="setAssetStatus(a, 'Perbaikan')">Perbaikan</button>
                          <button class="aw-btn aw-btn-ghost aw-btn-xs" :disabled="a.status === 'Aktif'" @click="setAssetStatus(a, 'Aktif')">Aktif</button>
                          <button class="aw-btn aw-btn-accent aw-btn-xs" @click="printLabel(a)">Cetak</button>
                          <button class="aw-btn aw-btn-ghost aw-btn-xs" @click="openMove(a)"><LucideArrowLeftRight :size="11" /> Move</button>
                          <button class="aw-btn aw-btn-ghost aw-btn-xs" @click="openAssetModal(a)"><LucidePencil :size="11" /> Edit</button>
                          <button class="aw-btn aw-btn-danger aw-btn-xs" @click="deleteAsset(a)"><LucideTrash2 :size="11" /> Hapus</button>
                        </div>
                      </div>
                    </div>
                  </td>
                </tr>
              </template>
              <tr v-if="!groups.length"><td colspan="5" class="aw-empty">Data tidak ditemukan</td></tr>
            </tbody>
          </table>
        </div>
      </template>

      <!-- ── Stock Opname ── -->
      <template v-else-if="activeTab === 'opname'">
        <div class="so-label">Stock Opname</div>

        <!-- Tanggal & divisi mengikuti tugas yang dijalankan dari Daftar Tugas -->
        <div class="so-task-info">
          <template v-if="activeTask">
            <b>Tugas:</b> {{ activeTask.nama || '-' }} &nbsp;·&nbsp;
            <b>Divisi:</b> {{ activeTask.divisi || '-' }} &nbsp;·&nbsp;
            <b>Tanggal:</b> {{ activeTask.tanggal || '-' }} &nbsp;·&nbsp;
            <b>Operator:</b> {{ activeTask.operator || '-' }}
          </template>
          <template v-else>
            Belum ada tugas yang dijalankan. Buka <b>Daftar Tugas</b> lalu klik <b>Jalankan Tugas</b>.
            <button class="aw-btn aw-btn-ghost aw-btn-xs" @click="activeTab = 'tugas'">Ke Daftar Tugas</button>
          </template>
        </div>

        <!-- Progress (hanya saat ada sesi berjalan) -->
        <template v-if="activeSoSession">
          <div class="so-progress-head">
            <b>Progress Scan:</b>
            <span>{{ soSudah.length }} / {{ soAssets.length }} Aset Ter-scan</span>
          </div>
          <div class="so-progress-track"><div class="so-progress-fill" :style="{ width: soProgress + '%' }"></div></div>
        </template>

        <!-- Sebelum sesi dimulai -->
        <div v-if="!activeSoSession" class="so-start">
          <div class="so-start-icon">📋</div>
          <div class="so-start-title">Belum ada Sesi Stock Opname</div>
          <div class="so-start-desc">Jalankan tuga dari <b>Daftar Tugas</b> untuk memulai sesi sesuai divisi & tanggal tugas.</div>
          <button class="aw-btn aw-btn-accent" @click="activeTab = 'tugas'"><LucidePlus :size="13" /> Ke Daftar Tugas</button>
        </div>

        <!-- Scanner + hasil -->
        <div v-else class="so-grid">
          <!-- QR Scanner -->
          <div class="so-scanner">
            <div class="so-card-title">Scan Aset</div>
            <div class="so-manual">
              <label>Input Manual</label>
              <div class="so-manual-row">
                <input v-model="manualCode" class="aw-input" placeholder="AST-001" @keydown.enter.prevent="manualScan" />
                <button class="aw-btn aw-btn-accent" @click="manualScan">Scan</button>
              </div>
            </div>
          </div>

          <!-- Sudah scan -->
          <div class="so-sudah">
            <div class="so-card-title">Sudah Scan ({{ soSudah.length }})</div>
            <table class="so-table">
              <thead><tr><th>#</th><th>KODE ASET</th><th>NAMA</th><th>DIVISI</th><th>QTY</th><th>KONDISI</th><th>JAM</th><th></th></tr></thead>
              <tbody>
                <tr v-for="(l, i) in soSudah" :key="l.id">
                  <td>{{ i + 1 }}</td><td class="so-code">{{ l.assetCode }}</td><td>{{ l.assetNama }}</td>
                  <td>{{ l.divisi || '-' }}</td><td>{{ l.qtyFisik }}</td><td>{{ l.kondisi }}</td>
                  <td>{{ (l.scannedAt || '').slice(11, 16) }}</td>
                  <td><button class="so-undo" title="Batalkan scan" @click="undoScan(l.id)">×</button></td>
                </tr>
                <tr v-if="!soSudah.length"><td colspan="8" class="aw-empty">Belum ada asset terscan</td></tr>
              </tbody>
            </table>
          </div>

          <!-- Belum scan -->
          <div class="so-belum">
            <div class="so-card-title">Belum Scan ({{ soBelum.length }})</div>
            <div class="so-belum-wrap">
              <table class="so-table">
                <thead><tr><th>KODE ASET</th><th>NAMA</th><th>DIVISI</th><th>QTY SISTEM</th><th>STATUS</th><th></th></tr></thead>
                <tbody>
                  <tr v-for="a in soBelum" :key="a.id">
                    <td class="so-code">{{ a.code }}</td><td>{{ a.nama }}</td><td>{{ a.divisi || '-' }}</td>
                    <td>{{ num(a.qty) }}</td>
                    <td><span class="so-status">{{ String(a.status || 'AKTIF').toUpperCase() }}</span></td>
                    <td><button class="aw-btn aw-btn-ghost aw-btn-xs" @click="scanRow(a)">Scan</button></td>
                  </tr>
                  <tr v-if="!soBelum.length"><td colspan="6" class="aw-empty">Semua asset sudah terscan</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </template>

      <!-- ── Daftar Tugas Stock Opname Asset ── -->
      <template v-else-if="activeTab === 'tugas'">
        <div class="so-label">Daftar Tugas Stock Opname Asset</div>
        <div class="hasil-panel">
          <div class="hasil-head">
            <button class="aw-btn aw-btn-accent" @click="openTaskModal"><LucidePlus :size="13" /> Buat Tugas</button>
            <span class="aw-muted">Buat tugas → langsung muncul di daftar → klik <b>Jalankan Tugas</b></span>
          </div>
          <table class="aw-table">
            <thead><tr><th>Nama Tugas</th><th>Divisi</th><th>Tanggal</th><th>Operator</th><th>Status</th><th>Progres</th><th>Aksi</th></tr></thead>
            <tbody>
              <tr v-for="t in tasks" :key="t.id">
                <td>{{ t.nama || '-' }}</td>
                <td>{{ t.divisi || '-' }}</td>
                <td>{{ t.tanggal || '-' }}</td>
                <td>{{ t.operator || '-' }}</td>
                <td><span class="aw-badge">{{ t.status || 'Menunggu' }}</span></td>
                <td>
                  <div class="aw-progress-cell">
                    <div class="so-progress-track"><div class="so-progress-fill" :style="{ width: taskProgress(t) + '%' }"></div></div>
                    <b>{{ taskProgress(t) }}%</b>
                  </div>
                </td>
                <td>
                  <button class="aw-btn aw-btn-ghost aw-btn-xs" @click="openTaskDetail(t)">Detail</button>
                  <button v-if="String(t.status ?? '') === 'Berjalan'" class="aw-btn aw-btn-primary aw-btn-xs" @click="lanjutkanTask(t)">Lanjutkan</button>
                  <button v-if="String(t.status ?? '') === 'Berjalan'" class="aw-btn aw-btn-ghost aw-btn-xs" @click="selesaikanTugas(t)">Selesai</button>
                  <button v-if="String(t.status ?? '') === 'Berjalan'" class="aw-btn aw-btn-danger aw-btn-xs" @click="resetTugas(t)">Reset</button>
                  <button v-else class="aw-btn aw-btn-primary aw-btn-xs" @click="jalankanTask(t)">Jalankan Tugas</button>
                  <button class="aw-btn aw-btn-danger aw-btn-xs" @click="hapusTask(t)">Hapus</button>
                </td>
              </tr>
              <tr v-if="!tasks.length"><td colspan="7" class="aw-empty">Belum ada tugas. Klik Buat Tugas.</td></tr>
            </tbody>
          </table>
        </div>
      </template>

      <!-- ── Hasil Stock Opname ── -->
      <template v-else>
        <div class="so-label">Hasil Stock Opname</div>
        <div class="hasil-panel">
          <div class="hasil-head">
            <div class="hasil-title">Riwayat Hasil Stock Opname · {{ selectedHasilIds.size }} dipilih</div>
            <div class="hasil-head-actions">
              <button class="aw-btn aw-btn-success aw-btn-xs" :disabled="!selectedHasilIds.size" @click="exportHasilTerpilih"><LucideDownload :size="12" /> Export Hasil SO ({{ selectedHasilIds.size }})</button>
              <button class="aw-btn aw-btn-ghost aw-btn-xs" @click="loadAll()">Refresh</button>
            </div>
          </div>
          <div class="hasil-chips">
            <button class="aw-chip" :class="{ 'aw-chip-active': hasilFilter === 'semua' }" @click="hasilFilter = 'semua'">Semua</button>
            <button class="aw-chip" :class="{ 'aw-chip-active': hasilFilter === 'sesuai' }" @click="hasilFilter = 'sesuai'">Stock Sesuai</button>
            <button class="aw-chip" :class="{ 'aw-chip-active': hasilFilter === 'tidak' }" @click="hasilFilter = 'tidak'">Stock Tidak Sesuai</button>
          </div>
        </div>
        <div class="aw-table-wrap">
          <table class="so-table hasil-table">
            <thead>
              <tr><th class="c"><input type="checkbox" class="hasil-check" :checked="allHasilChecked" @change="toggleAllHasil" title="Pilih semua" /></th><th>DTL</th><th>TANGGAL</th><th>DIVISI</th><th>TOTAL ASET</th><th>TER-SCAN</th><th>SELISIH</th><th>STATUS</th><th>DIBUAT OLEH</th><th>AKSI</th></tr>
            </thead>
            <tbody>
              <template v-for="s in hasilSessions" :key="s.id">
              <tr :class="{ 'hasil-row-new': highlightSessionId === String(s.id), 'hasil-row-picked': selectedHasilIds.has(String(s.id)) }">
                <td class="c"><input type="checkbox" class="hasil-check" :checked="selectedHasilIds.has(String(s.id))" @change="toggleHasilCheck(String(s.id))" /></td>
                <td class="c"><button class="aw-expand" @click="toggleHasil(String(s.id))"><LucideChevronDown :size="14" :class="{ 'aw-rotate': expandedHasil.has(String(s.id)) }" /></button></td>
                <td>{{ String(s.tanggal ?? '').slice(0, 10) }} <span v-if="highlightSessionId === String(s.id)" class="hasil-baru">BARU</span></td>
                <td>{{ s.divisi || '-' }}</td>
                <td>{{ s.totalAsset }}</td>
                <td>{{ s.terscan }}</td>
                <td>
                  <span class="hasil-selisih" :class="selisihOf(s) === 0 ? 'hasil-ok' : 'hasil-bad'">
                    {{ selisihOf(s) === 0 ? 'Sesuai' : 'Selisih ' + Math.abs(selisihOf(s)) }}
                  </span>
                </td>
                <td>
                  <span class="hasil-status" :class="String(s.status).toLowerCase() === 'selesai' ? 'hasil-selesai' : 'hasil-draft'">
                    {{ s.status || 'Draft' }}
                  </span>
                </td>
                <td>{{ s.createdBy || '-' }}</td>
                <td>
                  <div class="hasil-aksi">
                    <button class="aw-btn aw-btn-accent aw-btn-xs" @click="openHasilDetail(s)">Lihat</button>
                    <button class="aw-btn aw-btn-danger aw-btn-xs" @click="deleteHasil(s)">Hapus</button>
                  </div>
                </td>
              </tr>
              <tr v-if="expandedHasil.has(String(s.id))" class="hasil-detail-row">
                <td colspan="10">
                  <div class="hasil-detail-title">DATA HASIL SCAN — {{ s.divisi || 'Semua Divisi' }}</div>
                  <table class="so-table">
                    <thead><tr><th>KODE ASET</th><th>NAMA</th><th>DIVISI</th><th class="r">FISIK</th><th class="r">SISTEM</th><th class="r">SELISIH</th><th>KONDISI</th><th>JAM</th></tr></thead>
                    <tbody>
                      <tr v-for="l in logsOfSession(s)" :key="l.id" :class="{ 'hasil-row-selisih': selisihFisik(l) !== 0 }">
                        <td class="so-code">{{ l.assetCode }}</td><td>{{ l.assetNama }}</td><td>{{ l.divisi || '-' }}</td>
                        <td class="r">{{ l.qtyFisik }}</td><td class="r">{{ l.qtySistem }}</td>
                        <td class="r"><span class="hasil-selisih" :class="selisihFisik(l) === 0 ? 'hasil-ok' : 'hasil-bad'">{{ selisihFisik(l) === 0 ? 'Sesuai' : (selisihFisik(l) > 0 ? '+' : '') + selisihFisik(l) }}</span></td>
                        <td>{{ l.kondisi }}</td><td>{{ (l.scannedAt || '').slice(11,16) }}</td>
                      </tr>
                      <tr v-if="!logsOfSession(s).length"><td colspan="8" class="aw-empty">Detail scan belum tersimpan untuk sesi lama ini — klik Lihat untuk referensi aset.</td></tr>
                    </tbody>
                  </table>
                  <div class="hasil-missing-inline">
                    <div class="hasil-missing-title">Aset Belum Ter-scan / Selisih ({{ missingOfSession(s).length }})</div>
                    <div class="hasil-missing-wrap">
                      <table class="so-table">
                        <thead><tr><th>KODE ASET</th><th>NAMA</th><th>DIVISI</th><th class="r">QTY SISTEM</th><th>STATUS</th><th class="r">KETERANGAN</th></tr></thead>
                        <tbody>
                          <tr v-for="a in missingOfSession(s)" :key="a.id"><td class="so-code">{{ a.code }}</td><td>{{ a.nama }}</td><td>{{ a.divisi || '-' }}</td><td class="r">{{ num(a.qty) }}</td><td><span class="so-status">{{ String(a.status || 'AKTIF').toUpperCase() }}</span></td><td class="r"><span class="hasil-selisih hasil-bad">Belum di-scan</span></td></tr>
                          <tr v-if="!missingOfSession(s).length"><td colspan="6" class="aw-empty">Semua aset sudah ter-scan.</td></tr>
                        </tbody>
                      </table>
                    </div>
                  </div>
                </td>
              </tr>
              </template>
              <tr v-if="!hasilSessions.length"><td colspan="10" class="aw-empty">Belum ada riwayat hasil stock opname.</td></tr>
            </tbody>
          </table>
        </div>
      </template>
    </div>

    <!-- ── Modal asset ── -->
    <a-modal v-model:open="assetModalOpen" :title="editingAsset ? 'Edit Asset' : 'Tambah Asset'" :confirm-loading="assetSaving" ok-text="Simpan" cancel-text="Batal" width="620px" @ok="saveAsset">
      <div class="aw-form">
        <div class="aw-form-row"><div class="aw-field"><label>Kategori</label><input v-model="form.kategori" class="aw-input" /></div><div class="aw-field"><label>Kode Asset *</label><input v-model="form.code" class="aw-input" /></div></div>
        <div class="aw-form-row"><div class="aw-field"><label>Nama Asset *</label><input v-model="form.nama" class="aw-input" /></div><div class="aw-field"><label>Divisi</label><input v-model="form.divisi" class="aw-input" /></div></div>
        <div class="aw-form-row"><div class="aw-field"><label>Qty</label><input v-model.number="form.qty" type="number" min="0" class="aw-input" /></div></div>
        <div class="aw-form-row"><div class="aw-field"><label>Status</label><input v-model="form.status" class="aw-input" placeholder="Aktif / Rusak / Perbaikan" /></div><div class="aw-field"><label>Tanggal Masuk</label><input v-model="form.tanggalMasuk" type="date" class="aw-input" /></div></div>
      </div>
    </a-modal>

    <!-- ── Modal print label (banyak kode asset) ── -->
    <a-modal v-model:open="printOpen" title="Print Label Asset" ok-text="Print" cancel-text="Batal" width="560px" @ok="doPrintFromCodes">
      <div class="aw-form">
        <div class="aw-field">
          <label>Format Kertas</label>
          <div class="aw-formats">
            <label class="aw-format"><input v-model="printFormat" type="radio" value="a4" /> A4 Landscape — tersusun 5 kolom</label>
            <label class="aw-format"><input v-model="printFormat" type="radio" value="thermal" /> Thermal Label 100×150 mm — potret, 1 label per halaman</label>
          </div>
        </div>
        <div class="aw-field">
          <label>Tempel kode asset (bisa banyak — pisahkan dengan enter, koma, atau spasi)</label>
          <textarea
            v-model="printCodes"
            class="aw-input aw-print-input"
            rows="8"
            placeholder="Contoh:&#10;FCL-001&#10;FCL-002, FCL-003"
            @keydown.ctrl.enter.prevent="doPrintFromCodes"
          ></textarea>
        </div>
        <div class="aw-print-info">
          <span><b>{{ printPreview.found.length }}</b> asset ditemukan</span>
          <span v-if="printPreview.missing.length" class="aw-print-missing"><b>{{ printPreview.missing.length }}</b> kode tidak ditemukan</span>
        </div>
        <div v-if="printPreview.found.length" class="aw-print-preview">
          <div v-for="a in printPreview.found" :key="a.id" class="aw-print-item">
            <b>{{ a.code }}</b> — {{ a.nama }} <span class="aw-muted">({{ a.divisi || '-' }})</span>
          </div>
        </div>
        <div v-if="printPreview.missing.length" class="aw-print-missing-list">
          Tidak ditemukan: {{ printPreview.missing.join(', ') }}
        </div>
      </div>
    </a-modal>

    <!-- ── Modal move ── -->
    <a-modal v-model:open="moveOpen" title="Pindah Asset" :confirm-loading="moveSaving" ok-text="Pindahkan" cancel-text="Batal" width="460px" @ok="saveMove">
      <div class="aw-form">
        <div class="aw-field"><label>Divisi Baru</label><input v-model="moveForm.divisi" class="aw-input" list="aw-move-divisi" placeholder="Pilih atau ketik divisi" /></div>
        <datalist id="aw-move-divisi"><option v-for="d in divisiOptions" :key="d" :value="d" /></datalist>
        <p class="aw-muted" style="margin-top:8px">Data scan stock opname untuk aset ini akan ikut disinkronkan ke divisi baru.</p>
      </div>
    </a-modal>

    <!-- ── Modal laporan ── -->
    <a-modal v-model:open="reportOpen" title="Laporan Stock Opname" ok-text="Tutup" :footer="null" cancel-text="Batal" width="640px" @ok="reportOpen = false">
      <div class="aw-report">
        <div v-for="s in sessions" :key="s.id" class="aw-report-item">
          <b>{{ s.tanggal }}</b> — {{ s.divisi || 'Semua Divisi' }} · status: {{ s.status }} · total {{ s.totalAsset }} · terscan {{ s.terscan }}
        </div>
        <div v-if="!sessions.length" class="aw-empty">Belum ada laporan.</div>
      </div>
    </a-modal>

    <!-- ── Modal detail hasil opname ── -->
    <a-modal v-model:open="hasilDetailOpen" :title="'Detail Opname — ' + (hasilDetailSession?.tanggal || '')" ok-text="Tutup" :footer="null" cancel-text="Batal" width="760px" @ok="hasilDetailOpen = false">
      <div class="hasil-detail-meta">
        Divisi: <b>{{ hasilDetailSession?.divisi || 'Semua Divisi' }}</b> · Total: <b>{{ hasilDetailSession?.totalAsset }}</b> · Ter-scan: <b>{{ hasilDetailSession?.terscan }}</b>
      </div>
      <div class="hasil-detail-cards">
        <div><span>TOTAL ASET</span><b>{{ hasilDetailSession?.totalAsset }}</b></div>
        <div><span>TER-SCAN</span><b class="aw-green">{{ hasilDetailSession?.terscan }}</b></div>
        <div><span>SELISIH</span><b :class="num(hasilDetailSession?.totalAsset) - num(hasilDetailSession?.terscan) === 0 ? 'aw-green' : 'aw-red'">
          {{ num(hasilDetailSession?.totalAsset) - num(hasilDetailSession?.terscan) === 0 ? 'Sesuai' : 'Selisih ' + Math.abs(num(hasilDetailSession?.totalAsset) - num(hasilDetailSession?.terscan)) }}
        </b></div>
        <div><span>STATUS</span><b>{{ hasilDetailSession?.status || '-' }}</b></div>
      </div>
      <template v-if="hasilDetailLogs.length">
        <div class="hasil-detail-note hasil-detail-note-green">
          Selisih per aset = <b>Qty Fisik − Qty Sistem</b>. Baris dengan selisih ditandai merah.
        </div>
        <table class="so-table">
          <thead><tr><th>KODE ASET</th><th>NAMA</th><th>DIVISI</th><th class="r">FISIK</th><th class="r">SISTEM</th><th class="r">SELISIH</th><th>KONDISI</th><th>JAM</th></tr></thead>
          <tbody>
            <tr v-for="l in hasilDetailLogs" :key="l.id" :class="{ 'hasil-row-selisih': selisihFisik(l) !== 0 }">
              <td class="so-code">{{ l.assetCode }}</td><td>{{ l.assetNama }}</td><td>{{ l.divisi || '-' }}</td>
              <td class="r"><b>{{ l.qtyFisik }}</b></td><td class="r">{{ l.qtySistem }}</td>
              <td class="r">
                <span class="hasil-selisih" :class="selisihFisik(l) === 0 ? 'hasil-ok' : 'hasil-bad'">
                  {{ selisihFisik(l) === 0 ? 'Sesuai' : (selisihFisik(l) > 0 ? '+' : '') + selisihFisik(l) }}
                </span>
              </td>
              <td>{{ l.kondisi }}</td><td>{{ (l.scannedAt || '').slice(11,16) }}</td>
            </tr>
          </tbody>
        </table>
      <!-- Daftar aset yang belum ter-scan = sumber selisih -->
      <div class="hasil-missing">
        <div class="hasil-missing-title">Aset Belum Ter-scan / Selisih ({{ missingOfSession(hasilDetailSession).length }})</div>
        <div class="hasil-detail-note">
          Selisih <b>{{ Math.abs(num(hasilDetailSession?.totalAsset) - num(hasilDetailSession?.terscan)) }}</b>
          = {{ hasilDetailSession?.totalAsset }} total − {{ hasilDetailSession?.terscan }} ter-scan. Berikut daftar aset yang belum di-scan:
        </div>
        <div class="hasil-missing-wrap">
          <table class="so-table">
            <thead><tr><th>KODE ASET</th><th>NAMA</th><th>DIVISI</th><th class="r">QTY SISTEM</th><th>STATUS</th><th class="r">KETERANGAN</th></tr></thead>
            <tbody>
              <tr v-for="a in missingOfSession(hasilDetailSession)" :key="a.id">
                <td class="so-code">{{ a.code }}</td><td>{{ a.nama }}</td><td>{{ a.divisi || '-' }}</td>
                <td class="r">{{ num(a.qty) }}</td><td><span class="so-status">{{ String(a.status || 'AKTIF').toUpperCase() }}</span></td>
                <td class="r"><span class="hasil-selisih hasil-bad">Belum di-scan</span></td>
              </tr>
              <tr v-if="!missingOfSession(hasilDetailSession).length"><td colspan="6" class="aw-empty">Semua aset sudah ter-scan — tidak ada selisih.</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      </template>
      <template v-else>
        <div class="hasil-detail-note">Detail scan per aset belum tersimpan untuk sesi lama ini. Berikut referensi aset dari data master (divisi: {{ hasilDetailSession?.divisi || 'Semua Divisi' }}):</div>
        <table class="so-table">
          <thead><tr><th>KODE ASET</th><th>NAMA</th><th>DIVISI</th><th class="r">QTY SISTEM</th><th class="r">SELISIH</th><th>STATUS</th></tr></thead>
          <tbody>
            <tr v-for="a in hasilDetailReferensi" :key="a.id"><td class="so-code">{{ a.code }}</td><td>{{ a.nama }}</td><td>{{ a.divisi || '-' }}</td><td class="r">{{ num(a.qty) }}</td><td class="r aw-muted">—</td><td><span class="so-status">{{ String(a.status || 'AKTIF').toUpperCase() }}</span></td></tr>
            <tr v-if="!hasilDetailReferensi.length"><td colspan="6" class="aw-empty">Tidak ada data aset pada divisi ini.</td></tr>
          </tbody>
        </table>
      </template>
    </a-modal>

    <a-modal v-model:open="taskDetailOpen" title="Detail Tugas Stock Opname" ok-text="Tutup" :footer="null">
      <div v-if="detailTask" class="task-detail">
        <div class="task-detail-row"><span>Nama Tugas</span><b>{{ detailTask.nama || '-' }}</b></div>
        <div class="task-detail-row"><span>Divisi</span><b>{{ detailTask.divisi || '-' }}</b></div>
        <div class="task-detail-row"><span>Tanggal</span><b>{{ detailTask.tanggal || '-' }}</b></div>
        <div class="task-detail-row"><span>Operator</span><b>{{ detailTask.operator || '-' }}</b></div>
        <div class="task-detail-row"><span>Status</span><b>{{ detailTask.status || 'Menunggu' }}</b></div>
        <div class="task-detail-row"><span>Progres</span><b>{{ taskProgress(detailTask) }}%</b></div>
        <div class="so-progress-track"><div class="so-progress-fill" :style="{ width: taskProgress(detailTask) + '%' }"></div></div>
        <div class="task-detail-row"><span>Total Aset</span><b>{{ num(taskSession(detailTask)?.totalAsset) }}</b></div>
        <div class="task-detail-row"><span>Ter-scan</span><b>{{ num(taskSession(detailTask)?.terscan) || opnameLogs.filter((l) => String(l.sessionId) === String(taskSession(detailTask)?.id)).length }}</b></div>
      </div>
    </a-modal>

    <a-modal v-model:open="taskModalOpen" title="Buat Tugas Stock Opname Asset" ok-text="Buat Tugas" cancel-text="Batal" @ok="simpanTask">
      <div class="so-form">
        <label class="so-field"><span>Nama Tugas</span><input v-model="taskForm.nama" class="aw-input" placeholder="Mis. Opname Divisi Marketplace" /></label>
        <label class="so-field">
          <span>Divisi</span>
          <select v-model="taskForm.divisi" class="aw-input">
            <option value="">Semua Divisi</option>
            <option v-for="d in soDivisiOptions" :key="d" :value="d">{{ d }}</option>
          </select>
        </label>
        <label class="so-field"><span>Tanggal</span><input v-model="taskForm.tanggal" type="date" class="aw-input" /></label>
      </div>
    </a-modal>
  </Page>
</template>

<style scoped>
/* Asset Warehouse — token tema vben */
.aw-panel { background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; }
.aw-head { display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap; padding: 14px 16px; }
.aw-title { font-size: 14px; font-weight: 800; color: hsl(var(--foreground)); }
.aw-actions { display: flex; gap: 6px; flex-wrap: wrap; }
.aw-hidden-file { display: none; }
.aw-btn {
  display: inline-flex; align-items: center; justify-content: center; gap: 5px;
  border: 1px solid hsl(var(--border)); background: hsl(var(--muted)); color: hsl(var(--foreground));
  font-size: 12px; font-weight: 700; padding: 6px 12px; border-radius: 6px; cursor: pointer; white-space: nowrap;
}
.aw-btn:hover { filter: brightness(0.96); }
.aw-btn-xs { padding: 3px 8px; font-size: 10px; }
.aw-btn-primary { background: hsl(var(--primary)); border-color: hsl(var(--primary)); color: hsl(var(--primary-foreground)); }
.aw-btn-accent { background: hsl(var(--warning)); border-color: hsl(var(--warning)); color: hsl(var(--warning-foreground)); }
.aw-btn-danger { background: hsl(var(--destructive)); border-color: hsl(var(--destructive)); color: hsl(var(--destructive-foreground)); }

.aw-tabs { display: flex; gap: 18px; border-bottom: 1px solid hsl(var(--border)); padding: 0 16px; }
.aw-tab { border: none; background: transparent; color: hsl(var(--muted-foreground)); font-size: 12px; font-weight: 700; padding: 8px 0; cursor: pointer; border-bottom: 2px solid transparent; }
.aw-tab-active { color: hsl(var(--foreground)); border-bottom-color: hsl(var(--border)); }
.aw-tab-rusak { color: hsl(var(--destructive)); }
.aw-tab-perbaikan { color: hsl(var(--warning)); }
.aw-section-label { color: hsl(var(--warning)); font-size: 12px; font-weight: 800; margin: 14px 16px 6px; border-bottom: 2px solid hsl(var(--warning)); display: inline-block; }
.aw-section-sub { color: hsl(var(--muted-foreground)); font-size: 11px; margin: 4px 16px; }

.aw-stats { display: grid; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 8px; padding: 10px 16px; }
.aw-stat { background: hsl(var(--muted)); border: 1px solid hsl(var(--border)); border-radius: 6px; padding: 10px 12px; }
.aw-stat-label { font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.aw-stat-value { font-size: 20px; font-weight: 800; margin-top: 4px; color: hsl(var(--foreground)); }
.aw-primary { color: hsl(var(--warning)); }
.aw-orange { color: hsl(var(--warning)); }
.aw-purple { color: #a78bfa; }
.aw-green { color: hsl(var(--success)); }
.aw-red { color: hsl(var(--destructive)); }

.aw-filters { display: flex; gap: 8px; flex-wrap: wrap; padding: 0 16px 10px; }
.aw-search { flex: 1; min-width: 220px; height: 34px; padding: 2px 10px; border-radius: 6px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; outline: none; }
.aw-search:focus { border-color: hsl(var(--primary)); }
.aw-select { height: 34px; min-width: 140px; padding: 2px 8px; border-radius: 6px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; outline: none; }
.aw-chips { display: flex; gap: 6px; padding: 0 16px 10px; }
.aw-chip { border: 1px solid hsl(var(--border)); background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); font-size: 11px; font-weight: 700; padding: 4px 12px; border-radius: 6px; cursor: pointer; }
.aw-chip-active { background: hsl(var(--warning) / 0.16); color: hsl(var(--warning)); border-color: hsl(var(--warning)); }
.aw-chip-dark { background: hsl(var(--accent)); color: hsl(var(--foreground)); }

.aw-table-wrap { overflow-x: auto; border-top: 1px solid hsl(var(--border)); }
.aw-table { width: 100%; min-width: 900px; border-collapse: collapse; font-size: 12px; }
.aw-table th { background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); font-size: 10px; font-weight: 800; letter-spacing: 0.04em; text-align: left; padding: 10px 12px; border-bottom: 1px solid hsl(var(--border)); }
.aw-table th.r, .aw-table td.r { text-align: right; }
.aw-table th.c, .aw-table td.c { text-align: center; }
.aw-table td { padding: 10px 12px; border-bottom: 1px solid hsl(var(--border)); color: hsl(var(--foreground)); vertical-align: middle; }
.aw-group-row { cursor: pointer; }
.aw-group-row:hover { background: hsl(var(--accent)); }
.aw-expand { width: 24px; height: 24px; border-radius: 999px; border: 1px solid hsl(var(--border)); background: hsl(var(--muted)); color: hsl(var(--primary)); display: inline-flex; align-items: center; justify-content: center; cursor: pointer; }
.aw-rotate { transform: rotate(180deg); }
.aw-group-name { font-size: 13px; font-weight: 800; color: hsl(var(--warning)); text-transform: uppercase; letter-spacing: 0.04em; }
.aw-group-sub { font-size: 10px; color: hsl(var(--muted-foreground)); margin-top: 2px; }
.aw-qty { font-size: 16px; font-weight: 800; color: hsl(var(--success)); }
.aw-unit { font-size: 9px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.aw-sebar { font-size: 11px; color: hsl(var(--muted-foreground)); }
.aw-sebar b { color: hsl(var(--success)); }
.aw-records { font-size: 10px; font-weight: 800; background: hsl(var(--success) / 0.14); color: hsl(var(--success)); border-radius: 6px; padding: 4px 10px; }
.aw-empty { text-align: center; color: hsl(var(--muted-foreground)); padding: 24px 8px; }
.aw-table-simple td { white-space: nowrap; }

.aw-detail-row td { background: hsl(var(--muted) / 0.4); }
.aw-detail-title { font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); text-transform: uppercase; border-left: 3px solid hsl(var(--success)); padding-left: 8px; margin-bottom: 10px; }
.aw-detail-list { display: flex; flex-direction: column; gap: 8px; }
.aw-asset-card { border-left: 3px solid hsl(var(--success)); background: hsl(var(--card)); border-radius: 4px; padding: 10px; display: flex; justify-content: space-between; gap: 10px; flex-wrap: wrap; }
.aw-asset-fields { display: flex; flex-wrap: wrap; gap: 14px; }
.aw-asset-fields > div { display: flex; flex-direction: column; gap: 2px; }
.aw-print-input { height: auto; min-height: 150px; padding: 8px 10px; font-family: monospace; line-height: 1.6; resize: vertical; }
.aw-formats { display: flex; flex-direction: column; gap: 6px; padding: 8px 10px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--muted) / 0.4); }
.aw-format { display: flex; align-items: center; gap: 8px; font-size: 12px; font-weight: 600; color: hsl(var(--foreground)); cursor: pointer; }
.aw-format input { accent-color: hsl(var(--primary)); width: 15px; height: 15px; cursor: pointer; }
.aw-print-info { display: flex; gap: 12px; align-items: center; font-size: 11px; color: hsl(var(--muted-foreground)); }
.aw-print-info b { color: hsl(var(--foreground)); }
.aw-print-missing { color: hsl(var(--destructive)); }
.aw-print-missing b { color: hsl(var(--destructive)); }
.aw-print-preview { max-height: 200px; overflow-y: auto; border: 1px solid hsl(var(--border)); border-radius: 6px; padding: 6px 8px; display: flex; flex-direction: column; gap: 4px; }
.aw-print-item { font-size: 11px; color: hsl(var(--foreground)); }
.aw-print-missing-list { font-size: 11px; color: hsl(var(--destructive)); word-break: break-word; }
.aw-lbl { font-size: 9px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.aw-val { font-size: 11px; color: hsl(var(--foreground)); }
.aw-code { font-family: monospace; color: hsl(var(--primary)); font-weight: 700; }
.aw-teal { color: hsl(var(--success)); }
.aw-asset-actions { display: flex; gap: 4px; align-items: center; }

.aw-subhead { display: flex; justify-content: space-between; align-items: center; gap: 10px; padding: 14px 16px; color: hsl(var(--foreground)); font-size: 12px; }
.aw-report { display: flex; flex-direction: column; gap: 6px; }
.aw-report-item { background: hsl(var(--muted)); border: 1px solid hsl(var(--border)); border-radius: 6px; padding: 8px 10px; font-size: 12px; }

.aw-form { display: flex; flex-direction: column; gap: 12px; padding-top: 4px; }
.aw-form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.aw-field label { display: block; font-size: 11px; font-weight: 700; color: hsl(var(--muted-foreground)); margin-bottom: 4px; }
.aw-badge { display: inline-block; font-size: 10px; font-weight: 800; padding: 3px 9px; border-radius: 999px; background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); white-space: nowrap; }
.so-task-info { margin: 0 16px 12px; padding: 10px 12px; font-size: 11px; background: hsl(var(--muted)); border: 1px solid hsl(var(--border)); border-radius: 6px; color: hsl(var(--foreground)); }
.aw-progress-cell { display: flex; align-items: center; gap: 8px; min-width: 160px; }
.aw-progress-cell .so-progress-track { flex: 1; min-width: 70px; margin: 0; }
.aw-progress-cell b { font-size: 10px; min-width: 30px; text-align: right; }
.task-detail .so-progress-track { margin: 0; }
.task-detail { display: flex; flex-direction: column; gap: 10px; padding-top: 4px; }
.task-detail-row { display: flex; justify-content: space-between; gap: 12px; font-size: 12px; }
.task-detail-row > span { color: hsl(var(--muted-foreground)); }
.so-form { display: flex; flex-direction: column; gap: 12px; padding-top: 4px; }
.so-field { display: flex; flex-direction: column; gap: 5px; }
.so-field > span { font-size: 11px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.aw-input { height: 32px; width: 100%; padding: 4px 9px; border-radius: 6px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; outline: none; }
.aw-input:focus { border-color: hsl(var(--primary)); }

@media (max-width: 1100px) {
  .aw-stats { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}

/* ── Stock Opname QR scanner ── */
.so-label { color: hsl(var(--warning)); font-size: 12px; font-weight: 800; margin: 14px 16px 6px; border-bottom: 2px solid hsl(var(--warning)); display: inline-block; padding-bottom: 2px; }
.so-filter { display: flex; gap: 10px; align-items: end; flex-wrap: wrap; margin: 12px 16px; padding: 12px; background: hsl(var(--muted)); border: 1px solid hsl(var(--border)); border-radius: 6px; }
.so-filter-item { display: flex; flex-direction: column; gap: 4px; }
.so-filter-item label { font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.so-filter-item .aw-input { width: 220px; height: 34px; }
.so-laporan { margin-left: auto; }
.so-progress-head { display: flex; justify-content: space-between; gap: 10px; font-size: 11px; padding: 0 16px 6px; color: hsl(var(--foreground)); }
.so-progress-head span { color: hsl(var(--muted-foreground)); }
.so-progress-track { height: 6px; margin: 0 16px 12px; background: hsl(var(--muted)); border-radius: 999px; overflow: hidden; }
.so-progress-fill { height: 100%; background: hsl(var(--success)); transition: width 0.3s; }

.so-grid { display: grid; grid-template-columns: 340px 1fr; gap: 12px; padding: 0 16px 16px; }
.so-scanner { background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 6px; padding: 12px; }
.so-card-title { font-size: 12px; font-weight: 800; color: hsl(var(--foreground)); margin-bottom: 10px; }
.so-video { width: 100%; height: 100%; object-fit: cover; }
.so-link { background: hsl(var(--muted)); color: hsl(var(--foreground)); border: 1px solid hsl(var(--border)); font-size: 11px; font-weight: 700; padding: 6px 10px; border-radius: 4px; cursor: pointer; }
.so-manual { margin-top: 10px; }
.so-manual label { display: block; font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); margin-bottom: 4px; }
.so-manual-row { display: flex; gap: 6px; }

.so-sudah, .so-belum { background: hsl(var(--card)); border: 1px solid hsl(var(--success)); border-radius: 6px; padding: 10px 12px; }
.so-scanner { grid-column: 1; grid-row: 1 / span 2; }
.so-sudah { grid-column: 2; grid-row: 1; }
.so-belum { grid-column: 2; grid-row: 2; }
.so-belum { border-color: hsl(var(--warning)); }
.so-sudah .so-card-title { color: hsl(var(--success)); }
.so-belum .so-card-title { color: hsl(var(--warning)); }
.so-belum-wrap { max-height: 420px; overflow-y: auto; }
.so-table { width: 100%; border-collapse: collapse; font-size: 11px; }
.so-table th { background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); font-size: 10px; font-weight: 800; text-align: left; padding: 6px 8px; border-bottom: 1px solid hsl(var(--border)); }
.so-table td { padding: 6px 8px; border-bottom: 1px solid hsl(var(--border)); color: hsl(var(--foreground)); white-space: nowrap; }
.so-code { font-family: monospace; color: hsl(var(--primary)); font-weight: 700; }
.so-status { background: hsl(var(--destructive) / 0.14); color: hsl(var(--destructive)); font-size: 9px; font-weight: 800; padding: 2px 8px; border-radius: 999px; }
.so-undo { border: none; background: transparent; color: hsl(var(--destructive)); font-size: 16px; cursor: pointer; }
@media (max-width: 1100px) { .so-grid { grid-template-columns: 1fr; } }


/* ── Hasil Stock Opname ── */
.hasil-panel { margin: 0 16px 12px; padding: 12px; background: hsl(var(--muted)); border: 1px solid hsl(var(--border)); border-radius: 6px; }
.hasil-head { display: flex; justify-content: space-between; align-items: center; gap: 10px; margin-bottom: 10px; }
.hasil-title { font-size: 12px; font-weight: 800; color: hsl(var(--foreground)); }
.hasil-chips { display: flex; gap: 6px; }
.hasil-table th, .hasil-table td { padding: 9px 12px; }
.hasil-selisih, .hasil-status { display: inline-block; font-size: 10px; font-weight: 800; padding: 3px 9px; border-radius: 999px; white-space: nowrap; }
.hasil-ok { background: hsl(var(--success) / 0.14); color: hsl(var(--success)); }
.hasil-bad { background: hsl(var(--destructive) / 0.14); color: hsl(var(--destructive)); }
.hasil-selesai { background: hsl(var(--success) / 0.14); color: hsl(var(--success)); }
.hasil-draft { background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); border: 1px solid hsl(var(--border)); }
.hasil-aksi { display: flex; gap: 4px; }
.hasil-detail-meta { font-size: 11px; color: hsl(var(--muted-foreground)); margin-bottom: 10px; }

.hasil-detail-cards { display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; margin-bottom: 10px; }
.hasil-detail-cards > div { background: hsl(var(--muted)); border: 1px solid hsl(var(--border)); border-radius: 6px; padding: 8px 10px; display: flex; flex-direction: column; gap: 3px; }
.hasil-detail-cards span { font-size: 9px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.hasil-detail-cards b { font-size: 15px; color: hsl(var(--foreground)); }
.hasil-detail-note { font-size: 11px; color: hsl(var(--warning)); background: hsl(var(--warning) / 0.1); border: 1px solid hsl(var(--warning) / 0.3); border-radius: 6px; padding: 8px 10px; margin-bottom: 10px; }

.so-start { margin: 0 16px 16px; padding: 40px 16px; text-align: center; background: hsl(var(--card)); border: 1px dashed hsl(var(--warning)); border-radius: 8px; }
.so-start-icon { font-size: 34px; margin-bottom: 8px; }
.so-start-title { font-size: 14px; font-weight: 800; color: hsl(var(--foreground)); }
.so-start-desc { font-size: 11px; color: hsl(var(--muted-foreground)); margin: 6px 0 14px; }

.hasil-detail-note-green { background: hsl(var(--success) / 0.1); border-color: hsl(var(--success) / 0.3); color: hsl(var(--success)); }
.hasil-row-selisih { background: hsl(var(--destructive) / 0.08) !important; }
.aw-muted { color: hsl(var(--muted-foreground)); }

.hasil-row-new { background: hsl(var(--primary) / 0.08) !important; }
.hasil-baru { font-size: 9px; font-weight: 800; background: hsl(var(--primary)); color: hsl(var(--primary-foreground)); border-radius: 4px; padding: 2px 6px; margin-left: 6px; }
.hasil-detail-row td { background: hsl(var(--muted) / 0.4); }
.hasil-detail-title { font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); text-transform: uppercase; margin-bottom: 8px; }

.hasil-missing { margin-top: 12px; }
.hasil-missing-title { font-size: 11px; font-weight: 800; color: hsl(var(--destructive)); margin-bottom: 6px; }
.hasil-missing-wrap { max-height: 240px; overflow-y: auto; border: 1px solid hsl(var(--border)); border-radius: 6px; }
.hasil-missing-inline { margin-top: 10px; }

.hasil-head-actions { display: flex; gap: 6px; }
.hasil-check { accent-color: hsl(var(--primary)); width: 15px; height: 15px; cursor: pointer; }
.hasil-row-picked { background: hsl(var(--primary) / 0.06) !important; }
/* ── Mobile / layar sempit ─────────────────────────────────────────────────── */
@media (max-width: 767px) {
  .aw-tabs { overflow-x: auto; flex-wrap: nowrap; -webkit-overflow-scrolling: touch; }
  .aw-tab { flex: 0 0 auto; white-space: nowrap; }
  .so-task-info { margin: 0 10px 10px; line-height: 1.7; }
  .so-progress-head { margin: 0 10px 6px; }
  .so-progress-track { margin: 0 10px 12px; }
  .so-grid { grid-template-columns: 1fr !important; padding: 0 10px 12px; gap: 10px; }
  .so-scanner, .so-sudah, .so-belum { grid-column: auto !important; grid-row: auto !important; min-width: 0; }
  .so-manual-row { flex-wrap: wrap; }
  .so-manual-row .aw-input { min-width: 0; flex: 1; }
  .so-manual-row .aw-btn { flex: 0 0 auto; min-height: 36px; }
  .so-sudah, .so-belum { overflow-x: auto; -webkit-overflow-scrolling: touch; padding: 10px; }
  .so-belum-wrap { max-height: none; overflow: auto; }
  .so-table { min-width: 520px; }
  .so-table th, .so-table td { padding: 6px; font-size: 10px; }
  .so-start { margin: 0 10px 12px; padding: 16px 12px; }
  .so-card-title { font-size: 12px; }
  .aw-btn { min-height: 34px; }
  .hasil-panel { margin: 0 10px 12px; padding: 10px; overflow-x: auto; }
  .hasil-head { flex-wrap: wrap; }
}
</style>

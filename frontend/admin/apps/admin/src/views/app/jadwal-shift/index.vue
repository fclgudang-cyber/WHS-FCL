<script lang="ts" setup>
/**
 * Jadwal Shift / Roster — layout seperti aplikasi FCL asli:
 * filter bulan, divisi, nama + aksi Refresh/Setelan Jam/Template/Export/Import,
 * legenda shift, ringkasan harian, grid karyawan × hari dengan sel berwarna,
 * klik sel untuk ganti shift. Semua warna memakai token tema + warna shift.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

import { Page } from '@vben/common-ui';
import {
  LucideCloudDownload,
  LucideCloudUpload,
  LucideCopy,
  LucideDownload,
  LucidePlus,
  LucideRefreshCw,
  LucideSheet,
} from '@vben/icons';

import { Modal, notification } from 'ant-design-vue';
import dayjs from 'dayjs';
import * as XLSX from 'xlsx';

import {
  fclDelete,
  fclDeleteWhere,
  fclInsert,
  fclJadwalSheetPull,
  fclJadwalSheetSync,
  fclJadwalSheetTest,
  fclPatch,
  fclQuery,
} from '#/api/warehouse';
import FclCrud from '#/components/warehouse/warehouse-crud.vue';

import { DEFAULT_GOOGLE_SHEET_TAB, buildAppsScriptSource } from './google-sheet';
import { buildRosterPatch, normalizeRosterName, parseRosterSheet } from './import-roster';

interface RosterRow {
  id: string;
  Bulan?: string;
  Nama?: string;
  Jabatan?: string;
  Divisi?: string;
  [key: string]: any;
}
interface KaryawanRow {
  id: string;
  nama?: string | null;
  divisi?: string | null;
  jabatan?: string | null;
  status?: string | null;
}

const month = ref(dayjs().format('YYYY-MM'));
const divisiFilter = ref('');
const nameFilter = ref('');
const summaryDay = ref(dayjs().date());
const loading = ref(true);
const rows = ref<RosterRow[]>([]);
const karyawanList = ref<KaryawanRow[]>([]);
const syncing = ref(false);
const settingsOpen = ref(false);
const importInput = ref<HTMLInputElement | null>(null);

// ── Sinkron Google Sheet (Apps Script Web App) ──
const sheetOpen = ref(false);
const sheetUrl = ref('');
const sheetSecret = ref('');
const sheetName = ref(DEFAULT_GOOGLE_SHEET_TAB);
const sheetConfigId = ref<number | string | null>(null);
const sheetSavedUrl = ref('');
const sheetConfigured = computed(() => !!sheetSavedUrl.value.trim());
const sheetSaving = ref(false);
const sheetSyncing = ref(false);
const sheetPulling = ref(false);
const sheetScriptCopied = ref(false);
const sheetStatus = ref('');
const sheetStatusOk = ref(true);
const sheetLastSync = ref('');
const sheetScript = buildAppsScriptSource();
let sheetCopyTimer: ReturnType<typeof setTimeout> | null = null;

async function loadSheetConfig() {
  try {
    const list = await fclQuery<any>('jadwal_sheet', { select: '*', order: 'id.asc', limit: 1 });
    const row = list[0];
    if (!row) {
      sheetConfigId.value = null;
      sheetSavedUrl.value = '';
      return;
    }
    sheetConfigId.value = row.id ?? null;
    sheetUrl.value = String(row.webappUrl ?? '').trim();
    sheetSecret.value = String(row.secret ?? '').trim();
    sheetName.value = String(row.sheetName ?? '').trim() || DEFAULT_GOOGLE_SHEET_TAB;
    sheetSavedUrl.value = sheetUrl.value;
  } catch (err) {
    console.warn('[jadwal-shift] loadSheetConfig', err);
  }
}

async function openSheetSettings() {
  await loadSheetConfig();
  sheetOpen.value = true;
}

// Kode jadwal pendek dari template (P/P1/S/OFF) → nama shift aplikasi.
function mapShiftCode(raw: string): string {
  const value = String(raw ?? '').trim();
  if (!value) return '';
  const up = value.toUpperCase();
  const map: Record<string, string> = {
    P: 'PAGI',
    'P-KT': 'PAGI',
    P1: 'PAGI',
    'P1-KT': 'PAGI',
    S: 'MALAM',
    S2: 'MALAM',
    OFF: 'OFF',
  };
  return map[up] ?? up;
}

// Ambil data Jadwal Shift dari Google Sheet (tab "Template Export Sistem").
// Data lokal bulan terpilih diganti dengan isi sheet; job/kelas tetap dari
// master Karyawan atau data lokal sebelumnya.
async function pullFromSheet(silent = false): Promise<boolean> {
  if (!sheetConfigured.value) {
    if (!silent) {
      notification.warning({
        message: 'Ambil dari Google Sheet',
        description: 'Atur URL Web App Apps Script terlebih dahulu.',
      });
      await openSheetSettings();
    }
    return false;
  }
  if (sheetPulling.value) return false;
  sheetPulling.value = true;
  try {
    const res = await fclJadwalSheetPull(month.value);
    const incoming = Array.isArray(res.rows) ? res.rows : [];
    if (!incoming.length) {
      throw new Error(`Tab "${res.sheet}" belum berisi data jadwal`);
    }
    const masterByName = new Map<string, KaryawanRow>();
    if (!karyawanList.value.length) {
      try {
        karyawanList.value = await fclQuery<KaryawanRow>('karyawan', {
          select: '*',
          order: 'nama.asc',
          limit: 2000,
        });
      } catch {
        // lanjut tanpa master Karyawan
      }
    }
    karyawanList.value.forEach((k) => {
      const key = normalizeRosterName(k.nama);
      if (key) masterByName.set(key, k);
    });
    let existingForMonth: RosterRow[] = [];
    try {
      existingForMonth = await fclQuery<RosterRow>('jadwalroster', {
        filters: [{ col: 'Bulan', value: month.value }],
        limit: 10000,
      });
    } catch {
      existingForMonth = rows.value.filter((r) => String(r.Bulan ?? '').startsWith(month.value));
    }
    const existingJabatan = new Map<string, string>();
    existingForMonth.forEach((r) => {
      existingJabatan.set(normalizeRosterName(r.Nama), String(r.Jabatan ?? '').trim());
    });
    const totalDays = dayjs(`${month.value}-01`).daysInMonth();
    // Nama ganda di sheet: baris terakhir menang (hindari unique Bulan+Nama).
    const payloadByName = new Map<string, Record<string, string>>();
    for (const item of incoming) {
      const short = String(item?.[0] ?? '').trim();
      const fullRaw = String(item?.[1] ?? '').trim() || short;
      if (!fullRaw) continue;
      const key = normalizeRosterName(fullRaw);
      if (!key) continue;
      const master = masterByName.get(key);
      const nama = String(master?.nama ?? '').trim() || fullRaw;
      const divisi = String(item?.[2] ?? '').trim() || String(master?.divisi ?? '').trim();
      const jabatan = String(master?.jabatan ?? '').trim() || existingJabatan.get(key) || '';
      const row: Record<string, string> = {
        Bulan: month.value,
        Nama: nama,
        Jabatan: jabatan,
        Divisi: divisi,
      };
      // Selalu isi 31 kolom: hari di luar bulan terpilih dikosongkan agar
      // sisa nilai bulan lain tidak tertinggal saat update.
      for (let d = 1; d <= 31; d++) {
        row[String(d)] = d <= totalDays ? mapShiftCode(String(item?.[2 + d] ?? '')) : '';
      }
      payloadByName.set(key, row);
    }
    const payload = [...payloadByName.values()];
    if (!payload.length) throw new Error('Tidak ada baris valid di tab Google Sheet');

    // Petakan baris lama per nama. Baris lama yang namanya tidak ada di sheet
    // (atau duplikat) dihapus lebih dulu supaya update nama tidak bentrok
    // dengan unique index (Bulan, Nama).
    const existingByName = new Map<string, RosterRow>();
    const staleIds: string[] = [];
    existingForMonth.forEach((r) => {
      const key = normalizeRosterName(r.Nama);
      if (!key || existingByName.has(key) || !payloadByName.has(key)) {
        staleIds.push(String(r.id));
        return;
      }
      existingByName.set(key, r);
    });
    if (staleIds.length) {
      await fclDeleteWhere('jadwalroster', [{ col: 'id', op: 'in', value: staleIds.join(',') }]);
    }

    const toInsert: Record<string, string>[] = [];
    let updated = 0;
    for (const row of payload) {
      const found = existingByName.get(normalizeRosterName(row.Nama));
      if (found) {
        await fclPatch('jadwalroster', found.id, row);
        updated++;
      } else {
        toInsert.push(row);
      }
    }
    for (let i = 0; i < toInsert.length; i += 40) {
      await fclInsert('jadwalroster', toInsert.slice(i, i + 40));
    }
    await load(true, false);
    const info = `${dayjs().format('HH:mm:ss')} · ${payload.length} karyawan ← tab "${res.sheet}"`;
    sheetLastSync.value = `Terakhir diambil: ${info}`;
    sheetStatusOk.value = true;
    sheetStatus.value = `Berhasil mengambil ${payload.length} karyawan dari tab "${res.sheet}" (${updated} diperbarui, ${toInsert.length} ditambahkan, ${staleIds.length} dihapus).`;
    if (!silent) {
      notification.success({ message: 'Ambil dari Google Sheet', description: info });
    }
    return true;
  } catch (err: any) {
    sheetStatusOk.value = false;
    sheetStatus.value = `Gagal mengambil dari Google Sheet: ${err?.message || err}`;
    notification.error({
      message: 'Ambil dari Google Sheet',
      description: err?.message || String(err),
    });
    return false;
  } finally {
    sheetPulling.value = false;
  }
}

async function syncSheet() {
  if (!sheetConfigured.value) {
    notification.warning({
      message: 'Sinkron Google Sheet',
      description: 'Atur URL Web App Apps Script terlebih dahulu.',
    });
    await openSheetSettings();
    return;
  }
  if (sheetSyncing.value) return;
  sheetSyncing.value = true;
  try {
    const res = await fclJadwalSheetSync(month.value);
    const skipped = res.skipped ?? 0;
    const parts = [`${dayjs().format('HH:mm:ss')} · ${res.count} karyawan → tab "${res.sheet}" (${res.bulanExport})`];
    if (skipped > 0) parts.push(`${skipped} nama tidak ada di tab bulanan`);
    const info = parts.join(' · ');
    sheetLastSync.value = `Sinkron terakhir: ${info}`;
    sheetStatusOk.value = true;
    sheetStatus.value = `Sinkron berhasil: ${res.count} karyawan ditulis ke tab "${res.sheet}"${
      skipped > 0 ? `, ${skipped} nama tidak ditemukan (dilewati)` : ''
    }. Rumus tab "${res.template || DEFAULT_GOOGLE_SHEET_TAB}" tidak diubah.`;
    notification.success({ message: 'Sinkron Google Sheet', description: info });
  } catch (err: any) {
    sheetStatusOk.value = false;
    sheetStatus.value = `Sinkron gagal: ${err?.message || err}`;
    notification.error({
      message: 'Sinkron Google Sheet',
      description: err?.message || String(err),
    });
  } finally {
    sheetSyncing.value = false;
  }
}

async function saveSheetConfig(test = true) {
  const url = sheetUrl.value.trim();
  if (!/^https?:\/\//i.test(url)) {
    sheetStatusOk.value = false;
    sheetStatus.value = 'URL Web App Apps Script harus diawali https://';
    notification.error({ message: 'Setelan Google Sheet', description: sheetStatus.value });
    return;
  }
  const name = sheetName.value.trim() || DEFAULT_GOOGLE_SHEET_TAB;
  const secret = sheetSecret.value.trim();
  const payload = { webappUrl: url, secret, sheetName: name };
  sheetSaving.value = true;
  sheetStatus.value = '';
  try {
    if (sheetConfigId.value !== null && sheetConfigId.value !== undefined) {
      await fclPatch('jadwal_sheet', sheetConfigId.value, payload);
    } else {
      const created = (await fclInsert('jadwal_sheet', [payload])) as any;
      const row = Array.isArray(created) ? created[0] : created;
      sheetConfigId.value = row?.id ?? null;
    }
    sheetUrl.value = url;
    sheetSecret.value = secret;
    sheetName.value = name;
    sheetSavedUrl.value = url;
    if (test) {
      try {
        const res = await fclJadwalSheetTest();
        sheetStatusOk.value = true;
        sheetStatus.value = `Koneksi berhasil ke tab "${res.sheet || name}" (${res.title || 'Spreadsheet'}).`;
        notification.success({ message: 'Setelan Google Sheet', description: sheetStatus.value });
      } catch (err: any) {
        sheetStatusOk.value = false;
        sheetStatus.value = `Setelan tersimpan, tetapi tes gagal: ${err?.message || err}`;
        notification.warning({ message: 'Setelan Google Sheet', description: sheetStatus.value });
      }
    } else {
      sheetStatusOk.value = true;
      sheetStatus.value = 'Setelan tersimpan.';
      notification.success({ message: 'Setelan Google Sheet', description: sheetStatus.value });
    }
  } catch (err: any) {
    sheetStatusOk.value = false;
    sheetStatus.value = `Gagal menyimpan: ${err?.message || err}`;
    notification.error({ message: 'Setelan Google Sheet', description: sheetStatus.value });
  } finally {
    sheetSaving.value = false;
  }
}

async function copyScript() {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(sheetScript);
    } else {
      const ta = document.createElement('textarea');
      ta.value = sheetScript;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      document.execCommand('copy');
      document.body.removeChild(ta);
    }
    sheetScriptCopied.value = true;
    if (sheetCopyTimer) clearTimeout(sheetCopyTimer);
    sheetCopyTimer = setTimeout(() => {
      sheetScriptCopied.value = false;
    }, 2000);
  } catch (err: any) {
    notification.error({
      message: 'Salin Skrip Apps Script',
      description: err?.message || 'Clipboard tidak tersedia; salin manual dari kotak skrip.',
    });
  }
}

const SHIFTS = ['', 'PAGI', 'MALAM', 'SETENGAH HARI', 'SPLIT', 'SD', 'STD', 'IJIN', 'CUTI', 'SAKIT', 'ALFA', 'OFF', 'LIBUR'];

// Jam kerja normal per shift (bisa diubah lewat Setelan Jam bila diperlukan).
function jamShiftDasar(v?: string): number {
  const s = String(v ?? '').split('+')[0].toUpperCase();
  if (s.includes('SETENGAH') || s.includes('SPLIT')) return 4;
  if (s.includes('PAGI') || s.includes('MALAM')) return 8;
  return 0;
}
function jamLemburDari(v?: string): number {
  const s = String(v ?? '').toUpperCase();
  if (!s.includes('LEMBUR')) return 0;
  const m = s.match(/(\d+(?:[.,]\d+)?)\s*J/);
  return m ? Number(m[1].replace(',', '.')) : 0;
}
function jamKerjaHari(r: RosterRow, d: number): number {
  return jamShiftDasar(String(r[String(d)] ?? ''));
}
function totalJamHari(r: RosterRow, d: number): number {
  return jamKerjaHari(r, d) + jamLemburDari(String(r[String(d)] ?? ''));
}
function jamInfo(r: RosterRow, d: number): string {
  const v = String(r[String(d)] ?? '');
  const jk = jamKerjaHari(r, d);
  const jl = jamLemburDari(v);
  return jk || jl ? `Shift ${jk} jam + lembur ${jl} jam = total ${jk + jl} jam` : '';
}
// Label opsi shift menyertakan jam kerja agar terlihat di setiap tanggal.
function labelShift(o: string): string {
  if (!o) return '—';
  const jam = jamShiftDasar(o) + jamLemburDari(o);
  return jam ? `${o} · ${jam}J` : o;
}

const SHIFT_META: Record<string, { label: string; bg: string; fg: string }> = {
  PAGI: { label: 'PAGI', bg: 'hsl(152 60% 24%)', fg: 'hsl(152 80% 78%)' },
  MALAM: { label: 'MALAM', bg: 'hsl(200 60% 24%)', fg: 'hsl(198 90% 80%)' },
  SETENGAH_HARI: { label: 'SETENGAH HARI', bg: 'hsl(175 55% 22%)', fg: 'hsl(175 80% 75%)' },
  SPLIT: { label: 'SPLIT', bg: 'hsl(175 55% 22%)', fg: 'hsl(175 80% 75%)' },
  SD: { label: 'SD', bg: 'hsl(0 55% 30%)', fg: 'hsl(0 90% 80%)' },
  STD: { label: 'STD', bg: 'hsl(265 45% 30%)', fg: 'hsl(265 90% 85%)' },
  IJIN: { label: 'IJIN', bg: 'hsl(38 70% 26%)', fg: 'hsl(40 95% 75%)' },
  CUTI: { label: 'CUTI', bg: 'hsl(0 60% 34%)', fg: 'hsl(0 90% 82%)' },
  SAKIT: { label: 'SAKIT', bg: 'hsl(38 70% 26%)', fg: 'hsl(40 95% 75%)' },
  ALFA: { label: 'ALFA', bg: 'hsl(0 60% 34%)', fg: 'hsl(0 90% 82%)' },
  OFF: { label: 'OFF', bg: 'hsl(0 45% 26%)', fg: 'hsl(0 80% 80%)' },
  LIBUR: { label: 'LIBUR', bg: 'hsl(0 45% 26%)', fg: 'hsl(0 80% 80%)' },
  LEMBUR: { label: 'LEMBUR', bg: 'hsl(32 65% 26%)', fg: 'hsl(36 95% 75%)' },
};

function categoryOf(v?: string): string {
  const s = String(v ?? '').toUpperCase().trim();
  if (!s) return '';
  if (s.includes('LEMBUR')) return 'LEMBUR';
  if (s.includes('SETENGAH HARI') || s.includes('SPLIT')) return 'SETENGAH_HARI';
  if (s.includes('MALAM')) return 'MALAM';
  if (s.includes('PAGI')) return 'PAGI';
  for (const k of ['SD', 'STD', 'IJIN', 'CUTI', 'SAKIT', 'ALFA', 'OFF', 'LIBUR']) {
    if (s.includes(k)) return k;
  }
  return 'OTHER';
}

function cellStyle(v?: string): Record<string, string> {
  const meta = SHIFT_META[categoryOf(v)];
  return meta
    ? { background: meta.bg, color: meta.fg, borderColor: meta.fg + '55' }
    : { background: 'hsl(var(--muted))', color: 'hsl(var(--muted-foreground))', borderColor: 'transparent' };
}

const DAYS_IN_MONTH = computed(() => dayjs(`${month.value}-01`).daysInMonth());
const DAYS = computed(() => Array.from({ length: DAYS_IN_MONTH.value }, (_, i) => i + 1));
const DAY_NAMES = ['MIN', 'SEN', 'SEL', 'RAB', 'KAM', 'JUM', 'SAB'];

function dayLabel(d: number): string {
  return DAY_NAMES[dayjs(`${month.value}-${String(d).padStart(2, '0')}`).day()];
}

const divisiOptions = computed(() =>
  [...new Set([
    ...karyawanList.value.map((k) => String(k.divisi ?? '').trim()),
    ...rows.value.map((r) => String(r.Divisi ?? '').trim()),
  ].filter(Boolean))].sort((a, b) => a.localeCompare(b, 'id')),
);

const visibleRows = computed(() => {
  const q = nameFilter.value.trim().toLowerCase();
  return rows.value.filter((r) => {
    if (divisiFilter.value && String(r.Divisi ?? '') !== divisiFilter.value) return false;
    if (q && !String(r.Nama ?? '').toLowerCase().includes(q)) return false;
    return true;
  });
});

const summary = computed(() => {
  const c: Record<string, number> = { PAGI: 0, MALAM: 0, OFF: 0, CUTI: 0, ALFA: 0, SAKIT: 0, IJIN: 0 };
  visibleRows.value.forEach((r) => {
    const cat = categoryOf(r[String(summaryDay.value)]);
    if (cat in c) c[cat] += 1;
  });
  return { total: visibleRows.value.length, ...c };
});

function karyawanMap(): Map<string, KaryawanRow> {
  const map = new Map<string, KaryawanRow>();
  karyawanList.value.forEach((k) => {
    const nama = String(k.nama ?? '').trim().toLowerCase();
    if (nama) map.set(nama, k);
  });
  return map;
}

// Karyawan berstatus Resign tidak ditambahkan ke jadwal shift.
function isResigned(k: KaryawanRow): boolean {
  return /resign/i.test(String(k.status ?? ''));
}

// Sumber nama/jabatan/divisi roster adalah master Karyawan.
// full=true (tombol Sync Karyawan): juga tambah yang belum ada & hapus yang sudah tidak ada di master.
// Karyawan Resign tidak pernah ditambahkan; barisnya di bulan ini tidak dihapus
// bila sudah punya jadwal (sudah terjadwal).
async function syncFromMaster(full = false) {
  if (syncing.value) return { updated: 0, added: 0, removed: 0 };
  syncing.value = true;
  let updated = 0, added = 0, removed = 0;
  try {
    const map = karyawanMap();
    const existing = new Set(rows.value.map((r) => String(r.Nama ?? '').trim().toLowerCase()));

    for (const r of rows.value) {
      const k = map.get(String(r.Nama ?? '').trim().toLowerCase());
      if (!k) {
        // Nama roster tidak ada di master Karyawan → baris basi.
        if (full) {
          await fclDelete('jadwalroster', r.id);
          removed++;
        }
        continue;
      }
      const patch: Record<string, string> = {};
      const nama = String(k.nama ?? '').trim();
      const divisi = String(k.divisi ?? '').trim();
      const jabatan = String(k.jabatan ?? '').trim();
      if (String(r.Nama ?? '').trim() !== nama) patch.Nama = nama;
      if (String(r.Divisi ?? '').trim() !== divisi) patch.Divisi = divisi;
      if (String(r.Jabatan ?? '').trim() !== jabatan) patch.Jabatan = jabatan;
      if (Object.keys(patch).length) {
        await fclPatch('jadwalroster', r.id, patch);
        Object.assign(r, patch);
        updated++;
      }
    }

    if (full) {
      // karyawanMap sudah mendeduplikasi nama (key lowercase), jadi satu nama
      // hanya menghasilkan satu baris roster.
      const payload = [...map.values()]
        .filter((k) => !isResigned(k))
        .filter((k) => !existing.has(String(k.nama ?? '').trim().toLowerCase()))
        .map((k) => ({
          Bulan: month.value,
          Nama: String(k.nama ?? '').trim(),
          Jabatan: String(k.jabatan ?? '').trim(),
          Divisi: String(k.divisi ?? '').trim(),
        }))
        .filter((p) => !!p.Nama);
      if (payload.length) {
        await fclInsert('jadwalroster', payload);
        added = payload.length;
      }
    }
  } catch (err: any) {
    notification.error({ message: 'Sinkronisasi Karyawan', description: err?.message || 'Gagal menyinkronkan data' });
  } finally {
    syncing.value = false;
  }
  return { updated, added, removed };
}

async function syncKaryawan() {
  const res = await syncFromMaster(true);
  notification.success({
    message: 'Sinkronisasi Karyawan',
    description: `${res.updated} baris diperbarui, ${res.added} ditambahkan, ${res.removed} dihapus (tidak ada di master)`,
  });
  await load(false, false);
}

async function load(silent = false, doSync = true) {
  if (!silent) loading.value = true;
  try {
    const [all, kars] = await Promise.all([
      fclQuery<RosterRow>('jadwalroster', { select: '*', limit: 10000 }),
      fclQuery<KaryawanRow>('karyawan', { select: '*', order: 'nama.asc', limit: 2000 }),
    ]);
    karyawanList.value = kars || [];
    rows.value = (all || []).filter((r) => String(r.Bulan ?? '').startsWith(month.value));
    if (doSync && rows.value.length) await syncFromMaster(false);
  } catch (err: any) {
    console.error('[warehouse/jadwal-shift]', err);
    notification.error({ message: 'Jadwal Shift', description: err?.message || 'Gagal memuat roster' });
  } finally {
    if (!silent) loading.value = false;
  }
}

async function updateCell(row: RosterRow, day: number, value: string) {
  try {
    await fclPatch('jadwalroster', row.id, { [String(day)]: value });
    row[String(day)] = value;
  } catch (err: any) {
    notification.error({ message: 'Gagal simpan', description: err?.message || String(err) });
  }
}

function removeRow(row: RosterRow) {
  Modal.confirm({
    title: `Hapus ${row.Nama}?`,
    content: 'Baris roster ini akan dihapus permanen.',
    okText: 'Hapus', okType: 'danger',
    onOk: async () => {
      await fclDelete('jadwalroster', row.id);
      await load(true);
    },
  });
}

function downloadCsv(filename: string, lines: string[][]) {
  const csv = lines.map((cols) => cols.map((c) => `"${String(c ?? '').replace(/"/g, '""')}"`).join(',')).join('\n');
  const url = URL.createObjectURL(new Blob(['﻿' + csv], { type: 'text/csv;charset=utf-8;' }));
  const a = document.createElement('a'); a.href = url; a.download = filename; a.click(); URL.revokeObjectURL(url);
}

function exportRoster() {
  const header = ['Nama Karyawan', 'Jabatan', 'Divisi', ...DAYS.value.map((d) => `${dayLabel(d)} ${d}`)];
  const lines = [header, ...visibleRows.value.map((r) => [r.Nama ?? '', r.Jabatan ?? '', r.Divisi ?? '', ...DAYS.value.map((d) => String(r[String(d)] ?? ''))])];
  downloadCsv(`jadwal-shift-${month.value}.csv`, lines);
}

function downloadTemplate() {
  // Template Excel (.xlsx); impor juga tetap menerima CSV.
  const header = ['Nama Karyawan', 'Jabatan', 'Divisi', ...DAYS.value.map((d) => `${dayLabel(d)} ${d}`)];
  const ws = XLSX.utils.aoa_to_sheet([header]);
  const wb = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(wb, ws, 'Jadwal Shift');
  XLSX.writeFile(wb, 'template-jadwal-shift.xlsx');
}

// CSV parser penuh: pisah tanda (koma/;), pertahankan field kosong, dukung quote + kutip ganda + multiline.
function parseCsv(text: string): string[][] {
  const s = text.replace(/^\uFEFF/, '');
  const firstLine = s.split(/\r?\n/, 1)[0] ?? '';
  const sep = (firstLine.split(';').length - 1) > (firstLine.split(',').length - 1) ? ';' : ',';
  const rows: string[][] = [];
  let row: string[] = [];
  let field = '';
  let inQuotes = false;
  for (let i = 0; i < s.length; i++) {
    const ch = s[i];
    if (inQuotes) {
      if (ch === '"') {
        if (s[i + 1] === '"') { field += '"'; i++; } else inQuotes = false;
      } else field += ch;
    } else if (ch === '"') inQuotes = true;
    else if (ch === sep) { row.push(field); field = ''; }
    else if (ch === '\n') { row.push(field); rows.push(row); row = []; field = ''; }
    else if (ch === '\r') { /* abaikan; \n menutup baris */ }
    else field += ch;
  }
  if (field.length || row.length) { row.push(field); rows.push(row); }
  return rows.filter((r) => r.length > 0 && r.some((c) => c.trim() !== '')).map((r) => r.map((c) => c.trim()));
}

// Baca file Excel (.xlsx/.xls) ATAU CSV → matrix string.
async function readSheet(file: File): Promise<string[][]> {
  const name = file.name.toLowerCase();
  if (name.endsWith('.xlsx') || name.endsWith('.xls') || name.endsWith('.xlsm')) {
    const wb = XLSX.read(await file.arrayBuffer(), { type: 'array', cellDates: true });
    const ws = wb.Sheets[wb.SheetNames[0]];
    const aoa = XLSX.utils.sheet_to_json<any[]>(ws, { header: 1, defval: '', raw: false, blankrows: false });
    return aoa.map((r) => (Array.isArray(r) ? r : []).map((c) => (c == null ? '' : String(c)).trim()));
  }
  return parseCsv(await file.text());
}

async function importRoster(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0];
  if (!file) return;
  try {
    const parsed = await readSheet(file);
    // Kolom dideteksi dari header (lihat import-roster.ts) agar hari tidak
    // tertukar ketika file punya kolom tambahan atau urutan hari berbeda.
    const incoming = parseRosterSheet(parsed, DAYS.value, month.value);
    if (!incoming.size) throw new Error('Tidak ada baris valid');

    // Upsert: perbarui baris yang sudah ada (mis. dari Sync Karyawan),
    // hanya sisipkan baris benar-benar baru. Sel kosong pada file diabaikan
    // sehingga jadwal tanggal lain (mis. 1-20) tidak ikut terhapus.
    const existing = new Map<string, RosterRow>();
    rows.value.forEach((r) => existing.set(normalizeRosterName(r.Nama), r));

    let updated = 0;
    let unchanged = 0;
    const toInsert: Record<string, string>[] = [];
    for (const [key, row] of incoming) {
      const found = existing.get(key);
      if (found) {
        const patch = buildRosterPatch(row, found);
        if (Object.keys(patch).length === 0) {
          unchanged++;
          continue;
        }
        await fclPatch('jadwalroster', found.id, patch);
        Object.assign(found, patch);
        updated++;
      } else {
        const fresh = buildRosterPatch(row);
        if (Object.keys(fresh).length) {
          // Baris baru: hari yang tidak ada di file diisi kosong (bukan null).
          DAYS.value.forEach((d) => {
            if (fresh[String(d)] === undefined) fresh[String(d)] = '';
          });
          toInsert.push(fresh);
        }
      }
    }
    if (toInsert.length) {
      await fclInsert('jadwalroster', toInsert);
    }
    const parts = [`${updated} baris diperbarui`, `${toInsert.length} baris ditambahkan`];
    if (unchanged) parts.push(`${unchanged} baris tidak berubah`);
    notification.success({
      message: 'Import Roster',
      description: `${parts.join(', ')}. Sel kosong di file tidak mengosongkan jadwal yang sudah ada.`,
    });
    await load(true);
  } catch (err: any) {
    notification.error({ message: 'Import Roster', description: err?.message || 'Gagal membaca file (Excel/CSV)' });
  } finally {
    if (importInput.value) importInput.value.value = '';
  }
}

const shiftColumns: any[] = [
  { key: 'namaJadwal', title: 'Nama Jadwal', ellipsis: true },
  { key: 'divisi', title: 'Divisi', width: 140 },
  { key: 'shiftType', title: 'Tipe', width: 110 },
  { key: 'jamMasuk', title: 'Masuk', width: 90 },
  { key: 'jamPulang', title: 'Pulang', width: 90 },
  { key: 'toleransiMenit', title: 'Toleransi (mnt)', width: 120, align: 'right' },
];
// Divisi diambil dari master Karyawan (dan roster), tinggal pilih — tidak perlu diketik.
const shiftFields = computed<any[]>(() => [
  { name: 'namaJadwal', label: 'Nama Jadwal', type: 'input', required: true },
  {
    name: 'divisi',
    label: 'Divisi',
    type: 'select',
    options: divisiOptions.value,
    placeholder: 'Pilih divisi (kosong = semua)',
  },
  { name: 'shiftType', label: 'Tipe', type: 'select', options: ['Pagi', 'Malam', 'SPLIT', 'Custom'] },
  { name: 'jamMasuk', label: 'Jam Masuk', type: 'input', placeholder: '08:00' },
  { name: 'jamPulang', label: 'Jam Pulang', type: 'input', placeholder: '17:00' },
  { name: 'toleransiMenit', label: 'Toleransi (menit)', type: 'number', min: 0 },
]);

// Saat halaman dibuka/ganti bulan hanya muat data lokal (database).
// Google Sheet tidak diambil otomatis; tarik data hanya lewat tombol "Ambil dari Google Sheet".
async function initMonth() {
  rows.value = rows.value.filter((r) => String(r.Bulan ?? '').startsWith(month.value));
  await load();
}

watch(month, () => {
  void initMonth();
});
onMounted(() => {
  void initMonth();
  void loadSheetConfig();
});
onBeforeUnmount(() => {
  if (sheetCopyTimer) clearTimeout(sheetCopyTimer);
});
</script>

<template>
  <Page auto-content-height>
    <div class="js-root">
      <!-- ── Filter & aksi ── -->
      <div class="js-filter">
        <div class="js-field"><label>BULAN &amp; TAHUN</label><input v-model="month" type="month" class="js-input" /></div>
        <div class="js-field"><label>DIVISI</label>
          <select v-model="divisiFilter" class="js-input">
            <option value="">Semua Divisi</option>
            <option v-for="d in divisiOptions" :key="d" :value="d">{{ d }}</option>
          </select>
        </div>
        <div class="js-field"><label>CARI NAMA</label><input v-model="nameFilter" class="js-input" placeholder="Nama karyawan..." /></div>
        <button class="js-btn js-btn-ghost" @click="load()"><LucideRefreshCw :size="13" /> Refresh</button>
        <button class="js-btn js-btn-ghost" :disabled="syncing" @click="syncKaryawan"><LucideRefreshCw :size="13" /> {{ syncing ? 'Sinkron...' : 'Sync Karyawan' }}</button>
        <button class="js-btn js-btn-ghost" @click="settingsOpen = true">Setelan Jam</button>
        <button class="js-btn js-btn-ghost" @click="openSheetSettings"><LucideSheet :size="13" /> Setelan Sheet</button>
        <button class="js-btn js-btn-primary" :disabled="sheetPulling" @click="pullFromSheet(false)"><LucideCloudDownload :size="13" /> {{ sheetPulling ? 'Mengambil...' : 'Ambil dari Google Sheet' }}</button>
        <button class="js-btn js-btn-ghost" :disabled="sheetSyncing" @click="syncSheet"><LucideCloudUpload :size="13" /> {{ sheetSyncing ? 'Sinkron...' : 'Sinkron Google Sheet' }}</button>
        <div class="js-spacer"></div>
        <input ref="importInput" type="file" accept=".csv,text/csv,.xlsx,.xls,.xlsm,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,application/vnd.ms-excel" class="js-hidden" @change="importRoster" />
        <button class="js-btn js-btn-ghost" @click="downloadTemplate"><LucideDownload :size="13" /> Template Excel</button>
        <button class="js-btn js-btn-accent" @click="exportRoster"><LucideDownload :size="13" /> Ekspor Excel</button>
        <button class="js-btn js-btn-accent" @click="importInput?.click()"><LucidePlus :size="13" /> Import Excel</button>
      </div>

      <!-- ── Legenda ── -->
      <div class="js-legend">
        <span v-for="(meta, key) in SHIFT_META" :key="key" class="js-shift-chip" :style="{ background: meta.bg, color: meta.fg, borderColor: meta.fg + '66' }">{{ meta.label }}</span>
        <span class="js-hint">Klik sel untuk ganti shift</span>
      </div>

      <!-- ── Ringkasan ── -->
      <div class="js-summary">
        <b>Hari ini ({{ summaryDay }}):</b>
        <span>Total <b>{{ summary.total }}</b> Orang</span>
        <span>• <b class="js-pagi">Pagi: {{ summary.PAGI }}</b></span>
        <span>• <b class="js-malam">Malam: {{ summary.MALAM }}</b></span>
        <span>• <b class="js-off">OFF: {{ summary.OFF }}</b></span>
        <span>• CUTI: {{ summary.CUTI }}</span>
        <span>• ALFA: {{ summary.ALFA }}</span>
        <span>• SAKIT: {{ summary.SAKIT }}</span>
        <span>• IJIN: {{ summary.IJIN }}</span>
        <span class="js-muted">{{ divisiFilter || 'Semua Divisi' }}</span>
      </div>

      <!-- ── Grid roster ── -->
      <div class="js-grid-wrap">
        <table class="js-grid">
          <thead>
            <tr>
              <th class="js-col-name">NAMA KARYAWAN</th><th class="js-col-jab">JABATAN</th><th class="js-col-div">DIVISI</th>
              <th class="js-col-jam" title="Jam kerja normal sesuai shift">JAM KERJA</th>
              <th class="js-col-jam2" title="Jam lembur dari instruksi">JAM LEMBUR</th>
              <th class="js-col-jam3" title="Jam kerja + jam lembur">TOTAL JAM</th>
              <th v-for="d in DAYS" :key="d" :class="{ 'js-today': d === summaryDay }" @click="summaryDay = d">
                {{ dayLabel(d) }} <b>{{ d }}</b>
              </th>
              <th class="js-col-act"></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in visibleRows" :key="r.id">
              <td class="js-name">{{ r.Nama || '-' }}</td>
              <td><span class="js-badge">{{ r.Jabatan || '-' }}</span></td>
              <td><span class="js-badge js-badge-div">{{ r.Divisi || '-' }}</span></td>
              <td class="js-jam">{{ jamKerjaHari(r, summaryDay) ? `${jamKerjaHari(r, summaryDay)} jam` : '-' }}</td>
              <td class="js-jam js-jam-lembur">{{ jamLemburDari(String(r[String(summaryDay)] ?? '')) ? `${jamLemburDari(String(r[String(summaryDay)] ?? ''))} jam` : '-' }}</td>
              <td class="js-jam js-jam-total">{{ totalJamHari(r, summaryDay) ? `${totalJamHari(r, summaryDay)} jam` : '-' }}</td>
              <td v-for="d in DAYS" :key="d" class="js-cell-td" :class="{ 'js-today': d === summaryDay }">
                <select
                  class="js-cell"
                  :style="cellStyle(r[String(d)])"
                  :value="r[String(d)] || ''"
                  :title="jamInfo(r, d)"
                  @change="updateCell(r, d, ($event.target as HTMLSelectElement).value)"
                >
                  <option v-for="o in SHIFTS" :key="o" :value="o">{{ labelShift(o) }}</option>
                  <option v-if="r[String(d)] && !SHIFTS.includes(r[String(d)])" :value="r[String(d)]">{{ labelShift(r[String(d)]) }}</option>
                </select>
                <div v-if="totalJamHari(r, d)" class="js-cell-jam">{{ totalJamHari(r, d) }} jam</div>
              </td>
              <td class="js-col-act"><button class="js-btn js-btn-danger js-btn-xs" @click="removeRow(r)">Hapus</button></td>
            </tr>
            <tr v-if="!visibleRows.length"><td :colspan="DAYS.length + 7" class="js-empty">Belum ada data roster bulan ini.</td></tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- ── Modal setelan jam ── -->
    <a-modal v-model:open="settingsOpen" title="Setelan Jam & Shift" ok-text="Tutup" :footer="null" cancel-text="Batal" width="820px" @ok="settingsOpen = false">
      <FclCrud
        embedded
        title="Setelan Jam"
        table="jadwalshift"
        :columns="shiftColumns"
        :fields="shiftFields"
        :search-keys="['namaJadwal', 'divisi']"
        search-placeholder="Cari jadwal..."
        csv-name="jadwal-shift-setting.csv"
        form-title-create="Tambah Jadwal"
        form-title-edit="Edit Jadwal"
      />
    </a-modal>

    <!-- ── Modal sinkron Google Sheet ── -->
    <a-modal v-model:open="sheetOpen" title="Sinkron Google Sheet" width="780px" :footer="null">
      <div class="js-sheet-modal">
        <ol class="js-sheet-steps">
          <li>Buka spreadsheet <b>Jadwal Warehouse FCL</b>, lalu menu <b>Ekstensi (Extensions) → Apps Script</b>.</li>
          <li>
            Hapus isi editor, tempel skrip di bawah ini, lalu simpan (Ctrl+S).
            <div class="js-sheet-copy-row">
              <button class="js-btn js-btn-primary" @click="copyScript">
                <LucideCopy :size="13" /> {{ sheetScriptCopied ? 'Skrip Tersalin' : 'Salin Skrip Apps Script' }}
              </button>
            </div>
            <pre class="js-code">{{ sheetScript }}</pre>
          </li>
          <li>
            Klik <b>Deploy → New deployment</b>, pilih tipe <b>Web app</b>, isi <b>Execute as: Me</b> dan
            <b>Who has access: Anyone</b> (bukan “Anyone with Google account”), klik <b>Deploy</b>, lalu salin URL
            yang berakhiran <code>/exec</code>. Bila skrip pernah dipasang sebelumnya, tempel ulang skrip ini lalu
            <b>Deploy ulang</b> (Manage deployments → Edit → <b>New version</b> → Deploy) dan perbarui URL di bawah
            bila berubah.
          </li>
          <li>
            Buka URL <code>/exec</code> itu sekali di browser (login sebagai pemilik spreadsheet). Bila Google meminta
            izin, klik <b>Allow/Setujui</b>. Tanpa langkah ini server FCL akan menerima halaman login HTML dan tes
            gagal.
          </li>
          <li>
            Jangan klik <b>Run</b> pada fungsi <code>doPost</code>: skrip versi ini menolak eksekusi tanpa data
            Web App dan tidak mengubah sheet. Bila rumus tab <b>Template Export Sistem</b> sudah terlanjur terhapus,
            pilih fungsi <code>repairTemplate</code> di editor Apps Script lalu klik <b>Run</b> sekali untuk
            memulihkan rumus A2:AH.
          </li>
          <li>Tempel URL Web App tersebut di bawah, lalu klik <b>Simpan &amp; Tes</b>.</li>
        </ol>

        <div class="js-sheet-form">
          <div class="js-field">
            <label>URL WEB APP APPS SCRIPT</label>
            <input v-model="sheetUrl" class="js-input js-sheet-url" placeholder="https://script.google.com/macros/s/.../exec" />
          </div>
          <div class="js-sheet-row">
            <div class="js-field">
              <label>TAB TUJUAN</label>
              <input v-model="sheetName" class="js-input" :placeholder="DEFAULT_GOOGLE_SHEET_TAB" />
            </div>
            <div class="js-field">
              <label>SECRET (OPSIONAL)</label>
              <input v-model="sheetSecret" class="js-input" placeholder="samakan dengan SECRET di skrip" />
            </div>
          </div>
          <div class="js-sheet-actions">
            <button class="js-btn js-btn-primary" :disabled="sheetSaving" @click="saveSheetConfig(true)">
              <LucideCloudUpload :size="13" /> {{ sheetSaving ? 'Menyimpan...' : 'Simpan & Tes' }}
            </button>
            <button class="js-btn js-btn-primary" :disabled="sheetPulling" @click="pullFromSheet(false)">
              <LucideCloudDownload :size="13" /> {{ sheetPulling ? 'Mengambil...' : 'Ambil dari Google Sheet' }}
            </button>
            <button class="js-btn js-btn-accent" :disabled="sheetSyncing || !sheetConfigured" @click="syncSheet">
              <LucideSheet :size="13" /> {{ sheetSyncing ? 'Menyinkronkan...' : 'Sinkron Sekarang' }}
            </button>
            <span v-if="sheetLastSync" class="js-sheet-meta">{{ sheetLastSync }}</span>
          </div>
          <div v-if="sheetStatus" class="js-sheet-status" :class="{ 'js-sheet-err': !sheetStatusOk }">{{ sheetStatus }}</div>
          <p class="js-hint js-sheet-note">
            Tab <b>{{ sheetName || DEFAULT_GOOGLE_SHEET_TAB }}</b> berisi rumus (A2:AH mengacu ke tab
            <b>Database</b>) dan tidak pernah ditulis/dihapus oleh aplikasi. <b>Ambil dari Google Sheet</b>
            bersifat manual: membaca nilai terhitung tab tersebut untuk bulan terpilih (hanya <code>AL12</code>
            tanggal yang diatur), dan tidak berjalan otomatis saat halaman dibuka/ganti bulan.
            <b>Sinkron Google Sheet</b> juga manual: menulis data ke tab bulanan
            <b>Jadwal &lt;Bln&gt; &lt;Thn&gt;</b> (mis. Jadwal Des 2026), lalu mengatur <code>AL12</code> agar rumus
            Template menghitung ulang — rumus tidak terhapus.
          </p>
        </div>
      </div>
    </a-modal>
  </Page>
</template>

<style scoped>
/* Jadwal Shift — token tema */
.js-root { display: flex; flex-direction: column; gap: 10px; }
.js-filter { display: flex; gap: 8px; align-items: end; flex-wrap: wrap; padding: 12px; background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; }
.js-field { display: flex; flex-direction: column; gap: 4px; }
.js-field label { font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); letter-spacing: 0.04em; }
.js-input { height: 32px; padding: 2px 9px; border-radius: 6px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; outline: none; min-width: 150px; }
.js-input:focus { border-color: hsl(var(--primary)); }
.js-spacer { flex: 1; }
.js-hidden { display: none; }
.js-btn { display: inline-flex; align-items: center; justify-content: center; gap: 5px; border: 1px solid hsl(var(--border)); background: hsl(var(--muted)); color: hsl(var(--foreground)); font-size: 11px; font-weight: 700; padding: 6px 11px; border-radius: 6px; cursor: pointer; height: 32px; white-space: nowrap; }
.js-btn:hover { filter: brightness(0.96); }
.js-btn-xs { height: 24px; padding: 2px 8px; font-size: 10px; }
.js-btn-primary { background: hsl(var(--primary)); border-color: hsl(var(--primary)); color: hsl(var(--primary-foreground)); }
.js-btn-accent { background: hsl(var(--warning)); border-color: hsl(var(--warning)); color: hsl(var(--warning-foreground)); }
.js-btn-danger { background: hsl(var(--destructive)); border-color: hsl(var(--destructive)); color: hsl(var(--destructive-foreground)); }

.js-legend { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; padding: 8px 12px; background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; }
.js-shift-chip { font-size: 10px; font-weight: 800; padding: 3px 9px; border-radius: 999px; border: 1px solid; }
.js-hint { font-size: 10px; color: hsl(var(--muted-foreground)); margin-left: 8px; }
.js-summary { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; padding: 8px 12px; background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; font-size: 11px; color: hsl(var(--foreground)); }
.js-summary b { font-weight: 800; }
.js-pagi { color: hsl(var(--success)); }
.js-malam { color: hsl(198 90% 70%); }
.js-off { color: hsl(var(--destructive)); }
.js-muted { color: hsl(var(--muted-foreground)); margin-left: auto; }

.js-grid-wrap { overflow: auto; max-height: 620px; background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; }
.js-grid { border-collapse: separate; border-spacing: 0; width: max-content; min-width: 100%; font-size: 11px; }
.js-grid th { position: sticky; top: 0; z-index: 2; background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); font-size: 10px; font-weight: 800; padding: 7px 8px; border-bottom: 1px solid hsl(var(--border)); white-space: nowrap; cursor: pointer; }
.js-grid th b { color: hsl(var(--foreground)); }
.js-grid td { padding: 4px; border-bottom: 1px solid hsl(var(--border)); border-right: 1px solid hsl(var(--border)); }
.js-col-name { left: 0; z-index: 3 !important; min-width: 190px; }
.js-col-jab { left: 190px; z-index: 3 !important; min-width: 130px; }
.js-col-div { left: 320px; z-index: 3 !important; min-width: 100px; }
.js-col-jam { left: 420px; z-index: 3 !important; min-width: 78px; }
.js-col-jam2 { left: 498px; z-index: 3 !important; min-width: 82px; }
.js-col-jam3 { left: 580px; z-index: 3 !important; min-width: 82px; }
.js-col-act { min-width: 60px; }
.js-grid th.js-col-name, .js-grid th.js-col-jab, .js-grid th.js-col-div, .js-grid th.js-col-jam, .js-grid th.js-col-jam2, .js-grid th.js-col-jam3 { position: sticky; z-index: 4 !important; }
.js-grid td.js-name { position: sticky; left: 0; z-index: 1; background: hsl(var(--card)); font-weight: 700; min-width: 190px; }
.js-grid td:nth-child(2) { position: sticky; left: 190px; z-index: 1; background: hsl(var(--card)); }
.js-grid td:nth-child(3) { position: sticky; left: 320px; z-index: 1; background: hsl(var(--card)); }
.js-grid td:nth-child(4) { position: sticky; left: 420px; z-index: 1; background: hsl(var(--card)); }
.js-grid td:nth-child(5) { position: sticky; left: 498px; z-index: 1; background: hsl(var(--card)); }
.js-grid td:nth-child(6) { position: sticky; left: 580px; z-index: 1; background: hsl(var(--card)); }
.js-jam { text-align: center; font-size: 10px; font-weight: 700; color: hsl(var(--muted-foreground)); white-space: nowrap; }
.js-jam-lembur { color: #f59e0b; }
.js-jam-total { color: #16a34a; }
.js-today { box-shadow: inset 0 0 0 2px hsl(var(--primary) / 0.35); }
.js-badge { display: inline-block; font-size: 10px; font-weight: 700; padding: 2px 7px; border-radius: 999px; background: hsl(var(--primary) / 0.12); color: hsl(var(--primary)); white-space: nowrap; }
.js-badge-div { background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); }
.js-cell-td { width: 92px; min-width: 92px; }
.js-cell { width: 100%; min-width: 84px; height: 40px; border: 1px solid transparent; border-radius: 4px; font-size: 9px; font-weight: 800; text-align: center; cursor: pointer; padding: 2px; appearance: none; }
.js-cell-jam { margin-top: 2px; text-align: center; font-size: 9px; font-weight: 800; color: #16a34a; line-height: 1.1; }
.js-cell option { background: hsl(var(--card)); color: hsl(var(--foreground)); font-size: 11px; }
.js-empty { text-align: center; color: hsl(var(--muted-foreground)); padding: 24px 8px; }
.js-add { align-self: flex-start; }
.js-form { display: flex; flex-direction: column; gap: 10px; padding-top: 4px; }

/* Sinkron Google Sheet */
.js-sheet-modal { display: flex; flex-direction: column; gap: 12px; }
.js-sheet-steps { margin: 0; padding-left: 18px; display: flex; flex-direction: column; gap: 8px; font-size: 12px; color: hsl(var(--foreground)); }
.js-sheet-steps li { line-height: 1.5; }
.js-sheet-steps code { background: hsl(var(--muted)); padding: 1px 5px; border-radius: 4px; font-size: 11px; }
.js-sheet-copy-row { margin: 6px 0; }
.js-code { max-height: 180px; overflow: auto; background: hsl(var(--muted)); border: 1px solid hsl(var(--border)); border-radius: 6px; padding: 8px 10px; font-size: 10px; line-height: 1.45; white-space: pre; color: hsl(var(--foreground)); margin: 0; }
.js-sheet-form { display: flex; flex-direction: column; gap: 10px; }
.js-sheet-row { display: flex; gap: 8px; flex-wrap: wrap; }
.js-sheet-row .js-field { flex: 1; min-width: 220px; }
.js-sheet-url { width: 100%; box-sizing: border-box; }
.js-sheet-actions { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.js-sheet-meta { font-size: 10px; color: hsl(var(--muted-foreground)); margin-left: auto; }
.js-sheet-status { font-size: 11px; font-weight: 700; color: hsl(var(--success)); }
.js-sheet-err { color: hsl(var(--destructive)); }
.js-sheet-note { margin: 0; }
</style>

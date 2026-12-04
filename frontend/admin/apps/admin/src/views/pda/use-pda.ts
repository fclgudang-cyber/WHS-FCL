import { useUserStore } from '@vben/stores';

import dayjs from 'dayjs';

/** Tipe data bersama untuk mode PDA (memakai tabel REST FCL yang sama dengan admin). */

export interface StockRow {
  id?: number | string;
  sku?: string;
  barcode?: string;
  nama?: string;
  kategori?: string;
  satuan?: string;
  stok?: string | number;
  stokMin?: string | number;
  lokasi?: string;
  batch?: string;
  expDate?: string | null;
}

export interface AssetRow {
  id: string;
  code?: string;
  barcode?: string;
  nama?: string;
  kategori?: string;
  divisi?: string;
  qty?: string | number;
  status?: string;
}

export interface AssetTask {
  id: string;
  nama?: string;
  divisi?: string;
  tanggal?: string;
  status?: string;
  operator?: string;
  sessionId?: string;
  createdAt?: string;
}

export interface OpnameSession {
  id: string;
  tanggal?: string;
  divisi?: string;
  status?: string;
  totalAsset?: string | number;
  terscan?: string | number;
  createdBy?: string;
}

export interface OpnameLog {
  id: string;
  sessionId?: string;
  assetId?: string;
  assetCode?: string;
  assetNama?: string;
  divisi?: string;
  qtyFisik?: string | number;
  qtySistem?: string | number;
  kondisi?: string;
  scannedBy?: string;
  scannedAt?: string;
}

export interface KaryawanRow {
  id: string;
  nama?: string;
  divisi?: string;
  jabatan?: string;
  fingerprintId?: string;
  status?: string;
}

export interface AbsenRow {
  id: string;
  tanggal?: string;
  jam?: string;
  karyawanId?: string;
  nama?: string;
  divisi?: string;
  jabatan?: string;
  tipe?: string;
  sumber?: string;
  fingerprintId?: string;
  status?: string;
}

export interface ShiftSetting {
  id: string;
  namaJadwal?: string;
  shiftType?: string;
  divisi?: string;
  jamMasuk?: string;
  jamPulang?: string;
  toleransiMenit?: number | string;
}

export interface RosterRow {
  id: string;
  Bulan?: string;
  Nama?: string;
  [key: string]: any;
}

export interface StockOpnameRow {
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
  createdAt?: string;
}

export function num(v: unknown): number {
  const n = Number(v);
  return Number.isFinite(n) ? n : 0;
}

export function norm(v: unknown): string {
  return String(v ?? '').trim().toLowerCase();
}

/** '' berarti "Semua Divisi". */
export function normDivisi(v: unknown): string {
  const s = norm(v);
  return s === 'semua divisi' ? '' : s;
}

export function todayKey(): string {
  return dayjs().format('YYYY-MM-DD');
}

export function nowStamp(): string {
  return dayjs().format('YYYY-MM-DD HH:mm:ss');
}

export function timeOnly(v?: null | string): string {
  const m = String(v ?? '').match(/(\d{2}):(\d{2})/);
  return m ? `${m[1]}:${m[2]}` : '';
}

// ── Shift & jadwal ───────────────────────────────────────────────────────────
/** Fallback bila Setelan Jam belum diisi di menu Jadwal Shift. */
export const DEFAULT_SHIFT_SETTINGS: ShiftSetting[] = [
  {
    id: 'default-pagi',
    namaJadwal: 'Shift Pagi',
    divisi: '',
    shiftType: 'Pagi',
    jamMasuk: '08:00',
    jamPulang: '17:00',
    toleransiMenit: 15,
  },
  {
    id: 'default-malam',
    namaJadwal: 'Shift Malam',
    divisi: '',
    shiftType: 'Malam',
    jamMasuk: '16:00',
    jamPulang: '00:00',
    toleransiMenit: 15,
  },
];

export function normShift(v: unknown): string {
  const s = String(v ?? '').toUpperCase().trim();
  if (!s) return '';
  if (s.includes('MALAM')) return 'MALAM';
  if (s.includes('PAGI')) return 'PAGI';
  // OFF/LIBUR ditampilkan sesuai Jadwal Shift.
  if (s.includes('OFF') || s.includes('LIBUR')) return 'OFF';
  return s;
}

export function shiftSettingFor(
  list: ShiftSetting[],
  shift: string,
  divisi: string,
): ShiftSetting | undefined {
  const source = list.length ? list : DEFAULT_SHIFT_SETTINGS;
  const byDivisi = source.find(
    (s) =>
      normShift(s.shiftType) === shift &&
      String(s.divisi ?? '').trim() === divisi,
  );
  return (
    byDivisi ??
    source.find(
      (s) =>
        normShift(s.shiftType) === shift && !String(s.divisi ?? '').trim(),
    )
  );
}

export function isOffShift(shift: string): boolean {
  const s = String(shift ?? '').toUpperCase().trim();
  return s === 'OFF' || s === 'LIBUR' || s.includes('OFF');
}

export function toMinutes(v?: null | string): number {
  const m = String(v ?? '').match(/^(\d{1,2}):(\d{2})/);
  return m ? Number(m[1]) * 60 + Number(m[2]) : Number.NaN;
}

export function operatorName(): string {
  const u: any = useUserStore().userInfo ?? {};
  return (
    String(u.realname || u.nama || u.username || u.nickname || '').trim() ||
    'operator'
  );
}

// ── Umpan balik scanner (bunyi + getar) ──────────────────────────────────────
let audioCtx: AudioContext | null = null;

export function beep(ok = true): void {
  try {
    audioCtx ??= new AudioContext();
    if (audioCtx.state === 'suspended') void audioCtx.resume();
    const osc = audioCtx.createOscillator();
    const gain = audioCtx.createGain();
    osc.type = 'square';
    osc.frequency.value = ok ? 1400 : 260;
    gain.gain.value = 0.06;
    osc.connect(gain);
    gain.connect(audioCtx.destination);
    osc.start();
    osc.stop(audioCtx.currentTime + (ok ? 0.07 : 0.2));
  } catch {
    // Perangkat tidak mendukung Web Audio — abaikan.
  }
}

export function haptic(ok = true): void {
  try {
    navigator.vibrate?.(ok ? 50 : [80, 60, 80]);
  } catch {
    // Abaikan.
  }
}

export function feedback(ok = true): void {
  beep(ok);
  haptic(ok);
}

// ── Status stok ──────────────────────────────────────────────────────────────
export type StockStatus = 'Aman' | 'Habis' | 'Rendah';

export function stockStatus(total: number, min: number): StockStatus {
  if (total <= 0) return 'Habis';
  if (min > 0 && total <= min) return 'Rendah';
  return 'Aman';
}

export function stockStatusClass(status: StockStatus): string {
  if (status === 'Habis') return 'pda-badge-danger';
  if (status === 'Rendah') return 'pda-badge-warn';
  return 'pda-badge-ok';
}

export function fmtNum(v: unknown, digits = 0): string {
  return num(v).toLocaleString('id-ID', {
    maximumFractionDigits: digits,
    minimumFractionDigits: digits,
  });
}

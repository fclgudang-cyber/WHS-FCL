/**
 * State & aksi bersama untuk aplikasi Report Warehouse & Maintenance Warehouse.
 * Semua komponen tab memakai singleton state dari modul ini.
 */
import { computed, ref } from 'vue';

import { useAccessStore, useUserStore } from '@vben/stores';

import { Modal, message } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclDelete, fclInsert, fclPatch, fclQuery } from '#/api/warehouse';

export interface WarehouseRow {
  id: string;
  nama?: string;
  kode?: string;
  alamat?: string;
  status?: string;
}
export interface AreaRow {
  id: string;
  warehouseId?: string;
  nama?: string;
  kategori?: string;
  urutan?: string;
  status?: string;
}
export interface AsetRow {
  id: string;
  warehouseId?: string;
  areaId?: string;
  nama?: string;
  kode?: string;
  kategori?: string;
  lokasi?: string;
  status?: string;
}
export interface CeklistItemRow {
  id: string;
  jenis?: string;
  nama?: string;
  urutan?: string | number;
  aktif?: string;
}
export interface UserRow {
  id: string;
  nama?: string;
  peran?: string;
  warehouseId?: string;
  kontak?: string;
  aktif?: string;
  karyawanId?: string;
}
export interface KaryawanRow {
  id: string;
  nama?: string;
  divisi?: string;
  jabatan?: string;
  cabang?: string;
  telepon?: string;
  email?: string;
  status?: string;
}
export interface CeklistEntry {
  itemId: string;
  nama: string;
  status: string;
  catatan: string;
  foto: string[];
  tiketId?: string;
  tiketNomor?: string;
}
export interface ReportRow {
  id: string;
  jenis?: string;
  nomor?: string;
  tanggal?: string;
  jam?: string;
  petugas?: string;
  warehouseId?: string;
  warehouseNama?: string;
  areaId?: string;
  areaNama?: string;
  ceklistJson?: string;
  catatan?: string;
  fotoJson?: string;
  status?: string;
  skor?: string | number;
  supervisor?: string;
  catatanSupervisor?: string;
  verifiedAt?: string;
  createdAt?: string;
}
export interface TiketRow {
  id: string;
  nomor?: string;
  tanggal?: string;
  jam?: string;
  pelapor?: string;
  warehouseId?: string;
  warehouseNama?: string;
  areaId?: string;
  areaNama?: string;
  asetId?: string;
  asetNama?: string;
  judul?: string;
  deskripsi?: string;
  prioritas?: string;
  teknisi?: string;
  target?: string;
  jenis?: string;
  jadwal?: string;
  tanggalJatuhTempo?: string;
  tindakan?: string;
  sukuCadang?: string;
  biaya?: string | number;
  status?: string;
  fotoSebelumJson?: string;
  fotoSesudahJson?: string;
  catatanVerifikasi?: string;
  reportId?: string;
  selesaiAt?: string;
  dibuatOleh?: string;
  createdAt?: string;
}
export interface TiketLogRow {
  id: string;
  tiketId?: string;
  status?: string;
  oleh?: string;
  catatan?: string;
  createdAt?: string;
}
export interface PreventifRow {
  id: string;
  nama?: string;
  warehouseId?: string;
  warehouseNama?: string;
  areaId?: string;
  areaNama?: string;
  asetId?: string;
  asetNama?: string;
  jadwal?: string;
  tanggalMulai?: string;
  tanggalBerikutnya?: string;
  teknisi?: string;
  keterangan?: string;
  aktif?: string;
  createdAt?: string;
}

export const STATUS_REPORT = ['Draft', 'Dikirim', 'Disetujui', 'Perlu Perbaikan', 'Selesai'];
export const STATUS_TIKET = ['Dilaporkan', 'Ditugaskan', 'Dikerjakan', 'Menunggu Verifikasi', 'Selesai'];
export const PRIORITAS_LIST = ['Rendah', 'Sedang', 'Tinggi', 'Darurat'];
export const JADWAL_LIST = ['Harian', 'Mingguan', 'Bulanan'];
export const CEKLIST_KEBERSIHAN_DEFAULT = [
  'Lantai bersih dan kering',
  'Rak bersih dan tertata',
  'Lorong dan jalur evakuasi aman',
  'Loading dock bersih',
  'Toilet bersih dan air lancar',
  'Tempat sampah tidak penuh',
  'Tidak ada tanda hama',
];
export const CEKLIST_MAINTENANCE_DEFAULT = [
  'Listrik dan lampu',
  'Atap dan dinding',
  'Lantai',
  'Rak',
  'Pintu dan dock',
  'Forklift dan hand pallet',
  'APAR',
];
export const CEKLIST_SECURITY_DEFAULT = [
  'Pos security bersih dan tertata',
  'Pintu dan gerbang terkunci aman',
  'CCTV dan lampu penerangan berfungsi',
  'Area parkir dan loading dock aman',
  'Tidak ada orang/tamu tidak dikenal',
  'Buku tamu dan log jaga terisi',
  'APAR dan jalur evakuasi tidak terhalang',
];
export const AREA_DEFAULT = ['Loading Dock', 'Rak', 'Lorong', 'Toilet', 'Area Sampah', 'Kantor'];

export const loading = ref(true);
export const loadError = ref('');
export const warehouses = ref<WarehouseRow[]>([]);
export const areas = ref<AreaRow[]>([]);
export const asets = ref<AsetRow[]>([]);
export const ceklistItems = ref<CeklistItemRow[]>([]);
export const users = ref<UserRow[]>([]);
export const karyawanList = ref<KaryawanRow[]>([]);
export const activeKaryawan = computed(() =>
  karyawanList.value.filter((k) => String(k.status || '').toLowerCase() !== 'resign'),
);
export const reports = ref<ReportRow[]>([]);
export const tickets = ref<TiketRow[]>([]);
export const tiketLogs = ref<TiketLogRow[]>([]);
export const preventifs = ref<PreventifRow[]>([]);

// ── PDF preview global ────────────────────────────────────────────────────────
export const pdfOpen = ref(false);
export const pdfUrl = ref('');
export const pdfBlob = ref<Blob | null>(null);
export const pdfName = ref('');
export const pdfLoading = ref(false);

export function openPdfPreview(blob: Blob, name: string) {
  if (pdfUrl.value) URL.revokeObjectURL(pdfUrl.value);
  pdfBlob.value = blob;
  pdfName.value = name;
  pdfUrl.value = URL.createObjectURL(blob);
  pdfOpen.value = true;
}
export function closePdfPreview() {
  pdfOpen.value = false;
  if (pdfUrl.value) URL.revokeObjectURL(pdfUrl.value);
  pdfUrl.value = '';
  pdfBlob.value = null;
}
export function downloadBlob(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 2500);
}
export function downloadCurrentPdf() {
  if (pdfBlob.value) downloadBlob(pdfBlob.value, pdfName.value || 'dokumen.pdf');
}
export async function shareCurrentPdf() {
  const blob = pdfBlob.value;
  if (!blob) return;
  const file = new File([blob], pdfName.value || 'dokumen.pdf', { type: 'application/pdf' });
  const nav = navigator as any;
  try {
    if (nav.share && nav.canShare && nav.canShare({ files: [file] })) {
      await nav.share({ files: [file], title: pdfName.value });
    } else {
      downloadCurrentPdf();
      message.info('Fitur bagikan tidak tersedia di perangkat ini — file diunduh');
    }
  } catch (err: any) {
    if (err?.name !== 'AbortError') {
      downloadCurrentPdf();
      message.info('File diunduh sebagai alternatif');
    }
  }
}

// ── util ──────────────────────────────────────────────────────────────────────
export function parseArr<T = any>(raw: unknown): T[] {
  if (Array.isArray(raw)) return raw as T[];
  try {
    const v = JSON.parse(String(raw || '[]'));
    return Array.isArray(v) ? v : [];
  } catch {
    return [];
  }
}
export function reportItems(r: ReportRow): CeklistEntry[] {
  return parseArr<CeklistEntry>(r.ceklistJson);
}
export function reportFotos(r: ReportRow): string[] {
  return parseArr<string>(r.fotoJson);
}
export function tiketSebelum(t: TiketRow): string[] {
  return parseArr<string>(t.fotoSebelumJson);
}
export function tiketSesudah(t: TiketRow): string[] {
  return parseArr<string>(t.fotoSesudahJson);
}
export function todayStr(): string {
  return dayjs().format('YYYY-MM-DD');
}
export function nowTimeStr(): string {
  return dayjs().format('HH:mm');
}
export function nowDateTimeStr(): string {
  return dayjs().format('YYYY-MM-DD HH:mm');
}
export function fmtTgl(value: unknown): string {
  const s = String(value ?? '').slice(0, 10);
  if (!s) return '-';
  const d = dayjs(s);
  return d.isValid() ? d.format('DD MMM YYYY') : s;
}
export function fmtDateTime(value: unknown): string {
  if (!value) return '-';
  const d = dayjs(String(value));
  return d.isValid() ? d.format('DD MMM YYYY HH:mm') : String(value);
}
export function toNum(v: unknown): number {
  const n = Number(String(v ?? '').replace(/[^\d.-]/g, ''));
  return Number.isFinite(n) ? n : 0;
}
export function scoreFromEntries(entries: CeklistEntry[]): number {
  const ok = entries.filter((e) => e.status === 'OK').length;
  const bad = entries.filter((e) => e.status === 'Tidak OK').length;
  const relevant = ok + bad;
  if (relevant <= 0) return 100;
  return Math.round((ok / relevant) * 100);
}
export function badgeClass(v: unknown): string {
  const s = String(v ?? '').toLowerCase();
  if (s === 'draft') return 'gray';
  if (s === 'dikirim' || s === 'dilaporkan' || s === 'sedang') return 'blue';
  if (s === 'disetujui') return 'green';
  if (s === 'perlu perbaikan' || s === 'dikerjakan' || s === 'tinggi') return 'orange';
  if (s === 'selesai') return 'teal';
  if (s === 'ditugaskan') return 'indigo';
  if (s === 'menunggu verifikasi') return 'purple';
  if (s === 'darurat') return 'red';
  return 'gray';
}
export function fmtDuration(hours: number): string {
  if (!hours || hours <= 0) return '-';
  if (hours >= 24) return `${(hours / 24).toFixed(1)} hari`;
  return `${hours.toFixed(1)} jam`;
}
export function defaultChecklistItems(jenis: string): CeklistEntry[] {
  const master = ceklistItems.value
    .filter((i) => String(i.jenis) === jenis && String(i.aktif ?? '1') !== '0')
    .slice()
    .sort((a, b) => Number(a.urutan ?? 0) - Number(b.urutan ?? 0));
  const names = master.length
    ? master.map((i) => String(i.nama || ''))
    : jenis === 'Maintenance'
      ? CEKLIST_MAINTENANCE_DEFAULT
      : jenis === 'Security'
        ? CEKLIST_SECURITY_DEFAULT
        : CEKLIST_KEBERSIHAN_DEFAULT;
  return names.map((nama, idx) => ({
    itemId: master[idx]?.id ? String(master[idx]!.id) : String(idx + 1),
    nama,
    status: 'OK',
    catatan: '',
    foto: [],
  }));
}
export function areasByWh(warehouseId: unknown): AreaRow[] {
  return areas.value
    .filter((a) => !warehouseId || String(a.warehouseId) === String(warehouseId))
    .filter((a) => String(a.status ?? 'Aktif') !== 'Nonaktif')
    .slice()
    .sort((a, b) => Number(a.urutan ?? 0) - Number(b.urutan ?? 0));
}
export function asetsByWhArea(warehouseId: unknown, areaId?: unknown): AsetRow[] {
  return asets.value
    .filter((a) => !warehouseId || String(a.warehouseId) === String(warehouseId))
    .filter((a) => !areaId || String(a.areaId) === String(areaId))
    .filter((a) => String(a.status ?? 'Aktif') !== 'Nonaktif');
}
export function activeWarehouses(): WarehouseRow[] {
  return warehouses.value.filter((w) => String(w.status ?? 'Aktif') !== 'Nonaktif');
}
export function nextNomor(prefix: string, dateStr: string, rows: { nomor?: string }[]): string {
  const day = String(dateStr || todayStr()).replace(/-/g, '');
  const start = `${prefix}-${day}-`;
  let maxSeq = 0;
  for (const r of rows) {
    const n = String(r.nomor || '');
    if (n.startsWith(start)) {
      const seq = Number(n.slice(start.length));
      if (Number.isFinite(seq) && seq > maxSeq) maxSeq = seq;
    }
  }
  return `${start}${String(maxSeq + 1).padStart(4, '0')}`;
}
export function nextPreventifDate(base: unknown, jadwal: unknown): string {
  const d = dayjs(String(base || todayStr()));
  const j = String(jadwal || 'Mingguan');
  if (j === 'Harian') return d.add(1, 'day').format('YYYY-MM-DD');
  if (j === 'Bulanan') return d.add(1, 'month').format('YYYY-MM-DD');
  return d.add(7, 'day').format('YYYY-MM-DD');
}
export function isOverdue(t: TiketRow): boolean {
  return Boolean(t.target) && String(t.status) !== 'Selesai' && String(t.target).slice(0, 10) < todayStr();
}
export function preventifDue(p: PreventifRow): boolean {
  if (String(p.aktif ?? '1') === '0' || !p.tanggalBerikutnya) return false;
  const limit = dayjs().add(3, 'day').format('YYYY-MM-DD');
  return String(p.tanggalBerikutnya).slice(0, 10) <= limit;
}

export async function insertRow(table: string, row: Record<string, any>): Promise<any> {
  const res: any = await fclInsert(table, { ...row, createdAt: row.createdAt || new Date().toISOString() });
  return Array.isArray(res) ? res[0] : res;
}

export async function loadAll() {
  loading.value = true;
  loadError.value = '';
  try {
    const [wh, ar, as, it, us, rep, tik, lg, pv] = await Promise.all([
      fclQuery<WarehouseRow>('kebersihan_warehouse', { order: 'id.asc' }),
      fclQuery<AreaRow>('kebersihan_area', { order: 'id.asc' }),
      fclQuery<AsetRow>('kebersihan_aset', { order: 'id.asc' }),
      fclQuery<CeklistItemRow>('kebersihan_ceklist_item', { order: 'id.asc' }),
      fclQuery<UserRow>('kebersihan_user', { order: 'id.asc' }),
      fclQuery<ReportRow>('kebersihan_report', { order: 'id.desc' }),
      fclQuery<TiketRow>('kebersihan_tiket', { order: 'id.desc' }),
      fclQuery<TiketLogRow>('kebersihan_tiket_log', { order: 'id.asc' }),
      fclQuery<PreventifRow>('kebersihan_preventif', { order: 'id.asc' }),
    ]);
    warehouses.value = wh;
    areas.value = ar;
    asets.value = as;
    ceklistItems.value = it;
    users.value = us;
    reports.value = rep;
    tickets.value = tik;
    tiketLogs.value = lg;
    preventifs.value = pv;
  } catch (err: any) {
    loadError.value = err?.message || 'Gagal memuat data';
  }
  try {
    karyawanList.value = await fclQuery<KaryawanRow>('karyawan', { order: 'nama.asc' });
  } catch {
    karyawanList.value = [];
  } finally {
    loading.value = false;
  }
}

// ── peran & akses ─────────────────────────────────────────────────────────────
const accessStore = useAccessStore();
const userStore = useUserStore();
export const accessCodes = computed<string[]>(() => accessStore.accessCodes ?? []);
export const hasCode = (c: string) => accessCodes.value.includes(c);
export const namaAkun = computed(() => {
  const u: any = userStore.userInfo ?? {};
  return String(u.realname || u.nama || u.nickname || u.username || 'Pengguna').trim();
});
export const isAdmin = computed(
  () =>
    hasCode('sys:platform_admin') ||
    hasCode('sys:tenant_manager') ||
    hasCode('warehouse:kebersihan:admin'),
);
export const isSupervisor = computed(() => isAdmin.value || hasCode('warehouse:kebersihan:supervisor'));
export const isTeknisi = computed(() => isSupervisor.value || hasCode('warehouse:kebersihan:teknisi'));
export const isSecurity = computed(() => hasCode('warehouse:kebersihan:security'));
export const roleLabel = computed(() =>
  isAdmin.value
    ? 'Admin'
    : isSupervisor.value
      ? 'Supervisor'
      : isTeknisi.value
        ? 'Teknisi'
        : isSecurity.value
          ? 'Security'
          : 'Petugas/Pelapor',
);
export function canWorkTicket(t: TiketRow): boolean {
  return isTeknisi.value || String(t.teknisi || '') === namaAkun.value;
}
export const teknisiOptions = computed(() => {
  const names = users.value
    .filter((u) => ['teknisi', 'admin'].includes(String(u.peran || '').toLowerCase()))
    .filter((u) => String(u.aktif ?? '1') !== '0')
    .map((u) => String(u.nama || ''))
    .filter(Boolean);
  if (namaAkun.value && !names.includes(namaAkun.value)) names.push(namaAkun.value);
  return [...new Set(names)];
});
export const petugasOptions = computed(() => {
  const names = [
    ...users.value.map((u) => String(u.nama || '')),
    ...reports.value.map((r) => String(r.petugas || '')),
    ...tickets.value.map((t) => String(t.pelapor || '')),
  ].filter(Boolean);
  return [...new Set(names)].sort();
});

// ── notifikasi ────────────────────────────────────────────────────────────────
export interface NotifItem {
  id: string;
  type: string;
  title: string;
  desc: string;
  tab: 'dashboard' | 'maintenance' | 'report' | 'settings';
  sub?: string;
  refId?: string;
}
export const dismissedNotif = ref<Set<string>>(new Set());
export const notifOpen = ref(false);
export const pendingTicketId = ref('');
export const pendingMaintSub = ref('');
export const notifications = computed<NotifItem[]>(() => {
  const list: NotifItem[] = [];
  for (const r of reports.value) {
    if (r.status === 'Dikirim') {
      list.push({
        id: `rep-new-${r.id}`,
        type: 'Laporan Baru',
        title: `Laporan ${r.nomor || ''} menunggu persetujuan`,
        desc: `${r.areaNama || '-'} · ${r.petugas || '-'} · ${fmtTgl(r.tanggal)}`,
        tab: 'report',
        refId: String(r.id),
      });
    }
    if (r.status === 'Perlu Perbaikan') {
      list.push({
        id: `rep-fix-${r.id}`,
        type: 'Perlu Perbaikan',
        title: `Laporan ${r.nomor || ''} perlu perbaikan`,
        desc: `${r.areaNama || '-'} · ${r.catatanSupervisor || '-'}`,
        tab: 'report',
        refId: String(r.id),
      });
    }
  }
  for (const t of tickets.value) {
    if (t.status === 'Ditugaskan') {
      list.push({
        id: `tkt-assign-${t.id}`,
        type: 'Penugasan',
        title: `${t.nomor || ''} ditugaskan ke ${t.teknisi || '-'}`,
        desc: `${t.judul || '-'} · ${t.areaNama || '-'}`,
        tab: 'maintenance',
        sub: 'tiket',
        refId: String(t.id),
      });
    }
    if (t.prioritas === 'Darurat' && t.status !== 'Selesai') {
      list.push({
        id: `tkt-urgent-${t.id}`,
        type: 'Darurat',
        title: `Tiket Darurat: ${t.judul || t.nomor || ''}`,
        desc: `${t.areaNama || '-'} · ${t.teknisi || 'Belum ditugaskan'}`,
        tab: 'maintenance',
        sub: 'tiket',
        refId: String(t.id),
      });
    }
    if (isOverdue(t)) {
      list.push({
        id: `tkt-overdue-${t.id}`,
        type: 'Lewat Target',
        title: `Tiket ${t.nomor || ''} melewati target`,
        desc: `Target ${fmtTgl(t.target)} · status ${t.status || '-'}`,
        tab: 'maintenance',
        sub: 'tiket',
        refId: String(t.id),
      });
    }
  }
  for (const p of preventifs.value) {
    if (preventifDue(p)) {
      list.push({
        id: `prev-${p.id}`,
        type: 'Preventif',
        title: `Preventif jatuh tempo: ${p.nama || '-'}`,
        desc: `${p.jadwal || '-'} · ${p.areaNama || '-'} · ${fmtTgl(p.tanggalBerikutnya)}`,
        tab: 'maintenance',
        sub: 'preventif',
      });
    }
  }
  return list.filter((n) => !dismissedNotif.value.has(n.id));
});

// ── aksi laporan ceklist ──────────────────────────────────────────────────────
export function validateReportForm(form: any, requireComplete: boolean): void {
  if (!form.warehouseId) throw new Error('Pilih warehouse terlebih dahulu');
  if (form.jenis === 'Kebersihan' && !form.areaId) throw new Error('Pilih area terlebih dahulu');
  const entries = (form.entries || []) as CeklistEntry[];
  if (!entries.length) throw new Error('Tambahkan minimal 1 item pemeriksaan');
  if (!requireComplete) return;
  for (const e of entries) {
    if (e.status === 'Tidak OK') {
      if (!String(e.catatan || '').trim()) throw new Error(`Catatan wajib diisi untuk "${e.nama}"`);
      if (!(e.foto || []).length) throw new Error(`Foto wajib diunggah untuk "${e.nama}" yang Tidak OK`);
    }
  }
  if (form.jenis === 'Kebersihan' && !(form.foto || []).length) {
    throw new Error('Minimal 1 foto area wajib diunggah untuk laporan kebersihan');
  }
}

export async function saveReport(form: any, targetStatus: 'Draft' | 'Dikirim'): Promise<ReportRow> {
  validateReportForm(form, targetStatus === 'Dikirim');
  const entries = (form.entries || []) as CeklistEntry[];
  const wh = warehouses.value.find((w) => String(w.id) === String(form.warehouseId));
  const ar = areas.value.find((a) => String(a.id) === String(form.areaId));
  if (!wh) throw new Error('Warehouse tidak ditemukan');
  if (form.jenis === 'Kebersihan' && !ar) throw new Error('Area tidak ditemukan');
  const prefix = form.jenis === 'Maintenance' ? 'MNT' : 'KRB';
  const tanggal = String(form.tanggal || todayStr());
  const nomor = String(form.nomor || '').trim() || nextNomor(prefix, tanggal, reports.value);
  const payload: Record<string, any> = {
    jenis: form.jenis || 'Kebersihan',
    nomor,
    tanggal,
    jam: String(form.jam || nowTimeStr()),
    petugas: String(form.petugas || namaAkun.value),
    warehouseId: String(wh.id),
    warehouseNama: String(wh.nama || ''),
    areaId: ar ? String(ar.id) : '',
    areaNama: ar ? String(ar.nama || '') : form.jenis === 'Maintenance' ? 'Semua Area' : '',
    ceklistJson: JSON.stringify(entries),
    catatan: String(form.catatan || ''),
    fotoJson: JSON.stringify(form.foto || []),
    status: targetStatus,
    skor: String(scoreFromEntries(entries)),
  };
  if (targetStatus === 'Dikirim') {
    payload.verifiedAt = '';
    payload.supervisor = '';
  }
  let savedId = form.id ? String(form.id) : '';
  if (savedId) {
    await fclPatch('kebersihan_report', savedId, payload);
  } else {
    const created = await insertRow('kebersihan_report', payload);
    savedId = String(created?.id || '');
  }
  await loadAll();
  return reports.value.find((r) => String(r.id) === savedId) || ({ id: savedId, ...payload } as ReportRow);
}

export async function deleteReport(r: ReportRow) {
  await fclDelete('kebersihan_report', r.id);
  await loadAll();
}

export async function approveReport(
  r: ReportRow,
  action: 'revisi' | 'selesai' | 'setuju',
  catatan: string,
): Promise<void> {
  const note = String(catatan || '').trim();
  if (action === 'revisi' && !note) throw new Error('Catatan perbaikan wajib diisi');
  const changes: Record<string, any> = {
    supervisor: namaAkun.value,
    catatanSupervisor: note,
  };
  if (action === 'setuju') {
    changes.status = 'Disetujui';
    changes.verifiedAt = nowDateTimeStr();
  } else if (action === 'revisi') {
    changes.status = 'Perlu Perbaikan';
    changes.verifiedAt = '';
  } else {
    changes.status = 'Selesai';
    changes.verifiedAt = r.verifiedAt || nowDateTimeStr();
  }
  await fclPatch('kebersihan_report', r.id, changes);
  await loadAll();
}

export async function logTiket(tiketId: unknown, status: string, catatan: string) {
  try {
    await insertRow('kebersihan_tiket_log', {
      tiketId: String(tiketId),
      status,
      oleh: namaAkun.value,
      catatan,
    });
  } catch {
    /* log opsional, jangan gagalkan aksi utama */
  }
}

export async function buatTiketDariItem(report: ReportRow, index: number): Promise<TiketRow> {
  const items = reportItems(report);
  const item = items[index];
  if (!item) throw new Error('Item ceklist tidak ditemukan');
  if (item.status !== 'Tidak OK') throw new Error('Hanya item Tidak OK yang dapat dijadikan tiket');
  if (item.tiketId) throw new Error(`Tiket ${item.tiketNomor || ''} sudah dibuat untuk temuan ini`);
  const fotos = item.foto || [];
  if (!fotos.length) throw new Error('Foto temuan Tidak OK wajib tersedia sebelum membuat tiket');
  const payload: Record<string, any> = {
    nomor: nextNomor('TKT', todayStr(), tickets.value),
    tanggal: todayStr(),
    jam: nowTimeStr(),
    pelapor: report.petugas || namaAkun.value,
    warehouseId: String(report.warehouseId || ''),
    warehouseNama: String(report.warehouseNama || ''),
    areaId: String(report.areaId || ''),
    areaNama: String(report.areaNama || ''),
    asetId: '',
    asetNama: '',
    judul: `Temuan ceklist: ${item.nama}`,
    deskripsi: `${item.catatan || item.nama}\n\nSumber: Laporan ${report.nomor || ''} (${report.areaNama || '-'})`,
    prioritas: 'Sedang',
    teknisi: '',
    target: dayjs().add(3, 'day').format('YYYY-MM-DD'),
    jenis: 'Perbaikan',
    jadwal: '',
    tindakan: '',
    sukuCadang: '',
    biaya: '0',
    status: 'Dilaporkan',
    fotoSebelumJson: JSON.stringify(fotos),
    fotoSesudahJson: '[]',
    catatanVerifikasi: '',
    reportId: String(report.id),
    selesaiAt: '',
    dibuatOleh: namaAkun.value,
  };
  const created = await insertRow('kebersihan_tiket', payload);
  if (!created?.id) throw new Error('Gagal membuat tiket maintenance');
  const tiketNomor = String(created.nomor || payload.nomor);
  items[index] = { ...item, tiketId: String(created.id), tiketNomor };
  await fclPatch('kebersihan_report', report.id, {
    ceklistJson: JSON.stringify(items),
  });
  await logTiket(created.id, 'Dilaporkan', `Dibuat otomatis dari temuan ceklist ${report.nomor || ''}`);
  await loadAll();
  return tickets.value.find((t) => String(t.id) === String(created.id)) || (created as TiketRow);
}

// ── aksi tiket maintenance ────────────────────────────────────────────────────
export async function saveNewTicket(form: any): Promise<TiketRow> {
  if (!String(form.judul || '').trim()) throw new Error('Judul kerusakan wajib diisi');
  if (!String(form.deskripsi || '').trim()) throw new Error('Deskripsi wajib diisi');
  if (!form.warehouseId) throw new Error('Pilih warehouse');
  if (!form.areaId) throw new Error('Pilih area');
  if (!(form.fotoSebelum || []).length) throw new Error('Foto Sebelum wajib diunggah saat melaporkan kerusakan');
  const wh = warehouses.value.find((w) => String(w.id) === String(form.warehouseId));
  const ar = areas.value.find((a) => String(a.id) === String(form.areaId));
  const aset = asets.value.find((a) => String(a.id) === String(form.asetId));
  const payload: Record<string, any> = {
    nomor: nextNomor('TKT', todayStr(), tickets.value),
    tanggal: todayStr(),
    jam: nowTimeStr(),
    pelapor: namaAkun.value,
    warehouseId: String(form.warehouseId),
    warehouseNama: String(wh?.nama || ''),
    areaId: String(form.areaId),
    areaNama: String(ar?.nama || ''),
    asetId: form.asetId ? String(form.asetId) : '',
    asetNama: aset ? String(aset.nama || '') : '',
    judul: String(form.judul || '').trim(),
    deskripsi: String(form.deskripsi || '').trim(),
    prioritas: String(form.prioritas || 'Sedang'),
    teknisi: '',
    target: String(form.target || dayjs().add(3, 'day').format('YYYY-MM-DD')),
    jenis: String(form.jenis || 'Perbaikan'),
    jadwal: form.jenis === 'Preventif' ? String(form.jadwal || 'Mingguan') : '',
    tanggalJatuhTempo: '',
    tindakan: '',
    sukuCadang: '',
    biaya: '0',
    status: 'Dilaporkan',
    fotoSebelumJson: JSON.stringify(form.fotoSebelum || []),
    fotoSesudahJson: '[]',
    catatanVerifikasi: '',
    selesaiAt: '',
    dibuatOleh: namaAkun.value,
  };
  const created = await insertRow('kebersihan_tiket', payload);
  if (!created?.id) throw new Error('Gagal menyimpan tiket');
  await logTiket(created.id, 'Dilaporkan', `Tiket dilaporkan: ${payload.judul}`);
  await loadAll();
  return tickets.value.find((t) => String(t.id) === String(created.id)) || (created as TiketRow);
}

export async function assignTicket(
  t: TiketRow,
  edit: any,
): Promise<TiketRow> {
  if (!String(edit.teknisi || '').trim()) throw new Error('Pilih teknisi terlebih dahulu');
  const currentStatus = String(t.status || 'Dilaporkan');
  const nextStatus = ['Dilaporkan', 'Ditugaskan'].includes(currentStatus) ? 'Ditugaskan' : currentStatus;
  const changes: Record<string, any> = {
    teknisi: String(edit.teknisi || ''),
    prioritas: String(edit.prioritas || t.prioritas || 'Sedang'),
    target: String(edit.target || ''),
    status: nextStatus,
  };
  await fclPatch('kebersihan_tiket', t.id, changes);
  await logTiket(
    t.id,
    nextStatus,
    nextStatus === 'Ditugaskan'
      ? `Ditugaskan ke ${changes.teknisi} (prioritas ${changes.prioritas}, target ${changes.target || '-'})`
      : 'Penugasan diperbarui',
  );
  await loadAll();
  return tickets.value.find((x) => String(x.id) === String(t.id)) || t;
}

export async function startTicket(t: TiketRow): Promise<TiketRow> {
  await fclPatch('kebersihan_tiket', t.id, { status: 'Dikerjakan' });
  await logTiket(t.id, 'Dikerjakan', 'Teknisi mulai mengerjakan tiket');
  await loadAll();
  return tickets.value.find((x) => String(x.id) === String(t.id)) || t;
}

export async function submitTicketWork(t: TiketRow, edit: any): Promise<TiketRow> {
  const fotos = (edit.fotoSesudah || []) as string[];
  if (!fotos.length) throw new Error('Foto Sesudah wajib diunggah sebelum tiket ditutup / diverifikasi');
  const changes: Record<string, any> = {
    tindakan: String(edit.tindakan || ''),
    sukuCadang: String(edit.sukuCadang || ''),
    biaya: String(edit.biaya ?? '0'),
    fotoSesudahJson: JSON.stringify(fotos),
    status: 'Menunggu Verifikasi',
  };
  await fclPatch('kebersihan_tiket', t.id, changes);
  await logTiket(
    t.id,
    'Menunggu Verifikasi',
    `Pekerjaan selesai dikirim untuk verifikasi. Tindakan: ${changes.tindakan || '-'}`,
  );
  await loadAll();
  return tickets.value.find((x) => String(x.id) === String(t.id)) || t;
}

export async function verifyTicket(
  t: TiketRow,
  approve: boolean,
  catatan: string,
): Promise<TiketRow> {
  const note = String(catatan || '').trim();
  if (!approve && !note) throw new Error('Catatan penolakan wajib diisi');
  const changes: Record<string, any> = {};
  if (approve) {
    changes.status = 'Selesai';
    changes.selesaiAt = nowDateTimeStr();
    changes.catatanVerifikasi = note || 'Diverifikasi supervisor';
  } else {
    changes.status = 'Dikerjakan';
    changes.catatanVerifikasi = note;
  }
  await fclPatch('kebersihan_tiket', t.id, changes);
  await logTiket(
    t.id,
    String(changes.status),
    approve ? `Diverifikasi & diselesaikan. ${note}` : `Ditolak, kembali ke Dikerjakan: ${note}`,
  );
  await loadAll();
  return tickets.value.find((x) => String(x.id) === String(t.id)) || t;
}

export async function deleteTicket(t: TiketRow) {
  await fclDelete('kebersihan_tiket', t.id);
  await loadAll();
}

// ── aksi preventif ────────────────────────────────────────────────────────────
export async function savePreventif(form: any): Promise<void> {
  if (!String(form.nama || '').trim()) throw new Error('Nama jadwal preventif wajib diisi');
  if (!form.warehouseId) throw new Error('Pilih warehouse');
  const wh = warehouses.value.find((w) => String(w.id) === String(form.warehouseId));
  const ar = areas.value.find((a) => String(a.id) === String(form.areaId));
  const aset = asets.value.find((a) => String(a.id) === String(form.asetId));
  const mulai = String(form.tanggalMulai || todayStr());
  const next = String(form.tanggalBerikutnya || '') || nextPreventifDate(mulai, form.jadwal);
  const payload: Record<string, any> = {
    nama: String(form.nama || '').trim(),
    warehouseId: String(form.warehouseId),
    warehouseNama: String(wh?.nama || ''),
    areaId: form.areaId ? String(form.areaId) : '',
    areaNama: ar ? String(ar.nama || '') : '',
    asetId: form.asetId ? String(form.asetId) : '',
    asetNama: aset ? String(aset.nama || '') : '',
    jadwal: String(form.jadwal || 'Mingguan'),
    tanggalMulai: mulai,
    tanggalBerikutnya: next,
    teknisi: String(form.teknisi || ''),
    keterangan: String(form.keterangan || ''),
    aktif: String(form.aktif ?? '1'),
  };
  if (form.id) {
    await fclPatch('kebersihan_preventif', form.id, payload);
  } else {
    await insertRow('kebersihan_preventif', payload);
  }
  await loadAll();
}

export async function completePreventif(p: PreventifRow): Promise<void> {
  const next = nextPreventifDate(p.tanggalBerikutnya || todayStr(), p.jadwal);
  await fclPatch('kebersihan_preventif', p.id, { tanggalBerikutnya: next });
  await loadAll();
}

export async function deletePreventif(p: PreventifRow) {
  await fclDelete('kebersihan_preventif', p.id);
  await loadAll();
}

// ── pengaturan (admin) ────────────────────────────────────────────────────────
export type SettingEntity = 'area' | 'aset' | 'item' | 'pengguna' | 'warehouse';
export const SETTING_TABLES: Record<SettingEntity, string> = {
  warehouse: 'kebersihan_warehouse',
  area: 'kebersihan_area',
  aset: 'kebersihan_aset',
  item: 'kebersihan_ceklist_item',
  pengguna: 'kebersihan_user',
};

export async function syncUsersFromKaryawan(): Promise<{ added: number; updated: number }> {
  if (!karyawanList.value.length) {
    karyawanList.value = await fclQuery<KaryawanRow>('karyawan', { order: 'nama.asc' });
  }
  const active = karyawanList.value.filter(
    (k) => String(k.status || '').toLowerCase() !== 'resign' && String(k.nama || '').trim(),
  );
  let added = 0;
  let updated = 0;
  for (const k of active) {
    const kid = String(k.id);
    const nama = String(k.nama || '').trim();
    const kontak = String(k.telepon || k.email || '').trim();
    const linked = users.value.find((u) => String(u.karyawanId || '') === kid);
    const byName = linked
      ? undefined
      : users.value.find(
          (u) => !u.karyawanId && String(u.nama || '').trim().toLowerCase() === nama.toLowerCase(),
        );
    if (linked) {
      const changes: Record<string, string> = { karyawanId: kid };
      if (String(linked.nama || '') !== nama) changes.nama = nama;
      if (kontak && String(linked.kontak || '') !== kontak) changes.kontak = kontak;
      if (changes.nama || changes.kontak) {
        await fclPatch(SETTING_TABLES.pengguna, linked.id, changes);
        updated++;
      }
    } else if (byName) {
      await fclPatch(SETTING_TABLES.pengguna, byName.id, {
        karyawanId: kid,
        ...(kontak ? { kontak } : {}),
      });
      updated++;
    } else {
      const peran = /security|satpam/i.test(`${k.divisi || ''} ${k.jabatan || ''}`) ? 'Security' : 'Petugas';
      await insertRow(SETTING_TABLES.pengguna, {
        nama,
        peran,
        warehouseId: '',
        kontak,
        aktif: '1',
        karyawanId: kid,
      });
      added++;
    }
  }
  await loadAll();
  return { added, updated };
}

export async function saveSetting(entity: SettingEntity, form: Record<string, any>): Promise<void> {
  const payload: Record<string, any> = {};
  for (const [k, v] of Object.entries(form)) {
    if (k === 'id' || v === undefined || v === null) continue;
    payload[k] = typeof v === 'string' ? v : String(v);
  }
  if (entity === 'warehouse' || entity === 'area' || entity === 'aset' || entity === 'pengguna') {
    if (!String(payload.nama || '').trim()) throw new Error('Nama wajib diisi');
  }
  if (entity === 'item' && !String(payload.nama || '').trim()) throw new Error('Nama item ceklist wajib diisi');
  if ((entity === 'area' || entity === 'aset') && !payload.warehouseId) throw new Error('Warehouse wajib dipilih');
  if (entity === 'pengguna' && !payload.peran) throw new Error('Peran wajib dipilih');
  const table = SETTING_TABLES[entity];
  const id = String(form.id || '');
  if (id) {
    await fclPatch(table, id, payload);
  } else {
    await insertRow(table, payload);
  }
  await loadAll();
}

export async function deleteSetting(entity: SettingEntity, row: Record<string, any>): Promise<void> {
  await fclDelete(SETTING_TABLES[entity], row.id);
  await loadAll();
}

export function confirmDelete(title: string, content: string, onOk: () => Promise<void>) {
  Modal.confirm({
    title,
    content,
    okText: 'Hapus',
    okType: 'danger',
    cancelText: 'Batal',
    async onOk() {
      await onOk();
      message.success('Data berhasil dihapus');
    },
  });
}

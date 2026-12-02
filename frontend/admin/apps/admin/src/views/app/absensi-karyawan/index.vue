<script lang="ts" setup>
/**
 * Absensi Karyawan — daftar otomatis menampilkan SEMUA karyawan dari data master.
 * Setiap karyawan selalu muncul (meski belum absen), dengan data master tersinkron.
 * Catatan absen berasal dari mesin fingerprint; tidak ada input manual di halaman ini.
 */
import { computed, onMounted, ref, watch } from 'vue';

import { Page } from '@vben/common-ui';
import { LucideDownload, LucideRefreshCw } from '@vben/icons';

import { message, notification } from 'ant-design-vue';
import dayjs from 'dayjs';
import * as XLSX from 'xlsx';

import { fclPatch, fclQuery } from '#/api/warehouse';
import FclPagination from '#/components/warehouse/warehouse-pagination.vue';

interface Karyawan {
  id: string;
  nama?: string;
  divisi?: string;
  jabatan?: string;
  fingerprintId?: string;
  status?: string;
}
interface Absen {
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
  keterangan?: string;
}
interface ShiftSetting {
  id: string;
  namaJadwal?: string;
  divisi?: string;
  shiftType?: string;
  jamMasuk?: string;
  jamPulang?: string;
  toleransiMenit?: number;
}
interface RosterRow {
  id: string;
  Bulan?: string;
  Nama?: string;
  Divisi?: string;
  [key: string]: any;
}

// Fallback bila Setelan Jam belum diisi di menu Jadwal Shift.
const DEFAULT_SETTINGS: ShiftSetting[] = [
  { id: 'default-pagi', namaJadwal: 'Shift Pagi', divisi: '', shiftType: 'Pagi', jamMasuk: '08:00', jamPulang: '17:00', toleransiMenit: 15 },
  { id: 'default-malam', namaJadwal: 'Shift Malam', divisi: '', shiftType: 'Malam', jamMasuk: '16:00', jamPulang: '00:00', toleransiMenit: 15 },
];

function toMinutes(v?: string): number {
  const m = String(v ?? '').match(/^(\d{1,2}):(\d{2})/);
  return m ? Number(m[1]) * 60 + Number(m[2]) : NaN;
}
function normShift(v: unknown): string {
  const s = String(v ?? '').toUpperCase().trim();
  if (!s) return '';
  if (s.includes('MALAM')) return 'MALAM';
  if (s.includes('PAGI')) return 'PAGI';
  // OFF/LIBUR ditampilkan sesuai Jadwal Shift.
  if (s.includes('OFF') || s.includes('LIBUR')) return 'OFF';
  return s;
}
function settingFor(shift: string, divisi: string): ShiftSetting | undefined {
  const list = shiftSettings.value.length ? shiftSettings.value : DEFAULT_SETTINGS;
  const byDivisi = list.find((s) => normShift(s.shiftType) === shift && String(s.divisi ?? '').trim() === divisi);
  return byDivisi ?? list.find((s) => normShift(s.shiftType) === shift && !String(s.divisi ?? '').trim());
}

const loading = ref(true);
const syncing = ref(false);
const karyawan = ref<Karyawan[]>([]);
const absen = ref<Absen[]>([]);
const shiftSettings = ref<ShiftSetting[]>([]);
const roster = ref<RosterRow[]>([]);
const tanggal = ref(dayjs().format('YYYY-MM-DD'));
const divisiFilter = ref('');
const search = ref('');
const exportOpen = ref(false);
const exportFrom = ref(dayjs().format('YYYY-MM-DD'));
const exportTo = ref(dayjs().format('YYYY-MM-DD'));
const exporting = ref(false);
const page = ref(1);
const pageSize = ref(20);

function norm(s: unknown): string { return String(s ?? '').trim().toLowerCase(); }

function isOffShift(shift: string): boolean {
  const s = String(shift ?? '').toUpperCase().trim();
  return s === 'OFF' || s === 'LIBUR' || s.includes('OFF');
}

function shiftClass(shift: string): string {
  if (shift === 'MALAM') return 'ab-shift-malam';
  if (shift === 'PAGI') return 'ab-shift-pagi';
  if (shift === 'OFF') return 'ab-shift-off';
  return 'ab-shift-other';
}

function masterOf(a: Absen): Karyawan | null {
  if (a.karyawanId) {
    const byId = karyawan.value.find((k) => String(k.id) === String(a.karyawanId));
    if (byId) return byId;
  }
  const fp = norm(a.fingerprintId);
  if (fp) {
    const byFp = karyawan.value.find((k) => norm(k.fingerprintId) === fp);
    if (byFp) return byFp;
  }
  return karyawan.value.find((k) => norm(k.nama) === norm(a.nama)) ?? null;
}

// Satu baris ringkasan untuk satu karyawan pada satu tanggal.
// Dipakai baik oleh tabel harian maupun export rentang tanggal.
function buildRow(k: Karyawan, date: string) {
  const rows = absen.value.filter((a) => {
    const samePerson = String(a.karyawanId ?? '') === String(k.id)
      || (norm(a.fingerprintId) && norm(a.fingerprintId) === norm(k.fingerprintId))
      || norm(a.nama) === norm(k.nama);
    return samePerson && String(a.tanggal ?? '').slice(0, 10) === date;
  }).sort((a, b) => String(a.jam ?? '').localeCompare(String(b.jam ?? '')));
  const masuk = rows.find((r) => String(r.tipe).toUpperCase() === 'IN');
  const pulang = [...rows].reverse().find((r) => String(r.tipe).toUpperCase() === 'OUT');

  // Shift & jam masuk diambil dari Jadwal Shift → roster → Setelan Jam.
  const bulan = date.slice(0, 7);
  const hari = Number(date.slice(8, 10));
  const rosterRow = roster.value.find((r) =>
    String(r.Bulan ?? '').startsWith(bulan) && norm(r.Nama) === norm(k.nama),
  );
  const shift = normShift(rosterRow?.[String(hari)]);
  const setting = settingFor(shift, String(k.divisi ?? ''));
  const jamMasukSetelan = setting?.jamMasuk ?? '';
  const jamPulangSetelan = setting?.jamPulang ?? '';
  const toleransi = Number(setting?.toleransiMenit ?? 0);

  let absenStatus = masuk && pulang ? 'Hadir' : masuk ? 'Belum Pulang' : 'Belum Absen';
  if (masuk?.jam && jamMasukSetelan) {
    const aktual = toMinutes(masuk.jam);
    const setelan = toMinutes(jamMasukSetelan);
    if (Number.isFinite(aktual) && Number.isFinite(setelan) && aktual > setelan + toleransi) {
      absenStatus = 'Terlambat';
    }
  }

  return {
    id: String(k.id),
    tanggal: date,
    nama: k.nama ?? '-',
    divisi: k.divisi ?? '-',
    jabatan: k.jabatan ?? '-',
    fingerprintId: k.fingerprintId ?? '-',
    statusKaryawan: k.status ?? '-',
    shift,
    jamMasukSetelan,
    jamPulangSetelan,
    jamMasuk: masuk?.jam ?? '',
    jamPulang: pulang?.jam ?? '',
    sumber: masuk?.sumber ?? '',
    absenStatus,
  };
}

function isResigned(k: Karyawan): boolean {
  return /resign/i.test(String(k.status ?? ''));
}

// Karyawan Resign tidak tampil di Absensi Karyawan.
const activeKaryawan = computed(() => karyawan.value.filter((k) => !isResigned(k)));

// Setiap karyawan (non-resign) selalu muncul, digabung dengan absen pada tanggal terpilih.
const displayRows = computed(() => activeKaryawan.value.map((k) => buildRow(k, tanggal.value)));

const divisiOptions = computed(() =>
  [...new Set(activeKaryawan.value.map((k) => String(k.divisi ?? '').trim()).filter(Boolean))]
    .sort((a, b) => a.localeCompare(b, 'id')),
);

const filtered = computed(() => {
  const q = norm(search.value);
  const divisi = norm(divisiFilter.value);
  return displayRows.value.filter((r) => {
    if (divisi && norm(r.divisi) !== divisi) return false;
    if (!q) return true;
    return [r.nama, r.divisi, r.jabatan, r.fingerprintId].some((v) => norm(v).includes(q));
  });
});
const paged = computed(() => filtered.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value));
const hadirCount = computed(() => filtered.value.filter((r) => r.absenStatus !== 'Belum Absen').length);

// Dashboard ringkasan sesuai filter aktif.
const dashboard = computed(() => {
  const rows = filtered.value;
  const total = rows.length;
  const hadir = rows.filter((r) => r.absenStatus !== 'Belum Absen').length;
  // Karyawan shift OFF/LIBUR atau tidak punya shift (tidak dijadwalkan) tidak dihitung sebagai Alfa/Belum Absen.
  const alfa = rows.filter((r) => r.absenStatus === 'Belum Absen' && !isOffShift(r.shift) && r.shift !== '').length;
  const terlambat = rows.filter((r) => r.absenStatus === 'Terlambat').length;
  const persen = total ? Math.round((hadir / total) * 100) : 0;
  return { total, hadir, alfa, terlambat, persen };
});

async function load(silent = false) {
  if (!silent) loading.value = true;
  try {
    const [k, a, sh, ro] = await Promise.all([
      fclQuery<Karyawan>('karyawan', { select: '*', order: 'nama.asc', limit: 5000 }),
      fclQuery<Absen>('absensikaryawan', { select: '*', order: 'tanggal.desc,jam.desc', limit: 30000 }),
      fclQuery<ShiftSetting>('jadwalshift', { select: '*', limit: 1000 }),
      fclQuery<RosterRow>('jadwalroster', { select: '*', limit: 20000 }),
    ]);
    karyawan.value = k;
    absen.value = a;
    shiftSettings.value = sh || [];
    roster.value = ro || [];
  } catch (err: any) {
    console.error('[warehouse/absensi]', err);
    notification.error({ message: 'Absensi Karyawan', description: err?.message || 'Gagal memuat data' });
  } finally {
    if (!silent) loading.value = false;
  }
}

// Samakan data master ke seluruh baris absen yang cocok
async function syncNames() {
  const targets = absen.value.filter((a) => !!masterOf(a));
  if (!targets.length) { message.info('Belum ada baris absensi yang bisa disinkronkan'); return; }
  syncing.value = true;
  let ok = 0;
  try {
    for (const a of targets) {
      const m = masterOf(a)!;
      const patch: Record<string, any> = {};
      if (a.nama !== m.nama) patch.nama = m.nama;
      if (a.divisi !== m.divisi) patch.divisi = m.divisi;
      if (a.jabatan !== m.jabatan) patch.jabatan = m.jabatan;
      if (a.fingerprintId !== m.fingerprintId) patch.fingerprintId = m.fingerprintId ?? '';
      if (String(a.karyawanId ?? '') !== String(m.id)) patch.karyawanId = m.id;
      if (Object.keys(patch).length) { await fclPatch('absensikaryawan', a.id, patch); ok++; }
    }
    notification.success({ message: 'Sinkron', description: `${ok} baris absensi disesuaikan dengan data master` });
    await load(true);
  } catch (err: any) {
    notification.error({ message: 'Sinkron', description: err?.message || 'Gagal menyinkronkan' });
  } finally {
    syncing.value = false;
  }
}

const EXPORT_HEADERS = [
  'Tanggal', 'Nama', 'Divisi', 'Jabatan', 'Fingerprint ID', 'Shift',
  'Jam Masuk', 'Jam Masuk Setelan', 'Jam Pulang', 'Jam Pulang Setelan', 'Status', 'Sumber',
];

function openExport() {
  exportFrom.value = tanggal.value;
  exportTo.value = tanggal.value;
  exportOpen.value = true;
}

function doExport() {
  if (!exportFrom.value || !exportTo.value || exportFrom.value > exportTo.value) {
    message.warning('Tanggal mulai tidak boleh setelah tanggal akhir');
    return;
  }
  const dates: string[] = [];
  let cur = dayjs(exportFrom.value);
  const end = dayjs(exportTo.value);
  while (cur.isBefore(end) || cur.isSame(end, 'day')) {
    dates.push(cur.format('YYYY-MM-DD'));
    cur = cur.add(1, 'day');
    if (dates.length > 366) break;
  }

  const selected = karyawan.value.filter((k) => {
    const divisi = norm(divisiFilter.value);
    const q = norm(search.value);
    if (divisi && norm(k.divisi) !== divisi) return false;
    return !q || [k.nama, k.divisi, k.jabatan, k.fingerprintId].some((v) => norm(v).includes(q));
  });

  exporting.value = true;
  try {
    const lines: any[][] = [EXPORT_HEADERS];
    for (const date of dates) {
      for (const k of selected) {
        const r = buildRow(k, date);
        lines.push([
          r.tanggal, r.nama, r.divisi, r.jabatan, r.fingerprintId, r.shift,
          r.jamMasuk, r.jamMasukSetelan, r.jamPulang, r.jamPulangSetelan, r.absenStatus, r.sumber,
        ]);
      }
    }
    const ws = XLSX.utils.aoa_to_sheet(lines);
    ws['!cols'] = [
      { wch: 12 }, { wch: 28 }, { wch: 14 }, { wch: 18 }, { wch: 16 }, { wch: 10 },
      { wch: 12 }, { wch: 18 }, { wch: 12 }, { wch: 18 }, { wch: 14 }, { wch: 14 },
    ];
    const wb = XLSX.utils.book_new();
    XLSX.utils.book_append_sheet(wb, ws, 'Absensi');
    XLSX.writeFile(wb, `absensi-${exportFrom.value}-sd-${exportTo.value}.xlsx`);
    exportOpen.value = false;
    message.success(`Export ${selected.length} karyawan × ${dates.length} hari berhasil`);
  } catch (err: any) {
    notification.error({ message: 'Export', description: err?.message || 'Gagal membuat file Excel' });
  } finally {
    exporting.value = false;
  }
}

watch([search, tanggal, divisiFilter], () => { page.value = 1; });
onMounted(() => load());
</script>

<template>
  <Page auto-content-height>
    <div class="ab-root">
      <div class="ab-head">
        <div class="ab-title">Absensi Karyawan</div>
        <div class="ab-actions">
          <input v-model="tanggal" type="date" class="ab-date" />
          <button class="ab-btn ab-btn-ghost" @click="load()"><LucideRefreshCw :size="13" /> Refresh</button>
          <button class="ab-btn ab-btn-ghost" :loading="syncing" @click="syncNames"><LucideRefreshCw :size="13" /> Sinkron Nama</button>
          <button class="ab-btn ab-btn-ghost" @click="openExport"><LucideDownload :size="13" /> Export</button>
          <select v-model="divisiFilter" class="ab-select">
            <option value="">Semua Divisi</option>
            <option v-for="d in divisiOptions" :key="d" :value="d">{{ d }}</option>
          </select>
          <input v-model="search" class="ab-search" placeholder="Cari nama / divisi..." />
        </div>
      </div>
      <div class="ab-dash">
        <div class="ab-card ab-card-hadir">
          <div class="ab-card-num">{{ dashboard.hadir }}</div>
          <div class="ab-card-label">Total Hadir</div>
        </div>
        <div class="ab-card ab-card-alfa">
          <div class="ab-card-num">{{ dashboard.alfa }}</div>
          <div class="ab-card-label">Alfa / Belum Absen</div>
        </div>
        <div class="ab-card ab-card-late">
          <div class="ab-card-num">{{ dashboard.terlambat }}</div>
          <div class="ab-card-label">Terlambat</div>
        </div>
        <div class="ab-card ab-card-pct">
          <div class="ab-card-num">{{ dashboard.persen }}<span class="ab-card-unit">%</span></div>
          <div class="ab-card-label">Kehadiran</div>
          <div class="ab-card-bar"><div class="ab-card-bar-fill" :style="{ width: dashboard.persen + '%' }"></div></div>
        </div>
      </div>

      <div class="ab-hint">
        Menampilkan <b>{{ filtered.length }} karyawan</b> dari data master ·
        {{ hadirCount }} sudah tercatat absennya pada {{ tanggal }}. Shift & jam masuk mengikuti Setelan Jam di Jadwal Shift.
      </div>

      <div class="ab-table-wrap">
        <table class="ab-table">
          <thead><tr><th>NAMA</th><th>DIVISI</th><th>JABATAN</th><th>FINGERPRINT ID</th><th>SHIFT</th><th>JAM MASUK</th><th>JAM PULANG</th><th>STATUS</th></tr></thead>
          <tbody>
            <tr v-for="r in (paged as any[])" :key="r.id">
              <td class="ab-name">{{ r.nama }}</td>
              <td><span class="ab-badge">{{ r.divisi }}</span></td>
              <td>{{ r.jabatan }}</td>
              <td><span class="ab-badge ab-fp">{{ r.fingerprintId }}</span></td>
              <td>
                <span v-if="r.shift" class="ab-badge" :class="shiftClass(r.shift)">{{ r.shift }}</span>
                <span v-else>-</span>
              </td>
              <td>
                {{ r.jamMasuk || '-' }}
                <div v-if="r.jamMasukSetelan" class="ab-setelan">setelan {{ r.jamMasukSetelan }}</div>
              </td>
              <td>
                {{ r.jamPulang || '-' }}
                <div v-if="r.jamPulangSetelan" class="ab-setelan">setelan {{ r.jamPulangSetelan }}</div>
              </td>
              <td>
                <span class="ab-status" :class="r.absenStatus === 'Hadir' ? 'ab-hadir' : r.absenStatus === 'Belum Pulang' ? 'ab-setengah' : r.absenStatus === 'Terlambat' ? 'ab-late' : 'ab-belum'">
                  {{ r.absenStatus }}
                </span>
              </td>
            </tr>
            <tr v-if="!paged.length"><td colspan="8" class="ab-empty">Belum ada data karyawan. Tambahkan karyawan di menu SDM → Karyawan.</td></tr>
          </tbody>
        </table>
      </div>
      <FclPagination v-model:page="page" v-model:page-size="pageSize" :total="filtered.length" />
    </div>

    <a-modal
      v-model:open="exportOpen"
      title="Export Absensi ke Excel"
      ok-text="Export"
      cancel-text="Batal"
      :confirm-loading="exporting"
      @ok="doExport"
    >
      <div class="ab-export">
        <p class="ab-export-hint">
          Pilih rentang tanggal yang akan diekspor. Filter Divisi dan Cari yang sedang aktif ikut diterapkan.
        </p>
        <div class="ab-export-row"><label>Dari tanggal</label><input v-model="exportFrom" type="date" class="ab-date" /></div>
        <div class="ab-export-row"><label>Sampai tanggal</label><input v-model="exportTo" type="date" class="ab-date" /></div>
      </div>
    </a-modal>
  </Page>
</template>

<style scoped>
.ab-root { display: flex; flex-direction: column; gap: 10px; }
.ab-head { display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap; padding: 12px; background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; }
.ab-title { font-size: 14px; font-weight: 800; color: hsl(var(--foreground)); }
.ab-actions { display: flex; gap: 6px; flex-wrap: wrap; }
.ab-btn { display: inline-flex; align-items: center; justify-content: center; gap: 5px; border: 1px solid hsl(var(--border)); background: hsl(var(--muted)); color: hsl(var(--foreground)); font-size: 11px; font-weight: 700; padding: 6px 11px; border-radius: 6px; cursor: pointer; height: 32px; white-space: nowrap; }
.ab-btn:hover { filter: brightness(0.96); }
.ab-date, .ab-search, .ab-select { height: 32px; padding: 2px 9px; border-radius: 6px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 11px; outline: none; }
.ab-search { width: 220px; }
.ab-select { min-width: 150px; cursor: pointer; }
.ab-date:focus, .ab-search:focus, .ab-select:focus { border-color: hsl(var(--primary)); }
.ab-dash { display: grid; grid-template-columns: repeat(4, 1fr); gap: 10px; }
.ab-card { background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; padding: 12px 14px; }
.ab-card-num { font-size: 24px; font-weight: 900; line-height: 1; }
.ab-card-unit { font-size: 13px; font-weight: 800; margin-left: 2px; }
.ab-card-label { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 4px; font-weight: 700; }
.ab-card-hadir { border-left: 3px solid hsl(var(--success)); }
.ab-card-hadir .ab-card-num { color: hsl(var(--success)); }
.ab-card-alfa { border-left: 3px solid hsl(var(--destructive)); }
.ab-card-alfa .ab-card-num { color: hsl(var(--destructive)); }
.ab-card-late { border-left: 3px solid hsl(var(--warning)); }
.ab-card-late .ab-card-num { color: hsl(var(--warning)); }
.ab-card-pct { border-left: 3px solid hsl(var(--primary)); }
.ab-card-pct .ab-card-num { color: hsl(var(--primary)); }
.ab-card-bar { margin-top: 8px; height: 5px; border-radius: 999px; background: hsl(var(--muted)); overflow: hidden; }
.ab-card-bar-fill { height: 100%; background: hsl(var(--primary)); border-radius: 999px; transition: width .3s ease; }
@media (max-width: 720px) { .ab-dash { grid-template-columns: repeat(2, 1fr); } }
.ab-hint { font-size: 11px; color: hsl(var(--muted-foreground)); }
.ab-hint b { color: hsl(var(--primary)); }
.ab-export { display: flex; flex-direction: column; gap: 12px; padding-top: 4px; }
.ab-export-hint { font-size: 11px; color: hsl(var(--muted-foreground)); margin: 0; }
.ab-export-row { display: flex; align-items: center; gap: 12px; }
.ab-export-row label { font-size: 11px; font-weight: 800; min-width: 110px; color: hsl(var(--foreground)); }
.ab-export-row .ab-date { flex: 1; }
.ab-table-wrap { overflow-x: auto; background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; }
.ab-table { width: 100%; min-width: 980px; border-collapse: collapse; font-size: 11px; }
.ab-table th { background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); font-size: 10px; font-weight: 800; text-align: left; padding: 8px 10px; border-bottom: 1px solid hsl(var(--border)); }
.ab-table td { padding: 8px 10px; border-bottom: 1px solid hsl(var(--border)); color: hsl(var(--foreground)); }
.ab-table tbody tr:nth-child(even) { background: hsl(var(--muted) / 0.4); }
.ab-name { font-weight: 800; }
.ab-badge { display: inline-block; font-size: 10px; font-weight: 700; padding: 2px 7px; border-radius: 5px; background: hsl(var(--muted)); white-space: nowrap; }
.ab-fp { font-family: monospace; }
.ab-shift-pagi { background: hsl(var(--success) / 0.16); color: hsl(var(--success)); }
.ab-shift-malam { background: hsl(200 70% 50% / 0.16); color: hsl(200 90% 72%); }
.ab-shift-off { background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); }
.ab-shift-other { background: hsl(38 70% 50% / 0.16); color: hsl(38 90% 70%); }
.ab-setelan { font-size: 9px; font-weight: 700; color: hsl(var(--muted-foreground)); line-height: 1.2; }
.ab-status { display: inline-block; font-size: 10px; font-weight: 800; padding: 3px 10px; border-radius: 999px; white-space: nowrap; }
.ab-hadir { background: hsl(var(--success) / 0.14); color: hsl(var(--success)); }
.ab-setengah { background: hsl(var(--warning) / 0.16); color: hsl(var(--warning)); }
.ab-late { background: hsl(var(--destructive) / 0.16); color: hsl(var(--destructive)); }
.ab-belum { background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); }
.ab-empty { text-align: center; color: hsl(var(--muted-foreground)); padding: 22px 8px; }
</style>

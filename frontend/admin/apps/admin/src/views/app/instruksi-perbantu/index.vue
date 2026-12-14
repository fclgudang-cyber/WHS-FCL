<script lang="ts" setup>
/**
 * Instruksi Perbantu & Pengurangan.
 * Mirip Instruksi Lembur, tetapi mencatat karyawan yang dipinjamkan
 * (perbantuan) atau dikurangi jamnya (pengurangan) per divisi.
 * Hasil instruksi disinkronkan ke Laporan Kerja untuk semua divisi.
 */
import { computed, onMounted, reactive, ref, watch } from 'vue';

import { Page } from '@vben/common-ui';
import { LucidePlus, LucideRefreshCw, LucideTrash2 } from '@vben/icons';
import { useUserStore } from '@vben/stores';

import { Modal, message, notification } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclDelete, fclDeleteWhere, fclInsert, fclPatch, fclQuery } from '#/api/warehouse';

interface Karyawan {
  id: string;
  nama?: string | null;
  divisi?: string | null;
  jabatan?: string | null;
}
interface Roster {
  id: string;
  Bulan?: string;
  Nama?: string;
  Divisi?: string;
  Jabatan?: string;
  [key: string]: any;
}
type Tipe = 'Perbantuan' | 'Pengurangan';

interface Detail {
  key: string;
  nama: string;
  divisi: string;
  divisiTujuan: string;
  shift: string;
  jamKerja: number;
  tipe: Tipe;
  jam: number;
  totalJam: number;
  alasan: string;
  rosterId: string;
}

interface Agg {
  perbantuan: number;
  names: string[];
  jamPerbantuan: number;
  pengurangan: number;
  jamPengurangan: number;
}

const userStore = useUserStore();
const namaAkun = () => {
  const u: any = userStore.userInfo ?? {};
  return String(u.realname || u.nama || u.username || u.nickname || '').trim();
};

const masters = ref<any[]>([]);
const details = ref<any[]>([]);
const karyawanList = ref<Karyawan[]>([]);
const rosterList = ref<Roster[]>([]);
const loading = ref(true);
const search = ref('');

const modalOpen = ref(false);
const saving = ref(false);
const detailOpen = ref(false);
const detailRows = ref<any[]>([]);
const detailTitle = ref('');
const syncingAll = ref(false);

const form = reactive({
  tanggal: dayjs().format('YYYY-MM-DD'),
  judul: '',
  shiftLaporan: 'Pagi',
  divisiFilter: 'Semua Divisi',
  keterangan: '',
  terapkanKeLaporan: true,
});
const items = ref<Detail[]>([]);
const syncInfo = ref('');
const syncing = ref(false);

let seq = 0;
const newItem = (): Detail => ({
  key: `new-${++seq}`,
  nama: '',
  divisi: '',
  divisiTujuan: '',
  shift: '',
  jamKerja: 0,
  tipe: 'Perbantuan',
  jam: 0,
  totalJam: 0,
  alasan: '',
  rosterId: '',
});

// ── Alasan (dropdown, bisa ditambah dari UI) ─────────────────────────────────
const DEFAULT_ALASAN = [
  'Bersih',
  'Berangkat Modern Trade (MT)',
  'Perbantuan Inbound',
  'Perbantuan Consumable',
];
const alasanList = ref<string[]>([...DEFAULT_ALASAN]);
const alasanModalOpen = ref(false);
const alasanBaru = ref('');
const alasanTargetRow = ref<Detail | null>(null);

async function loadAlasan() {
  try {
    const rows = await fclQuery<any>('instruksiperbantualasan', {
      select: '*',
      order: 'createdAt.asc',
      limit: 500,
    });
    const unique = new Map<string, string>();
    rows.forEach((r) => {
      const name = String(r.alasan ?? '').trim();
      if (name) unique.set(name.toLowerCase(), name);
    });
    if (unique.size > 0) {
      alasanList.value = [...unique.values()];
    } else {
      await seedAlasan();
    }
  } catch {
    // Tabel belum dibuat / offline: pakai daftar default agar dropdown tetap jalan.
    alasanList.value = [...DEFAULT_ALASAN];
  }
}

async function seedAlasan() {
  try {
    await fclInsert(
      'instruksiperbantualasan',
      DEFAULT_ALASAN.map((alasan) => ({
        alasan,
        createdAt: dayjs().format('YYYY-MM-DDTHH:mm:ss'),
      })),
    );
  } catch {
    /* tetap pakai daftar default di memori */
  }
  alasanList.value = [...DEFAULT_ALASAN];
}

function onAlasanChange(row: Detail) {
  if (row.alasan !== '__add__') return;
  row.alasan = '';
  alasanTargetRow.value = row;
  alasanBaru.value = '';
  alasanModalOpen.value = true;
}

async function simpanAlasan() {
  const value = alasanBaru.value.trim();
  if (!value) {
    message.warning('Alasan wajib diisi');
    return;
  }
  const existing = alasanList.value.find(
    (a) => a.toLowerCase() === value.toLowerCase(),
  );
  const finalValue = existing ?? value;
  if (!existing) {
    try {
      await fclInsert('instruksiperbantualasan', [
        { alasan: value, createdAt: dayjs().format('YYYY-MM-DDTHH:mm:ss') },
      ]);
    } catch {
      /* tetap dipakai di sesi ini */
    }
    alasanList.value = [...alasanList.value, value];
  }
  if (alasanTargetRow.value) alasanTargetRow.value.alasan = finalValue;
  alasanModalOpen.value = false;
  alasanTargetRow.value = null;
}

const divisiOptions = computed(() =>
  [
    'Semua Divisi',
    ...new Set(
      karyawanList.value
        .map((k) => String(k.divisi ?? '').trim())
        .filter(Boolean),
    ),
  ].sort((a, b) =>
    a === 'Semua Divisi'
      ? -1
      : b === 'Semua Divisi'
        ? 1
        : a.localeCompare(b, 'id'),
  ),
);

// Pilihan divisi tujuan untuk dropdown (tanpa opsi "Semua Divisi").
const divisiTujuanOptions = computed(() =>
  [
    ...new Set(
      karyawanList.value
        .map((k) => String(k.divisi ?? '').trim())
        .filter(Boolean),
    ),
  ].sort((a, b) => a.localeCompare(b, 'id')),
);

const namaOptions = computed(() => {
  const d = form.divisiFilter;
  return [
    ...new Set(
      karyawanList.value
        .filter((k) => d === 'Semua Divisi' || String(k.divisi ?? '') === d)
        .map((k) => String(k.nama ?? '').trim())
        .filter(Boolean),
    ),
  ].sort((a, b) => a.localeCompare(b, 'id'));
});

function karyawanMap(): Map<string, Karyawan> {
  const m = new Map<string, Karyawan>();
  karyawanList.value.forEach((k) => {
    const n = String(k.nama ?? '').trim().toLowerCase();
    if (n) m.set(n, k);
  });
  return m;
}

function rosterMap(): Map<string, Roster> {
  const m = new Map<string, Roster>();
  const monthKey = dayjs(form.tanggal).isValid()
    ? dayjs(form.tanggal).format('YYYY-MM')
    : '';
  rosterList.value
    .filter((r) => String(r.Bulan ?? '') === monthKey)
    .forEach((r) => {
      const n = String(r.Nama ?? '').trim().toLowerCase();
      if (n) m.set(n, r);
    });
  return m;
}

function jamShiftDari(shift: string): number {
  const s = shift.toUpperCase();
  if (s.includes('SETENGAH') || s.includes('SPLIT')) return 4;
  if (s.includes('MALAM')) return 8;
  if (s.includes('PAGI')) return 8;
  return 0;
}

// Deteksi otomatis divisi (Karyawan) dan shift/jam (Jadwal Shift).
function isiOtomatis(row: Detail) {
  const k = karyawanMap().get(row.nama.trim().toLowerCase());
  row.divisi = k ? String(k.divisi ?? '').trim() : '';
  const r = rosterMap().get(row.nama.trim().toLowerCase());
  const dayKey = String(dayjs(form.tanggal).date());
  const shift = r ? String(r[dayKey] ?? '').trim() : '';
  row.rosterId = r?.id ?? '';
  row.shift = shift;
  row.jamKerja = jamShiftDari(shift);
  // Jam perbantuan/pengurangan mengikuti jam shift bila belum diisi.
  if (!row.jam) row.jam = row.jamKerja;
  row.totalJam = Number(row.jam || 0);
}

watch(
  () => items.value.map((i) => i.nama),
  () => items.value.forEach(isiOtomatis),
);
watch(
  () => [form.tanggal, form.divisiFilter],
  () => {
    items.value.forEach(isiOtomatis);
    updateSyncInfo();
  },
);

function updateSyncInfo() {
  const d = dayjs(form.tanggal);
  syncInfo.value = d.isValid()
    ? `Jadwal Shift ${d.format('YYYY-MM')} (tgl ${d.date()}) tersinkron`
    : 'Belum ada tanggal';
}

async function syncJadwal() {
  syncing.value = true;
  try {
    const [k, r] = await Promise.all([
      fclQuery<Karyawan>('karyawan', {
        select: '*',
        order: 'nama.asc',
        limit: 3000,
      }),
      fclQuery<Roster>('jadwalroster', { select: '*', limit: 10_000 }),
    ]);
    karyawanList.value = k;
    rosterList.value = r;
    items.value.forEach(isiOtomatis);
    updateSyncInfo();
    notification.success({
      message: 'Sinkronkan Jadwal Shift',
      description: 'Data Karyawan & roster berhasil dimuat',
    });
  } catch (err: any) {
    notification.error({
      message: 'Sinkronkan Jadwal Shift',
      description: err?.message || 'Gagal memuat data',
    });
  } finally {
    syncing.value = false;
  }
}

async function load() {
  loading.value = true;
  const [k, r, m, d] = await Promise.allSettled([
    fclQuery<Karyawan>('karyawan', {
      select: '*',
      order: 'nama.asc',
      limit: 3000,
    }),
    fclQuery<Roster>('jadwalroster', { select: '*', limit: 10_000 }),
    fclQuery<any>('instruksiperbantu', {
      select: '*',
      order: 'tanggal.desc',
      limit: 1000,
    }),
    fclQuery<any>('instruksiperbantudetail', { select: '*', limit: 5000 }),
  ]);
  if (k.status === 'fulfilled') karyawanList.value = k.value as Karyawan[];
  if (r.status === 'fulfilled') rosterList.value = r.value as Roster[];
  masters.value = m.status === 'fulfilled' ? (m.value as any[]) : [];
  details.value = d.status === 'fulfilled' ? (d.value as any[]) : [];

  const firstFailed = [k, r, m, d].find((x) => x.status === 'rejected');
  if (firstFailed && firstFailed.status === 'rejected') {
    const reason: any = firstFailed.reason;
    notification.error({
      message: 'Instruksi Perbantu',
      description:
        reason?.message ||
        'Gagal memuat data. Pastikan tabel instruksiperbantu sudah dibuat.',
    });
  }
  loading.value = false;
}
onMounted(() => {
  void load();
  void loadAlasan();
});

function bukaBaru() {
  form.tanggal = dayjs().format('YYYY-MM-DD');
  form.judul = '';
  form.shiftLaporan = 'Pagi';
  form.divisiFilter = 'Semua Divisi';
  form.keterangan = '';
  form.terapkanKeLaporan = true;
  items.value = [newItem(), newItem(), newItem()];
  updateSyncInfo();
  modalOpen.value = true;
}

const filteredMasters = computed(() => {
  const q = search.value.trim().toLowerCase();
  return q
    ? masters.value.filter((m) =>
        `${m.judul ?? ''} ${m.keterangan ?? ''}`.toLowerCase().includes(q),
      )
    : masters.value;
});

function masterDetails(id: unknown): any[] {
  return details.value.filter((d) => String(d.instruksiId) === String(id));
}
function countTipe(id: unknown, tipe: Tipe): number {
  return masterDetails(id).filter((d) => String(d.tipe) === tipe).length;
}
// Jam pengurangan divisi asal selalu mengikuti (sinkron dengan) jam perbantuan.
// Jadi bila perbantuan 4 jam, jam pengurangan divisi asal juga 4 jam.
function jamPenguranganAsal(jam: number): number {
  return jam;
}
// Jumlah pengurangan: tipe Pengurangan lama + divisi asal yang dipinjamkan ke divisi lain.
function countPengurangan(id: unknown): number {
  return masterDetails(id).filter((d) => {
    if (isPengurang(d)) return true;
    return originOnlyTokens(d).length > 0;
  }).length;
}
// Jam pengurangan per baris: divisi asal berkurang sesuai aturan jam di atas.
function penguranganJam(d: any): number {
  if (isPengurang(d)) {
    return Number(d.jamPengurangan ?? d.totalJam ?? 0);
  }
  if (originOnlyTokens(d).length) {
    return jamPenguranganAsal(detailJam(d));
  }
  return 0;
}

function lihatDetail(m: any) {
  detailTitle.value = `${m.judul || 'Instruksi'} — ${String(m.tanggal || '').slice(0, 10)}`;
  detailRows.value = masterDetails(m.id);
  detailOpen.value = true;
}

function hapusInstruksi(m: any) {
  Modal.confirm({
    title: 'Hapus instruksi?',
    content: `Hapus "${m.judul || 'instruksi'}" beserta detail karyawannya? Perbantuan & pengurangan pada Laporan Kerja tanggal ini akan dihitung ulang.`,
    okText: 'Hapus',
    okType: 'danger',
    async onOk() {
      const tanggal = String(m.tanggal ?? '').slice(0, 10);
      const affected = [
        ...new Set(
          masterDetails(m.id)
            .flatMap((d) => affectedDivisi(d))
            .filter(Boolean),
        ),
      ];
      await fclDeleteWhere('instruksiperbantudetail', [
        { col: 'instruksiId', value: String(m.id) },
      ]);
      await fclDelete('instruksiperbantu', m.id);
      notification.success({ message: 'Instruksi dihapus' });
      await load();
      if (tanggal) {
        try {
          await syncTanggal(tanggal, affected);
        } catch (err: any) {
          notification.error({
            message: 'Sinkron Laporan Kerja',
            description: err?.message || 'Gagal memperbarui laporan kerja',
          });
        }
      }
    },
  });
}

async function simpan() {
  if (!form.tanggal) {
    message.warning('Tanggal instruksi wajib diisi');
    return;
  }
  if (!form.judul.trim()) {
    message.warning('Judul / pekerjaan wajib diisi');
    return;
  }
  const valid = items.value.filter((i) => i.nama.trim());
  if (!valid.length) {
    message.warning('Pilih minimal satu nama karyawan');
    return;
  }
  // Divisi asal wajib diketahui agar perbantuan dan pengurangan
  // benar-benar tersinkron ke Laporan Kerja (divisi asal = pengurangan).
  if (valid.some((i) => !String(i.divisi ?? '').trim())) {
    message.warning(
      'Divisi asal karyawan belum terisi. Pastikan karyawan ada di master Karyawan lalu klik Sinkronkan Jadwal Shift.',
    );
    return;
  }
  // Divisi tujuan wajib untuk Perbantuan. Pengurangan tanpa divisi tujuan
  // otomatis memakai divisi asal karyawan.
  if (
    valid.some(
      (i) => i.tipe === 'Perbantuan' && !String(i.divisiTujuan ?? '').trim(),
    )
  ) {
    message.warning(
      'Pilih DIVISI TUJUAN untuk setiap karyawan perbantuan agar perbantuan & pengurangan tersinkron ke Laporan Kerja',
    );
    return;
  }
  saving.value = true;
  try {
    const tanggal = dayjs(form.tanggal).format('YYYY-MM-DD');
    const inserted = await fclInsert<any>('instruksiperbantu', [
      {
        tanggal,
        judul: form.judul.trim(),
        keterangan: form.keterangan,
        shiftLaporan: form.shiftLaporan,
        createdBy: namaAkun(),
        createdAt: dayjs().format('YYYY-MM-DDTHH:mm:ss'),
      },
    ]);
    const masterId = Array.isArray(inserted)
      ? inserted[0]?.id
      : (inserted as any)?.id;
    await fclInsert(
      'instruksiperbantudetail',
      valid.map((i) => ({
        instruksiId: masterId,
        nama: i.nama.trim(),
        divisi: i.divisi,
        // Pengurangan tanpa divisi tujuan = kurangi divisi asal.
        divisiTujuan:
          i.tipe === 'Pengurangan'
            ? i.divisiTujuan || i.divisi
            : i.divisiTujuan,
        tipe: i.tipe,
        shift: i.shift,
        alasan: i.alasan || '',
        jamKerja: String(i.jamKerja),
        jamPerbantuan: i.tipe === 'Perbantuan' ? String(i.jam) : '0',
        // Jam pengurangan disimpan sinkron dengan jam perbantuan (divisi asal).
        jamPengurangan: String(i.jam),
        totalJam: String(i.jam),
        createdAt: dayjs().format('YYYY-MM-DDTHH:mm:ss'),
      })),
    );

    notification.success({
      message: 'Instruksi perbantu disimpan',
      description: `${valid.length} karyawan tercatat`,
    });
    modalOpen.value = false;
    await load();

    if (form.terapkanKeLaporan) {
      try {
        const total = await syncTanggal(tanggal);
        notification.success({
          message: 'Sinkron Laporan Kerja',
          description: `${total} baris laporan diperbarui untuk tanggal ${tanggal}`,
        });
      } catch (err: any) {
        notification.error({
          message: 'Sinkron Laporan Kerja',
          description: err?.message || 'Gagal memperbarui laporan kerja',
        });
      }
    }
  } catch (err: any) {
    notification.error({
      message: 'Instruksi Perbantu',
      description: err?.message || 'Gagal menyimpan',
    });
  } finally {
    saving.value = false;
  }
}

// ── Sinkronisasi ke Laporan Kerja ────────────────────────────────────────────
function norm(v: unknown): string {
  return String(v ?? '').replace(/\s+/g, ' ').trim().toUpperCase();
}
// Kunci pembanding divisi: abaikan spasi & tanda baca sehingga
// "MARKET PLACE", "MARKET-PLACE", dan "MARKETPLACE" dianggap sama.
function divKey(v: unknown): string {
  return norm(v).replace(/[^A-Z0-9]/g, '');
}
// Pecah nilai divisi gabungan ("A / B, C") menjadi token unik.
function divisionTokens(v: unknown): string[] {
  return [
    ...new Set(
      String(v ?? '')
        .split(/[,/;|]+/)
        .map(norm)
        .filter(Boolean),
    ),
  ];
}
// Divisi tujuan = divisiTujuan, fallback ke divisi karyawan bila kosong.
function targetTokens(d: any): string[] {
  const t = divisionTokens(d.divisiTujuan);
  return t.length ? t : divisionTokens(d.divisi);
}
// Divisi asal karyawan (yang dipinjamkan).
function originTokens(d: any): string[] {
  return divisionTokens(d.divisi);
}
// Token divisi asal yang bukan bagian dari divisi tujuan.
// Hanya token ini yang dikurangi (pengurangan) di Laporan Kerja.
function originOnlyTokens(d: any): string[] {
  const targets = new Set(targetTokens(d).map(divKey));
  return originTokens(d).filter((t) => !targets.has(divKey(t)));
}
function isPengurang(d: any): boolean {
  return /pengurang/i.test(String(d.tipe));
}
function detailJam(d: any): number {
  return Number(d.jamPerbantuan ?? d.totalJam ?? 0);
}
// Divisi yang terdampak oleh satu detail instruksi: tujuan (ditambah) + asal (dikurangi).
function affectedDivisi(d: any): string[] {
  return [...new Set([...targetTokens(d), ...originOnlyTokens(d)])];
}

const emptyAgg = (): Agg => ({
  perbantuan: 0,
  names: [],
  jamPerbantuan: 0,
  pengurangan: 0,
  jamPengurangan: 0,
});

/**
 * Hitung perbantuan & pengurangan untuk satu baris Laporan Kerja.
 * Divisi pada laporan bisa gabungan ("GUDANG, DRIVER"), sehingga pencocokan
 * memakai token + kunci yang dinormalisasi (bukan perbandingan teks mentah).
 * Setiap detail dihitung paling banyak satu kali per baris.
 */
function aggForRow(list: any[], rowKeys: Set<string>): Agg | null {
  const perbantuan = list.filter(
    (d) => !isPengurang(d) && targetTokens(d).some((t) => rowKeys.has(divKey(t))),
  );
  const pengurangan = list.filter((d) => {
    if (isPengurang(d)) {
      return targetTokens(d).some((t) => rowKeys.has(divKey(t)));
    }
    return originOnlyTokens(d).some((t) => rowKeys.has(divKey(t)));
  });
  if (!perbantuan.length && !pengurangan.length) return null;
  return {
    perbantuan: perbantuan.length,
    names: perbantuan.map((d) => String(d.nama ?? '').trim()).filter(Boolean),
    jamPerbantuan: perbantuan.reduce((s, d) => s + detailJam(d), 0),
    pengurangan: pengurangan.length,
    jamPengurangan: pengurangan.reduce((s, d) => s + penguranganJam(d), 0),
  };
}

function recalcLaporan(row: any, agg: Agg | null): Record<string, any> {
  const tl = Number(row.totalTeamLeader ?? 0);
  const st = Number(row.totalStaff ?? 0);
  const ad = Number(row.totalAdmin ?? 0);
  const phl = Number(row.totalPHL ?? 0);
  const lembur = Number(row.jamLembur ?? 0);
  const jamPHL = Number(row.jamKerjaPHL ?? 0);
  const pb = Number(agg?.perbantuan ?? 0);
  const pg = Number(agg?.pengurangan ?? 0);
  const jpb = Number(agg?.jamPerbantuan ?? 0);
  const jpg = Number(agg?.jamPengurangan ?? 0);
  const jamNormal = (tl + st + ad) * 8;
  const totalJam = jamNormal + lembur + jpb + jamPHL - jpg;
  const totalOrang = Math.max(0, tl + st + ad + phl + pb - pg);
  return {
    perbantuan: String(pb),
    perbantuanNames: agg?.names.join(', ') ?? '',
    jamPerbantuan: String(jpb),
    pengurangan: String(pg),
    jamPengurangan: String(jpg),
    totalOrang: String(totalOrang),
    totalJamKerja: String(Math.round(totalJam * 10) / 10),
    totalKecukupanJamKerja: String(jamNormal),
    totalKesesuaian: String(Math.round((totalJam - jamNormal) * 10) / 10),
    autoHitung: 'Ya',
  };
}

/**
 * Hitung ulang perbantuan & pengurangan pada Laporan Kerja untuk satu tanggal.
 * `resetDivisions` dipakai saat instruksi dihapus agar divisi yang tidak lagi
 * punya instruksi dikembalikan ke nol.
 */
async function syncTanggal(
  tanggal: string,
  resetDivisions: string[] = [],
): Promise<number> {
  const date = dayjs(tanggal).format('YYYY-MM-DD');
  const ids = new Set(
    masters.value
      .filter((m) => String(m.tanggal ?? '').slice(0, 10) === date)
      .map((m) => String(m.id)),
  );
  const detailsForDate = details.value.filter((d) =>
    ids.has(String(d.instruksiId)),
  );
  const resetKeys = resetDivisions.map(divKey).filter(Boolean);

  const laporan = await fclQuery<any>('laporankerja', {
    select: '*',
    // ilike "YYYY-MM-DD%" agar baris dengan jam (ISO) juga ikut tertangkap.
    filters: [{ col: 'tanggal', op: 'ilike', value: `${date}%` }],
    limit: 1000,
  });

  const handled = new Set<string>();
  let changed = 0;

  for (const row of laporan) {
    const rowKeys = new Set(
      divisionTokens(row.divisi).map(divKey).filter(Boolean),
    );
    const agg = aggForRow(detailsForDate, rowKeys);
    const reset = [...resetKeys].some((k) => rowKeys.has(k));
    if (agg) {
      await fclPatch('laporankerja', row.id, recalcLaporan(row, agg));
      rowKeys.forEach((k) => handled.add(k));
      changed += 1;
    } else if (reset) {
      await fclPatch('laporankerja', row.id, recalcLaporan(row, null));
      changed += 1;
    }
  }

  // Divisi yang punya instruksi tetapi belum punya laporan → buat baris baru.
  const missing = new Map<string, { label: string; agg: Agg }>();
  const ensureMissing = (token: string): Agg => {
    const key = divKey(token);
    let entry = missing.get(key);
    if (!entry) {
      entry = { label: norm(token), agg: emptyAgg() };
      missing.set(key, entry);
    }
    return entry.agg;
  };
  for (const d of detailsForDate) {
    if (isPengurang(d)) {
      for (const t of targetTokens(d)) {
        if (handled.has(divKey(t))) continue;
        const agg = ensureMissing(t);
        agg.pengurangan += 1;
        agg.jamPengurangan += Number(d.jamPengurangan ?? d.totalJam ?? 0);
      }
      continue;
    }
    for (const t of targetTokens(d)) {
      if (handled.has(divKey(t))) continue;
      const agg = ensureMissing(t);
      agg.perbantuan += 1;
      agg.jamPerbantuan += detailJam(d);
      const nama = String(d.nama ?? '').trim();
      if (nama) agg.names.push(nama);
    }
    for (const t of originOnlyTokens(d)) {
      if (handled.has(divKey(t))) continue;
      const agg = ensureMissing(t);
      agg.pengurangan += 1;
      agg.jamPengurangan += jamPenguranganAsal(detailJam(d));
    }
  }

  for (const { label, agg } of missing.values()) {
    const totalJam = agg.jamPerbantuan - agg.jamPengurangan;
    await fclInsert('laporankerja', [
      {
        tanggal: date,
        divisi: label,
        perbantuan: String(agg.perbantuan),
        perbantuanNames: agg.names.join(', '),
        jamPerbantuan: String(agg.jamPerbantuan),
        pengurangan: String(agg.pengurangan),
        jamPengurangan: String(agg.jamPengurangan),
        totalOrang: String(Math.max(0, agg.perbantuan - agg.pengurangan)),
        totalJamKerja: String(Math.round(Math.max(0, totalJam) * 10) / 10),
        totalKecukupanJamKerja: '0',
        totalKesesuaian: String(Math.round(totalJam * 10) / 10),
        autoHitung: 'Ya',
        createdBy: namaAkun(),
        createdAt: dayjs().format('YYYY-MM-DDTHH:mm:ss'),
      },
    ]);
    changed += 1;
  }
  return changed;
}

async function sinkronMaster(m: any) {
  try {
    const total = await syncTanggal(String(m.tanggal ?? '').slice(0, 10));
    notification.success({
      message: 'Sinkron Laporan Kerja',
      description: `${total} baris laporan diperbarui`,
    });
  } catch (err: any) {
    notification.error({
      message: 'Sinkron Laporan Kerja',
      description: err?.message || 'Gagal memperbarui laporan kerja',
    });
  }
}

async function sinkronSemuaDivisi() {
  const dates = [
    ...new Set(
      masters.value
        .map((m) => String(m.tanggal ?? '').slice(0, 10))
        .filter(Boolean),
    ),
  ];
  if (!dates.length) {
    message.warning('Belum ada instruksi untuk disinkronkan');
    return;
  }
  syncingAll.value = true;
  let changed = 0;
  try {
    for (const d of dates) {
      changed += await syncTanggal(d);
    }
    notification.success({
      message: 'Sinkron Semua Divisi',
      description: `${dates.length} tanggal diproses, ${changed} baris laporan diperbarui`,
    });
  } catch (err: any) {
    notification.error({
      message: 'Sinkron Semua Divisi',
      description: err?.message || 'Gagal menyinkronkan laporan kerja',
    });
  } finally {
    syncingAll.value = false;
  }
}
</script>

<template>
  <Page auto-content-height>
    <div class="il-page">
      <div class="il-head">
        <div class="il-title">Instruksi Perbantu &amp; Pengurangan</div>
        <div class="il-tools">
          <input
            v-model="search"
            type="text"
            class="il-input"
            placeholder="Cari instruksi..."
          />
          <button
            class="il-btn il-btn-ghost"
            :disabled="syncingAll"
            @click="sinkronSemuaDivisi"
          >
            <LucideRefreshCw :size="13" />
            {{ syncingAll ? 'Sinkron...' : 'Sinkron Semua Divisi' }}
          </button>
          <button class="il-btn il-btn-primary" @click="bukaBaru">
            <LucidePlus :size="13" /> Instruksi Baru
          </button>
        </div>
      </div>

      <div class="il-card">
        <table class="il-table">
          <thead>
            <tr>
              <th>TANGGAL</th>
              <th>JUDUL INSTRUKSI</th>
              <th>KETERANGAN</th>
              <th>DIBUAT OLEH</th>
              <th>PERBANTUAN</th>
              <th>PENGURANGAN</th>
              <th>AKSI</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in filteredMasters" :key="m.id">
              <td>{{ String(m.tanggal || '').slice(0, 10) }}</td>
              <td><b>{{ m.judul || '-' }}</b></td>
              <td>{{ m.keterangan || '-' }}</td>
              <td>{{ m.createdBy || '-' }}</td>
              <td>{{ countTipe(m.id, 'Perbantuan') }} org</td>
              <td>{{ countPengurangan(m.id) }} org</td>
              <td>
                <button class="il-btn il-btn-ghost" @click="lihatDetail(m)">
                  Detail
                </button>
                <button
                  class="il-btn il-btn-ghost"
                  @click="sinkronMaster(m)"
                >
                  Sinkron
                </button>
                <button class="il-btn il-btn-red" @click="hapusInstruksi(m)">
                  Hapus
                </button>
              </td>
            </tr>
            <tr v-if="!filteredMasters.length">
              <td colspan="7" class="il-empty">
                {{ loading ? 'Memuat...' : 'Belum ada instruksi perbantu.' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal: tambah instruksi -->
    <a-modal
      v-model:open="modalOpen"
      title="Tambah Instruksi Perbantu & Pengurangan"
      width="1080px"
      :confirm-loading="saving"
      ok-text="Simpan Instruksi"
      cancel-text="Batal"
      @ok="simpan"
    >
      <div class="il-form">
        <div class="il-note">
          Tipe instruksi: <b>Perbantuan</b> (karyawan dari <b>divisi asal</b>
          dipinjamkan ke <b>divisi tujuan</b>; divisi tujuan bertambah orang &amp;
          jam, divisi asal otomatis dikurangi <b>1 orang</b> dengan jam yang
          sama) atau <b>Pengurangan</b> (jam divisi tujuan dikurangi; bila divisi
          tujuan dikosongkan, dipakai divisi asal). Kolom <b>ALASAN</b> di ujung
          baris bisa dipilih dari daftar atau ditambah sendiri.
          Shift &amp; jam shift per baris <b>TERKUNCI</b> 🔒 dari Jadwal Shift.
          Saat disimpan, perubahan otomatis disinkronkan ke Laporan Kerja untuk
          <b>semua divisi</b> pada tanggal ini.
        </div>

        <div class="il-grid4">
          <label class="il-f">
            <span>TANGGAL INSTRUKSI *</span>
            <input v-model="form.tanggal" type="date" class="il-input" />
          </label>
          <label class="il-f">
            <span class="il-merah">JUDUL / PEKERJAAN * (WAJIB)</span>
            <input
              v-model="form.judul"
              class="il-input"
              placeholder="Contoh: Bantu packing divisi marketplace"
            />
          </label>
          <label class="il-f">
            <span>SHIFT LAPORAN (PAGI / MALAM)</span>
            <select v-model="form.shiftLaporan" class="il-input">
              <option>Pagi</option>
              <option>Malam</option>
            </select>
            <small>
              Laporan memakai shift {{ form.shiftLaporan }} — kolom Shift baris
              terkunci ikuti Jadwal Shift karyawan.
            </small>
          </label>
          <label class="il-f">
            <span>FILTER DIVISI</span>
            <select v-model="form.divisiFilter" class="il-input">
              <option v-for="d in divisiOptions" :key="d" :value="d">
                {{ d }}
              </option>
            </select>
          </label>
        </div>

        <label class="il-f">
          <span>KETERANGAN</span>
          <input
            v-model="form.keterangan"
            class="il-input"
            placeholder="Catatan tambahan (opsional)"
          />
        </label>

        <div class="il-syncbar">
          <span>✓ {{ syncInfo }}</span>
          <button
            type="button"
            class="il-btn il-btn-ghost"
            :disabled="syncing"
            @click="syncJadwal"
          >
            <LucideRefreshCw :size="13" />
            {{ syncing ? 'Sinkron...' : 'Sinkronkan Jadwal Shift' }}
          </button>
        </div>

        <div class="il-detail-table">
          <div class="il-detail-head">
            <span>NAMA KARYAWAN *</span>
            <span>DIVISI</span>
            <span>DIVISI TUJUAN</span>
            <span>SHIFT 🔒</span>
            <span>JAM SHIFT 🔒</span>
            <span>TIPE</span>
            <span>JAM *</span>
            <span>ALASAN</span>
            <span></span>
          </div>
          <div
            v-for="(row, i) in items"
            :key="row.key"
            class="il-detail-row"
          >
            <select v-model="row.nama" class="il-input">
              <option value="">Ketik nama...</option>
              <option v-for="n in namaOptions" :key="n" :value="n">
                {{ n }}
              </option>
            </select>
            <span class="il-readonly">{{ row.divisi || '-' }}</span>
            <select v-model="row.divisiTujuan" class="il-input">
              <option value="">Pilih divisi tujuan...</option>
              <option v-for="d in divisiTujuanOptions" :key="d" :value="d">
                {{ d }}
              </option>
            </select>
            <span class="il-readonly">
              {{ row.shift || '— belum simpan' }}
            </span>
            <span class="il-readonly">
              {{ row.jamKerja ? `${row.jamKerja} jam` : 'Auto' }}
            </span>
            <select v-model="row.tipe" class="il-input">
              <option value="Perbantuan">Perbantuan</option>
              <option value="Pengurangan">Pengurangan</option>
            </select>
            <input
              v-model.number="row.jam"
              type="number"
              min="0"
              class="il-input"
              @input="row.totalJam = Number(row.jam || 0)"
            />
            <select
              v-model="row.alasan"
              class="il-input"
              @change="onAlasanChange(row)"
            >
              <option value="">Pilih alasan...</option>
              <option v-for="a in alasanList" :key="a" :value="a">
                {{ a }}
              </option>
              <option value="__add__">+ Tambah alasan...</option>
            </select>
            <button
              type="button"
              class="il-del"
              @click="items.splice(i, 1)"
            >
              <LucideTrash2 :size="13" />
            </button>
          </div>
        </div>

        <div class="il-detail-actions">
          <button
            type="button"
            class="il-btn il-btn-ghost"
            @click="items.push(newItem())"
          >
            <LucidePlus :size="13" /> Tambah Baris
          </button>
          <label class="il-check">
            <input v-model="form.terapkanKeLaporan" type="checkbox" />
            TERAPKAN PERBANTUAN &amp; PENGURANGAN KE LAPORAN KERJA (SEMUA
            DIVISI)
          </label>
        </div>
      </div>
    </a-modal>

    <!-- Modal: tambah alasan -->
    <a-modal
      v-model:open="alasanModalOpen"
      title="Tambah Alasan"
      ok-text="Tambah"
      cancel-text="Batal"
      @ok="simpanAlasan"
    >
      <div class="il-alasan-form">
        <input
          v-model="alasanBaru"
          class="il-input"
          placeholder="Contoh: Perbantuan Consumable"
          @keyup.enter="simpanAlasan"
        />
        <small>
          Alasan ini langsung dipakai di dropdown baris yang sedang diisi dan
          tersimpan untuk semua pengguna.
        </small>
      </div>
    </a-modal>

    <!-- Modal: detail instruksi -->
    <a-modal
      v-model:open="detailOpen"
      :title="detailTitle"
      :footer="null"
      width="900px"
    >
      <table class="il-table">
        <thead>
          <tr>
            <th>NAMA</th>
            <th>DIVISI</th>
            <th>DIVISI TUJUAN</th>
            <th>SHIFT</th>
            <th>JAM KERJA</th>
            <th>TIPE</th>
            <th>ALASAN</th>
            <th>JAM PERBANTUAN</th>
            <th>JAM PENGURANGAN</th>
            <th>TOTAL</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="d in detailRows" :key="d.id">
            <td>{{ d.nama }}</td>
            <td>{{ d.divisi || '-' }}</td>
            <td>{{ d.divisiTujuan || '-' }}</td>
            <td>{{ d.shift || '-' }}</td>
            <td>{{ d.jamKerja }}</td>
            <td>{{ d.tipe || '-' }}</td>
            <td>{{ d.alasan || '-' }}</td>
            <td>{{ d.jamPerbantuan }}</td>
            <td>{{ penguranganJam(d) }}</td>
            <td>{{ d.totalJam }}</td>
          </tr>
          <tr v-if="!detailRows.length">
            <td colspan="10" class="il-empty">Tidak ada detail.</td>
          </tr>
        </tbody>
      </table>
    </a-modal>
  </Page>
</template>

<style scoped>
.il-page { display: flex; flex-direction: column; gap: 12px; }
.il-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.il-title { font-size: 16px; font-weight: 800; }
.il-tools { display: flex; gap: 8px; flex-wrap: wrap; }
.il-input { width: 100%; height: 34px; padding: 0 9px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; }
select.il-input { padding-right: 4px; }
.il-btn { display: inline-flex; align-items: center; gap: 5px; border: 0; border-radius: 6px; padding: 7px 12px; font-size: 11px; font-weight: 800; cursor: pointer; color: #fff; }
.il-btn-primary { background: #f59e0b; }
.il-btn-ghost { background: hsl(var(--muted)); color: hsl(var(--foreground)); border: 1px solid hsl(var(--border)); }
.il-btn-red { background: #dc2626; }
.il-card { border: 1px solid hsl(var(--border)); border-radius: 8px; overflow: hidden; }
.il-table { width: 100%; border-collapse: collapse; font-size: 12px; }
.il-table th { background: hsl(var(--muted)); text-align: left; padding: 9px 10px; font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.il-table td { padding: 9px 10px; border-top: 1px solid hsl(var(--border)); }
.il-table td:last-child { white-space: nowrap; }
.il-empty { text-align: center; color: hsl(var(--muted-foreground)); padding: 24px; }
.il-form { display: flex; flex-direction: column; gap: 12px; }
.il-note { padding: 10px 12px; border: 1px solid hsl(var(--border)); border-radius: 6px; background: hsl(var(--muted)); font-size: 10px; line-height: 1.5; color: hsl(var(--muted-foreground)); }
.il-grid4 { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.il-f { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
.il-f > span { font-size: 10px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.il-f small { font-size: 9px; color: hsl(var(--muted-foreground)); line-height: 1.3; }
.il-merah { color: #dc2626 !important; }
.il-syncbar { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 8px 10px; border: 1px solid hsl(var(--border)); border-radius: 6px; font-size: 11px; }
.il-detail-table { border: 1px solid hsl(var(--border)); border-radius: 8px; overflow: hidden; }
.il-detail-head, .il-detail-row { display: grid; grid-template-columns: 1.4fr 1fr 1.2fr 0.9fr 0.8fr 1fr 0.7fr 1.2fr 34px; gap: 7px; align-items: center; padding: 8px; }
.il-detail-head { background: hsl(var(--muted)); font-size: 9px; font-weight: 800; color: hsl(var(--muted-foreground)); }
.il-detail-row { border-top: 1px solid hsl(var(--border)); }
.il-readonly { font-size: 11px; padding: 7px 4px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.il-del { display: inline-flex; align-items: center; justify-content: center; width: 26px; height: 26px; border: 0; border-radius: 5px; background: #dc2626; color: #fff; cursor: pointer; }
.il-detail-actions { display: flex; align-items: center; gap: 16px; flex-wrap: wrap; }
.il-check { display: inline-flex; align-items: center; gap: 6px; font-size: 10px; font-weight: 700; }
.il-alasan-form { display: flex; flex-direction: column; gap: 6px; }
.il-alasan-form small { font-size: 10px; color: hsl(var(--muted-foreground)); }
@media (max-width: 1200px) { .il-grid4 { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>

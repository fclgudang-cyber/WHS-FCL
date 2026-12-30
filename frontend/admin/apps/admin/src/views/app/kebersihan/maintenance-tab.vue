<script lang="ts" setup>
/** Tab Maintenance: tiket perbaikan, jadwal preventif, dan ceklist mingguan. */
import { computed, reactive, ref, watch } from 'vue';

import {
  LucideCheck,
  LucideDownload,
  LucideFilePenLine,
  LucidePlus,
  LucideRefreshCw,
  LucideSend,
  LucideTrash2,
} from '@vben/icons';

import { message } from 'ant-design-vue';
import dayjs from 'dayjs';

import { formatRp } from '#/api/warehouse';

import {
  activeWarehouses,
  areasByWh,
  asetsByWhArea,
  assignTicket,
  badgeClass,
  canWorkTicket,
  completePreventif,
  confirmDelete,
  defaultChecklistItems,
  deletePreventif,
  deleteTicket,
  fmtDateTime,
  fmtTgl,
  isAdmin,
  isOverdue,
  isSupervisor,
  JADWAL_LIST,
  nextPreventifDate,
  preventifDue,
  preventifs,
  PRIORITAS_LIST,
  reportItems,
  reports,
  saveNewTicket,
  savePreventif,
  startTicket,
  STATUS_TIKET,
  submitTicketWork,
  teknisiOptions,
  tiketLogs,
  tiketSebelum,
  tiketSesudah,
  tickets,
  toNum,
  todayStr,
  verifyTicket,
  warehouses,
  type PreventifRow,
  type ReportRow,
  type TiketRow,
} from './kebersihan-core';
import PhotoPicker from './photo-picker.vue';
import {
  openReportDetail,
  openReportForm,
  previewReportPdf,
} from './report-ui';
import { pendingMaintSub, pendingTicketId } from './kebersihan-core';

const maintSubTab = ref<'ceklist' | 'preventif' | 'tiket'>('tiket');

watch([pendingTicketId, tickets], () => {
  if (!pendingTicketId.value) return;
  const found = tickets.value.find((t) => String(t.id) === String(pendingTicketId.value));
  if (found) {
    maintSubTab.value = 'tiket';
    openTiketDetail(found);
    pendingTicketId.value = '';
  }
});
watch(pendingMaintSub, (sub) => {
  if (!sub) return;
  if (sub === 'tiket' || sub === 'preventif' || sub === 'ceklist') {
    maintSubTab.value = sub;
  }
  pendingMaintSub.value = '';
});

// ── Tiket list & filter ───────────────────────────────────────────────────────
const tiketSearch = ref('');
const tiketStatus = ref('');
const tiketPrio = ref('');
const tiketWh = ref('');

const filteredTickets = computed<TiketRow[]>(() => {
  const q = tiketSearch.value.trim().toLowerCase();
  return tickets.value
    .filter((t) => {
      if (tiketStatus.value && String(t.status || '') !== tiketStatus.value) return false;
      if (tiketPrio.value && String(t.prioritas || '') !== tiketPrio.value) return false;
      if (tiketWh.value && String(t.warehouseId || '') !== String(tiketWh.value)) return false;
      if (q) {
        const hay = [t.nomor, t.judul, t.deskripsi, t.pelapor, t.teknisi, t.areaNama, t.asetNama]
          .map((v) => String(v || '').toLowerCase())
          .join(' ');
        if (!hay.includes(q)) return false;
      }
      return true;
    })
    .sort((a, b) =>
      `${String(b.tanggal || '')} ${String(b.jam || '')} ${String(b.id || '').padStart(10, '0')}`.localeCompare(
        `${String(a.tanggal || '')} ${String(a.jam || '')} ${String(a.id || '').padStart(10, '0')}`,
      ),
    );
});

// ── Form tiket baru ───────────────────────────────────────────────────────────
const tiketModalOpen = ref(false);
const tiketSaving = ref(false);
const tiketForm = reactive<Record<string, any>>({
  judul: '',
  deskripsi: '',
  warehouseId: '',
  areaId: '',
  asetId: '',
  prioritas: 'Sedang',
  target: '',
  jenis: 'Perbaikan',
  jadwal: 'Mingguan',
  fotoSebelum: [],
});

const tiketAreaOptions = computed(() => areasByWh(tiketForm.warehouseId));
const tiketAsetOptions = computed(() => asetsByWhArea(tiketForm.warehouseId, tiketForm.areaId));

function openTiketForm(prefill?: Record<string, any>) {
  Object.assign(tiketForm, {
    judul: '',
    deskripsi: '',
    warehouseId: '',
    areaId: '',
    asetId: '',
    prioritas: 'Sedang',
    target: dayjs().add(3, 'day').format('YYYY-MM-DD'),
    jenis: 'Perbaikan',
    jadwal: 'Mingguan',
    fotoSebelum: [] as string[],
  });
  if (prefill) {
    for (const [k, v] of Object.entries(prefill)) {
      if (v !== undefined && v !== null && k in tiketForm) {
        (tiketForm as any)[k] = k === 'fotoSebelum' ? [...(v as string[])] : String(v);
      }
    }
  }
  tiketModalOpen.value = true;
}

function onTiketWhChange() {
  tiketForm.areaId = '';
  tiketForm.asetId = '';
}
function onTiketAreaChange() {
  tiketForm.asetId = '';
}

async function submitNewTiket() {
  tiketSaving.value = true;
  try {
    const created = await saveNewTicket(tiketForm);
    tiketModalOpen.value = false;
    maintSubTab.value = 'tiket';
    message.success(`Tiket ${created.nomor || ''} berhasil dilaporkan`);
    openTiketDetail(created);
  } catch (err: any) {
    message.warning(err?.message || 'Gagal melaporkan tiket');
  } finally {
    tiketSaving.value = false;
  }
}

// ── Detail tiket ──────────────────────────────────────────────────────────────
const tiketDetailOpen = ref(false);
const tiketDetailId = ref('');
const tiketDetail = computed<TiketRow | null>(
  () => tickets.value.find((t) => String(t.id) === String(tiketDetailId.value)) || null,
);
const detailLogs = computed(() =>
  tiketLogs.value
    .filter((l) => String(l.tiketId) === String(tiketDetailId.value))
    .slice()
    .sort((a, b) => Number(a.id || 0) - Number(b.id || 0)),
);
const tiketEdit = reactive<Record<string, any>>({
  teknisi: '',
  prioritas: 'Sedang',
  target: '',
  tindakan: '',
  sukuCadang: '',
  biaya: '',
  fotoSesudah: [],
  catatanVerifikasi: '',
});

function syncTiketEdit(t: TiketRow) {
  Object.assign(tiketEdit, {
    teknisi: String(t.teknisi || ''),
    prioritas: String(t.prioritas || 'Sedang'),
    target: String(t.target || ''),
    tindakan: String(t.tindakan || ''),
    sukuCadang: String(t.sukuCadang || ''),
    biaya: String(t.biaya ?? ''),
    fotoSesudah: tiketSesudah(t),
    catatanVerifikasi: String(t.catatanVerifikasi || ''),
  });
}

function openTiketDetail(t: TiketRow) {
  tiketDetailId.value = String(t.id);
  syncTiketEdit(t);
  tiketDetailOpen.value = true;
}

function refreshTiketDetail() {
  const found = tickets.value.find((t) => String(t.id) === String(tiketDetailId.value));
  if (found) syncTiketEdit(found);
}

async function handleAssign() {
  const t = tiketDetail.value;
  if (!t) return;
  tiketSaving.value = true;
  try {
    await assignTicket(t, tiketEdit);
    refreshTiketDetail();
    message.success('Penugasan tiket disimpan');
  } catch (err: any) {
    message.warning(err?.message || 'Gagal menugaskan tiket');
  } finally {
    tiketSaving.value = false;
  }
}

async function handleStart() {
  const t = tiketDetail.value;
  if (!t) return;
  tiketSaving.value = true;
  try {
    await startTicket(t);
    refreshTiketDetail();
    message.success('Tiket mulai dikerjakan');
  } catch (err: any) {
    message.warning(err?.message || 'Gagal memulai tiket');
  } finally {
    tiketSaving.value = false;
  }
}

async function handleSubmitWork() {
  const t = tiketDetail.value;
  if (!t) return;
  tiketSaving.value = true;
  try {
    await submitTicketWork(t, tiketEdit);
    refreshTiketDetail();
    message.success('Tiket dikirim untuk verifikasi');
  } catch (err: any) {
    message.warning(err?.message || 'Gagal mengirim pekerjaan');
  } finally {
    tiketSaving.value = false;
  }
}

async function handleVerify(approve: boolean) {
  const t = tiketDetail.value;
  if (!t) return;
  tiketSaving.value = true;
  try {
    await verifyTicket(t, approve, tiketEdit.catatanVerifikasi);
    refreshTiketDetail();
    message.success(approve ? 'Tiket diselesaikan' : 'Tiket ditolak dan kembali ke Dikerjakan');
  } catch (err: any) {
    message.warning(err?.message || 'Gagal memverifikasi tiket');
  } finally {
    tiketSaving.value = false;
  }
}

function handleDeleteTiket(t: TiketRow) {
  confirmDelete('Hapus tiket?', `Tiket ${t.nomor || ''} akan dihapus permanen.`, async () => {
    tiketDetailOpen.value = false;
    await deleteTicket(t);
  });
}

// ── Preventif ─────────────────────────────────────────────────────────────────
const prevModalOpen = ref(false);
const prevSaving = ref(false);
const prevForm = reactive<Record<string, any>>({
  id: '',
  nama: '',
  warehouseId: '',
  areaId: '',
  asetId: '',
  jadwal: 'Mingguan',
  tanggalMulai: todayStr(),
  tanggalBerikutnya: '',
  teknisi: '',
  keterangan: '',
  aktif: '1',
});
const prevAreaOptions = computed(() => areasByWh(prevForm.warehouseId));
const prevAsetOptions = computed(() => asetsByWhArea(prevForm.warehouseId, prevForm.areaId));

const sortedPreventifs = computed<PreventifRow[]>(() =>
  [...preventifs.value].sort((a, b) => {
    const da = preventifDue(a) ? 0 : 1;
    const db = preventifDue(b) ? 0 : 1;
    if (da !== db) return da - db;
    return String(a.tanggalBerikutnya || '').localeCompare(String(b.tanggalBerikutnya || ''));
  }),
);

function recalcPrevNext() {
  prevForm.tanggalBerikutnya = nextPreventifDate(prevForm.tanggalMulai || todayStr(), prevForm.jadwal);
}

function openPrevForm(row?: PreventifRow) {
  Object.assign(prevForm, {
    id: '',
    nama: '',
    warehouseId: '',
    areaId: '',
    asetId: '',
    jadwal: 'Mingguan',
    tanggalMulai: todayStr(),
    tanggalBerikutnya: '',
    teknisi: '',
    keterangan: '',
    aktif: '1',
  });
  if (row) {
    Object.assign(prevForm, {
      id: String(row.id),
      nama: row.nama || '',
      warehouseId: String(row.warehouseId || ''),
      areaId: String(row.areaId || ''),
      asetId: String(row.asetId || ''),
      jadwal: row.jadwal || 'Mingguan',
      tanggalMulai: row.tanggalMulai || todayStr(),
      tanggalBerikutnya: row.tanggalBerikutnya || '',
      teknisi: row.teknisi || '',
      keterangan: row.keterangan || '',
      aktif: String(row.aktif ?? '1'),
    });
  } else {
    recalcPrevNext();
  }
  prevModalOpen.value = true;
}

function onPrevWhChange() {
  prevForm.areaId = '';
  prevForm.asetId = '';
}
function onPrevAreaChange() {
  prevForm.asetId = '';
}

async function submitPrev() {
  prevSaving.value = true;
  try {
    await savePreventif(prevForm);
    prevModalOpen.value = false;
    message.success('Jadwal preventif disimpan');
  } catch (err: any) {
    message.warning(err?.message || 'Gagal menyimpan jadwal preventif');
  } finally {
    prevSaving.value = false;
  }
}

function buatTiketPreventif(p: PreventifRow) {
  openTiketForm({
    judul: `Preventif: ${p.nama || ''}`,
    deskripsi: `${p.keterangan || 'Pemeriksaan preventif rutin'}\nJadwal: ${p.jadwal || '-'} · Jatuh tempo ${fmtTgl(p.tanggalBerikutnya)}`,
    warehouseId: String(p.warehouseId || ''),
    areaId: String(p.areaId || ''),
    asetId: String(p.asetId || ''),
    jenis: 'Preventif',
    jadwal: String(p.jadwal || 'Mingguan'),
    prioritas: 'Sedang',
    target: String(p.tanggalBerikutnya || ''),
  });
}

async function handleCompletePreventif(p: PreventifRow) {
  const next = nextPreventifDate(p.tanggalBerikutnya || todayStr(), p.jadwal);
  await completePreventif(p);
  message.success(`Preventif selesai. Jadwal berikutnya: ${fmtTgl(next)}`);
}

function handleDeletePreventif(p: PreventifRow) {
  confirmDelete('Hapus jadwal preventif?', `Jadwal "${p.nama || ''}" akan dihapus.`, async () => {
    await deletePreventif(p);
  });
}

// ── Ceklist maintenance mingguan ──────────────────────────────────────────────
const maintenanceReports = computed<ReportRow[]>(() =>
  reports.value
    .filter((r) => String(r.jenis) === 'Maintenance')
    .slice()
    .sort((a, b) =>
      `${String(b.tanggal || '')} ${String(b.jam || '')}`.localeCompare(
        `${String(a.tanggal || '')} ${String(a.jam || '')}`,
      ),
    ),
);
const maintenanceItemNames = computed(() =>
  defaultChecklistItems('Maintenance').map((i) => i.nama),
);

function canEditReport(r: ReportRow): boolean {
  if (isAdmin.value) return true;
  return r.status === 'Draft' || r.status === 'Perlu Perbaikan';
}

function notOkCount(r: ReportRow): number {
  return reportItems(r).filter((e) => e.status === 'Tidak OK').length;
}
</script>

<template>
  <div class="kb-tab-body">
    <div class="kb-subtabs">
      <button type="button" :class="{ active: maintSubTab === 'tiket' }" @click="maintSubTab = 'tiket'">
        Tiket Perbaikan ({{ tickets.length }})
      </button>
      <button type="button" :class="{ active: maintSubTab === 'preventif' }" @click="maintSubTab = 'preventif'">
        Preventif ({{ preventifs.length }})
      </button>
      <button type="button" :class="{ active: maintSubTab === 'ceklist' }" @click="maintSubTab = 'ceklist'">
        Ceklist Mingguan
      </button>
    </div>

    <!-- ── Tiket ─────────────────────────────────────────────────────────── -->
    <template v-if="maintSubTab === 'tiket'">
      <div class="kb-toolbar">
        <div>
          <div class="kb-toolbar-title">Maintenance Tiket</div>
          <div class="kb-muted">Alur: Dilaporkan → Ditugaskan → Dikerjakan → Menunggu Verifikasi → Selesai</div>
        </div>
        <div class="kb-toolbar-actions">
          <button type="button" class="kb-btn kb-btn-primary" @click="openTiketForm()">
            <LucidePlus :size="15" /> Lapor Kerusakan
          </button>
        </div>
      </div>

      <div class="kb-filter-bar">
        <div class="kb-field kb-field-inline kb-grow">
          <label>Cari</label>
          <input v-model="tiketSearch" class="kb-input" placeholder="Cari nomor, judul, pelapor, teknisi..." />
        </div>
        <div class="kb-field kb-field-inline">
          <label>Status</label>
          <select v-model="tiketStatus" class="kb-input">
            <option value="">Semua Status</option>
            <option v-for="s in STATUS_TIKET" :key="s" :value="s">{{ s }}</option>
          </select>
        </div>
        <div class="kb-field kb-field-inline">
          <label>Prioritas</label>
          <select v-model="tiketPrio" class="kb-input">
            <option value="">Semua Prioritas</option>
            <option v-for="p in PRIORITAS_LIST" :key="p" :value="p">{{ p }}</option>
          </select>
        </div>
        <div class="kb-field kb-field-inline">
          <label>Warehouse</label>
          <select v-model="tiketWh" class="kb-input">
            <option value="">Semua Warehouse</option>
            <option v-for="w in warehouses" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
          </select>
        </div>
      </div>

      <div v-if="!filteredTickets.length" class="kb-empty-box">
        <p>Belum ada tiket maintenance pada filter ini.</p>
        <button type="button" class="kb-btn kb-btn-primary" @click="openTiketForm()">
          <LucidePlus :size="14" /> Lapor Kerusakan
        </button>
      </div>

      <div v-else class="kb-card-grid">
        <div v-for="t in filteredTickets" :key="t.id" class="kb-item-card">
          <div class="kb-item-head">
            <div>
              <div class="kb-item-title">{{ t.nomor || '-' }}</div>
              <div class="kb-ticket-title">{{ t.judul || '-' }}</div>
            </div>
            <span class="kb-badge" :class="badgeClass(t.status)">{{ t.status }}</span>
          </div>
          <div class="kb-item-meta">
            <span class="kb-badge" :class="badgeClass(t.prioritas)">{{ t.prioritas || 'Sedang' }}</span>
            <span class="kb-badge indigo">{{ t.jenis || 'Perbaikan' }}</span>
            <span v-if="isOverdue(t)" class="kb-badge red">Lewat Target</span>
          </div>
          <div class="kb-item-meta">
            <span>{{ t.warehouseNama || '-' }}</span>
            <span>· {{ t.areaNama || '-' }}</span>
            <span v-if="t.asetNama">· {{ t.asetNama }}</span>
          </div>
          <div class="kb-item-meta">
            <span>Pelapor: <b>{{ t.pelapor || '-' }}</b></span>
            <span>Teknisi: <b>{{ t.teknisi || 'Belum ditugaskan' }}</b></span>
          </div>
          <div class="kb-item-meta">
            <span>Target: {{ fmtTgl(t.target) }}</span>
            <span v-if="toNum(t.biaya) > 0">Biaya: {{ formatRp(toNum(t.biaya)) }}</span>
          </div>
          <div class="kb-card-actions">
            <button type="button" class="kb-btn kb-btn-sm kb-btn-primary" @click="openTiketDetail(t)">Detail & Aksi</button>
            <button v-if="isAdmin" type="button" class="kb-btn kb-btn-sm kb-btn-danger" @click="handleDeleteTiket(t)">
              <LucideTrash2 :size="13" />
            </button>
          </div>
        </div>
      </div>
    </template>

    <!-- ── Preventif ─────────────────────────────────────────────────────── -->
    <template v-else-if="maintSubTab === 'preventif'">
      <div class="kb-toolbar">
        <div>
          <div class="kb-toolbar-title">Jadwal Preventif</div>
          <div class="kb-muted">Pemeriksaan rutin harian, mingguan, dan bulanan dengan pengingat jatuh tempo.</div>
        </div>
        <div class="kb-toolbar-actions">
          <button type="button" class="kb-btn kb-btn-primary" @click="openPrevForm()">
            <LucidePlus :size="15" /> Tambah Jadwal
          </button>
        </div>
      </div>

      <div v-if="!sortedPreventifs.length" class="kb-empty-box">
        <p>Belum ada jadwal preventif.</p>
      </div>
      <div v-else class="kb-card-grid">
        <div v-for="p in sortedPreventifs" :key="p.id" class="kb-item-card">
          <div class="kb-item-head">
            <div>
              <div class="kb-item-title">{{ p.nama || '-' }}</div>
              <div class="kb-muted">{{ p.warehouseNama || '-' }} · {{ p.areaNama || '-' }}<template v-if="p.asetNama"> · {{ p.asetNama }}</template></div>
            </div>
            <span class="kb-badge" :class="preventifDue(p) ? 'red' : 'green'">
              {{ String(p.aktif ?? '1') === '0' ? 'Nonaktif' : preventifDue(p) ? 'Jatuh Tempo / Segera' : 'Aktif' }}
            </span>
          </div>
          <div class="kb-item-meta">
            <span class="kb-badge indigo">{{ p.jadwal || 'Mingguan' }}</span>
            <span>Berikutnya: <b>{{ fmtTgl(p.tanggalBerikutnya) }}</b></span>
            <span>Teknisi: <b>{{ p.teknisi || '-' }}</b></span>
          </div>
          <div v-if="p.keterangan" class="kb-detail-note">{{ p.keterangan }}</div>
          <div class="kb-card-actions">
            <button type="button" class="kb-btn kb-btn-sm kb-btn-primary" @click="buatTiketPreventif(p)">
              <LucidePlus :size="13" /> Buat Tiket
            </button>
            <button type="button" class="kb-btn kb-btn-sm kb-btn-success" @click="handleCompletePreventif(p)">
              <LucideCheck :size="13" /> Selesai & Jadwalkan Berikutnya
            </button>
            <button type="button" class="kb-btn kb-btn-sm" @click="openPrevForm(p)">
              <LucideFilePenLine :size="13" /> Edit
            </button>
            <button v-if="isAdmin" type="button" class="kb-btn kb-btn-sm kb-btn-danger" @click="handleDeletePreventif(p)">
              <LucideTrash2 :size="13" />
            </button>
          </div>
        </div>
      </div>
    </template>

    <!-- ── Ceklist mingguan ──────────────────────────────────────────────── -->
    <template v-else>
      <div class="kb-toolbar">
        <div>
          <div class="kb-toolbar-title">Ceklist Maintenance Mingguan</div>
          <div class="kb-muted">Item: {{ maintenanceItemNames.join('; ') }}</div>
        </div>
        <div class="kb-toolbar-actions">
          <button type="button" class="kb-btn kb-btn-primary" @click="openReportForm('Maintenance')">
            <LucidePlus :size="15" /> Buat Ceklist Mingguan
          </button>
        </div>
      </div>

      <div v-if="!maintenanceReports.length" class="kb-empty-box">
        <p>Belum ada ceklist maintenance mingguan.</p>
      </div>
      <div v-else class="kb-card-grid">
        <div v-for="r in maintenanceReports" :key="r.id" class="kb-item-card">
          <div class="kb-item-head">
            <div>
              <div class="kb-item-title">{{ r.nomor || '-' }}</div>
              <div class="kb-muted">{{ fmtTgl(r.tanggal) }} · {{ r.jam || '-' }}</div>
            </div>
            <span class="kb-badge" :class="badgeClass(r.status)">{{ r.status || 'Draft' }}</span>
          </div>
          <div class="kb-item-meta">
            <span class="kb-badge indigo">Maintenance</span>
            <span>{{ r.warehouseNama || '-' }}</span>
            <span>· {{ r.areaNama || 'Semua Area' }}</span>
          </div>
          <div class="kb-item-meta">
            <span>Petugas: <b>{{ r.petugas || '-' }}</b></span>
            <span>Skor: <b>{{ r.skor ?? 0 }}%</b></span>
            <span v-if="notOkCount(r) > 0" class="kb-text-danger">{{ notOkCount(r) }} Tidak OK</span>
          </div>
          <div class="kb-card-actions">
            <button type="button" class="kb-btn kb-btn-sm" @click="openReportDetail(r)">Detail</button>
            <button v-if="canEditReport(r)" type="button" class="kb-btn kb-btn-sm" @click="openReportForm('Maintenance', r)">
              <LucideFilePenLine :size="13" /> Edit
            </button>
            <button type="button" class="kb-btn kb-btn-sm" @click="previewReportPdf(r)">
              <LucideDownload :size="13" /> PDF
            </button>
          </div>
        </div>
      </div>
    </template>

    <!-- Modal lapor tiket -->
    <a-modal
      v-model:open="tiketModalOpen"
      :footer="null"
      :width="720"
      wrap-class-name="kb-modal-wrap"
      title="Lapor Kerusakan / Maintenance"
    >
      <div class="kb-form">
        <div class="kb-field">
          <label>Judul <span class="kb-req">*</span></label>
          <input v-model="tiketForm.judul" class="kb-input" placeholder="Contoh: Lampu loading dock mati" />
        </div>
        <div class="kb-field">
          <label>Deskripsi <span class="kb-req">*</span></label>
          <textarea v-model="tiketForm.deskripsi" class="kb-input kb-textarea" rows="3" placeholder="Jelaskan kerusakan / temuan" />
        </div>
        <div class="kb-grid-3">
          <div class="kb-field">
            <label>Warehouse <span class="kb-req">*</span></label>
            <select v-model="tiketForm.warehouseId" class="kb-input" @change="onTiketWhChange">
              <option value="">— Pilih Warehouse —</option>
              <option v-for="w in activeWarehouses()" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Area <span class="kb-req">*</span></label>
            <select v-model="tiketForm.areaId" class="kb-input" @change="onTiketAreaChange">
              <option value="">— Pilih Area —</option>
              <option v-for="a in tiketAreaOptions" :key="a.id" :value="String(a.id)">{{ a.nama }}</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Aset <span class="kb-muted">(opsional)</span></label>
            <select v-model="tiketForm.asetId" class="kb-input">
              <option value="">— Tanpa Aset —</option>
              <option v-for="a in tiketAsetOptions" :key="a.id" :value="String(a.id)">{{ a.nama }} ({{ a.kode }})</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Prioritas</label>
            <select v-model="tiketForm.prioritas" class="kb-input">
              <option v-for="p in PRIORITAS_LIST" :key="p" :value="p">{{ p }}</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Target Selesai</label>
            <input v-model="tiketForm.target" type="date" class="kb-input" />
          </div>
          <div class="kb-field">
            <label>Jenis</label>
            <select v-model="tiketForm.jenis" class="kb-input">
              <option value="Perbaikan">Perbaikan</option>
              <option value="Preventif">Preventif</option>
            </select>
          </div>
          <div v-if="tiketForm.jenis === 'Preventif'" class="kb-field">
            <label>Jadwal Preventif</label>
            <select v-model="tiketForm.jadwal" class="kb-input">
              <option v-for="j in JADWAL_LIST" :key="j" :value="j">{{ j }}</option>
            </select>
          </div>
        </div>
        <PhotoPicker
          v-model="tiketForm.fotoSebelum"
          label="Foto Sebelum (wajib)"
          :max="5"
          :min="1"
          hint="JPG/PNG maks 5 MB, otomatis dikompres"
        />
        <div class="kb-modal-footer">
          <button type="button" class="kb-btn" @click="tiketModalOpen = false">Batal</button>
          <button type="button" class="kb-btn kb-btn-primary" :disabled="tiketSaving" @click="submitNewTiket">
            <LucideSend :size="14" /> Lapor Tiket
          </button>
        </div>
      </div>
    </a-modal>

    <!-- Modal detail tiket -->
    <a-modal
      v-model:open="tiketDetailOpen"
      :footer="null"
      :width="820"
      wrap-class-name="kb-modal-wrap"
      :title="`Tiket ${tiketDetail?.nomor || ''}`"
    >
      <div v-if="tiketDetail" class="kb-detail">
        <div class="kb-detail-top">
          <span class="kb-badge" :class="badgeClass(tiketDetail.status)">{{ tiketDetail.status }}</span>
          <span class="kb-badge" :class="badgeClass(tiketDetail.prioritas)">{{ tiketDetail.prioritas }}</span>
          <span v-if="isOverdue(tiketDetail)" class="kb-badge red">Lewat Target</span>
          <div class="kb-detail-actions">
            <button v-if="isAdmin" type="button" class="kb-btn kb-btn-sm kb-btn-danger" @click="handleDeleteTiket(tiketDetail)">
              <LucideTrash2 :size="13" /> Hapus
            </button>
          </div>
        </div>

        <h3 class="kb-detail-title">{{ tiketDetail.judul }}</h3>
        <div class="kb-info-grid">
          <div><small>Tanggal / Jam</small><b>{{ fmtTgl(tiketDetail.tanggal) }} · {{ tiketDetail.jam || '-' }}</b></div>
          <div><small>Pelapor</small><b>{{ tiketDetail.pelapor || '-' }}</b></div>
          <div><small>Warehouse</small><b>{{ tiketDetail.warehouseNama || '-' }}</b></div>
          <div><small>Area</small><b>{{ tiketDetail.areaNama || '-' }}</b></div>
          <div><small>Aset</small><b>{{ tiketDetail.asetNama || '-' }}</b></div>
          <div><small>Jenis / Jadwal</small><b>{{ tiketDetail.jenis || 'Perbaikan' }} {{ tiketDetail.jadwal ? '· ' + tiketDetail.jadwal : '' }}</b></div>
          <div><small>Teknisi</small><b>{{ tiketDetail.teknisi || 'Belum ditugaskan' }}</b></div>
          <div><small>Target</small><b>{{ fmtTgl(tiketDetail.target) }}</b></div>
          <div v-if="String(tiketDetail.status) === 'Selesai'"><small>Selesai</small><b>{{ fmtDateTime(tiketDetail.selesaiAt) }}</b></div>
        </div>
        <div class="kb-detail-note">{{ tiketDetail.deskripsi }}</div>

        <div class="kb-section-title">Foto Sebelum</div>
        <div v-if="tiketSebelum(tiketDetail).length" class="kb-photo-strip">
          <a v-for="(u, i) in tiketSebelum(tiketDetail)" :key="i" :href="u" target="_blank" rel="noopener">
            <img :src="u" class="kb-mini-img" alt="Foto sebelum" />
          </a>
        </div>
        <div v-else class="kb-muted">Tidak ada foto sebelum.</div>

        <div class="kb-section-title">Foto Sesudah</div>
        <template v-if="String(tiketDetail.status) === 'Dikerjakan' && canWorkTicket(tiketDetail)">
          <PhotoPicker
            v-model="tiketEdit.fotoSesudah"
            label="Foto Sesudah (wajib sebelum verifikasi)"
            :max="5"
            :min="1"
            hint="Maks 5 foto, JPG/PNG, otomatis dikompres"
          />
        </template>
        <template v-else>
          <div v-if="tiketSesudah(tiketDetail).length" class="kb-photo-strip">
            <a v-for="(u, i) in tiketSesudah(tiketDetail)" :key="i" :href="u" target="_blank" rel="noopener">
              <img :src="u" class="kb-mini-img" alt="Foto sesudah" />
            </a>
          </div>
          <div v-else class="kb-muted">Belum ada foto sesudah.</div>
        </template>

        <!-- Penugasan -->
        <div v-if="isSupervisor && String(tiketDetail.status) !== 'Selesai'" class="kb-review-box">
          <div class="kb-section-title">
            {{ tiketDetail.status === 'Dilaporkan' ? 'Tugaskan Teknisi' : 'Ubah Penugasan / Prioritas' }}
          </div>
          <div class="kb-grid-3">
            <div class="kb-field">
              <label>Teknisi <span class="kb-req">*</span></label>
              <select v-model="tiketEdit.teknisi" class="kb-input">
                <option value="">— Pilih Teknisi —</option>
                <option v-for="n in teknisiOptions" :key="n" :value="n">{{ n }}</option>
              </select>
            </div>
            <div class="kb-field">
              <label>Prioritas</label>
              <select v-model="tiketEdit.prioritas" class="kb-input">
                <option v-for="p in PRIORITAS_LIST" :key="p" :value="p">{{ p }}</option>
              </select>
            </div>
            <div class="kb-field">
              <label>Target</label>
              <input v-model="tiketEdit.target" type="date" class="kb-input" />
            </div>
          </div>
          <div class="kb-modal-footer">
            <button type="button" class="kb-btn kb-btn-primary" :disabled="tiketSaving" @click="handleAssign">
              <LucideSend :size="14" /> {{ tiketDetail.status === 'Dilaporkan' ? 'Tugaskan' : 'Simpan Penugasan' }}
            </button>
          </div>
        </div>
        <div v-else-if="String(tiketDetail.status) === 'Dilaporkan'" class="kb-detail-note warn">
          Menunggu penugasan supervisor.
        </div>

        <!-- Mulai kerja -->
        <div v-if="String(tiketDetail.status) === 'Ditugaskan' && canWorkTicket(tiketDetail)" class="kb-review-box">
          <div class="kb-modal-footer">
            <button type="button" class="kb-btn kb-btn-primary" :disabled="tiketSaving" @click="handleStart">
              <LucideRefreshCw :size="14" /> Mulai Kerjakan
            </button>
          </div>
        </div>

        <!-- Form pekerjaan teknisi -->
        <div v-if="String(tiketDetail.status) === 'Dikerjakan' && canWorkTicket(tiketDetail)" class="kb-review-box">
          <div class="kb-section-title">Laporan Pekerjaan Teknisi</div>
          <div class="kb-field">
            <label>Tindakan</label>
            <textarea v-model="tiketEdit.tindakan" class="kb-input kb-textarea" rows="2" placeholder="Tindakan yang dilakukan" />
          </div>
          <div class="kb-grid-2">
            <div class="kb-field">
              <label>Suku Cadang</label>
              <input v-model="tiketEdit.sukuCadang" class="kb-input" placeholder="Contoh: Lampu LED 20W" />
            </div>
            <div class="kb-field">
              <label>Biaya (Rp)</label>
              <input v-model="tiketEdit.biaya" type="number" min="0" class="kb-input" placeholder="0" />
            </div>
          </div>
          <div class="kb-modal-footer">
            <button type="button" class="kb-btn kb-btn-primary" :disabled="tiketSaving" @click="handleSubmitWork">
              <LucideSend :size="14" /> Kirim Menunggu Verifikasi
            </button>
          </div>
        </div>

        <!-- Verifikasi supervisor -->
        <div v-if="String(tiketDetail.status) === 'Menunggu Verifikasi' && isSupervisor" class="kb-review-box">
          <div class="kb-section-title">Verifikasi Supervisor</div>
          <div class="kb-info-grid">
            <div><small>Tindakan</small><b>{{ tiketDetail.tindakan || '-' }}</b></div>
            <div><small>Suku Cadang</small><b>{{ tiketDetail.sukuCadang || '-' }}</b></div>
            <div><small>Biaya</small><b>{{ formatRp(toNum(tiketDetail.biaya)) }}</b></div>
          </div>
          <div class="kb-field">
            <label>Catatan Verifikasi</label>
            <textarea v-model="tiketEdit.catatanVerifikasi" class="kb-input kb-textarea" rows="2" placeholder="Catatan verifikasi / alasan penolakan" />
          </div>
          <div class="kb-modal-footer">
            <button type="button" class="kb-btn kb-btn-warn" :disabled="tiketSaving" @click="handleVerify(false)">
              Tolak (Kembali ke Dikerjakan)
            </button>
            <button type="button" class="kb-btn kb-btn-success" :disabled="tiketSaving" @click="handleVerify(true)">
              <LucideCheck :size="14" /> Verifikasi & Selesaikan
            </button>
          </div>
        </div>

        <div v-if="tiketDetail.tindakan || tiketDetail.sukuCadang" class="kb-detail-note">
          Tindakan: {{ tiketDetail.tindakan || '-' }}
          <template v-if="tiketDetail.sukuCadang"> · Suku cadang: {{ tiketDetail.sukuCadang }}</template>
          <template v-if="toNum(tiketDetail.biaya) > 0"> · Biaya: {{ formatRp(toNum(tiketDetail.biaya)) }}</template>
        </div>
        <div v-if="tiketDetail.catatanVerifikasi" class="kb-detail-note warn">
          Catatan Verifikasi: {{ tiketDetail.catatanVerifikasi }}
        </div>

        <div class="kb-section-title">Riwayat Status</div>
        <div v-if="!detailLogs.length" class="kb-muted">Belum ada riwayat.</div>
        <div v-else class="kb-timeline">
          <div v-for="l in detailLogs" :key="l.id" class="kb-timeline-row">
            <span class="kb-badge" :class="badgeClass(l.status)">{{ l.status }}</span>
            <div>
              <b>{{ l.oleh || '-' }}</b>
              <span class="kb-muted"> · {{ fmtDateTime(l.createdAt) }}</span>
              <div class="kb-timeline-note">{{ l.catatan }}</div>
            </div>
          </div>
        </div>
      </div>
    </a-modal>

    <!-- Modal preventif -->
    <a-modal
      v-model:open="prevModalOpen"
      :footer="null"
      :width="640"
      wrap-class-name="kb-modal-wrap"
      :title="prevForm.id ? 'Edit Jadwal Preventif' : 'Tambah Jadwal Preventif'"
    >
      <div class="kb-form">
        <div class="kb-field">
          <label>Nama Pemeriksaan <span class="kb-req">*</span></label>
          <input v-model="prevForm.nama" class="kb-input" placeholder="Contoh: Cek rutin forklift" />
        </div>
        <div class="kb-grid-2">
          <div class="kb-field">
            <label>Warehouse <span class="kb-req">*</span></label>
            <select v-model="prevForm.warehouseId" class="kb-input" @change="onPrevWhChange">
              <option value="">— Pilih Warehouse —</option>
              <option v-for="w in activeWarehouses()" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Area</label>
            <select v-model="prevForm.areaId" class="kb-input" @change="onPrevAreaChange">
              <option value="">— Pilih Area —</option>
              <option v-for="a in prevAreaOptions" :key="a.id" :value="String(a.id)">{{ a.nama }}</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Aset <span class="kb-muted">(opsional)</span></label>
            <select v-model="prevForm.asetId" class="kb-input">
              <option value="">— Tanpa Aset —</option>
              <option v-for="a in prevAsetOptions" :key="a.id" :value="String(a.id)">{{ a.nama }} ({{ a.kode }})</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Jadwal</label>
            <select v-model="prevForm.jadwal" class="kb-input" @change="recalcPrevNext">
              <option v-for="j in JADWAL_LIST" :key="j" :value="j">{{ j }}</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Tanggal Mulai</label>
            <input v-model="prevForm.tanggalMulai" type="date" class="kb-input" @change="recalcPrevNext" />
          </div>
          <div class="kb-field">
            <label>Jatuh Tempo Berikutnya</label>
            <input v-model="prevForm.tanggalBerikutnya" type="date" class="kb-input" />
          </div>
          <div class="kb-field">
            <label>Teknisi</label>
            <select v-model="prevForm.teknisi" class="kb-input">
              <option value="">— Pilih Teknisi —</option>
              <option v-for="n in teknisiOptions" :key="n" :value="n">{{ n }}</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Status</label>
            <select v-model="prevForm.aktif" class="kb-input">
              <option value="1">Aktif</option>
              <option value="0">Nonaktif</option>
            </select>
          </div>
        </div>
        <div class="kb-field">
          <label>Keterangan</label>
          <textarea v-model="prevForm.keterangan" class="kb-input kb-textarea" rows="2" placeholder="Catatan pemeriksaan preventif" />
        </div>
        <div class="kb-modal-footer">
          <button type="button" class="kb-btn" @click="prevModalOpen = false">Batal</button>
          <button type="button" class="kb-btn kb-btn-primary" :disabled="prevSaving" @click="submitPrev">
            <LucideSend :size="14" /> Simpan
          </button>
        </div>
      </div>
    </a-modal>
  </div>
</template>

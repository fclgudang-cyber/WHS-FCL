<script lang="ts" setup>
/** Tab Report Warehouse: daftar laporan ceklist, buat/edit, PDF, rekap, ceklist kosong. */
import { computed, ref } from 'vue';

import {
  LucideCheck,
  LucideDownload,
  LucideFilePenLine,
  LucidePlus,
  LucideSheet,
  LucideTrash2,
} from '@vben/icons';

import { message } from 'ant-design-vue';
import dayjs from 'dayjs';
import * as XLSX from 'xlsx';

import {
  badgeClass,
  confirmDelete,
  deleteReport,
  fmtTgl,
  isAdmin,
  pdfLoading,
  reportItems,
  reports,
  STATUS_REPORT,
  tickets,
  toNum,
  warehouses,
  type ReportRow,
  type TiketRow,
} from './kebersihan-core';
import {
  blankGenerating,
  blankJenis,
  blankOpen,
  generateBlankChecklist,
  openRecapPdfData,
  openReportDetail,
  openReportForm,
  previewReportPdf,
} from './report-ui';

const repSearch = ref('');
const repStatus = ref('');
const repWh = ref('');
const repJenis = ref('');

const filteredReports = computed<ReportRow[]>(() => {
  const q = repSearch.value.trim().toLowerCase();
  return reports.value
    .filter((r) => {
      if (repJenis.value && String(r.jenis || 'Kebersihan') !== repJenis.value) return false;
      if (repStatus.value && String(r.status || '') !== repStatus.value) return false;
      if (repWh.value && String(r.warehouseId || '') !== String(repWh.value)) return false;
      if (q) {
        const hay = [r.nomor, r.areaNama, r.warehouseNama, r.petugas, r.catatan, r.jenis]
          .map((v) => String(v || '').toLowerCase())
          .join(' ');
        if (!hay.includes(q)) return false;
      }
      return true;
    })
    .sort((a, b) =>
      `${String(b.tanggal || '')} ${String(b.jam || '')}`.localeCompare(
        `${String(a.tanggal || '')} ${String(a.jam || '')}`,
      ),
    );
});

function notOkCount(r: ReportRow): number {
  return reportItems(r).filter((e) => e.status === 'Tidak OK').length;
}

function canEdit(r: ReportRow): boolean {
  if (isAdmin.value) return true;
  return r.status === 'Draft' || r.status === 'Perlu Perbaikan';
}

function handleEdit(r: ReportRow) {
  openReportForm((r.jenis as any) || 'Kebersihan', r);
}

function handleDelete(r: ReportRow) {
  confirmDelete('Hapus laporan?', `Laporan ${r.nomor || ''} akan dihapus permanen.`, async () => {
    await deleteReport(r);
  });
}

async function handleBlankGenerate() {
  await generateBlankChecklist();
}

// ── Export / Rekap (custom range + rekap tahunan) ─────────────────────────────
const BULAN_SHORT = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
type ExportPeriod = 'bulanan' | 'custom' | 'harian' | 'mingguan' | 'tahunan';
const exportOpen = ref(false);
const expPeriod = ref<ExportPeriod>('bulanan');
const expFrom = ref(dayjs().startOf('month').format('YYYY-MM-DD'));
const expTo = ref(dayjs().format('YYYY-MM-DD'));
const expYear = ref(String(dayjs().year()));
const expWh = ref('');
const expJenis = ref('');

const expYearOptions = computed(() => {
  const years = new Set<string>([String(dayjs().year())]);
  for (const row of [...reports.value, ...tickets.value]) {
    const y = String((row as any).tanggal || '').slice(0, 4);
    if (/^\d{4}$/.test(y)) years.add(y);
  }
  return [...years].sort((a, b) => b.localeCompare(a));
});

function applyExpPeriod() {
  const now = dayjs();
  if (expPeriod.value === 'harian') {
    expFrom.value = now.format('YYYY-MM-DD');
    expTo.value = now.format('YYYY-MM-DD');
  } else if (expPeriod.value === 'mingguan') {
    expFrom.value = now.startOf('week').format('YYYY-MM-DD');
    expTo.value = now.endOf('week').format('YYYY-MM-DD');
  } else if (expPeriod.value === 'bulanan') {
    expFrom.value = now.startOf('month').format('YYYY-MM-DD');
    expTo.value = now.endOf('month').format('YYYY-MM-DD');
  } else if (expPeriod.value === 'tahunan') {
    expFrom.value = `${expYear.value}-01-01`;
    expTo.value = `${expYear.value}-12-31`;
  }
}

function openExportModal(period: ExportPeriod = 'bulanan') {
  expPeriod.value = period;
  // Sinkronkan jenis laporan export dengan filter Jenis yang sedang aktif di tab Report.
  expJenis.value = repJenis.value;
  expWh.value = repWh.value;
  if (period === 'tahunan') expYear.value = String(dayjs().year());
  if (period !== 'custom') applyExpPeriod();
  exportOpen.value = true;
}

function onExpPeriodChange() {
  if (expPeriod.value !== 'custom') applyExpPeriod();
}

function onExpYearChange() {
  if (expPeriod.value === 'tahunan') applyExpPeriod();
}

function onExpDateChange() {
  if (expPeriod.value !== 'custom') expPeriod.value = 'custom';
}

function inExpRange(tanggal: unknown): boolean {
  const t = String(tanggal || '').slice(0, 10);
  if (!t) return false;
  if (expFrom.value && t < expFrom.value) return false;
  if (expTo.value && t > expTo.value) return false;
  return true;
}

const expReports = computed<ReportRow[]>(() =>
  reports.value
    .filter((r) => {
      if (!inExpRange(r.tanggal)) return false;
      if (expJenis.value && String(r.jenis || 'Kebersihan') !== expJenis.value) return false;
      if (expWh.value && String(r.warehouseId || '') !== String(expWh.value)) return false;
      return true;
    })
    .sort((a, b) =>
      `${String(a.tanggal || '')} ${String(a.jam || '')}`.localeCompare(
        `${String(b.tanggal || '')} ${String(b.jam || '')}`,
      ),
    ),
);

const expTickets = computed<TiketRow[]>(() => {
  // Tiket adalah bagian dari Maintenance; sembunyikan bila jenis laporan yang
  // dipilih hanya Kebersihan atau Security agar export sinkron dengan jenisnya.
  if (expJenis.value && expJenis.value !== 'Maintenance') return [];
  return tickets.value
    .filter((t) => {
      if (!inExpRange(t.tanggal)) return false;
      if (expWh.value && String(t.warehouseId || '') !== String(expWh.value)) return false;
      return true;
    })
    .sort((a, b) =>
      `${String(a.tanggal || '')} ${String(a.jam || '')}`.localeCompare(
        `${String(b.tanggal || '')} ${String(b.jam || '')}`,
      ),
    );
});

const expAvgScore = computed(() => {
  const list = expReports.value.filter((r) => String(r.status || '') !== 'Draft');
  if (!list.length) return 0;
  return Math.round(list.reduce((s, r) => s + toNum(r.skor), 0) / list.length);
});

const expMonthlyRows = computed(() => {
  if (!expFrom.value || !expTo.value) return [];
  const start = dayjs(expFrom.value).startOf('month');
  const end = dayjs(expTo.value).startOf('month');
  if (!start.isValid() || !end.isValid() || start.isAfter(end)) return [];
  const rows: { label: string; reports: number; avgScore: number; tickets: number; done: number; cost: number }[] = [];
  let cur = start;
  let guard = 0;
  while ((cur.isBefore(end) || cur.isSame(end)) && guard < 120) {
    const ym = cur.format('YYYY-MM');
    const reps = expReports.value.filter((r) => String(r.tanggal || '').slice(0, 7) === ym);
    const tiks = expTickets.value.filter((t) => String(t.tanggal || '').slice(0, 7) === ym);
    const valid = reps.filter((r) => String(r.status || '') !== 'Draft');
    const avg = valid.length
      ? Math.round(valid.reduce((s, r) => s + toNum(r.skor), 0) / valid.length)
      : 0;
    rows.push({
      label: `${BULAN_SHORT[cur.month()]} ${cur.year()}`,
      reports: reps.length,
      avgScore: avg,
      tickets: tiks.length,
      done: tiks.filter((t) => String(t.status) === 'Selesai').length,
      cost: tiks.reduce((s, t) => s + toNum(t.biaya), 0),
    });
    cur = cur.add(1, 'month');
    guard++;
  }
  return rows;
});

function exportTitle(): string {
  if (expPeriod.value === 'tahunan') return `Rekap Tahunan ${expYear.value}`;
  if (expPeriod.value === 'harian') return 'Rekap Harian';
  if (expPeriod.value === 'mingguan') return 'Rekap Mingguan';
  if (expPeriod.value === 'bulanan') return 'Rekap Bulanan';
  return 'Rekap Custom';
}

function exportLabel(): string {
  if (expFrom.value === expTo.value) return fmtTgl(expFrom.value);
  return `${fmtTgl(expFrom.value)} s/d ${fmtTgl(expTo.value)}`;
}

function exportFileBase(): string {
  if (expPeriod.value === 'tahunan') return `Rekap_Tahunan_${expYear.value}`;
  return `Rekap_Report_Warehouse_${expFrom.value}_sd_${expTo.value}`;
}

function validateExport(): boolean {
  if (!expFrom.value || !expTo.value) {
    message.warning('Pilih tanggal awal dan akhir');
    return false;
  }
  if (expFrom.value > expTo.value) {
    message.warning('Tanggal awal tidak boleh melebihi tanggal akhir');
    return false;
  }
  return true;
}

function whNameById(id: unknown): string {
  return warehouses.value.find((w) => String(w.id) === String(id))?.nama || 'Semua Warehouse';
}

function handleExportExcel() {
  if (!validateExport()) return;
  const wb = XLSX.utils.book_new();
  const totalBiaya = expTickets.value.reduce((s, t) => s + toNum(t.biaya), 0);
  const done = expTickets.value.filter((t) => String(t.status) === 'Selesai').length;
  const ringkasan: any[][] = [
    ['REKAP REPORT WAREHOUSE & MAINTENANCE'],
    ['Judul', exportTitle()],
    ['Periode', exportLabel()],
    ['Dari Tanggal', expFrom.value],
    ['Sampai Tanggal', expTo.value],
    ['Jenis Laporan', expJenis.value || 'Semua Jenis'],
    ['Warehouse', expWh.value ? whNameById(expWh.value) : 'Semua Warehouse'],
    ['Total Laporan', expReports.value.length],
    ['Rata-rata Skor', `${expAvgScore.value}%`],
    ['Total Tiket', expTickets.value.length],
    ['Tiket Selesai', done],
    ['Total Biaya', totalBiaya],
  ];
  XLSX.utils.book_append_sheet(wb, XLSX.utils.aoa_to_sheet(ringkasan), 'Ringkasan');

  const bulanan: any[][] = [
    ['Bulan', 'Jumlah Laporan', 'Rata-rata Skor (%)', 'Total Tiket', 'Tiket Selesai', 'Total Biaya'],
    ...expMonthlyRows.value.map((m) => [m.label, m.reports, m.avgScore, m.tickets, m.done, m.cost]),
    [
      'TOTAL',
      expMonthlyRows.value.reduce((s, m) => s + m.reports, 0),
      expAvgScore.value,
      expMonthlyRows.value.reduce((s, m) => s + m.tickets, 0),
      expMonthlyRows.value.reduce((s, m) => s + m.done, 0),
      expMonthlyRows.value.reduce((s, m) => s + m.cost, 0),
    ],
  ];
  XLSX.utils.book_append_sheet(wb, XLSX.utils.aoa_to_sheet(bulanan), 'Rekap Bulanan');

  const laporan: any[][] = [
    ['Nomor', 'Jenis', 'Tanggal', 'Jam', 'Warehouse', 'Area', 'Petugas', 'Status', 'Skor', 'Catatan', 'Supervisor', 'Catatan Supervisor'],
    ...expReports.value.map((r) => [
      r.nomor || '',
      r.jenis || '',
      r.tanggal || '',
      r.jam || '',
      r.warehouseNama || '',
      r.areaNama || '',
      r.petugas || '',
      r.status || '',
      r.skor ?? '',
      r.catatan || '',
      r.supervisor || '',
      r.catatanSupervisor || '',
    ]),
  ];
  XLSX.utils.book_append_sheet(wb, XLSX.utils.aoa_to_sheet(laporan), 'Laporan');

  const tiket: any[][] = [
    ['Nomor', 'Tanggal', 'Pelapor', 'Warehouse', 'Area', 'Aset', 'Judul', 'Deskripsi', 'Prioritas', 'Teknisi', 'Target', 'Jenis', 'Status', 'Tindakan', 'Suku Cadang', 'Biaya', 'Selesai'],
    ...expTickets.value.map((t) => [
      t.nomor || '',
      t.tanggal || '',
      t.pelapor || '',
      t.warehouseNama || '',
      t.areaNama || '',
      t.asetNama || '',
      t.judul || '',
      t.deskripsi || '',
      t.prioritas || '',
      t.teknisi || '',
      t.target || '',
      t.jenis || '',
      t.status || '',
      t.tindakan || '',
      t.sukuCadang || '',
      toNum(t.biaya),
      t.selesaiAt || '',
    ]),
  ];
  XLSX.utils.book_append_sheet(wb, XLSX.utils.aoa_to_sheet(tiket), 'Tiket');

  XLSX.writeFile(wb, `${exportFileBase()}.xlsx`);
}

function handleExportPdf() {
  if (!validateExport()) return;
  void openRecapPdfData(
    exportTitle(),
    exportLabel(),
    expReports.value,
    expTickets.value,
    expMonthlyRows.value,
    `${exportFileBase()}.pdf`,
  );
}
</script>

<template>
  <div class="kb-tab-body">
    <div class="kb-toolbar">
      <div>
        <div class="kb-toolbar-title">Report Warehouse Harian</div>
        <div class="kb-muted">Ceklist kebersihan area & ceklist maintenance mingguan.</div>
      </div>
      <div class="kb-toolbar-actions">
        <button type="button" class="kb-btn kb-btn-primary" @click="openReportForm('Kebersihan')">
          <LucidePlus :size="15" /> Buat Laporan
        </button>
        <button type="button" class="kb-btn" @click="blankOpen = true">Ceklist Kosong</button>
        <button type="button" class="kb-btn" @click="openExportModal('bulanan')">
          <LucideDownload :size="15" /> Export / Rekap
        </button>
        <button type="button" class="kb-btn" @click="openExportModal('tahunan')">
          <LucideSheet :size="15" /> Rekap Tahunan
        </button>
      </div>
    </div>

    <div class="kb-filter-bar">
      <div class="kb-field kb-field-inline kb-grow">
        <label>Cari</label>
        <input v-model="repSearch" class="kb-input" placeholder="Cari nomor, area, petugas..." />
      </div>
      <div class="kb-field kb-field-inline">
        <label>Jenis</label>
        <select v-model="repJenis" class="kb-input">
          <option value="">Semua</option>
          <option value="Kebersihan">Kebersihan</option>
          <option value="Maintenance">Maintenance</option>
          <option value="Security">Security</option>
        </select>
      </div>
      <div class="kb-field kb-field-inline">
        <label>Status</label>
        <select v-model="repStatus" class="kb-input">
          <option value="">Semua Status</option>
          <option v-for="s in STATUS_REPORT" :key="s" :value="s">{{ s }}</option>
        </select>
      </div>
      <div class="kb-field kb-field-inline">
        <label>Warehouse</label>
        <select v-model="repWh" class="kb-input">
          <option value="">Semua Warehouse</option>
          <option v-for="w in warehouses" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
        </select>
      </div>
    </div>

    <div v-if="!filteredReports.length" class="kb-empty-box">
      <p>Belum ada laporan pada filter ini.</p>
      <button type="button" class="kb-btn kb-btn-primary" @click="openReportForm('Kebersihan')">
        <LucidePlus :size="14" /> Buat Laporan Pertama
      </button>
    </div>

    <div v-else class="kb-card-grid">
      <div v-for="r in filteredReports" :key="r.id" class="kb-item-card">
        <div class="kb-item-head">
          <div>
            <div class="kb-item-title">{{ r.nomor || '-' }}</div>
            <div class="kb-muted">{{ fmtTgl(r.tanggal) }} · {{ r.jam || '-' }}</div>
          </div>
          <span class="kb-badge" :class="badgeClass(r.status)">{{ r.status || 'Draft' }}</span>
        </div>
        <div class="kb-item-meta">
          <span class="kb-badge indigo">{{ r.jenis || 'Kebersihan' }}</span>
          <span>{{ r.warehouseNama || '-' }}</span>
          <span>· {{ r.areaNama || '-' }}</span>
        </div>
        <div class="kb-item-meta">
          <span>Petugas: <b>{{ r.petugas || '-' }}</b></span>
          <span>Skor: <b>{{ r.skor ?? 0 }}%</b></span>
          <span v-if="notOkCount(r) > 0" class="kb-text-danger">
            <LucideCheck :size="12" /> {{ notOkCount(r) }} Tidak OK
          </span>
        </div>
        <div class="kb-card-actions">
          <button type="button" class="kb-btn kb-btn-sm" @click="openReportDetail(r)">Detail</button>
          <button v-if="canEdit(r)" type="button" class="kb-btn kb-btn-sm" @click="handleEdit(r)">
            <LucideFilePenLine :size="13" /> Edit
          </button>
          <button type="button" class="kb-btn kb-btn-sm" @click="previewReportPdf(r)">
            <LucideDownload :size="13" /> PDF
          </button>
          <button
            v-if="isAdmin || ['Draft', 'Perlu Perbaikan'].includes(String(r.status))"
            type="button"
            class="kb-btn kb-btn-sm kb-btn-danger"
            @click="handleDelete(r)"
          >
            <LucideTrash2 :size="13" />
          </button>
        </div>
      </div>
    </div>

    <a-modal v-model:open="blankOpen" :footer="null" :width="460" wrap-class-name="kb-modal-wrap" title="Ceklist Kosong (PDF)">
      <div class="kb-form">
        <p class="kb-muted">Buat lembar ceklist kosong A4 untuk diisi manual di lapangan.</p>
        <div class="kb-field">
          <label>Jenis</label>
          <select v-model="blankJenis" class="kb-input">
            <option value="Kebersihan">Kebersihan (Harian)</option>
            <option value="Maintenance">Maintenance (Mingguan)</option>
            <option value="Security">Security</option>
          </select>
        </div>
        <div class="kb-modal-footer">
          <button type="button" class="kb-btn" @click="blankOpen = false">Batal</button>
          <button type="button" class="kb-btn kb-btn-primary" :disabled="blankGenerating" @click="handleBlankGenerate">
            {{ blankGenerating ? 'Membuat...' : 'Preview PDF' }}
          </button>
        </div>
      </div>
    </a-modal>

    <a-modal
      v-model:open="exportOpen"
      :footer="null"
      :width="620"
      wrap-class-name="kb-modal-wrap"
      :title="`Export / Rekap — ${exportTitle()}`"
    >
      <div class="kb-form">
        <div class="kb-field">
          <label>Periode</label>
          <select v-model="expPeriod" class="kb-input" @change="onExpPeriodChange">
            <option value="harian">Harian</option>
            <option value="mingguan">Mingguan</option>
            <option value="bulanan">Bulanan</option>
            <option value="tahunan">Tahunan (Rekap Tahunan)</option>
            <option value="custom">Custom (Pilih Tanggal)</option>
          </select>
        </div>
        <div v-if="expPeriod === 'tahunan'" class="kb-field">
          <label>Tahun</label>
          <select v-model="expYear" class="kb-input" @change="onExpYearChange">
            <option v-for="y in expYearOptions" :key="y" :value="y">{{ y }}</option>
          </select>
        </div>
        <div class="kb-grid-2">
          <div class="kb-field">
            <label>Dari Tanggal <span class="kb-req">*</span></label>
            <input v-model="expFrom" type="date" class="kb-input" @change="onExpDateChange" />
          </div>
          <div class="kb-field">
            <label>Sampai Tanggal <span class="kb-req">*</span></label>
            <input v-model="expTo" type="date" class="kb-input" @change="onExpDateChange" />
          </div>
        </div>
        <div class="kb-grid-2">
          <div class="kb-field">
            <label>Jenis Laporan</label>
            <select v-model="expJenis" class="kb-input">
              <option value="">Semua Jenis</option>
              <option value="Kebersihan">Kebersihan</option>
              <option value="Maintenance">Maintenance</option>
              <option value="Security">Security</option>
            </select>
          </div>
          <div class="kb-field">
            <label>Warehouse</label>
            <select v-model="expWh" class="kb-input">
              <option value="">Semua Warehouse</option>
              <option v-for="w in warehouses" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
            </select>
          </div>
        </div>
        <div class="kb-muted">
          Data sesuai filter: <b>{{ expReports.length }}</b> laporan · <b>{{ expTickets.length }}</b> tiket · rata-rata skor
          <b>{{ expAvgScore }}%</b>
        </div>
        <div v-if="expMonthlyRows.length > 1" class="kb-table-wrap" style="max-height: 210px; overflow: auto">
          <table class="kb-table">
            <thead>
              <tr>
                <th>Bulan</th>
                <th>Laporan</th>
                <th>Skor</th>
                <th>Tiket</th>
                <th>Selesai</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="m in expMonthlyRows" :key="m.label">
                <td><b>{{ m.label }}</b></td>
                <td>{{ m.reports }}</td>
                <td>{{ m.avgScore }}%</td>
                <td>{{ m.tickets }}</td>
                <td>{{ m.done }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="kb-modal-footer">
          <button type="button" class="kb-btn" @click="exportOpen = false">Batal</button>
          <button type="button" class="kb-btn" @click="handleExportExcel">
            <LucideSheet :size="14" /> Download Excel
          </button>
          <button type="button" class="kb-btn kb-btn-primary" :disabled="pdfLoading" @click="handleExportPdf">
            <LucideDownload :size="14" /> {{ pdfLoading ? 'Membuat PDF...' : 'Preview PDF' }}
          </button>
        </div>
      </div>
    </a-modal>
  </div>
</template>

<script lang="ts" setup>
/** Tab Dashboard: skor kebersihan per area, statistik tiket, temuan & riwayat. */
import { computed, ref } from 'vue';

import { LucideDownload, LucideSheet } from '@vben/icons';

import dayjs from 'dayjs';
import * as XLSX from 'xlsx';

import { formatRp } from '#/api/warehouse';

import {
  badgeClass,
  fmtDuration,
  fmtTgl,
  isOverdue,
  petugasOptions,
  reports,
  STATUS_REPORT,
  STATUS_TIKET,
  tickets,
  toNum,
  warehouses,
  type ReportRow,
  type TiketRow,
} from './kebersihan-core';
import { openRecapPdfRange, openReportDetail } from './report-ui';

const dashFrom = ref(dayjs().startOf('month').format('YYYY-MM-DD'));
const dashTo = ref(dayjs().format('YYYY-MM-DD'));
const dashWh = ref('');
const dashPetugas = ref('');
const dashStatus = ref('');

function inDate(tanggal: unknown): boolean {
  const t = String(tanggal || '').slice(0, 10);
  if (!t) return true;
  if (dashFrom.value && t < dashFrom.value) return false;
  if (dashTo.value && t > dashTo.value) return false;
  return true;
}

const dashReports = computed<ReportRow[]>(() =>
  reports.value.filter((r) => {
    if (!inDate(r.tanggal)) return false;
    if (dashWh.value && String(r.warehouseId) !== String(dashWh.value)) return false;
    if (dashPetugas.value && String(r.petugas || '') !== dashPetugas.value) return false;
    if (dashStatus.value && String(r.status || '') !== dashStatus.value) return false;
    return true;
  }),
);

const dashTickets = computed<TiketRow[]>(() =>
  tickets.value.filter((t) => {
    if (!inDate(t.tanggal)) return false;
    if (dashWh.value && String(t.warehouseId) !== String(dashWh.value)) return false;
    if (
      dashPetugas.value &&
      String(t.pelapor || '') !== dashPetugas.value &&
      String(t.teknisi || '') !== dashPetugas.value
    ) {
      return false;
    }
    return true;
  }),
);

const avgScore = computed(() => {
  const list = dashReports.value.filter((r) => String(r.status) !== 'Draft');
  if (!list.length) return 0;
  return Math.round(list.reduce((s, r) => s + toNum(r.skor), 0) / list.length);
});

const activeTickets = computed(
  () => dashTickets.value.filter((t) => String(t.status) !== 'Selesai').length,
);
const doneTickets = computed(
  () => dashTickets.value.filter((t) => String(t.status) === 'Selesai').length,
);
const totalBiaya = computed(() =>
  dashTickets.value.reduce((s, t) => s + toNum(t.biaya), 0),
);

const avgCompletionHours = computed(() => {
  const done = dashTickets.value.filter((t) => String(t.status) === 'Selesai');
  let total = 0;
  let count = 0;
  for (const t of done) {
    const end = dayjs(String(t.selesaiAt || t.createdAt || ''));
    let start = dayjs(String(t.createdAt || ''));
    if (!start.isValid() && t.tanggal) {
      start = dayjs(`${t.tanggal} ${t.jam || '00:00'}`);
    }
    if (!start.isValid() || !end.isValid()) continue;
    const diffMin = end.diff(start, 'minute');
    if (diffMin >= 0) {
      total += diffMin / 60;
      count += 1;
    }
  }
  return count ? Math.round((total / count) * 10) / 10 : 0;
});

const areaScores = computed(() => {
  const map = new Map<string, { total: number; count: number }>();
  for (const r of dashReports.value) {
    if (String(r.status) === 'Draft') continue;
    const key = String(r.areaNama || 'Tanpa Area');
    const cur = map.get(key) || { total: 0, count: 0 };
    cur.total += toNum(r.skor);
    cur.count += 1;
    map.set(key, cur);
  }
  return [...map.entries()]
    .map(([area, v]) => ({ area, skor: Math.round(v.total / v.count), jumlah: v.count }))
    .sort((a, b) => b.skor - a.skor);
});

const statusCounts = computed(() => {
  const counts: Record<string, number> = {};
  for (const s of STATUS_TIKET) counts[s] = 0;
  for (const t of dashTickets.value) {
    const s = String(t.status || 'Dilaporkan');
    counts[s] = (counts[s] || 0) + 1;
  }
  return STATUS_TIKET.map((s) => ({ status: s, count: counts[s] || 0 }));
});

const maxAreaScore = computed(() => Math.max(100, ...areaScores.value.map((a) => a.skor)));

interface FindingItem {
  key: string;
  tipe: string;
  nomor: string;
  tanggal: string;
  area: string;
  aset: string;
  detail: string;
  status: string;
  report?: ReportRow;
  tiket?: TiketRow;
}

const unresolvedFindings = computed<FindingItem[]>(() => {
  const out: FindingItem[] = [];
  for (const r of dashReports.value) {
    if (String(r.status) === 'Selesai') continue;
    let items: any[] = [];
    try {
      items = JSON.parse(String(r.ceklistJson || '[]'));
    } catch {
      items = [];
    }
    if (!Array.isArray(items)) items = [];
    items.forEach((it, idx) => {
      if (String(it?.status) !== 'Tidak OK') return;
      out.push({
        key: `r-${r.id}-${idx}`,
        tipe: 'Ceklist',
        nomor: String(r.nomor || ''),
        tanggal: String(r.tanggal || ''),
        area: String(r.areaNama || '-'),
        aset: '-',
        detail: `${it.nama || '-'}${it.catatan ? ': ' + it.catatan : ''}`,
        status: String(r.status || '-'),
        report: r,
      });
    });
  }
  for (const t of dashTickets.value) {
    if (String(t.status) === 'Selesai') continue;
    out.push({
      key: `t-${t.id}`,
      tipe: 'Tiket',
      nomor: String(t.nomor || ''),
      tanggal: String(t.tanggal || ''),
      area: String(t.areaNama || '-'),
      aset: String(t.asetNama || '-'),
      detail: String(t.judul || '-'),
      status: String(t.status || '-'),
      tiket: t,
    });
  }
  return out.sort((a, b) => b.tanggal.localeCompare(a.tanggal));
});

const ticketHistory = computed<TiketRow[]>(() =>
  [...dashTickets.value].sort((a, b) =>
    `${String(b.tanggal || '')}${String(b.jam || '')}`.localeCompare(
      `${String(a.tanggal || '')}${String(a.jam || '')}`,
    ),
  ),
);

function openFindingPdf(f: FindingItem) {
  if (f.report) openReportDetail(f.report);
}

function exportExcel() {
  const wb = XLSX.utils.book_new();
  const ringkasan: any[][] = [
    ['RINGKASAN REPORT KEBERSIHAN & MAINTENANCE'],
    ['Periode', `${fmtTgl(dashFrom.value)} s/d ${fmtTgl(dashTo.value)}`],
    ['Rata-rata Skor Kebersihan', `${avgScore.value}%`],
    ['Total Laporan Ceklist', dashReports.value.length],
    ['Total Tiket', dashTickets.value.length],
    ['Tiket Aktif', activeTickets.value],
    ['Tiket Selesai', doneTickets.value],
    ['Rata-rata Waktu Selesai', fmtDuration(avgCompletionHours.value)],
    ['Total Biaya', totalBiaya.value],
    [],
    ['Skor per Area'],
    ['Area', 'Skor', 'Jumlah Laporan'],
    ...areaScores.value.map((a) => [a.area, a.skor, a.jumlah]),
    [],
    ['Tiket per Status'],
    ['Status', 'Jumlah'],
    ...statusCounts.value.map((s) => [s.status, s.count]),
  ];
  XLSX.utils.book_append_sheet(wb, XLSX.utils.aoa_to_sheet(ringkasan), 'Ringkasan');

  const laporan: any[][] = [
    ['Nomor', 'Jenis', 'Tanggal', 'Jam', 'Warehouse', 'Area', 'Petugas', 'Status', 'Skor', 'Catatan', 'Supervisor'],
    ...dashReports.value.map((r) => [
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
    ]),
  ];
  XLSX.utils.book_append_sheet(wb, XLSX.utils.aoa_to_sheet(laporan), 'Laporan');

  const tiket: any[][] = [
    ['Nomor', 'Tanggal', 'Pelapor', 'Warehouse', 'Area', 'Aset', 'Judul', 'Deskripsi', 'Prioritas', 'Teknisi', 'Target', 'Jenis', 'Status', 'Tindakan', 'Suku Cadang', 'Biaya', 'Selesai'],
    ...dashTickets.value.map((t) => [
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

  const temuan: any[][] = [
    ['Tipe', 'Nomor', 'Tanggal', 'Area', 'Aset', 'Detail', 'Status'],
    ...unresolvedFindings.value.map((f) => [f.tipe, f.nomor, f.tanggal, f.area, f.aset, f.detail, f.status]),
  ];
  XLSX.utils.book_append_sheet(wb, XLSX.utils.aoa_to_sheet(temuan), 'Temuan');

  const name = `Rekap_Kebersihan_${dashFrom.value}_sd_${dashTo.value}.xlsx`;
  XLSX.writeFile(wb, name);
}

function exportPdf() {
  const label = `${fmtTgl(dashFrom.value)} s/d ${fmtTgl(dashTo.value)}`;
  void openRecapPdfRange('Rekap Kebersihan & Maintenance', label, dashFrom.value, dashTo.value);
}
</script>

<template>
  <div class="kb-tab-body">
    <div class="kb-filter-bar">
      <div class="kb-field kb-field-inline">
        <label>Dari Tanggal</label>
        <input v-model="dashFrom" type="date" class="kb-input" />
      </div>
      <div class="kb-field kb-field-inline">
        <label>Sampai Tanggal</label>
        <input v-model="dashTo" type="date" class="kb-input" />
      </div>
      <div class="kb-field kb-field-inline">
        <label>Warehouse</label>
        <select v-model="dashWh" class="kb-input">
          <option value="">Semua Warehouse</option>
          <option v-for="w in warehouses" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
        </select>
      </div>
      <div class="kb-field kb-field-inline">
        <label>Petugas / Teknisi</label>
        <select v-model="dashPetugas" class="kb-input">
          <option value="">Semua</option>
          <option v-for="p in petugasOptions" :key="p" :value="p">{{ p }}</option>
        </select>
      </div>
      <div class="kb-field kb-field-inline">
        <label>Status Laporan</label>
        <select v-model="dashStatus" class="kb-input">
          <option value="">Semua Status</option>
          <option v-for="s in STATUS_REPORT" :key="s" :value="s">{{ s }}</option>
        </select>
      </div>
      <div class="kb-filter-actions">
        <button type="button" class="kb-btn" @click="exportExcel"><LucideSheet :size="14" /> Export Excel</button>
        <button type="button" class="kb-btn kb-btn-primary" @click="exportPdf"><LucideDownload :size="14" /> Export PDF</button>
      </div>
    </div>

    <div class="kb-stats-grid">
      <div class="kb-stat-card blue">
        <span class="kb-stat-label">Rata-rata Skor Kebersihan</span>
        <b class="kb-stat-value">{{ avgScore }}%</b>
        <span class="kb-stat-sub">{{ dashReports.length }} laporan</span>
      </div>
      <div class="kb-stat-card indigo">
        <span class="kb-stat-label">Tiket Aktif</span>
        <b class="kb-stat-value">{{ activeTickets }}</b>
        <span class="kb-stat-sub">{{ dashTickets.length }} total tiket</span>
      </div>
      <div class="kb-stat-card green">
        <span class="kb-stat-label">Tiket Selesai</span>
        <b class="kb-stat-value">{{ doneTickets }}</b>
        <span class="kb-stat-sub">Rata-rata {{ fmtDuration(avgCompletionHours) }}</span>
      </div>
      <div class="kb-stat-card orange">
        <span class="kb-stat-label">Total Biaya Maintenance</span>
        <b class="kb-stat-value kb-stat-money">{{ formatRp(totalBiaya) }}</b>
        <span class="kb-stat-sub">Sesuai filter</span>
      </div>
    </div>

    <div class="kb-two-col">
      <div class="kb-panel">
        <div class="kb-panel-title">Skor Kebersihan per Area</div>
        <div v-if="!areaScores.length" class="kb-empty">Belum ada data laporan pada filter ini.</div>
        <div v-for="a in areaScores" :key="a.area" class="kb-bar-row">
          <div class="kb-bar-head">
            <span>{{ a.area }}</span>
            <b :class="{ low: a.skor < 75 }">{{ a.skor }}% <small>({{ a.jumlah }})</small></b>
          </div>
          <div class="kb-bar-track">
            <div
              class="kb-bar-fill"
              :class="{ low: a.skor < 75, mid: a.skor >= 75 && a.skor < 90 }"
              :style="{ width: `${Math.min(100, (a.skor / maxAreaScore) * 100)}%` }"
            />
          </div>
        </div>
      </div>

      <div class="kb-panel">
        <div class="kb-panel-title">Tiket per Status</div>
        <div class="kb-status-grid">
          <div v-for="s in statusCounts" :key="s.status" class="kb-status-card">
            <span class="kb-badge" :class="badgeClass(s.status)">{{ s.status }}</span>
            <b>{{ s.count }}</b>
          </div>
        </div>
      </div>
    </div>

    <div class="kb-panel">
      <div class="kb-panel-title">Temuan Belum Selesai ({{ unresolvedFindings.length }})</div>
      <div v-if="!unresolvedFindings.length" class="kb-empty">Tidak ada temuan yang belum selesai. 🎉</div>
      <div v-else class="kb-finding-list">
        <div v-for="f in unresolvedFindings" :key="f.key" class="kb-finding-row">
          <div class="kb-finding-main">
            <div class="kb-finding-head">
              <span class="kb-badge gray">{{ f.tipe }}</span>
              <b>{{ f.nomor }}</b>
              <span class="kb-badge" :class="badgeClass(f.status)">{{ f.status }}</span>
              <span class="kb-muted">{{ fmtTgl(f.tanggal) }}</span>
            </div>
            <div class="kb-finding-detail">{{ f.area }}<template v-if="f.aset && f.aset !== '-'"> · {{ f.aset }}</template> — {{ f.detail }}</div>
          </div>
          <button
            v-if="f.report"
            type="button"
            class="kb-btn kb-btn-sm"
            @click="openFindingPdf(f)"
          >
            Lihat
          </button>
        </div>
      </div>
    </div>

    <div class="kb-panel">
      <div class="kb-panel-title">Riwayat per Area / Aset</div>
      <div class="kb-table-wrap">
        <table class="kb-table">
          <thead>
            <tr>
              <th>Tanggal</th>
              <th>Nomor</th>
              <th>Area</th>
              <th>Aset</th>
              <th>Judul</th>
              <th>Prioritas</th>
              <th>Status</th>
              <th>Biaya</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in ticketHistory" :key="t.id">
              <td>{{ fmtTgl(t.tanggal) }}</td>
              <td>{{ t.nomor }}</td>
              <td>{{ t.areaNama || '-' }}</td>
              <td>{{ t.asetNama || '-' }}</td>
              <td>{{ t.judul }}</td>
              <td>
                <span class="kb-badge" :class="badgeClass(t.prioritas)">{{ t.prioritas }}</span>
                <span v-if="isOverdue(t)" class="kb-badge red">Lewat Target</span>
              </td>
              <td><span class="kb-badge" :class="badgeClass(t.status)">{{ t.status }}</span></td>
              <td>{{ formatRp(toNum(t.biaya)) }}</td>
            </tr>
            <tr v-if="!ticketHistory.length">
              <td colspan="8" class="kb-empty">Belum ada riwayat tiket.</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

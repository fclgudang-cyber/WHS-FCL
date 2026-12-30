<script lang="ts" setup>
/** Tab Report Kebersihan: daftar laporan ceklist, buat/edit, PDF, rekap, ceklist kosong. */
import { computed, ref } from 'vue';

import {
  LucideCheck,
  LucideDownload,
  LucideFilePenLine,
  LucidePlus,
  LucideTrash2,
} from '@vben/icons';


import {
  badgeClass,
  confirmDelete,
  deleteReport,
  fmtTgl,
  isAdmin,
  reportItems,
  reports,
  STATUS_REPORT,
  warehouses,
  type ReportRow,
} from './kebersihan-core';
import {
  blankGenerating,
  blankJenis,
  blankOpen,
  generateBlankChecklist,
  openRecapPdf,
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

function openRecap(period: 'bulanan' | 'harian' | 'mingguan') {
  openRecapPdf(period);
}
</script>

<template>
  <div class="kb-tab-body">
    <div class="kb-toolbar">
      <div>
        <div class="kb-toolbar-title">Report Kebersihan Harian</div>
        <div class="kb-muted">Ceklist kebersihan area & ceklist maintenance mingguan.</div>
      </div>
      <div class="kb-toolbar-actions">
        <button type="button" class="kb-btn kb-btn-primary" @click="openReportForm('Kebersihan')">
          <LucidePlus :size="15" /> Buat Laporan
        </button>
        <button type="button" class="kb-btn" @click="blankOpen = true">Ceklist Kosong</button>
        <button type="button" class="kb-btn" @click="openRecap('harian')">Rekap Harian</button>
        <button type="button" class="kb-btn" @click="openRecap('mingguan')">Rekap Mingguan</button>
        <button type="button" class="kb-btn" @click="openRecap('bulanan')">Rekap Bulanan</button>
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
          <label>Jenis Ceklist</label>
          <select v-model="blankJenis" class="kb-input">
            <option value="Kebersihan">Kebersihan (Harian)</option>
            <option value="Maintenance">Maintenance (Mingguan)</option>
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
  </div>
</template>

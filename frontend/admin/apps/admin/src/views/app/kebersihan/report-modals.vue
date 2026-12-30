<script lang="ts" setup>
/** Modal form & detail laporan ceklist (Kebersihan / Maintenance mingguan). */
import { computed, ref, watch } from 'vue';

import { LucideCheck, LucideDownload, LucideFilePenLine, LucidePlus, LucideSend, LucideTrash2 } from '@vben/icons';

import { message } from 'ant-design-vue';

import {
  activeWarehouses,
  approveReport,
  areasByWh,
  badgeClass,
  buatTiketDariItem,
  confirmDelete,
  defaultChecklistItems,
  deleteReport,
  fmtDateTime,
  fmtTgl,
  isAdmin,
  isSupervisor,
  reportFotos,
  reportItems,
  reports,
  saveReport,
  type ReportRow,
} from './kebersihan-core';
import PhotoPicker from './photo-picker.vue';
import {
  detailReport,
  openReportDetail,
  openReportForm,
  previewReportPdf,
  reportDetailOpen,
  reportForm,
  reportFormOpen,
  reportSaving,
  resetReportEntries,
  reviewCatatan,
  syncDetailReport,
} from './report-ui';

const reportAreaOptions = computed(() => areasByWh(reportForm.warehouseId));

const detailItems = computed(() => (detailReport.value ? reportItems(detailReport.value) : []));
const detailFotos = computed(() => (detailReport.value ? reportFotos(detailReport.value) : []));

const addItemOpen = ref(false);
watch(reportFormOpen, (open) => {
  if (open) addItemOpen.value = false;
});

const availableChecklistItems = computed(() => {
  const entries = (reportForm.entries || []) as any[];
  const usedIds = new Set(entries.map((e) => String(e.itemId || '')));
  const usedNames = new Set(entries.map((e) => String(e.nama || '')));
  return defaultChecklistItems(reportForm.jenis).filter(
    (item) => !usedIds.has(String(item.itemId)) && !usedNames.has(String(item.nama)),
  );
});

function addChecklistItem(item: any) {
  reportForm.entries.push({
    itemId: item.itemId,
    nama: item.nama,
    status: 'OK',
    catatan: '',
    foto: [],
  });
  addItemOpen.value = false;
}

function removeChecklistEntry(idx: number) {
  const entry = reportForm.entries[idx];
  if (!entry) return;
  if (entry.tiketId) {
    message.warning('Item yang sudah memiliki tiket maintenance tidak dapat dihapus');
    return;
  }
  reportForm.entries.splice(idx, 1);
}

function onWarehouseChange() {
  reportForm.areaId = '';
}

function onJenisChange() {
  if (!reportForm.id) {
    resetReportEntries(reportForm.jenis);
    addItemOpen.value = false;
  }
}

function canEditReport(r: ReportRow | null): boolean {
  if (!r) return false;
  if (isAdmin.value) return true;
  return r.status === 'Draft' || r.status === 'Perlu Perbaikan';
}

async function handleSave(target: 'Draft' | 'Dikirim') {
  reportSaving.value = true;
  try {
    const saved = await saveReport(reportForm, target);
    reportFormOpen.value = false;
    message.success(target === 'Draft' ? 'Draft laporan disimpan' : 'Laporan berhasil dikirim');
    if (reportDetailOpen.value && String(saved.id) === String(detailReport.value?.id || '')) {
      const found = reports.value.find((r) => String(r.id) === String(saved.id));
      if (found) openReportDetail(found);
    }
  } catch (err: any) {
    message.warning(err?.message || 'Gagal menyimpan laporan');
  } finally {
    reportSaving.value = false;
  }
}

async function handleApprove(action: 'revisi' | 'selesai' | 'setuju') {
  const r = detailReport.value;
  if (!r) return;
  try {
    await approveReport(r, action, reviewCatatan.value);
    syncDetailReport();
    message.success(
      action === 'setuju'
        ? 'Laporan disetujui'
        : action === 'revisi'
          ? 'Laporan dikembalikan untuk perbaikan'
          : 'Laporan diselesaikan',
    );
  } catch (err: any) {
    message.warning(err?.message || 'Gagal memperbarui status');
  }
}

async function handleDeleteReport(r: ReportRow) {
  confirmDelete('Hapus laporan?', `Laporan ${r.nomor || ''} akan dihapus permanen.`, async () => {
    await deleteReport(r);
    reportDetailOpen.value = false;
  });
}

async function handleCreateTicket(r: ReportRow, index: number) {
  if (!r) return;
  try {
    const t = await buatTiketDariItem(r, index);
    syncDetailReport();
    message.success(`Tiket maintenance ${t.nomor || ''} berhasil dibuat`);
  } catch (err: any) {
    message.warning(err?.message || 'Gagal membuat tiket');
  }
}

async function handleCreateTicketFromForm(index: number) {
  if (!reportForm.id) {
    message.warning('Simpan laporan terlebih dahulu sebelum membuat tiket');
    return;
  }
  const saved = reports.value.find((r) => String(r.id) === String(reportForm.id));
  if (!saved) return;
  try {
    const t = await buatTiketDariItem(saved, index);
    const refreshed = reports.value.find((r) => String(r.id) === String(saved.id));
    if (refreshed) {
      reportForm.entries = reportItems(refreshed).map((e) => ({
        ...e,
        catatan: e.catatan || '',
        foto: Array.isArray(e.foto) ? [...e.foto] : [],
      }));
    }
    message.success(`Tiket maintenance ${t.nomor || ''} dibuat`);
  } catch (err: any) {
    message.warning(err?.message || 'Gagal membuat tiket');
  }
}

function openEdit(r: ReportRow) {
  reportDetailOpen.value = false;
  openReportForm((r.jenis as any) || 'Kebersihan', r);
}
</script>

<template>
  <a-modal
    v-model:open="reportFormOpen"
    :footer="null"
    :width="860"
    wrap-class-name="kb-modal-wrap"
    :title="reportForm.id ? 'Edit Laporan Warehouse' : 'Buat Laporan Warehouse'"
  >
    <div class="kb-form">
      <div class="kb-grid-3">
        <div class="kb-field">
          <label>Jenis</label>
          <select v-model="reportForm.jenis" class="kb-input" :disabled="!!reportForm.id" @change="onJenisChange">
            <option value="Kebersihan">Kebersihan (Harian)</option>
            <option value="Maintenance">Maintenance (Mingguan / Preventif)</option>
            <option value="Security">Security</option>
          </select>
        </div>
        <div class="kb-field">
          <label>Nomor Laporan</label>
          <input v-model="reportForm.nomor" class="kb-input" readonly placeholder="Otomatis saat disimpan" />
        </div>
        <div class="kb-field">
          <label>Petugas</label>
          <input v-model="reportForm.petugas" class="kb-input" readonly />
        </div>
        <div class="kb-field">
          <label>Tanggal</label>
          <input v-model="reportForm.tanggal" type="date" class="kb-input" />
        </div>
        <div class="kb-field">
          <label>Jam</label>
          <input v-model="reportForm.jam" type="time" class="kb-input" />
        </div>
        <div class="kb-field">
          <label>Status</label>
          <input :value="reportForm.status" class="kb-input" readonly />
        </div>
        <div class="kb-field">
          <label>Warehouse <span class="kb-req">*</span></label>
          <select v-model="reportForm.warehouseId" class="kb-input" @change="onWarehouseChange">
            <option value="">— Pilih Warehouse —</option>
            <option v-for="w in activeWarehouses()" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
          </select>
        </div>
        <div class="kb-field">
          <label>Area <span v-if="reportForm.jenis === 'Kebersihan'" class="kb-req">*</span><span v-else class="kb-muted">(opsional)</span></label>
          <select v-model="reportForm.areaId" class="kb-input">
            <option value="">{{ reportForm.jenis === 'Maintenance' ? '— Semua Area / Tanpa Area —' : '— Pilih Area —' }}</option>
            <option v-for="a in reportAreaOptions" :key="a.id" :value="String(a.id)">{{ a.nama }}</option>
          </select>
        </div>
      </div>

      <div class="kb-check-section-head">
        <div class="kb-section-title">Laporan Pemeriksaan</div>
        <button
          type="button"
          class="kb-btn kb-btn-sm kb-btn-primary"
          :disabled="!availableChecklistItems.length"
          @click="addItemOpen = !addItemOpen"
        >
          <LucidePlus :size="13" /> Tambah Pemeriksaan
        </button>
      </div>
      <div v-if="addItemOpen" class="kb-picker-box">
        <div class="kb-picker-head">
          <b>Pilih Item Pemeriksaan</b>
          <button type="button" class="kb-link" @click="addItemOpen = false">Tutup</button>
        </div>
        <div v-if="!availableChecklistItems.length" class="kb-muted">Semua item pemeriksaan sudah ditambahkan.</div>
        <div v-else class="kb-picker-list">
          <button
            v-for="item in availableChecklistItems"
            :key="item.itemId + '-' + item.nama"
            type="button"
            class="kb-picker-item"
            @click="addChecklistItem(item)"
          >
            <LucidePlus :size="14" /> {{ item.nama }}
          </button>
        </div>
      </div>
      <div v-if="!reportForm.entries.length" class="kb-empty-box" style="padding: 16px">
        <p>Belum ada item pemeriksaan. Klik <b>Tambah Pemeriksaan</b> lalu pilih item.</p>
      </div>
      <div v-else class="kb-check-list">
        <div v-for="(entry, idx) in reportForm.entries" :key="entry.itemId + '-' + idx" class="kb-check-row">
          <div class="kb-check-head">
            <span class="kb-check-no">{{ idx + 1 }}</span>
            <span class="kb-check-name">{{ entry.nama }}</span>
            <select v-model="entry.status" class="kb-input kb-status-select" :class="badgeClass(entry.status)">
              <option value="OK">OK</option>
              <option value="Tidak OK">Tidak OK</option>
              <option value="Tidak Berlaku">Tidak Berlaku</option>
            </select>
            <button
              v-if="!entry.tiketId"
              type="button"
              class="kb-btn kb-btn-sm kb-btn-danger"
              title="Hapus item pemeriksaan"
              @click="removeChecklistEntry(idx)"
            >
              <LucideTrash2 :size="13" />
            </button>
          </div>
          <template v-if="entry.status === 'Tidak OK'">
            <textarea
              v-model="entry.catatan"
              class="kb-input kb-textarea"
              rows="2"
              placeholder="Catatan temuan (wajib diisi untuk Tidak OK)"
            />
            <PhotoPicker
              v-model="entry.foto"
              label="Foto Temuan (wajib)"
              :max="5"
              :min="1"
              hint="Maks 5 foto, JPG/PNG, otomatis dikompres"
            />
            <div class="kb-check-extra">
              <span v-if="entry.tiketId" class="kb-badge teal">Tiket: {{ entry.tiketNomor || entry.tiketId }}</span>
              <button
                v-else
                type="button"
                class="kb-btn kb-btn-sm kb-btn-warn"
                :disabled="!reportForm.id"
                @click="handleCreateTicketFromForm(idx)"
              >
                <LucidePlus :size="13" /> Buat Tiket Maintenance
              </button>
            </div>
          </template>
        </div>
      </div>

      <div class="kb-field">
        <label>Catatan Umum</label>
        <textarea v-model="reportForm.catatan" class="kb-input kb-textarea" rows="2" placeholder="Catatan tambahan pemeriksaan" />
      </div>

      <div class="kb-field">
        <PhotoPicker
          v-model="reportForm.foto"
          :label="reportForm.jenis === 'Kebersihan' ? 'Foto Area (minimal 1)' : 'Foto Lokasi (opsional)'"
          :max="5"
          :min="reportForm.jenis === 'Kebersihan' ? 1 : 0"
          hint="Maks 5 foto per area, JPG/PNG maks 5 MB, otomatis dikompres"
        />
      </div>

      <div class="kb-modal-footer">
        <button type="button" class="kb-btn" @click="reportFormOpen = false">Batal</button>
        <button type="button" class="kb-btn" :disabled="reportSaving" @click="handleSave('Draft')">
          <LucideFilePenLine :size="14" /> Simpan Draft
        </button>
        <button type="button" class="kb-btn kb-btn-primary" :disabled="reportSaving" @click="handleSave('Dikirim')">
          <LucideSend :size="14" /> Kirim Laporan
        </button>
      </div>
    </div>
  </a-modal>

  <a-modal
    v-model:open="reportDetailOpen"
    :footer="null"
    :width="820"
    wrap-class-name="kb-modal-wrap"
    :title="`Detail Laporan ${detailReport?.nomor || ''}`"
  >
    <div v-if="detailReport" class="kb-detail">
      <div class="kb-detail-top">
        <span class="kb-badge" :class="badgeClass(detailReport.status)">{{ detailReport.status }}</span>
        <span class="kb-badge indigo">Skor {{ detailReport.skor ?? 0 }}%</span>
        <div class="kb-detail-actions">
          <button type="button" class="kb-btn kb-btn-sm" @click="previewReportPdf(detailReport)">
            <LucideDownload :size="13" /> PDF
          </button>
          <button v-if="canEditReport(detailReport)" type="button" class="kb-btn kb-btn-sm" @click="openEdit(detailReport)">
            <LucideFilePenLine :size="13" /> Edit
          </button>
          <button
            v-if="isAdmin || ['Draft', 'Perlu Perbaikan'].includes(String(detailReport.status))"
            type="button"
            class="kb-btn kb-btn-sm kb-btn-danger"
            @click="handleDeleteReport(detailReport)"
          >
            <LucideTrash2 :size="13" /> Hapus
          </button>
        </div>
      </div>

      <div class="kb-info-grid">
        <div><small>Jenis</small><b>{{ detailReport.jenis }}</b></div>
        <div><small>Tanggal / Jam</small><b>{{ fmtTgl(detailReport.tanggal) }} · {{ detailReport.jam || '-' }}</b></div>
        <div><small>Warehouse</small><b>{{ detailReport.warehouseNama || '-' }}</b></div>
        <div><small>Area</small><b>{{ detailReport.areaNama || '-' }}</b></div>
        <div><small>Petugas</small><b>{{ detailReport.petugas || '-' }}</b></div>
        <div><small>Supervisor</small><b>{{ detailReport.supervisor || '-' }}</b></div>
        <div v-if="detailReport.verifiedAt"><small>Diverifikasi</small><b>{{ fmtDateTime(detailReport.verifiedAt) }}</b></div>
      </div>

      <div class="kb-section-title">Laporan Pemeriksaan</div>
      <div class="kb-detail-checks">
        <div v-for="(entry, idx) in detailItems" :key="idx" class="kb-detail-check">
          <div class="kb-check-head">
            <span class="kb-check-no">{{ idx + 1 }}</span>
            <span class="kb-check-name">{{ entry.nama }}</span>
            <span class="kb-badge" :class="badgeClass(entry.status)">{{ entry.status }}</span>
          </div>
          <div v-if="entry.catatan" class="kb-detail-note">Catatan: {{ entry.catatan }}</div>
          <div v-if="entry.foto?.length" class="kb-photo-strip">
            <a v-for="(u, i) in entry.foto" :key="i" :href="u" target="_blank" rel="noopener">
              <img :src="u" class="kb-mini-img" alt="Foto temuan" />
            </a>
          </div>
          <div v-if="entry.status === 'Tidak OK'" class="kb-check-extra">
            <span v-if="entry.tiketId" class="kb-badge teal">Tiket: {{ entry.tiketNomor || entry.tiketId }}</span>
            <button
              v-else
              type="button"
              class="kb-btn kb-btn-sm kb-btn-warn"
              @click="handleCreateTicket(detailReport, idx)"
            >
              <LucidePlus :size="13" /> Buat Tiket Maintenance
            </button>
          </div>
        </div>
      </div>

      <div v-if="detailReport.catatan" class="kb-detail-note">Catatan Umum: {{ detailReport.catatan }}</div>
      <div v-if="detailReport.catatanSupervisor" class="kb-detail-note warn">
        Catatan Supervisor: {{ detailReport.catatanSupervisor }}
      </div>

      <template v-if="detailFotos.length">
        <div class="kb-section-title">Foto Area</div>
        <div class="kb-photo-strip">
          <a v-for="(u, i) in detailFotos" :key="i" :href="u" target="_blank" rel="noopener">
            <img :src="u" class="kb-mini-img" alt="Foto area" />
          </a>
        </div>
      </template>

      <div v-if="isSupervisor && ['Dikirim', 'Perlu Perbaikan', 'Disetujui'].includes(String(detailReport.status))" class="kb-review-box">
        <div class="kb-section-title">Persetujuan Supervisor</div>
        <textarea
          v-model="reviewCatatan"
          class="kb-input kb-textarea"
          rows="2"
          placeholder="Catatan supervisor (wajib jika perlu perbaikan)"
        />
        <div class="kb-modal-footer">
          <button
            v-if="detailReport.status === 'Dikirim'"
            type="button"
            class="kb-btn kb-btn-warn"
            @click="handleApprove('revisi')"
          >
            Perlu Perbaikan
          </button>
          <button
            v-if="detailReport.status === 'Dikirim'"
            type="button"
            class="kb-btn kb-btn-success"
            @click="handleApprove('setuju')"
          >
            <LucideCheck :size="14" /> Setujui
          </button>
          <button
            v-if="['Disetujui', 'Perlu Perbaikan'].includes(String(detailReport.status))"
            type="button"
            class="kb-btn kb-btn-success"
            @click="handleApprove('selesai')"
          >
            <LucideCheck :size="14" /> Tandai Selesai
          </button>
        </div>
      </div>
    </div>
  </a-modal>
</template>

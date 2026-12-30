<script lang="ts" setup>
/**
 * Report Warehouse & Maintenance Warehouse (FCL)
 * Menu: Organisasi & SDM → Kebersihan & Maintenance.
 */
import { onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { LucideDownload, LucideRefreshCw, LucideUpload } from '@vben/icons';

import { message } from 'ant-design-vue';

import DashboardTab from './dashboard-tab.vue';
import {
  closePdfPreview,
  dismissedNotif,
  downloadCurrentPdf,
  isAdmin,
  loadAll,
  loadError,
  loading,
  namaAkun,
  notifications,
  notifOpen,
  pdfBlob,
  pdfLoading,
  pdfName,
  pdfOpen,
  pdfUrl,
  pendingMaintSub,
  pendingTicketId,
  reports,
  roleLabel,
  shareCurrentPdf,
  type NotifItem,
} from './kebersihan-core';
import MaintenanceTab from './maintenance-tab.vue';
import ReportModals from './report-modals.vue';
import ReportTab from './report-tab.vue';
import { openReportDetail } from './report-ui';
import SettingsTab from './settings-tab.vue';

const activeTab = ref<'dashboard' | 'maintenance' | 'report' | 'settings'>('dashboard');

function handleNotif(n: NotifItem) {
  dismissedNotif.value = new Set([...dismissedNotif.value, n.id]);
  notifOpen.value = false;
  if (n.tab === 'report') {
    activeTab.value = 'report';
    if (n.refId) {
      const found = reports.value.find((r) => String(r.id) === String(n.refId));
      if (found) openReportDetail(found);
    }
  } else if (n.tab === 'maintenance') {
    activeTab.value = 'maintenance';
    if (n.sub === 'preventif') {
      pendingMaintSub.value = 'preventif';
    } else {
      pendingMaintSub.value = 'tiket';
      if (n.refId) pendingTicketId.value = n.refId;
    }
  }
}

function markAllRead() {
  const ids = notifications.value.map((n) => n.id);
  dismissedNotif.value = new Set([...dismissedNotif.value, ...ids]);
}

async function refreshAll() {
  await loadAll();
  if (loadError.value) message.error(loadError.value);
  else message.success('Data diperbarui');
}

function tabClass(tab: string) {
  return { active: activeTab.value === tab };
}

onMounted(() => {
  void loadAll();
});
</script>

<template>
  <Page>
    <div class="kb-page">
      <div class="kb-header">
        <div class="kb-header-left">
          <div class="kb-title">Report Warehouse &amp; Maintenance</div>
          <div class="kb-sub">Organisasi &amp; SDM · {{ namaAkun }} · <span class="kb-role-chip">{{ roleLabel }}</span></div>
        </div>
        <div class="kb-header-right">
          <button type="button" class="kb-btn kb-btn-sm" title="Muat ulang data" @click="refreshAll">
            <LucideRefreshCw :size="14" /> <span class="kb-hide-xs">Refresh</span>
          </button>
          <div class="kb-notif-wrap">
            <button type="button" class="kb-btn kb-btn-sm kb-notif-btn" @click="notifOpen = !notifOpen">
              🔔 Notifikasi
              <span v-if="notifications.length" class="kb-notif-dot">{{ notifications.length }}</span>
            </button>
            <div v-if="notifOpen" class="kb-notif-panel">
              <div class="kb-notif-panel-head">
                <b>Notifikasi ({{ notifications.length }})</b>
                <button v-if="notifications.length" type="button" class="kb-link" @click="markAllRead">Tandai semua dibaca</button>
              </div>
              <div v-if="!notifications.length" class="kb-empty">Tidak ada notifikasi baru.</div>
              <div v-else class="kb-notif-list">
                <button
                  v-for="n in notifications"
                  :key="n.id"
                  type="button"
                  class="kb-notif-item"
                  @click="handleNotif(n)"
                >
                  <span class="kb-notif-type">{{ n.type }}</span>
                  <b>{{ n.title }}</b>
                  <span class="kb-muted">{{ n.desc }}</span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="kb-tabs">
        <button type="button" class="kb-tab-btn" :class="tabClass('dashboard')" @click="activeTab = 'dashboard'">📊 Dashboard</button>
        <button type="button" class="kb-tab-btn" :class="tabClass('report')" @click="activeTab = 'report'">📋 Report Warehouse</button>
        <button type="button" class="kb-tab-btn" :class="tabClass('maintenance')" @click="activeTab = 'maintenance'">🔧 Maintenance</button>
        <button v-if="isAdmin" type="button" class="kb-tab-btn" :class="tabClass('settings')" @click="activeTab = 'settings'">⚙️ Pengaturan</button>
      </div>

      <div v-if="loading" class="kb-loading">Memuat data Report Warehouse &amp; Maintenance…</div>
      <div v-else-if="loadError" class="kb-empty-box">
        <p class="kb-text-danger">Gagal memuat data: {{ loadError }}</p>
        <button type="button" class="kb-btn kb-btn-primary" @click="refreshAll">Coba Lagi</button>
      </div>
      <template v-else>
        <DashboardTab v-if="activeTab === 'dashboard'" />
        <ReportTab v-else-if="activeTab === 'report'" />
        <MaintenanceTab v-else-if="activeTab === 'maintenance'" />
        <SettingsTab v-else-if="activeTab === 'settings' && isAdmin" />
      </template>

      <ReportModals />

      <a-modal
        :open="pdfOpen"
        :footer="null"
        :width="920"
        wrap-class-name="kb-modal-wrap"
        :title="pdfName || 'Preview PDF'"
        @cancel="closePdfPreview"
      >
        <div class="kb-pdf-wrap">
          <div v-if="pdfLoading" class="kb-loading">Membuat PDF…</div>
          <iframe v-else-if="pdfUrl" :src="pdfUrl" class="kb-pdf-frame" title="Preview PDF"></iframe>
          <div class="kb-modal-footer">
            <button type="button" class="kb-btn" @click="closePdfPreview">Tutup</button>
            <button type="button" class="kb-btn" :disabled="!pdfBlob" @click="downloadCurrentPdf">
              <LucideDownload :size="14" /> Download PDF
            </button>
            <button type="button" class="kb-btn kb-btn-primary" :disabled="!pdfBlob" @click="shareCurrentPdf">
              <LucideUpload :size="14" /> Bagikan
            </button>
          </div>
        </div>
      </a-modal>
    </div>
  </Page>
</template>

<style>
/* Gaya global berprefiks kb- agar dipakai seluruh komponen tab kebersihan. */
.kb-page { display: flex; flex-direction: column; gap: 12px; color: hsl(var(--foreground)); }
.kb-header { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.kb-title { font-size: 20px; font-weight: 800; line-height: 1.25; }
.kb-sub { font-size: 12px; color: hsl(var(--muted-foreground)); margin-top: 2px; }
.kb-role-chip { display: inline-block; padding: 1px 8px; border-radius: 999px; background: rgba(59, 130, 246, 0.12); color: #1d4ed8; font-weight: 700; }
.kb-header-right { display: flex; align-items: center; gap: 8px; position: relative; }
.kb-notif-wrap { position: relative; }
.kb-notif-btn { position: relative; }
.kb-notif-dot { display: inline-flex; align-items: center; justify-content: center; min-width: 18px; height: 18px; padding: 0 5px; border-radius: 999px; background: #dc2626; color: #fff; font-size: 10px; font-weight: 800; }
.kb-notif-panel { position: absolute; right: 0; top: calc(100% + 6px); width: min(360px, 92vw); max-height: 70vh; overflow-y: auto; background: hsl(var(--background)); border: 1px solid hsl(var(--border)); border-radius: 12px; box-shadow: 0 12px 30px rgba(15, 23, 42, 0.18); z-index: 3000; padding: 10px; }
.kb-notif-panel-head { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; font-size: 13px; }
.kb-link { border: 0; background: transparent; color: #1d4ed8; font-size: 11px; cursor: pointer; font-weight: 600; }
.kb-notif-list { display: flex; flex-direction: column; gap: 6px; }
.kb-notif-item { display: flex; flex-direction: column; gap: 2px; text-align: left; border: 1px solid hsl(var(--border)); border-radius: 10px; padding: 8px 10px; background: hsl(var(--background)); color: hsl(var(--foreground)); cursor: pointer; font-size: 12px; }
.kb-notif-item:hover { border-color: #93c5fd; background: rgba(59, 130, 246, 0.06); }
.kb-notif-type { font-size: 10px; font-weight: 800; text-transform: uppercase; letter-spacing: .4px; color: #1d4ed8; }
.kb-tabs { display: flex; gap: 8px; overflow-x: auto; padding-bottom: 2px; border-bottom: 1px solid hsl(var(--border)); }
.kb-tab-btn { border: 0; background: transparent; color: hsl(var(--muted-foreground)); font-size: 13px; font-weight: 700; padding: 9px 12px; border-bottom: 2px solid transparent; cursor: pointer; white-space: nowrap; border-radius: 8px 8px 0 0; }
.kb-tab-btn.active { color: #1d4ed8; border-bottom-color: #1d4ed8; background: rgba(59, 130, 246, 0.06); }
.kb-subtabs { display: flex; gap: 6px; flex-wrap: wrap; }
.kb-subtabs button { border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 12px; font-weight: 600; padding: 7px 12px; border-radius: 999px; cursor: pointer; }
.kb-subtabs button.active { background: #1d4ed8; border-color: #1d4ed8; color: #fff; }
.kb-tab-body { display: flex; flex-direction: column; gap: 12px; }
.kb-toolbar { display: flex; justify-content: space-between; align-items: flex-start; gap: 10px; flex-wrap: wrap; }
.kb-toolbar-title { font-size: 16px; font-weight: 800; }
.kb-toolbar-actions { display: flex; gap: 6px; flex-wrap: wrap; }
.kb-filter-bar { display: flex; gap: 10px; flex-wrap: wrap; align-items: flex-end; background: hsl(var(--background)); border: 1px solid hsl(var(--border)); border-radius: 12px; padding: 10px 12px; }
.kb-filter-actions { display: flex; gap: 6px; flex-wrap: wrap; margin-left: auto; }
.kb-field { display: flex; flex-direction: column; gap: 4px; min-width: 0; }
.kb-field > label { font-size: 11px; font-weight: 700; color: hsl(var(--muted-foreground)); text-transform: uppercase; letter-spacing: .3px; }
.kb-field-inline { min-width: 140px; }
.kb-grow { flex: 1 1 200px; }
.kb-input { width: 100%; box-sizing: border-box; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); border-radius: 8px; padding: 8px 10px; font-size: 13px; outline: none; min-height: 36px; }
.kb-input:focus { border-color: #3b82f6; box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.15); }
.kb-input[readonly] { background: hsl(var(--muted)); }
.kb-textarea { resize: vertical; min-height: 64px; }
.kb-req { color: #dc2626; }
.kb-muted { color: hsl(var(--muted-foreground)); font-size: 12px; }
.kb-text-danger { color: #dc2626; font-weight: 700; font-size: 12px; }
.kb-btn { display: inline-flex; align-items: center; justify-content: center; gap: 5px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); border-radius: 8px; padding: 8px 12px; font-size: 13px; font-weight: 600; cursor: pointer; white-space: nowrap; }
.kb-btn:hover { background: hsl(var(--muted)); }
.kb-btn:disabled { opacity: .55; cursor: not-allowed; }
.kb-btn-sm { padding: 6px 9px; font-size: 12px; }
.kb-btn-primary { background: #1d4ed8; border-color: #1d4ed8; color: #fff; }
.kb-btn-primary:hover { background: #1e40af; }
.kb-btn-success { background: #16a34a; border-color: #16a34a; color: #fff; }
.kb-btn-success:hover { background: #15803d; }
.kb-btn-warn { background: #d97706; border-color: #d97706; color: #fff; }
.kb-btn-warn:hover { background: #b45309; }
.kb-btn-danger { color: #dc2626; border-color: #fecaca; }
.kb-btn-danger:hover { background: #fee2e2; }
.kb-badge { display: inline-flex; align-items: center; gap: 3px; padding: 2px 8px; border-radius: 999px; font-size: 11px; font-weight: 700; white-space: nowrap; background: #e5e7eb; color: #374151; }
.kb-badge.gray { background: #e5e7eb; color: #374151; }
.kb-badge.blue { background: #dbeafe; color: #1d4ed8; }
.kb-badge.green { background: #dcfce7; color: #15803d; }
.kb-badge.orange { background: #ffedd5; color: #c2410c; }
.kb-badge.teal { background: #ccfbf1; color: #0f766e; }
.kb-badge.indigo { background: #e0e7ff; color: #4338ca; }
.kb-badge.purple { background: #f3e8ff; color: #7e22ce; }
.kb-badge.red { background: #fee2e2; color: #b91c1c; }
.kb-form { display: flex; flex-direction: column; gap: 12px; }
.kb-grid-2 { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
.kb-grid-3 { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
.kb-modal-footer { display: flex; justify-content: flex-end; gap: 8px; flex-wrap: wrap; padding-top: 4px; }
.kb-section-title { font-size: 12px; font-weight: 800; text-transform: uppercase; letter-spacing: .4px; color: hsl(var(--muted-foreground)); margin-top: 4px; }
.kb-check-section-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; flex-wrap: wrap; }
.kb-picker-box { border: 1px dashed hsl(var(--primary) / 0.5); border-radius: 10px; padding: 10px; background: hsl(var(--primary) / 0.04); display: flex; flex-direction: column; gap: 8px; }
.kb-picker-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; font-size: 12px; }
.kb-picker-list { display: flex; flex-direction: column; gap: 6px; max-height: 220px; overflow: auto; }
.kb-picker-item { display: flex; align-items: center; gap: 8px; text-align: left; padding: 9px 10px; border: 1px solid hsl(var(--border)); border-radius: 8px; background: hsl(var(--background)); color: inherit; cursor: pointer; font-size: 12.5px; }
.kb-picker-item:hover { border-color: hsl(var(--primary)); background: hsl(var(--primary) / 0.08); }
.kb-check-list { display: flex; flex-direction: column; gap: 8px; }
.kb-check-row { border: 1px solid hsl(var(--border)); border-radius: 10px; padding: 10px; display: flex; flex-direction: column; gap: 8px; }
.kb-check-head { display: flex; align-items: center; gap: 8px; }
.kb-check-no { display: inline-flex; align-items: center; justify-content: center; min-width: 22px; height: 22px; border-radius: 999px; background: hsl(var(--muted)); font-size: 11px; font-weight: 700; }
.kb-check-name { flex: 1; font-size: 13px; font-weight: 600; }
.kb-status-select { width: auto; min-width: 120px; }
.kb-status-select.oranges { background: #ffedd5; color: #c2410c; }
.kb-check-extra { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.kb-detail { display: flex; flex-direction: column; gap: 10px; }
.kb-detail-top { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.kb-detail-actions { margin-left: auto; display: flex; gap: 6px; flex-wrap: wrap; }
.kb-detail-title { font-size: 16px; font-weight: 800; margin: 0; }
.kb-info-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px 12px; background: hsl(var(--muted)); border-radius: 10px; padding: 10px 12px; }
.kb-info-grid > div { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.kb-info-grid small { font-size: 10px; color: hsl(var(--muted-foreground)); text-transform: uppercase; letter-spacing: .3px; }
.kb-info-grid b { font-size: 12.5px; word-break: break-word; }
.kb-detail-checks { display: flex; flex-direction: column; gap: 6px; }
.kb-detail-check { border: 1px solid hsl(var(--border)); border-radius: 10px; padding: 8px 10px; display: flex; flex-direction: column; gap: 6px; }
.kb-detail-note { font-size: 12.5px; background: hsl(var(--muted)); border-radius: 8px; padding: 8px 10px; white-space: pre-wrap; word-break: break-word; }
.kb-detail-note.warn { background: #fff7ed; color: #9a3412; border: 1px solid #fed7aa; }
.kb-photo-strip { display: flex; flex-wrap: wrap; gap: 8px; }
.kb-mini-img { width: 84px; height: 84px; object-fit: cover; border-radius: 8px; border: 1px solid hsl(var(--border)); display: block; }
.kb-review-box { border: 1px dashed #93c5fd; background: rgba(59, 130, 246, 0.04); border-radius: 12px; padding: 12px; display: flex; flex-direction: column; gap: 10px; }
.kb-stats-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; }
.kb-stat-card { border: 1px solid hsl(var(--border)); border-top: 4px solid #3b82f6; border-radius: 12px; padding: 12px; background: hsl(var(--background)); display: flex; flex-direction: column; gap: 4px; }
.kb-stat-card.indigo { border-top-color: #6366f1; }
.kb-stat-card.green { border-top-color: #16a34a; }
.kb-stat-card.orange { border-top-color: #f59e0b; }
.kb-stat-label { font-size: 11px; color: hsl(var(--muted-foreground)); font-weight: 700; text-transform: uppercase; letter-spacing: .3px; }
.kb-stat-value { font-size: 24px; font-weight: 800; line-height: 1.1; }
.kb-stat-money { font-size: 17px; }
.kb-stat-sub { font-size: 11px; color: hsl(var(--muted-foreground)); }
.kb-two-col { display: grid; grid-template-columns: minmax(0, 1.3fr) minmax(0, 1fr); gap: 12px; }
.kb-panel { border: 1px solid hsl(var(--border)); border-radius: 12px; background: hsl(var(--background)); padding: 12px; display: flex; flex-direction: column; gap: 10px; }
.kb-panel-title { font-size: 14px; font-weight: 800; }
.kb-bar-row { display: flex; flex-direction: column; gap: 4px; }
.kb-bar-head { display: flex; justify-content: space-between; font-size: 12.5px; gap: 8px; }
.kb-bar-head b.low { color: #dc2626; }
.kb-bar-head small { color: hsl(var(--muted-foreground)); font-weight: 400; }
.kb-bar-track { height: 9px; border-radius: 999px; background: hsl(var(--muted)); overflow: hidden; }
.kb-bar-fill { height: 100%; border-radius: 999px; background: linear-gradient(90deg, #22c55e, #16a34a); }
.kb-bar-fill.mid { background: linear-gradient(90deg, #fbbf24, #f59e0b); }
.kb-bar-fill.low { background: linear-gradient(90deg, #f87171, #dc2626); }
.kb-status-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(120px, 1fr)); gap: 8px; }
.kb-status-card { border: 1px solid hsl(var(--border)); border-radius: 10px; padding: 8px 10px; display: flex; flex-direction: column; gap: 4px; align-items: flex-start; }
.kb-status-card b { font-size: 20px; }
.kb-finding-list { display: flex; flex-direction: column; gap: 8px; }
.kb-finding-row { display: flex; justify-content: space-between; align-items: center; gap: 8px; border: 1px solid hsl(var(--border)); border-radius: 10px; padding: 8px 10px; }
.kb-finding-main { display: flex; flex-direction: column; gap: 3px; min-width: 0; }
.kb-finding-head { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; font-size: 12px; }
.kb-finding-detail { font-size: 12px; color: hsl(var(--muted-foreground)); word-break: break-word; }
.kb-table-wrap { overflow-x: auto; border: 1px solid hsl(var(--border)); border-radius: 12px; background: hsl(var(--background)); }
.kb-table { width: 100%; border-collapse: collapse; font-size: 12.5px; min-width: 640px; }
.kb-table th { text-align: left; font-size: 11px; text-transform: uppercase; letter-spacing: .3px; color: hsl(var(--muted-foreground)); background: hsl(var(--muted)); padding: 8px 10px; white-space: nowrap; }
.kb-table td { padding: 8px 10px; border-top: 1px solid hsl(var(--border)); vertical-align: middle; }
.kb-table-actions { display: flex; gap: 5px; flex-wrap: wrap; }
.kb-card-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 10px; }
.kb-item-card { border: 1px solid hsl(var(--border)); border-radius: 12px; background: hsl(var(--background)); padding: 12px; display: flex; flex-direction: column; gap: 8px; }
.kb-item-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 8px; }
.kb-item-title { font-size: 14px; font-weight: 800; }
.kb-ticket-title { font-size: 13px; font-weight: 600; margin-top: 2px; }
.kb-item-meta { display: flex; flex-wrap: wrap; gap: 4px 8px; font-size: 12px; color: hsl(var(--muted-foreground)); align-items: center; }
.kb-item-meta b { color: hsl(var(--foreground)); }
.kb-card-actions { display: flex; gap: 6px; flex-wrap: wrap; margin-top: 2px; }
.kb-empty { text-align: center; color: hsl(var(--muted-foreground)); font-size: 12.5px; padding: 12px; }
.kb-empty-box { border: 1px dashed hsl(var(--border)); border-radius: 12px; padding: 24px 16px; display: flex; flex-direction: column; align-items: center; gap: 8px; color: hsl(var(--muted-foreground)); }
.kb-loading { padding: 28px 12px; text-align: center; color: hsl(var(--muted-foreground)); font-size: 13px; }
.kb-timeline { display: flex; flex-direction: column; gap: 8px; }
.kb-timeline-row { display: flex; gap: 8px; align-items: flex-start; font-size: 12px; border-left: 2px solid hsl(var(--border)); padding-left: 10px; }
.kb-timeline-note { color: hsl(var(--muted-foreground)); font-size: 12px; margin-top: 2px; white-space: pre-wrap; }
.kb-pdf-wrap { display: flex; flex-direction: column; gap: 10px; }
.kb-pdf-frame { width: 100%; height: min(72vh, 760px); border: 1px solid hsl(var(--border)); border-radius: 8px; background: #f8fafc; }
.kb-modal-wrap .ant-modal { max-width: 96vw; }
.kb-modal-wrap .ant-modal-body { max-height: 78vh; overflow-y: auto; }
@media (max-width: 900px) {
  .kb-stats-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .kb-two-col { grid-template-columns: 1fr; }
  .kb-info-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 640px) {
  .kb-title { font-size: 17px; }
  .kb-hide-xs { display: none; }
  .kb-grid-2, .kb-grid-3 { grid-template-columns: 1fr; }
  .kb-field-inline { min-width: 0; flex: 1 1 100%; }
  .kb-filter-actions { width: 100%; margin-left: 0; }
  .kb-filter-actions .kb-btn { flex: 1; }
  .kb-stats-grid { grid-template-columns: 1fr 1fr; gap: 8px; }
  .kb-stat-value { font-size: 20px; }
  .kb-card-grid { grid-template-columns: 1fr; }
  .kb-check-head { flex-wrap: wrap; }
  .kb-status-select { width: 100%; }
  .kb-modal-wrap .ant-modal { margin: 8px auto; }
  .kb-pdf-frame { height: 62vh; }
  .kb-finding-row { flex-direction: column; align-items: flex-start; }
}
</style>

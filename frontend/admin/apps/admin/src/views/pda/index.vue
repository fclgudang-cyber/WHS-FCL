<script lang="ts" setup>
/**
 * Mode PDA / Native handheld — shell utama.
 * Empat tab operasional dengan navigasi bawah, tanpa sidebar admin.
 */
import { computed, onMounted, onUnmounted, ref } from 'vue';

import { IconifyIcon } from '@vben/icons';

import { useRouter } from 'vue-router';

import dayjs from 'dayjs';

import PdaAssetSo from './components/pda-asset-so.vue';
import PdaHome from './components/pda-home.vue';
import PdaStockCheck from './components/pda-stock-check.vue';
import PdaStockOpname from './components/pda-stock-opname.vue';
import { operatorName } from './use-pda';

const tabs = [
  { key: 'home', label: 'Beranda', icon: 'lucide:home', comp: PdaHome },
  {
    key: 'asset',
    label: 'Asset SO',
    icon: 'lucide:clipboard-check',
    comp: PdaAssetSo,
  },
  {
    key: 'stock',
    label: 'Cek Stock',
    icon: 'lucide:package-search',
    comp: PdaStockCheck,
  },
  {
    key: 'opname',
    label: 'SO Barang',
    icon: 'lucide:list-checks',
    comp: PdaStockOpname,
  },
] as const;

type TabKey = (typeof tabs)[number]['key'];

const router = useRouter();
const active = ref<TabKey>('home');
const now = ref(dayjs());
const operator = operatorName();

let clockTimer: ReturnType<typeof setInterval> | null = null;

const current = computed(
  () => tabs.find((t) => t.key === active.value)!.comp,
);

function goAdmin() {
  void router.push('/warehouse/dashboard');
}

onMounted(() => {
  clockTimer = setInterval(() => {
    now.value = dayjs();
  }, 30_000);
});

onUnmounted(() => {
  if (clockTimer) clearInterval(clockTimer);
});
</script>

<template>
  <div class="pda-app">
    <header class="pda-topbar">
      <div class="pda-brand">
        <div class="pda-brand-logo">
          <IconifyIcon icon="lucide:scan-barcode" />
        </div>
        <div class="pda-brand-text">
          <div class="pda-brand-name">GhostWMS <span>PDA</span></div>
          <div class="pda-brand-sub">
            {{ operator }} · {{ now.format('DD MMM HH:mm') }}
          </div>
        </div>
      </div>
      <button class="pda-topbar-btn" type="button" @click="goAdmin">
        <IconifyIcon icon="lucide:monitor" />
        <span>Admin</span>
      </button>
    </header>

    <main class="pda-main">
      <KeepAlive>
        <component :is="current" />
      </KeepAlive>
    </main>

    <nav class="pda-nav">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        class="pda-nav-item"
        :class="{ 'pda-nav-active': active === tab.key }"
        type="button"
        @click="active = tab.key"
      >
        <IconifyIcon class="pda-nav-icon" :icon="tab.icon" />
        <span class="pda-nav-label">{{ tab.label }}</span>
      </button>
    </nav>
  </div>
</template>

<style>
.pda-app,
.pda-app *,
.pda-app *::before,
.pda-app *::after {
  box-sizing: border-box;
}

.pda-app {
  --pda-bg: #eef2f7;
  --pda-card: #ffffff;
  --pda-border: #e2e8f0;
  --pda-primary: #2563eb;
  --pda-primary-soft: #dbeafe;
  --pda-ok: #15803d;
  --pda-warn: #b45309;
  --pda-danger: #b91c1c;
  --pda-text: #0f172a;
  --pda-muted: #64748b;

  display: flex;
  flex-direction: column;
  min-height: 100vh;
  max-width: 720px;
  margin: 0 auto;
  background: var(--pda-bg);
  color: var(--pda-text);
  font-family:
    'Inter', 'Segoe UI', system-ui, -apple-system, sans-serif;
  -webkit-tap-highlight-color: transparent;
}

.pda-topbar {
  position: sticky;
  top: 0;
  z-index: 30;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 14px;
  background: linear-gradient(135deg, #0f172a, #1e3a8a);
  color: #fff;
  box-shadow: 0 6px 18px rgba(15, 23, 42, 0.18);
}

.pda-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.pda-brand-logo {
  display: grid;
  width: 38px;
  height: 38px;
  place-items: center;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.14);
  color: #93c5fd;
  font-size: 21px;
}

.pda-brand-text {
  min-width: 0;
}

.pda-brand-name {
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 0.2px;
}

.pda-brand-name span {
  color: #93c5fd;
}

.pda-brand-sub {
  overflow: hidden;
  max-width: 220px;
  font-size: 10.5px;
  color: rgba(255, 255, 255, 0.7);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pda-topbar-btn {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 5px;
  padding: 7px 10px;
  border: 1px solid rgba(255, 255, 255, 0.25);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
}

.pda-topbar-btn:active {
  background: rgba(255, 255, 255, 0.2);
}

.pda-main {
  flex: 1;
  padding: 12px 12px 96px;
}

.pda-nav {
  position: fixed;
  bottom: 0;
  left: 50%;
  z-index: 40;
  display: grid;
  width: 100%;
  max-width: 720px;
  padding: 6px 8px calc(6px + env(safe-area-inset-bottom));
  border-top: 1px solid var(--pda-border);
  background: rgba(255, 255, 255, 0.98);
  box-shadow: 0 -8px 24px rgba(15, 23, 42, 0.08);
  grid-template-columns: repeat(4, 1fr);
  transform: translateX(-50%);
  backdrop-filter: blur(10px);
}

.pda-nav-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  padding: 7px 2px;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: var(--pda-muted);
  font-size: 10px;
  font-weight: 600;
  cursor: pointer;
  transition:
    color 0.15s ease,
    background 0.15s ease;
}

.pda-nav-icon {
  font-size: 22px;
}

.pda-nav-label {
  line-height: 1;
}

.pda-nav-active {
  background: var(--pda-primary-soft);
  color: var(--pda-primary);
}

/* ── Kerangka view ─────────────────────────────────────────────────── */
.pda-view {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.pda-view-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 2px 2px 4px;
}

.pda-view-head-main {
  flex: 1;
  min-width: 0;
}

.pda-view-title {
  font-size: 18px;
  font-weight: 750;
  line-height: 1.2;
  letter-spacing: -0.2px;
}

.pda-view-sub {
  margin-top: 2px;
  color: var(--pda-muted);
  font-size: 11px;
  line-height: 1.35;
}

.pda-ghost-btn {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border: 1px solid var(--pda-border);
  border-radius: 10px;
  background: #fff;
  color: var(--pda-muted);
  font-size: 16px;
  cursor: pointer;
}

.pda-back {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  border: 1px solid var(--pda-border);
  border-radius: 11px;
  background: #fff;
  color: var(--pda-text);
  font-size: 18px;
  cursor: pointer;
}

.pda-subhead {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 2px;
}

.pda-subhead-title {
  font-size: 15px;
  font-weight: 700;
}

.pda-subhead-sub {
  color: var(--pda-muted);
  font-size: 11px;
}

/* ── Toolbar / input ───────────────────────────────────────────────── */
.pda-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pda-date-input {
  min-height: 40px;
  padding: 0 10px;
  border: 1px solid var(--pda-border);
  border-radius: 11px;
  background: #fff;
  color: var(--pda-text);
  font-size: 13px;
  font-weight: 600;
  outline: none;
}

.pda-date-input:focus {
  border-color: var(--pda-primary);
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.14);
}

.pda-search {
  flex: 1;
}

.pda-select {
  width: 100%;
}

.pda-app .ant-input-affix-wrapper,
.pda-app .ant-select-selector,
.pda-app .ant-input {
  border-radius: 11px !important;
}

.pda-app .ant-input-affix-wrapper {
  min-height: 40px;
}

.pda-app .ant-input-affix-wrapper .anticon,
.pda-app .ant-input-prefix {
  color: var(--pda-muted);
}

.pda-scan {
  display: flex;
  align-items: stretch;
  gap: 8px;
}

.pda-scan-input {
  flex: 1;
}

.pda-scan-btn {
  min-width: 84px;
  height: 46px;
  border-radius: 12px;
  font-weight: 700;
}

.pda-scan .ant-input-affix-wrapper {
  height: 46px;
  border: 2px solid #bfdbfe;
  border-radius: 12px !important;
  background: #fff;
  box-shadow: 0 2px 8px rgba(37, 99, 235, 0.08);
}

.pda-scan .ant-input-affix-wrapper-focused {
  border-color: var(--pda-primary);
  box-shadow: 0 0 0 4px rgba(37, 99, 235, 0.14);
}

.pda-scan-icon {
  color: var(--pda-primary);
  font-size: 20px;
}

.pda-app .ant-input {
  font-size: 14px;
}

/* ── Kartu & daftar ────────────────────────────────────────────────── */
.pda-card {
  display: block;
  width: 100%;
  padding: 12px;
  border: 1px solid var(--pda-border);
  border-radius: 14px;
  background: var(--pda-card);
  color: inherit;
  font: inherit;
  text-align: left;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.04);
}

button.pda-card {
  cursor: pointer;
}

button.pda-card:active {
  border-color: #bfdbfe;
  background: #f8fbff;
}

.pda-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.pda-list-compact {
  gap: 6px;
}

.pda-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  padding: 48px 16px;
  color: var(--pda-muted);
  font-size: 12px;
}

.pda-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 40px 20px;
  border: 1px dashed #cbd5e1;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.6);
  color: var(--pda-muted);
  font-size: 12px;
  text-align: center;
}

.pda-empty .iconify,
.pda-empty > svg {
  font-size: 34px;
  opacity: 0.7;
}

.pda-empty-sm {
  padding: 24px 16px;
}

.pda-empty-lg {
  padding: 56px 24px;
}

.pda-empty-title {
  color: var(--pda-text);
  font-size: 15px;
  font-weight: 700;
}

.pda-muted {
  color: var(--pda-muted);
  font-size: 11px;
}

.pda-section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 6px;
  padding: 0 2px;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.6px;
  text-transform: uppercase;
}

.pda-section-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 18px;
  padding: 0 6px;
  border-radius: 999px;
  background: #e2e8f0;
  color: var(--pda-muted);
  font-size: 10px;
}

/* ── Statistik ─────────────────────────────────────────────────────── */
.pda-stat-grid {
  display: grid;
  gap: 8px;
  grid-template-columns: repeat(4, minmax(0, 1fr));
}

.pda-stat-grid-3 {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.pda-stat {
  padding: 10px;
  border: 1px solid var(--pda-border);
  border-radius: 12px;
  background: #fff;
}

.pda-stat-label {
  overflow: hidden;
  color: var(--pda-muted);
  font-size: 9.5px;
  font-weight: 700;
  letter-spacing: 0.3px;
  text-overflow: ellipsis;
  text-transform: uppercase;
  white-space: nowrap;
}

.pda-stat-value {
  margin-top: 3px;
  font-size: 20px;
  font-weight: 800;
  line-height: 1;
}

.pda-stat-ok .pda-stat-value {
  color: var(--pda-ok);
}

.pda-stat-warn .pda-stat-value {
  color: var(--pda-warn);
}

.pda-stat-danger .pda-stat-value {
  color: var(--pda-danger);
}

/* ── Badge / chip ──────────────────────────────────────────────────── */
.pda-badge {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 3px;
  padding: 3px 8px;
  border-radius: 999px;
  font-size: 10px;
  font-weight: 700;
  line-height: 1.2;
  white-space: nowrap;
}

.pda-badge-ok {
  background: #dcfce7;
  color: var(--pda-ok);
}

.pda-badge-warn {
  background: #fef3c7;
  color: var(--pda-warn);
}

.pda-badge-danger {
  background: #fee2e2;
  color: var(--pda-danger);
}

.pda-badge-info {
  background: var(--pda-primary-soft);
  color: #1d4ed8;
}

.pda-tag {
  display: inline-flex;
  align-items: center;
  padding: 3px 8px;
  border-radius: 999px;
  background: #f1f5f9;
  color: #475569;
  font-size: 10px;
  font-weight: 600;
}

.pda-chip-row {
  display: flex;
  gap: 6px;
  overflow-x: auto;
  padding-bottom: 2px;
  scrollbar-width: none;
}

.pda-chip-row::-webkit-scrollbar {
  display: none;
}

.pda-chip-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.pda-chip {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 5px;
  padding: 6px 10px;
  border: 1px solid var(--pda-border);
  border-radius: 999px;
  background: #fff;
  color: #334155;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
}

.pda-chip-active {
  border-color: var(--pda-primary);
  background: var(--pda-primary);
  color: #fff;
}

.pda-chip-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 16px;
  padding: 0 5px;
  border-radius: 999px;
  background: rgba(100, 116, 139, 0.14);
  font-size: 9.5px;
}

.pda-chip-active .pda-chip-count {
  background: rgba(255, 255, 255, 0.22);
}

/* ── Progress ──────────────────────────────────────────────────────── */
.pda-progress {
  height: 7px;
  margin-top: 8px;
  overflow: hidden;
  border-radius: 999px;
  background: #e2e8f0;
}

.pda-progress-bar {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #2563eb, #22c55e);
  transition: width 0.25s ease;
}

.pda-progress-lg {
  height: 10px;
  margin-top: 12px;
}

.pda-progress-card {
  padding: 14px;
  border: 1px solid var(--pda-border);
  border-radius: 14px;
  background: #fff;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.04);
}

.pda-progress-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.pda-progress-value {
  font-size: 28px;
  font-weight: 800;
  line-height: 1;
}

.pda-progress-label {
  margin-top: 3px;
  color: var(--pda-muted);
  font-size: 10.5px;
}

.pda-progress-rest {
  text-align: right;
}

.pda-progress-rest-value {
  color: var(--pda-warn);
  font-size: 20px;
  font-weight: 800;
  line-height: 1;
}

/* ── Notifikasi hasil ──────────────────────────────────────────────── */
.pda-result {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 10px 12px;
  border: 1px solid transparent;
  border-radius: 12px;
  font-size: 12px;
}

.pda-result > .iconify,
.pda-result > svg {
  flex-shrink: 0;
  margin-top: 1px;
  font-size: 18px;
}

.pda-result-title {
  font-weight: 700;
}

.pda-result-detail {
  margin-top: 1px;
  font-size: 11px;
  line-height: 1.4;
  opacity: 0.85;
}

.pda-result-ok {
  border-color: #bbf7d0;
  background: #f0fdf4;
  color: #166534;
}

.pda-result-error {
  border-color: #fecaca;
  background: #fef2f2;
  color: #991b1b;
}

.pda-note {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 12px;
  border: 1px solid #e2e8f0;
  border-radius: 12px;
  background: #f8fafc;
  color: var(--pda-muted);
  font-size: 11px;
  line-height: 1.4;
}

.pda-note-center {
  justify-content: center;
  text-align: center;
}

/* ── Aksi ──────────────────────────────────────────────────────────── */
.pda-action-row {
  display: flex;
  gap: 8px;
  margin-top: 2px;
}

.pda-action-btn {
  flex: 1;
  height: 42px;
  border-radius: 11px;
  font-weight: 700;
}

.pda-primary-btn {
  height: 44px;
  border-radius: 12px;
  font-weight: 700;
}

.pda-icon-btn {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  border: 1px solid #fecaca;
  border-radius: 10px;
  background: #fff1f2;
  color: var(--pda-danger);
  font-size: 16px;
  cursor: pointer;
}

.pda-mini-btn {
  flex-shrink: 0;
  padding: 5px 10px;
  border-radius: 8px;
  background: var(--pda-primary-soft);
  color: #1d4ed8;
  font-size: 11px;
  font-weight: 700;
}

.pda-link {
  display: inline-flex;
  align-items: center;
  gap: 1px;
  color: var(--pda-primary);
  font-size: 11px;
  font-weight: 700;
}

/* ── Beranda / absensi ─────────────────────────────────────────────── */
.pda-person {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.pda-avatar {
  display: grid;
  flex-shrink: 0;
  width: 42px;
  height: 42px;
  place-items: center;
  border-radius: 50%;
  background: linear-gradient(135deg, #dbeafe, #bfdbfe);
  color: #1d4ed8;
  font-size: 13px;
  font-weight: 800;
}

.pda-person-main {
  flex: 1;
  min-width: 0;
}

.pda-person-name {
  overflow: hidden;
  font-size: 14px;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pda-person-meta {
  overflow: hidden;
  margin-top: 1px;
  color: var(--pda-muted);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pda-person-times {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 5px;
}

.pda-time {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  color: #334155;
  font-size: 11px;
  font-weight: 600;
}

.pda-time .iconify,
.pda-time > svg {
  color: var(--pda-muted);
  font-size: 13px;
}

/* ── Profil user ───────────────────────────────────────────────────── */
.pda-profile {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px;
  border: 1px solid #c7d2fe;
  border-radius: 16px;
  background: linear-gradient(135deg, #fff, #eff6ff);
  box-shadow: 0 4px 14px rgba(37, 99, 235, 0.08);
}

.pda-profile-head {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.pda-profile-avatar {
  display: grid;
  flex-shrink: 0;
  width: 48px;
  height: 48px;
  place-items: center;
  border-radius: 50%;
  background: linear-gradient(135deg, #2563eb, #60a5fa);
  color: #fff;
  font-size: 16px;
  font-weight: 800;
}

.pda-profile-main {
  flex: 1;
  min-width: 0;
}

.pda-profile-label {
  color: #2563eb;
  font-size: 9.5px;
  font-weight: 800;
  letter-spacing: 0.4px;
  text-transform: uppercase;
}

.pda-profile-name {
  overflow: hidden;
  font-size: 17px;
  font-weight: 800;
  line-height: 1.2;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pda-profile-meta {
  overflow: hidden;
  margin-top: 1px;
  color: var(--pda-muted);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pda-profile-shift {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.pda-profile-hours {
  color: #334155;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  font-weight: 700;
}

.pda-profile-times {
  display: grid;
  gap: 8px;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.pda-profile-time {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px 10px;
  border: 1px solid #dbeafe;
  border-radius: 11px;
  background: #fff;
}

.pda-profile-time span {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--pda-muted);
  font-size: 9.5px;
  font-weight: 700;
  letter-spacing: 0.3px;
  text-transform: uppercase;
}

.pda-profile-time span .iconify {
  font-size: 12px;
}

.pda-profile-time strong {
  font-size: 18px;
  font-variant-numeric: tabular-nums;
  font-weight: 800;
}

.pda-profile-note {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 8px 10px;
  border-radius: 10px;
  background: #fff7ed;
  color: #9a3412;
  font-size: 10.5px;
  line-height: 1.4;
}

.pda-profile-note .iconify {
  flex-shrink: 0;
  margin-top: 1px;
  font-size: 14px;
}

.pda-shift-pagi {
  background: #dcfce7;
  color: #15803d;
}

.pda-shift-malam {
  background: #dbeafe;
  color: #1d4ed8;
}

.pda-shift-off {
  background: #f1f5f9;
  color: #64748b;
}

.pda-shift-other {
  background: #fef3c7;
  color: #b45309;
}

.pda-shift .iconify {
  font-size: 11px;
}

/* ── Asset SO ──────────────────────────────────────────────────────── */
.pda-task {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.pda-task-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.pda-task-name {
  min-width: 0;
  font-size: 14px;
  font-weight: 700;
  line-height: 1.3;
}

.pda-task-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  color: var(--pda-muted);
  font-size: 10.5px;
}

.pda-task-meta span {
  display: inline-flex;
  align-items: center;
  gap: 3px;
}

.pda-task-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  color: var(--pda-muted);
  font-size: 10.5px;
}

.pda-scan-row,
.pda-asset-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 9px 12px;
}

.pda-scan-row-main {
  flex: 1;
  min-width: 0;
}

.pda-scan-code {
  font-family: ui-monospace, 'Cascadia Mono', monospace;
  font-size: 12.5px;
  font-weight: 700;
}

.pda-scan-name {
  overflow: hidden;
  margin-top: 1px;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pda-scan-time {
  margin-top: 1px;
  color: var(--pda-muted);
  font-size: 10px;
}

/* ── Cek stock ─────────────────────────────────────────────────────── */
.pda-result-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.pda-result-main {
  min-width: 0;
}

.pda-result-name {
  overflow: hidden;
  font-size: 13px;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pda-result-meta {
  overflow: hidden;
  margin-top: 1px;
  color: var(--pda-muted);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pda-result-side {
  display: flex;
  flex-shrink: 0;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
}

.pda-result-qty {
  font-size: 11px;
  font-weight: 700;
}

.pda-detail-head {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.pda-detail-title {
  font-size: 18px;
  font-weight: 800;
  line-height: 1.2;
}

.pda-detail-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.pda-detail-meta {
  display: grid;
  gap: 8px;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.pda-detail-meta div {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.pda-detail-meta span {
  color: var(--pda-muted);
  font-size: 9.5px;
  font-weight: 700;
  letter-spacing: 0.3px;
  text-transform: uppercase;
}

.pda-detail-meta strong {
  font-family: ui-monospace, 'Cascadia Mono', monospace;
  font-size: 12px;
}

.pda-batch {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.pda-batch-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.pda-batch-loc {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12.5px;
  font-weight: 700;
}

.pda-batch-qty {
  font-size: 13px;
  font-weight: 800;
}

.pda-batch-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  color: var(--pda-muted);
  font-size: 10.5px;
}

.pda-exp {
  padding: 1px 6px;
  border-radius: 999px;
  background: #f1f5f9;
}

.pda-exp-soon {
  background: #fef3c7;
  color: var(--pda-warn);
}

.pda-exp-expired {
  background: #fee2e2;
  color: var(--pda-danger);
}

/* ── Stock opname ──────────────────────────────────────────────────── */
.pda-session {
  display: flex;
  flex-direction: column;
  gap: 6px;
  cursor: pointer;
}

.pda-session-note {
  padding: 6px 8px;
  border-radius: 8px;
  background: #f8fafc;
  color: var(--pda-muted);
  font-size: 10.5px;
}

.pda-session-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 2px;
}

.pda-session-actions .ant-btn {
  border-radius: 8px;
  font-size: 11px;
}

.pda-filter-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  width: fit-content;
  padding: 6px 10px;
  border: 1px solid #bfdbfe;
  border-radius: 999px;
  background: #eff6ff;
  color: #1d4ed8;
  font-size: 11px;
  font-weight: 700;
}

.pda-filter-clear {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  font-size: 13px;
  cursor: pointer;
}

.pda-editor {
  border-color: #93c5fd;
  background: #f8fbff;
}

.pda-editor-title {
  font-size: 15px;
  font-weight: 800;
}

.pda-editor-meta {
  margin-top: 2px;
  color: var(--pda-muted);
  font-size: 10.5px;
}

.pda-editor-grid {
  display: grid;
  gap: 10px;
  margin-top: 10px;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.pda-editor-stat,
.pda-editor-qty {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.pda-editor-stat span,
.pda-editor-qty span {
  color: var(--pda-muted);
  font-size: 9.5px;
  font-weight: 700;
  letter-spacing: 0.3px;
  text-transform: uppercase;
}

.pda-editor-stat strong {
  font-size: 24px;
  font-weight: 800;
  line-height: 1;
}

.pda-qty-input {
  width: 100%;
  padding: 7px 8px;
  border: 2px solid var(--pda-primary);
  border-radius: 12px;
  background: #fff;
  color: #1d4ed8;
  font-size: 24px;
  font-weight: 800;
  line-height: 1.1;
  outline: none;
  text-align: center;
}

.pda-qty-input:focus {
  box-shadow: 0 0 0 4px rgba(37, 99, 235, 0.14);
}

.pda-editor-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 10px;
}

.pda-count-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 12px;
}

.pda-count-saved {
  border-color: #bbf7d0;
  background: #fbfefc;
}

.pda-count-values {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 1px;
  font-size: 10.5px;
}

.pda-count-values strong {
  font-size: 11.5px;
}

/* ── Modal form ────────────────────────────────────────────────────── */
.pda-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-top: 4px;
}

.pda-form-label {
  margin-top: 4px;
  color: #64748b;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.3px;
  text-transform: uppercase;
}

.pda-form .pda-date-input {
  width: 100%;
}

.pda-textarea {
  width: 100%;
  padding: 8px 10px;
  border: 1px solid #e2e8f0;
  border-radius: 11px;
  background: #fff;
  color: #0f172a;
  font-family: inherit;
  font-size: 13px;
  outline: none;
  resize: vertical;
}

.pda-textarea:focus {
  border-color: #2563eb;
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.14);
}

.pda-modal .ant-modal {
  max-width: 520px;
}

.pda-modal .ant-modal-content {
  border-radius: 16px;
}

@media (max-width: 380px) {
  .pda-stat-grid {
    gap: 6px;
  }

  .pda-stat {
    padding: 8px;
  }

  .pda-stat-value {
    font-size: 17px;
  }

  .pda-stat-label {
    font-size: 8.5px;
  }

  .pda-scan-btn {
    min-width: 70px;
  }
}
</style>

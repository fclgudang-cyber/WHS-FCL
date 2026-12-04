<script lang="ts" setup>
/**
 * Asset Warehouse — Stock Opname (Mode PDA).
 * Mengetuk tugas langsung membuka layar scan. Sesi SO otomatis dibuat untuk
 * tanggal + divisi tugas, lalu setiap scan disimpan ke `assetopnamelog`.
 */
import { computed, onMounted, ref } from 'vue';

import { IconifyIcon } from '@vben/icons';

import { Modal, notification } from 'ant-design-vue';

import { fclDelete, fclInsert, fclPatch, fclQuery } from '#/api/warehouse';

import {
  type AssetRow,
  type AssetTask,
  feedback,
  norm,
  normDivisi,
  nowStamp,
  num,
  type OpnameLog,
  type OpnameSession,
  operatorName,
  todayKey,
} from '../use-pda';
import PdaScanInput from './pda-scan-input.vue';

const loading = ref(true);
const busy = ref(false);
const assets = ref<AssetRow[]>([]);
const tasks = ref<AssetTask[]>([]);
const sessions = ref<OpnameSession[]>([]);
const logs = ref<OpnameLog[]>([]);

const view = ref<'list' | 'scan'>('list');
const activeTask = ref<AssetTask | null>(null);
const scanCode = ref('');
const scanRef = ref<any>(null);
const filter = ref<'Semua' | 'Menunggu' | 'Berjalan' | 'Selesai'>('Semua');
const filters = ['Semua', 'Menunggu', 'Berjalan', 'Selesai'] as const;
const lastResult = ref<null | { detail?: string; ok: boolean; title: string }>(
  null,
);

function sessionForTask(t: AssetTask): null | OpnameSession {
  const byId = sessions.value.find(
    (s) => String(s.id) === String(t.sessionId ?? ''),
  );
  if (byId) return byId;
  const list = sessions.value.filter(
    (s) =>
      String(s.tanggal ?? '') === String(t.tanggal ?? '') &&
      normDivisi(s.divisi) === normDivisi(t.divisi),
  );
  const done = norm(t.status) === 'selesai';
  return (
    (done
      ? list.find((s) => norm(s.status) === 'selesai') ??
        list.find((s) => norm(s.status) === 'berjalan')
      : list.find((s) => norm(s.status) === 'berjalan') ??
        list.find((s) => norm(s.status) === 'selesai')) ??
    list[0] ??
    null
  );
}

const activeSession = computed(() =>
  activeTask.value ? sessionForTask(activeTask.value) : null,
);

const sessionLogs = computed(() =>
  logs.value.filter(
    (l) => String(l.sessionId) === String(activeSession.value?.id),
  ),
);

const scannedCodes = computed(
  () => new Set(sessionLogs.value.map((l) => norm(l.assetCode))),
);

const scopeAssets = computed(() => {
  const div = normDivisi(
    activeSession.value?.divisi ?? activeTask.value?.divisi ?? '',
  );
  return assets.value.filter((a) => !div || norm(a.divisi) === div);
});

const totalTarget = computed(
  () => num(activeSession.value?.totalAsset) || scopeAssets.value.length,
);

const scannedCount = computed(() => sessionLogs.value.length);

const progressPct = computed(() =>
  totalTarget.value
    ? Math.min(100, Math.round((scannedCount.value / totalTarget.value) * 100))
    : 0,
);

const remainingAssets = computed(() =>
  scopeAssets.value.filter((a) => !scannedCodes.value.has(norm(a.code))),
);

const recentScans = computed(() =>
  [...sessionLogs.value].sort((a, b) =>
    String(b.scannedAt ?? '').localeCompare(String(a.scannedAt ?? '')),
  ),
);

const canScan = computed(
  () =>
    !!activeSession.value &&
    norm(activeSession.value.status) === 'berjalan' &&
    norm(activeTask.value?.status) !== 'selesai',
);

const taskCounts = computed(() => {
  const list = tasks.value;
  return {
    Semua: list.length,
    Menunggu: list.filter((t) => norm(t.status) === 'menunggu').length,
    Berjalan: list.filter((t) => norm(t.status) === 'berjalan').length,
    Selesai: list.filter((t) => norm(t.status) === 'selesai').length,
  };
});

const filteredTasks = computed(() =>
  tasks.value.filter(
    (t) => filter.value === 'Semua' || norm(t.status) === norm(filter.value),
  ),
);

function taskProgress(t: AssetTask): number {
  const sess = sessionForTask(t);
  const total = num(sess?.totalAsset);
  if (!total) return 0;
  const scanned = logs.value.filter(
    (l) => String(l.sessionId) === String(sess?.id),
  ).length;
  return Math.min(100, Math.round((scanned / total) * 100));
}

function taskScanned(t: AssetTask): number {
  const sess = sessionForTask(t);
  return logs.value.filter((l) => String(l.sessionId) === String(sess?.id))
    .length;
}

function taskTotal(t: AssetTask): number {
  const sess = sessionForTask(t);
  return num(sess?.totalAsset);
}

function statusClass(status?: string): string {
  const s = norm(status);
  if (s === 'selesai') return 'pda-badge-ok';
  if (s === 'berjalan') return 'pda-badge-info';
  return 'pda-badge-warn';
}

async function loadAll(silent = false) {
  if (!silent) loading.value = true;
  try {
    const [a, t, s, l] = await Promise.all([
      fclQuery<AssetRow>('assetwarehouse', {
        select: '*',
        order: 'createdAt.desc',
        limit: 10_000,
      }),
      fclQuery<AssetTask>('assettask', {
        select: '*',
        order: 'createdAt.desc',
        limit: 1000,
      }),
      fclQuery<OpnameSession>('assetopnamesession', {
        select: '*',
        order: 'createdAt.desc',
        limit: 1000,
      }),
      fclQuery<OpnameLog>('assetopnamelog', {
        select: '*',
        order: 'scannedAt.desc',
        limit: 20_000,
      }),
    ]);
    assets.value = a;
    tasks.value = t;
    sessions.value = s;
    logs.value = l;
  } catch (err: any) {
    notification.error({
      message: 'Asset Stock Opname',
      description: err?.message || 'Gagal memuat data asset',
    });
  } finally {
    if (!silent) loading.value = false;
  }
}

async function startTask(t: AssetTask) {
  if (busy.value) return;
  busy.value = true;
  try {
    activeTask.value = t;
    const done = norm(t.status) === 'selesai';
    let session = sessionForTask(t);

    if (!session && !done) {
      const div = normDivisi(t.divisi);
      const total = assets.value.filter(
        (a) => !div || norm(a.divisi) === div,
      ).length;
      await fclInsert('assetopnamesession', [
        {
          tanggal: t.tanggal || todayKey(),
          divisi: t.divisi || 'Semua Divisi',
          status: 'Berjalan',
          totalAsset: String(total),
          terscan: '0',
          createdBy: operatorName(),
          createdAt: nowStamp(),
        },
      ]);
      await loadAll(true);
      session = sessionForTask(t);
    }

    if (!session) {
      notification.warning({
        message: 'Sesi tidak ditemukan',
        description: 'Tugas ini sudah selesai dan data sesinya tidak tersedia.',
      });
      activeTask.value = null;
      view.value = 'list';
      return;
    }

    if (!done) {
      const patch: Record<string, any> = {};
      if (norm(t.status) !== 'berjalan') patch.status = 'Berjalan';
      if (String(t.sessionId ?? '') !== String(session.id))
        patch.sessionId = String(session.id);
      if (!t.operator) patch.operator = operatorName();
      if (Object.keys(patch).length) {
        await fclPatch('assettask', t.id, patch);
      }
      await loadAll(true);
    }

    view.value = 'scan';
    lastResult.value = null;
    scanCode.value = '';
    setTimeout(() => scanRef.value?.focus(), 200);
  } catch (err: any) {
    notification.error({
      message: 'Mulai Tugas',
      description: err?.message || 'Gagal memulai tugas stock opname',
    });
  } finally {
    busy.value = false;
  }
}

function backToList() {
  view.value = 'list';
  activeTask.value = null;
  lastResult.value = null;
  scanCode.value = '';
}

async function recordScan(rawCode: string) {
  const raw = String(rawCode ?? '').trim();
  if (!raw) return;
  scanCode.value = '';
  const key = norm(raw);
  const session = activeSession.value;
  if (!session) {
    lastResult.value = {
      ok: false,
      title: 'Sesi belum aktif',
      detail: 'Kembali ke daftar tugas lalu jalankan tugas terlebih dahulu.',
    };
    feedback(false);
    return;
  }
  if (norm(session.status) !== 'berjalan') {
    lastResult.value = {
      ok: false,
      title: 'Sesi sudah selesai',
      detail: 'Sesi ini hanya bisa dilihat, tidak bisa menambah scan.',
    };
    feedback(false);
    return;
  }
  if (scannedCodes.value.has(key)) {
    lastResult.value = {
      ok: false,
      title: 'Sudah pernah terscan',
      detail: raw,
    };
    feedback(false);
    setTimeout(() => scanRef.value?.focus(), 60);
    return;
  }
  const asset = assets.value.find((a) => norm(a.code) === key);
  if (!asset) {
    lastResult.value = {
      ok: false,
      title: 'Kode asset ditolak',
      detail: `"${raw}" tidak terdaftar di master Asset Warehouse.`,
    };
    feedback(false);
    setTimeout(() => scanRef.value?.focus(), 60);
    return;
  }

  busy.value = true;
  try {
    const divSesi = String(session.divisi ?? '').trim();
    const divAset = String(asset.divisi ?? '').trim();
    let warning = '';
    if (
      divSesi &&
      norm(divSesi) !== 'semua divisi' &&
      divAset &&
      norm(divAset) !== norm(divSesi)
    ) {
      warning = `Aset milik divisi ${divAset}, sesi untuk ${divSesi}.`;
    }

    await fclInsert('assetopnamelog', [
      {
        sessionId: String(session.id),
        assetId: String(asset.id),
        assetCode: String(asset.code ?? '').trim(),
        assetNama: String(asset.nama ?? ''),
        divisi: asset.divisi ?? session.divisi ?? '-',
        qtyFisik: String(num(asset.qty) || 1),
        qtySistem: String(num(asset.qty)),
        kondisi: 'Baik',
        catatan: '',
        scannedBy: operatorName(),
        scannedAt: nowStamp(),
      },
    ]);
    const nextCount = sessionLogs.value.length + 1;
    await fclPatch('assetopnamesession', session.id, {
      terscan: String(nextCount),
    });

    lastResult.value = {
      ok: true,
      title: 'Aset terscan',
      detail: `${asset.code ?? '-'} · ${asset.nama ?? '-'}${
        warning ? ` · ${warning}` : ''
      }`,
    };
    feedback(true);
    await loadAll(true);
    setTimeout(() => scanRef.value?.focus(), 60);
  } catch (err: any) {
    lastResult.value = {
      ok: false,
      title: 'Gagal menyimpan scan',
      detail: err?.message || 'Terjadi kesalahan saat menyimpan',
    };
    feedback(false);
  } finally {
    busy.value = false;
  }
}

function undoScan(log: OpnameLog) {
  const session = activeSession.value;
  if (!session || !canScan.value) return;
  Modal.confirm({
    title: 'Batalkan scan ini?',
    content: `${log.assetCode ?? '-'} · ${log.assetNama ?? '-'}`,
    okText: 'Batalkan',
    okType: 'danger',
    onOk: async () => {
      try {
        await fclDelete('assetopnamelog', log.id);
        const next = Math.max(0, sessionLogs.value.length - 1);
        await fclPatch('assetopnamesession', session.id, {
          terscan: String(next),
        });
        await loadAll(true);
        feedback(true);
      } catch (err: any) {
        notification.error({
          message: 'Undo Scan',
          description: err?.message || 'Gagal membatalkan scan',
        });
      }
    },
  });
}

function finishSession() {
  const session = activeSession.value;
  const task = activeTask.value;
  if (!session || !task) return;
  const belum = Math.max(0, totalTarget.value - scannedCount.value);
  Modal.confirm({
    title: 'Selesaikan Stock Opname?',
    content: `Terscan ${scannedCount.value} dari ${totalTarget.value} aset. ${
      belum > 0 ? `${belum} aset belum terscan akan tercatat sebagai selisih.` : 'Semua aset sudah terscan.'
    }`,
    okText: 'Selesaikan',
    cancelText: 'Batal',
    onOk: async () => {
      try {
        await fclPatch('assetopnamesession', session.id, {
          status: 'Selesai',
          totalAsset: String(totalTarget.value),
          terscan: String(scannedCount.value),
          approvedAt: nowStamp(),
        });
        await fclPatch('assettask', task.id, { status: 'Selesai' });
        notification.success({
          message: 'Stock Opname selesai',
          description: `${scannedCount.value} aset terscan. Data masuk ke Hasil SO.`,
        });
        feedback(true);
        backToList();
        await loadAll(true);
      } catch (err: any) {
        notification.error({
          message: 'Selesaikan SO',
          description: err?.message || 'Gagal menyelesaikan sesi',
        });
      }
    },
  });
}

function resetSession() {
  const session = activeSession.value;
  if (!session) return;
  Modal.confirm({
    title: 'Reset sesi SO?',
    content:
      'Semua scan pada sesi ini akan dihapus dan tugas dikembalikan ke Menunggu.',
    okText: 'Reset',
    okType: 'danger',
    onOk: async () => {
      try {
        const list = logs.value.filter(
          (l) => String(l.sessionId) === String(session.id),
        );
        for (const l of list) await fclDelete('assetopnamelog', l.id);
        await fclDelete('assetopnamesession', session.id);
        const related = tasks.value.filter(
          (t) =>
            String(t.sessionId ?? '') === String(session.id) ||
            (String(t.tanggal ?? '') === String(session.tanggal ?? '') &&
              normDivisi(t.divisi) === normDivisi(session.divisi)),
        );
        for (const t of related) {
          await fclPatch('assettask', t.id, {
            status: 'Menunggu',
            sessionId: '',
          });
        }
        notification.success({
          message: 'Sesi direset',
          description: 'Siap memulai sesi baru dari daftar tugas.',
        });
        backToList();
        await loadAll(true);
      } catch (err: any) {
        notification.error({
          message: 'Reset Sesi',
          description: err?.message || 'Gagal mereset sesi',
        });
      }
    },
  });
}

onMounted(() => void loadAll());
</script>

<template>
  <div class="pda-view">
    <!-- ── Daftar tugas ─────────────────────────────────────────────── -->
    <template v-if="view === 'list'">
      <div class="pda-view-head">
        <div>
          <div class="pda-view-title">Asset Warehouse</div>
          <div class="pda-view-sub">
            Stock Opname · ketuk tugas untuk langsung scan
          </div>
        </div>
        <a-button class="pda-ghost-btn" size="small" @click="loadAll(true)">
          <IconifyIcon icon="lucide:refresh-cw" />
        </a-button>
      </div>

      <div class="pda-chip-row">
        <button
          v-for="f in filters"
          :key="f"
          class="pda-chip"
          :class="{ 'pda-chip-active': filter === f }"
          type="button"
          @click="filter = f"
        >
          {{ f }}
          <span class="pda-chip-count">{{ taskCounts[f] }}</span>
        </button>
      </div>

      <div v-if="loading" class="pda-loading">
        <a-spin size="large" />
        <span>Memuat tugas stock opname…</span>
      </div>

      <div v-else class="pda-list">
        <button
          v-for="t in filteredTasks"
          :key="t.id"
          class="pda-card pda-task"
          type="button"
          @click="startTask(t)"
        >
          <div class="pda-task-head">
            <div class="pda-task-name">{{ t.nama || 'Tugas Stock Opname' }}</div>
            <span class="pda-badge" :class="statusClass(t.status)">
              {{ t.status || 'Menunggu' }}
            </span>
          </div>
          <div class="pda-task-meta">
            <span>
              <IconifyIcon icon="lucide:calendar" />
              {{ t.tanggal || '-' }}
            </span>
            <span>
              <IconifyIcon icon="lucide:building-2" />
              {{ t.divisi || 'Semua Divisi' }}
            </span>
          </div>
          <div class="pda-progress">
            <div
              class="pda-progress-bar"
              :style="{ width: taskProgress(t) + '%' }"
            ></div>
          </div>
          <div class="pda-task-foot">
            <span>
              {{ taskScanned(t) }} / {{ taskTotal(t) || '—' }} aset
            </span>
            <span class="pda-link">
              {{
                norm(t.status) === 'selesai'
                  ? 'Lihat hasil'
                  : norm(t.status) === 'berjalan'
                    ? 'Lanjutkan scan'
                    : 'Mulai scan'
              }}
              <IconifyIcon icon="lucide:chevron-right" />
            </span>
          </div>
        </button>

        <div v-if="!filteredTasks.length" class="pda-empty">
          <IconifyIcon icon="lucide:clipboard-list" />
          <div>Belum ada tugas stock opname pada filter ini.</div>
        </div>
      </div>
    </template>

    <!-- ── Layar scan ───────────────────────────────────────────────── -->
    <template v-else>
      <div class="pda-view-head">
        <button class="pda-back" type="button" @click="backToList">
          <IconifyIcon icon="lucide:arrow-left" />
        </button>
        <div class="pda-view-head-main">
          <div class="pda-view-title">
            {{ activeTask?.nama || 'Scan Asset' }}
          </div>
          <div class="pda-view-sub">
            {{ activeTask?.tanggal || '-' }} ·
            {{ activeSession?.divisi || activeTask?.divisi || 'Semua Divisi' }}
          </div>
        </div>
        <span class="pda-badge" :class="statusClass(activeSession?.status)">
          {{ activeSession?.status || 'Tanpa Sesi' }}
        </span>
      </div>

      <div class="pda-progress-card">
        <div class="pda-progress-top">
          <div>
            <div class="pda-progress-value">{{ progressPct }}%</div>
            <div class="pda-progress-label">
              {{ scannedCount }} / {{ totalTarget }} aset terscan
            </div>
          </div>
          <div class="pda-progress-rest">
            <div class="pda-progress-rest-value">
              {{ remainingAssets.length }}
            </div>
            <div class="pda-progress-label">belum terscan</div>
          </div>
        </div>
        <div class="pda-progress pda-progress-lg">
          <div
            class="pda-progress-bar"
            :style="{ width: progressPct + '%' }"
          ></div>
        </div>
      </div>

      <PdaScanInput
        v-if="canScan"
        ref="scanRef"
        v-model="scanCode"
        :disabled="busy"
        placeholder="Scan kode asset lalu Enter"
        @scan="recordScan"
      />
      <div v-else class="pda-note">
        <IconifyIcon icon="lucide:info" />
        Sesi ini sudah selesai — data hanya bisa dilihat.
      </div>

      <div
        v-if="lastResult"
        class="pda-result"
        :class="lastResult.ok ? 'pda-result-ok' : 'pda-result-error'"
      >
        <IconifyIcon
          :icon="lastResult.ok ? 'lucide:circle-check' : 'lucide:triangle-alert'"
        />
        <div>
          <div class="pda-result-title">{{ lastResult.title }}</div>
          <div v-if="lastResult.detail" class="pda-result-detail">
            {{ lastResult.detail }}
          </div>
        </div>
      </div>

      <div v-if="canScan" class="pda-action-row">
        <a-button class="pda-action-btn" danger @click="resetSession">
          <IconifyIcon icon="lucide:rotate-ccw" />
          Reset
        </a-button>
        <a-button
          class="pda-action-btn"
          type="primary"
          @click="finishSession"
        >
          <IconifyIcon icon="lucide:check" />
          Selesaikan
        </a-button>
      </div>

      <div class="pda-section-title">
        Scan terakhir
        <span class="pda-section-count">{{ recentScans.length }}</span>
      </div>
      <div v-if="recentScans.length" class="pda-list pda-list-compact">
        <div
          v-for="log in recentScans.slice(0, 50)"
          :key="log.id"
          class="pda-card pda-scan-row"
        >
          <div class="pda-scan-row-main">
            <div class="pda-scan-code">{{ log.assetCode || '-' }}</div>
            <div class="pda-scan-name">{{ log.assetNama || '-' }}</div>
            <div class="pda-scan-time">
              {{ String(log.scannedAt || '').slice(11, 16) }} ·
              qty {{ num(log.qtyFisik) }}
            </div>
          </div>
          <button
            v-if="canScan"
            class="pda-icon-btn"
            type="button"
            @click="undoScan(log)"
          >
            <IconifyIcon icon="lucide:undo-2" />
          </button>
        </div>
      </div>
      <div v-else class="pda-empty pda-empty-sm">
        <IconifyIcon icon="lucide:scan-line" />
        <div>Belum ada aset yang terscan.</div>
      </div>

      <template v-if="canScan && remainingAssets.length">
        <div class="pda-section-title">
          Belum terscan
          <span class="pda-section-count">{{ remainingAssets.length }}</span>
        </div>
        <div class="pda-list pda-list-compact">
          <button
            v-for="a in remainingAssets.slice(0, 40)"
            :key="a.id"
            class="pda-card pda-asset-row"
            type="button"
            @click="recordScan(String(a.code ?? ''))"
          >
            <div class="pda-scan-row-main">
              <div class="pda-scan-code">{{ a.code || '-' }}</div>
              <div class="pda-scan-name">{{ a.nama || '-' }}</div>
              <div class="pda-scan-time">
                {{ a.kategori || '-' }} · qty {{ num(a.qty) }}
              </div>
            </div>
            <span class="pda-mini-btn">Scan</span>
          </button>
        </div>
        <div
          v-if="remainingAssets.length > 40"
          class="pda-note pda-note-center"
        >
          Menampilkan 40 dari {{ remainingAssets.length }} aset. Gunakan
          scanner untuk mempercepat.
        </div>
      </template>
    </template>
  </div>
</template>

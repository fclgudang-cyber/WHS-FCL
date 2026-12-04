<script lang="ts" setup>
/**
 * Stock Opname Stock Barang (Mode PDA).
 * Buat sesi per lokasi / semua lokasi, lalu hitung fisik dengan scan lokasi
 * atau SKU. Setiap hitungan disimpan bertahap, dan sesi bisa diselesaikan,
 * di-Adjustment, atau ditolak.
 */
import { computed, nextTick, onMounted, ref } from 'vue';

import { IconifyIcon } from '@vben/icons';

import { Modal, notification } from 'ant-design-vue';

import {
  fclDeleteWhere,
  fclInsert,
  fclPatch,
  fclQuery,
} from '#/api/warehouse';

import {
  feedback,
  fmtNum,
  norm,
  nowStamp,
  num,
  type StockOpnameRow,
  type StockRow,
  todayKey,
} from '../use-pda';
import PdaScanInput from './pda-scan-input.vue';

interface SessionView {
  id: string;
  tanggal: string;
  jenis: string;
  lokasi: string;
  status: string;
  catatan: string;
  detailCount: number;
  createdAt: string;
}

interface WorkItem {
  key: string;
  sku: string;
  nama: string;
  lokasi: string;
  batch: string;
  barcode: string;
  expDate: string;
  satuan: string;
  stokSistem: number;
  fisik: number;
  rowId: string;
  saved: boolean;
}

const loading = ref(true);
const busy = ref(false);
const creating = ref(false);
const stock = ref<StockRow[]>([]);
const opnameRows = ref<StockOpnameRow[]>([]);

const view = ref<'list' | 'work'>('list');
const activeSessionId = ref('');
const workItems = ref<WorkItem[]>([]);

const scanQuery = ref('');
const searchTerm = ref('');
const scanRef = ref<any>(null);
const qtyRef = ref<HTMLInputElement | null>(null);
const fisik = ref(0);
const selectedKey = ref('');
const locationFilter = ref('');
const lastResult = ref<null | { detail?: string; ok: boolean; title: string }>(
  null,
);

const createOpen = ref(false);
const createTanggal = ref(todayKey());
const createJenis = ref<'lokasi' | 'semua'>('semua');
const createLokasi = ref('');
const createCatatan = ref('');

const locations = computed(() =>
  [
    ...new Set(
      stock.value
        .map((r) => String(r.lokasi ?? '').trim())
        .filter(Boolean),
    ),
  ].sort((a, b) => a.localeCompare(b, 'id')),
);

const sessions = computed<SessionView[]>(() => {
  const map = new Map<string, StockOpnameRow[]>();
  for (const r of opnameRows.value) {
    const key = String(r.sessionId || r.id);
    if (!map.has(key)) map.set(key, []);
    map.get(key)!.push(r);
  }
  return [...map.entries()]
    .map(([id, list]) => {
      const marker = list.find((r) => !String(r.sku ?? '').trim()) ?? list[0]!;
      const statuses = list.map((r) => norm(r.status));
      let status = 'Menunggu';
      if (statuses.length && statuses.every((s) => s === 'ditolak')) {
        status = 'Ditolak';
      } else if (
        statuses.length &&
        statuses.every((s) => s === 'adjusted')
      ) {
        status = 'Adjusted';
      } else if (statuses.some((s) => s === 'selesai')) {
        status = 'Selesai';
      }
      return {
        id,
        tanggal: String(marker.tanggal ?? ''),
        jenis: String(marker.jenis ?? 'Semua Lokasi'),
        lokasi: String(marker.lokasiTarget ?? 'Semua Lokasi'),
        status,
        catatan: String(marker.catatan ?? ''),
        detailCount: list.filter((r) => String(r.sku ?? '').trim()).length,
        createdAt: String(marker.createdAt ?? ''),
      };
    })
    .sort(
      (a, b) =>
        b.tanggal.localeCompare(a.tanggal) ||
        b.createdAt.localeCompare(a.createdAt),
    );
});

const activeSession = computed(
  () => sessions.value.find((s) => s.id === activeSessionId.value) ?? null,
);

const readOnly = computed(
  () => !!activeSession.value && norm(activeSession.value.status) !== 'menunggu',
);

const canAdjust = computed(
  () => norm(activeSession.value?.status) === 'selesai',
);

const canReject = computed(
  () => norm(activeSession.value?.status) === 'selesai',
);

const sessionCounts = computed(() => {
  const list = sessions.value;
  return {
    total: list.length,
    menunggu: list.filter((s) => norm(s.status) === 'menunggu').length,
    selesai: list.filter((s) => norm(s.status) === 'selesai').length,
    final: list.filter(
      (s) => ['adjusted', 'ditolak'].includes(norm(s.status)),
    ).length,
  };
});

const selectedItem = computed(
  () => workItems.value.find((i) => i.key === selectedKey.value) ?? null,
);

const workStats = computed(() => {
  const total = workItems.value.length;
  const saved = workItems.value.filter((i) => i.saved).length;
  return {
    total,
    saved,
    remaining: total - saved,
    pct: total ? Math.min(100, Math.round((saved / total) * 100)) : 0,
  };
});

const workLocations = computed(() =>
  [
    ...new Set(
      workItems.value
        .map((i) => String(i.lokasi ?? '').trim())
        .filter(Boolean),
    ),
  ].sort((a, b) => a.localeCompare(b, 'id')),
);

const scanResults = computed(() => {
  const q = norm(searchTerm.value);
  if (!q) return [];
  return workItems.value
    .filter(
      (i) =>
        norm(i.sku).includes(q) ||
        norm(i.nama).includes(q) ||
        norm(i.batch).includes(q) ||
        norm(i.lokasi).includes(q) ||
        (i.barcode && norm(i.barcode).includes(q)),
    )
    .slice(0, 30);
});

const visibleItems = computed(() => {
  const loc = norm(locationFilter.value);
  return workItems.value
    .filter((i) => !loc || norm(i.lokasi) === loc)
    .slice()
    .sort(
      (a, b) =>
        Number(a.saved) - Number(b.saved) ||
        a.nama.localeCompare(b.nama, 'id'),
    );
});

function itemKey(sku: string, batch: string, lokasi: string): string {
  return `${norm(sku)}|${norm(batch)}|${norm(lokasi)}`;
}

function statusClass(status?: string): string {
  const s = norm(status);
  if (s === 'selesai') return 'pda-badge-ok';
  if (s === 'adjusted') return 'pda-badge-info';
  if (s === 'ditolak') return 'pda-badge-danger';
  return 'pda-badge-warn';
}

async function loadStock() {
  stock.value = await fclQuery<StockRow>('stock', {
    select: '*',
    order: 'sku.asc',
    limit: 20_000,
  });
}

async function loadOpname() {
  opnameRows.value = await fclQuery<StockOpnameRow>('stockopname', {
    select: '*',
    order: 'createdAt.desc',
    limit: 20_000,
  });
}

async function loadAll(silent = false) {
  if (!silent) loading.value = true;
  try {
    await Promise.all([loadStock(), loadOpname()]);
  } catch (err: any) {
    notification.error({
      message: 'Stock Opname',
      description: err?.message || 'Gagal memuat data stock opname',
    });
  } finally {
    if (!silent) loading.value = false;
  }
}

function buildWorkItems(session: SessionView) {
  const details = opnameRows.value.filter(
    (r) =>
      String(r.sessionId) === session.id && String(r.sku ?? '').trim() !== '',
  );
  const existing = new Map<string, StockOpnameRow>();
  for (const d of details) {
    existing.set(
      itemKey(d.sku ?? '', d.batch ?? '', d.lokasi ?? ''),
      d,
    );
  }

  const scope =
    norm(session.jenis) === 'lokasi tertentu'
      ? stock.value.filter((r) => norm(r.lokasi) === norm(session.lokasi))
      : stock.value;

  const items: WorkItem[] = scope.map((r) => {
    const key = itemKey(r.sku ?? '', r.batch ?? '', r.lokasi ?? '');
    const found = existing.get(key);
    return {
      key,
      sku: String(r.sku ?? ''),
      nama: String(r.nama ?? '-'),
      lokasi: String(r.lokasi ?? ''),
      batch: String(r.batch ?? ''),
      barcode: String(r.barcode ?? ''),
      expDate: String(r.expDate ?? ''),
      satuan: String(r.satuan ?? ''),
      stokSistem: num(found?.stokSistem ?? r.stok),
      fisik: found ? num(found.stokFisik) : num(r.stok),
      rowId: found?.id ?? '',
      saved: !!found,
    };
  });

  // Baris lama yang stoknya sudah tidak ada tetap ditampilkan agar tidak hilang.
  const scopeKeys = new Set(items.map((i) => i.key));
  for (const d of details) {
    const key = itemKey(d.sku ?? '', d.batch ?? '', d.lokasi ?? '');
    if (scopeKeys.has(key)) continue;
    items.push({
      key,
      sku: String(d.sku ?? ''),
      nama: String(d.nama ?? '-'),
      lokasi: String(d.lokasi ?? ''),
      batch: String(d.batch ?? ''),
      barcode: '',
      expDate: String(d.expDate ?? ''),
      satuan: '',
      stokSistem: num(d.stokSistem),
      fisik: num(d.stokFisik),
      rowId: d.id,
      saved: true,
    });
  }

  items.sort(
    (a, b) =>
      a.lokasi.localeCompare(b.lokasi, 'id') ||
      a.nama.localeCompare(b.nama, 'id'),
  );
  workItems.value = items;
}

function openSession(session: SessionView) {
  activeSessionId.value = session.id;
  locationFilter.value =
    norm(session.jenis) === 'lokasi tertentu' ? session.lokasi : '';
  selectedKey.value = '';
  scanQuery.value = '';
  searchTerm.value = '';
  lastResult.value = null;
  buildWorkItems(session);
  view.value = 'work';
  setTimeout(() => scanRef.value?.focus(), 150);
}

function backToList() {
  view.value = 'list';
  activeSessionId.value = '';
  workItems.value = [];
  selectedKey.value = '';
  locationFilter.value = '';
  scanQuery.value = '';
  searchTerm.value = '';
  lastResult.value = null;
}

function openCreate() {
  createTanggal.value = todayKey();
  createJenis.value = 'semua';
  createLokasi.value = '';
  createCatatan.value = '';
  createOpen.value = true;
}

async function createSession() {
  if (createJenis.value === 'lokasi' && !createLokasi.value) {
    notification.warning({
      message: 'Lokasi belum dipilih',
      description: 'Pilih lokasi yang akan dihitung terlebih dahulu.',
    });
    return;
  }
  creating.value = true;
  try {
    const id = `SO-PDA-${Date.now()}`;
    const lokasiTarget =
      createJenis.value === 'semua' ? 'Semua Lokasi' : createLokasi.value;
    await fclInsert('stockopname', [
      {
        id,
        sessionId: id,
        tanggal: createTanggal.value,
        jenis:
          createJenis.value === 'semua'
            ? 'Semua Lokasi'
            : 'Lokasi Tertentu',
        lokasiTarget,
        status: 'Menunggu',
        catatan: createCatatan.value.trim(),
        createdAt: nowStamp(),
      },
    ]);
    await loadOpname();
    const session = sessions.value.find((s) => s.id === id);
    createOpen.value = false;
    if (session) openSession(session);
    notification.success({
      message: 'Sesi dibuat',
      description: 'Mulai scan lokasi atau SKU untuk menghitung fisik.',
    });
  } catch (err: any) {
    notification.error({
      message: 'Buat Sesi',
      description: err?.message || 'Gagal membuat sesi stock opname',
    });
  } finally {
    creating.value = false;
  }
}

function selectItem(item: WorkItem) {
  selectedKey.value = item.key;
  fisik.value = num(item.fisik);
  scanQuery.value = '';
  searchTerm.value = '';
  lastResult.value = null;
  nextTick(() => {
    qtyRef.value?.focus();
    qtyRef.value?.select();
  });
}

function matchSystem() {
  if (selectedItem.value) fisik.value = selectedItem.value.stokSistem;
  nextTick(() => qtyRef.value?.focus());
}

function handleScan(value: string) {
  const raw = String(value ?? '').trim();
  if (!raw) return;
  const key = norm(raw);
  scanQuery.value = '';
  searchTerm.value = raw;

  const byLocation = workLocations.value.find((l) => norm(l) === key);
  if (byLocation) {
    locationFilter.value = byLocation;
    selectedKey.value = '';
    searchTerm.value = '';
    lastResult.value = {
      ok: true,
      title: 'Lokasi dipilih',
      detail: `Menampilkan barang di lokasi ${byLocation}.`,
    };
    feedback(true);
    setTimeout(() => scanRef.value?.focus(), 60);
    return;
  }

  const exact = workItems.value.filter(
    (i) =>
      norm(i.sku) === key || (i.barcode && norm(i.barcode) === key),
  );
  const match =
    exact.find((i) => !i.saved) ?? exact[0] ?? null;
  if (match) {
    locationFilter.value = '';
    selectItem(match);
    lastResult.value = {
      ok: true,
      title: 'Barang ditemukan',
      detail: `${match.sku} · ${match.nama}`,
    };
    feedback(true);
    return;
  }

  if (scanResults.value.length === 1) {
    const only = scanResults.value[0]!;
    locationFilter.value = '';
    selectItem(only);
    feedback(true);
    return;
  }

  if (scanResults.value.length > 1) {
    selectedKey.value = '';
    lastResult.value = {
      ok: true,
      title: 'Beberapa barang cocok',
      detail: 'Pilih salah satu barang pada daftar di bawah.',
    };
    feedback(true);
    return;
  }

  lastResult.value = {
    ok: false,
    title: 'Barang tidak ditemukan',
    detail: `"${raw}" tidak ada dalam cakupan sesi ini.`,
  };
  searchTerm.value = '';
  feedback(false);
  setTimeout(() => scanRef.value?.focus(), 60);
}

async function saveSelected() {
  const item = selectedItem.value;
  const session = activeSession.value;
  if (!item || !session) return;
  const fisikValue = num(fisik.value);
  item.fisik = fisikValue;
  busy.value = true;
  try {
    const selisih = fisikValue - item.stokSistem;
    if (item.rowId) {
      await fclPatch('stockopname', item.rowId, {
        stokFisik: String(fisikValue),
        selisih: String(selisih),
        status: 'Menunggu',
      });
    } else {
      const rowId = `${session.id}-${Date.now()}`;
      await fclInsert('stockopname', [
        {
          id: rowId,
          sessionId: session.id,
          tanggal: session.tanggal,
          sku: item.sku,
          nama: item.nama,
          lokasi: item.lokasi,
          batch: item.batch,
          expDate: item.expDate,
          stokSistem: String(item.stokSistem),
          stokFisik: String(fisikValue),
          selisih: String(selisih),
          status: 'Menunggu',
          createdAt: nowStamp(),
        },
      ]);
      item.rowId = rowId;
    }
    item.saved = true;
    lastResult.value = {
      ok: true,
      title: 'Hitungan disimpan',
      detail: `${item.sku} · sistem ${fmtNum(item.stokSistem)} · fisik ${fmtNum(
        fisikValue,
      )} · selisih ${fmtNum(selisih)}`,
    };
    feedback(true);
    selectedKey.value = '';
    scanQuery.value = '';
    searchTerm.value = '';
    await loadOpname();
    setTimeout(() => scanRef.value?.focus(), 80);
  } catch (err: any) {
    notification.error({
      message: 'Simpan Hitungan',
      description: err?.message || 'Gagal menyimpan hasil hitung',
    });
  } finally {
    busy.value = false;
  }
}

function finishOpname() {
  const session = activeSession.value;
  if (!session) return;
  const belum = workStats.value.remaining;
  Modal.confirm({
    title: 'Selesaikan stock opname?',
    content: `${
      belum > 0
        ? `${belum} barang belum dihitung akan memakai stok sistem sebagai fisik. `
        : ''
    }Hasil akan disimpan sebagai status Selesai.`,
    okText: 'Selesaikan',
    cancelText: 'Batal',
    onOk: async () => {
      busy.value = true;
      try {
        await fclDeleteWhere('stockopname', [
          { col: 'sessionId', value: session.id },
        ]);
        const marker = {
          id: session.id,
          sessionId: session.id,
          tanggal: session.tanggal,
          jenis: session.jenis,
          lokasiTarget: session.lokasi,
          status: 'Selesai',
          catatan: session.catatan,
          createdAt: nowStamp(),
        };
        const details = workItems.value.map((i) => ({
          sessionId: session.id,
          tanggal: session.tanggal,
          sku: i.sku,
          nama: i.nama,
          lokasi: i.lokasi,
          batch: i.batch,
          expDate: i.expDate,
          stokSistem: String(i.stokSistem),
          stokFisik: String(num(i.fisik)),
          selisih: String(num(i.fisik) - i.stokSistem),
          status: 'Selesai',
          createdAt: nowStamp(),
        }));
        await fclInsert('stockopname', [marker, ...details]);
        notification.success({
          message: 'Stock opname selesai',
          description: `${details.length} barang tercatat. Pilih Adjustment atau Tolak.`,
        });
        feedback(true);
        backToList();
        await loadAll(true);
      } catch (err: any) {
        notification.error({
          message: 'Selesaikan Opname',
          description: err?.message || 'Gagal menyimpan hasil opname',
        });
      } finally {
        busy.value = false;
      }
    },
  });
}

function adjustment(session: SessionView) {
  Modal.confirm({
    title: 'Terapkan adjustment?',
    content: `Stok sistem akan diubah sesuai stok fisik sesi ${session.tanggal} (${session.lokasi}).`,
    okText: 'Adjustment',
    onOk: async () => {
      try {
        const details = opnameRows.value.filter(
          (r) =>
            String(r.sessionId) === session.id &&
            String(r.sku ?? '').trim() !== '',
        );
        let updated = 0;
        let dibuat = 0;
        for (const r of details) {
          const found = stock.value.find(
            (x) =>
              norm(x.sku) === norm(r.sku) &&
              norm(x.batch) === norm(r.batch) &&
              norm(x.lokasi) === norm(r.lokasi),
          );
          if (found) {
            await fclPatch('stock', found.id!, {
              stok: String(num(r.stokFisik)),
            });
            updated++;
          } else {
            await fclInsert('stock', [
              {
                sku: r.sku || '',
                nama: r.nama || '',
                batch: r.batch || '',
                expDate: r.expDate || '',
                lokasi: r.lokasi || '',
                stok: String(num(r.stokFisik)),
                stokAwal: num(r.stokFisik),
                satuan: '',
                createdAt: nowStamp(),
                createdBy: 'opname',
              },
            ]);
            dibuat++;
          }
        }
        const rows = opnameRows.value.filter(
          (r) => String(r.sessionId) === session.id,
        );
        for (const r of rows) {
          await fclPatch('stockopname', r.id, {
            status: 'Adjusted',
            adjustedAt: nowStamp(),
          });
        }
        notification.success({
          message: 'Adjustment diterapkan',
          description: `${updated} stok diupdate, ${dibuat} dibuat.`,
        });
        await loadAll(true);
      } catch (err: any) {
        notification.error({
          message: 'Adjustment',
          description: err?.message || 'Gagal menerapkan adjustment',
        });
      }
    },
  });
}

function rejectSession(session: SessionView) {
  Modal.confirm({
    title: 'Tolak sesi opname?',
    content: 'Stok tidak akan diubah. Sesi ditandai sebagai Ditolak.',
    okText: 'Tolak',
    okType: 'danger',
    onOk: async () => {
      try {
        const rows = opnameRows.value.filter(
          (r) => String(r.sessionId) === session.id,
        );
        for (const r of rows) {
          await fclPatch('stockopname', r.id, { status: 'Ditolak' });
        }
        notification.success({ message: 'Sesi ditolak' });
        await loadAll(true);
      } catch (err: any) {
        notification.error({
          message: 'Tolak Sesi',
          description: err?.message || 'Gagal menolak sesi',
        });
      }
    },
  });
}

function deleteSession(session: SessionView) {
  Modal.confirm({
    title: 'Hapus sesi opname?',
    content: `Sesi ${session.tanggal} (${session.lokasi}) beserta seluruh hasilnya akan dihapus.`,
    okText: 'Hapus',
    okType: 'danger',
    onOk: async () => {
      try {
        await fclDeleteWhere('stockopname', [
          { col: 'sessionId', value: session.id },
        ]);
        if (activeSessionId.value === session.id) backToList();
        notification.success({ message: 'Sesi dihapus' });
        await loadAll(true);
      } catch (err: any) {
        notification.error({
          message: 'Hapus Sesi',
          description: err?.message || 'Gagal menghapus sesi',
        });
      }
    },
  });
}

onMounted(() => void loadAll());
</script>

<template>
  <div class="pda-view">
    <!-- ── Daftar sesi ──────────────────────────────────────────────── -->
    <template v-if="view === 'list'">
      <div class="pda-view-head">
        <div>
          <div class="pda-view-title">Stock Opname Barang</div>
          <div class="pda-view-sub">
            Hitung fisik per lokasi dengan scan
          </div>
        </div>
        <a-button class="pda-ghost-btn" size="small" @click="loadAll(true)">
          <IconifyIcon icon="lucide:refresh-cw" />
        </a-button>
      </div>

      <a-button
        block
        class="pda-primary-btn"
        type="primary"
        @click="openCreate"
      >
        <IconifyIcon icon="lucide:plus" />
        Sesi Opname Baru
      </a-button>

      <div class="pda-stat-grid">
        <div class="pda-stat">
          <div class="pda-stat-label">Total Sesi</div>
          <div class="pda-stat-value">{{ sessionCounts.total }}</div>
        </div>
        <div class="pda-stat pda-stat-warn">
          <div class="pda-stat-label">Menunggu</div>
          <div class="pda-stat-value">{{ sessionCounts.menunggu }}</div>
        </div>
        <div class="pda-stat pda-stat-ok">
          <div class="pda-stat-label">Selesai</div>
          <div class="pda-stat-value">{{ sessionCounts.selesai }}</div>
        </div>
        <div class="pda-stat">
          <div class="pda-stat-label">Final</div>
          <div class="pda-stat-value">{{ sessionCounts.final }}</div>
        </div>
      </div>

      <div v-if="loading" class="pda-loading">
        <a-spin size="large" />
        <span>Memuat sesi stock opname…</span>
      </div>

      <div v-else class="pda-list">
        <div
          v-for="s in sessions"
          :key="s.id"
          class="pda-card pda-session"
          role="button"
          tabindex="0"
          @click="openSession(s)"
          @keydown.enter="openSession(s)"
        >
          <div class="pda-task-head">
            <div class="pda-task-name">
              {{ s.lokasi }}
            </div>
            <span class="pda-badge" :class="statusClass(s.status)">
              {{ s.status }}
            </span>
          </div>
          <div class="pda-task-meta">
            <span>
              <IconifyIcon icon="lucide:calendar" />
              {{ s.tanggal || '-' }}
            </span>
            <span>
              <IconifyIcon icon="lucide:package" />
              {{ s.detailCount }} item
            </span>
          </div>
          <div v-if="s.catatan" class="pda-session-note">
            {{ s.catatan }}
          </div>
          <div class="pda-session-actions">
            <a-button
              v-if="norm(s.status) === 'menunggu'"
              size="small"
              type="primary"
              @click.stop="openSession(s)"
            >
              <IconifyIcon icon="lucide:play" />
              Kerjakan
            </a-button>
            <template v-if="norm(s.status) === 'selesai'">
              <a-button
                size="small"
                type="primary"
                @click.stop="adjustment(s)"
              >
                Adjustment
              </a-button>
              <a-button size="small" @click.stop="rejectSession(s)">
                Tolak
              </a-button>
            </template>
            <a-button
              size="small"
              type="text"
              @click.stop="deleteSession(s)"
            >
              <IconifyIcon icon="lucide:trash-2" />
            </a-button>
          </div>
        </div>

        <div v-if="!sessions.length" class="pda-empty">
          <IconifyIcon icon="lucide:clipboard-list" />
          <div>Belum ada sesi stock opname.</div>
          <a-button class="pda-action-btn" @click="openCreate">
            Buat sesi pertama
          </a-button>
        </div>
      </div>
    </template>

    <!-- ── Kerjakan sesi ───────────────────────────────────────────── -->
    <template v-else>
      <div class="pda-view-head">
        <button class="pda-back" type="button" @click="backToList">
          <IconifyIcon icon="lucide:arrow-left" />
        </button>
        <div class="pda-view-head-main">
          <div class="pda-view-title">
            {{ activeSession?.lokasi || 'Stock Opname' }}
          </div>
          <div class="pda-view-sub">
            {{ activeSession?.tanggal || '-' }} ·
            {{ activeSession?.jenis || '-' }}
          </div>
        </div>
        <span class="pda-badge" :class="statusClass(activeSession?.status)">
          {{ activeSession?.status || '-' }}
        </span>
      </div>

      <div class="pda-progress-card">
        <div class="pda-progress-top">
          <div>
            <div class="pda-progress-value">{{ workStats.pct }}%</div>
            <div class="pda-progress-label">
              {{ workStats.saved }} / {{ workStats.total }} item dihitung
            </div>
          </div>
          <div class="pda-progress-rest">
            <div class="pda-progress-rest-value">
              {{ workStats.remaining }}
            </div>
            <div class="pda-progress-label">belum</div>
          </div>
        </div>
        <div class="pda-progress pda-progress-lg">
          <div
            class="pda-progress-bar"
            :style="{ width: workStats.pct + '%' }"
          ></div>
        </div>
      </div>

      <PdaScanInput
        v-if="!readOnly"
        ref="scanRef"
        v-model="scanQuery"
        :disabled="busy"
        placeholder="Scan lokasi atau SKU"
        @scan="handleScan"
      />
      <div v-else class="pda-note">
        <IconifyIcon icon="lucide:info" />
        Sesi ini sudah {{ activeSession?.status }} — hitungan tidak bisa diubah.
      </div>

      <div v-if="locationFilter" class="pda-filter-chip">
        <IconifyIcon icon="lucide:map-pin" />
        Lokasi {{ locationFilter }}
        <button
          type="button"
          class="pda-filter-clear"
          @click="locationFilter = ''"
        >
          <IconifyIcon icon="lucide:x" />
        </button>
      </div>

      <div
        v-if="lastResult"
        class="pda-result"
        :class="lastResult.ok ? 'pda-result-ok' : 'pda-result-error'"
      >
        <IconifyIcon
          :icon="
            lastResult.ok ? 'lucide:circle-check' : 'lucide:triangle-alert'
          "
        />
        <div>
          <div class="pda-result-title">{{ lastResult.title }}</div>
          <div v-if="lastResult.detail" class="pda-result-detail">
            {{ lastResult.detail }}
          </div>
        </div>
      </div>

      <!-- Editor hitungan -->
      <div
        v-if="selectedItem && !readOnly"
        class="pda-card pda-editor"
      >
        <div class="pda-editor-title">{{ selectedItem.nama }}</div>
        <div class="pda-editor-meta">
          {{ selectedItem.sku }} · {{ selectedItem.lokasi || 'Tanpa lokasi' }}
          <template v-if="selectedItem.batch">
            · batch {{ selectedItem.batch }}
          </template>
        </div>
        <div class="pda-editor-grid">
          <div class="pda-editor-stat">
            <span>Stok sistem</span>
            <strong>{{ fmtNum(selectedItem.stokSistem) }}</strong>
          </div>
          <div class="pda-editor-qty">
            <span>Stok fisik</span>
            <input
              ref="qtyRef"
              v-model.number="fisik"
              class="pda-qty-input"
              inputmode="numeric"
              min="0"
              type="number"
              @keydown.enter.prevent="saveSelected"
            />
          </div>
        </div>
        <div class="pda-editor-actions">
          <a-button size="small" @click="matchSystem">
            Samakan sistem
          </a-button>
          <a-button
            :loading="busy"
            size="small"
            type="primary"
            @click="saveSelected"
          >
            <IconifyIcon icon="lucide:check" />
            Simpan
          </a-button>
        </div>
      </div>

      <!-- Hasil pencarian scan -->
      <template v-if="searchTerm && !selectedItem">
        <div class="pda-section-title">
          Hasil pencarian
          <span class="pda-section-count">{{ scanResults.length }}</span>
        </div>
        <div class="pda-list pda-list-compact">
          <button
            v-for="i in scanResults"
            :key="i.key"
            class="pda-card pda-result-row"
            type="button"
            @click="selectItem(i)"
          >
            <div class="pda-result-main">
              <div class="pda-result-name">{{ i.nama }}</div>
              <div class="pda-result-meta">
                {{ i.sku }} · {{ i.lokasi || '-' }}
                <template v-if="i.batch"> · {{ i.batch }}</template>
              </div>
            </div>
            <div class="pda-result-side">
              <span
                v-if="i.saved"
                class="pda-badge pda-badge-ok"
              >
                Tersimpan
              </span>
              <div class="pda-result-qty">
                {{ fmtNum(i.stokSistem) }}
              </div>
            </div>
          </button>
        </div>
      </template>

      <div v-if="!readOnly" class="pda-action-row">
        <a-button class="pda-action-btn" :loading="busy" @click="finishOpname">
          <IconifyIcon icon="lucide:check" />
          Selesaikan Opname
        </a-button>
      </div>

      <template v-if="canAdjust || canReject">
        <div class="pda-action-row">
          <a-button
            v-if="canReject"
            class="pda-action-btn"
            danger
            @click="activeSession && rejectSession(activeSession)"
          >
            Tolak
          </a-button>
          <a-button
            v-if="canAdjust"
            class="pda-action-btn"
            type="primary"
            @click="activeSession && adjustment(activeSession)"
          >
            Adjustment
          </a-button>
        </div>
      </template>

      <div class="pda-section-title">
        Daftar barang
        <span class="pda-section-count">{{ visibleItems.length }}</span>
      </div>
      <div class="pda-list pda-list-compact">
        <button
          v-for="i in visibleItems.slice(0, 200)"
          :key="i.key"
          class="pda-card pda-count-row"
          type="button"
          :class="{ 'pda-count-saved': i.saved }"
          @click="!readOnly && selectItem(i)"
        >
          <div class="pda-result-main">
            <div class="pda-result-name">{{ i.nama }}</div>
            <div class="pda-result-meta">
              {{ i.sku }} · {{ i.lokasi || '-' }}
              <template v-if="i.batch"> · {{ i.batch }}</template>
            </div>
          </div>
          <div class="pda-result-side">
            <div class="pda-count-values">
              <span class="pda-muted">Sistem {{ fmtNum(i.stokSistem) }}</span>
              <strong>Fisik {{ fmtNum(i.fisik) }}</strong>
            </div>
            <span
              class="pda-badge"
              :class="i.saved ? 'pda-badge-ok' : 'pda-badge-warn'"
            >
              {{ i.saved ? 'Tersimpan' : 'Belum' }}
            </span>
          </div>
        </button>
      </div>
      <div
        v-if="visibleItems.length > 200"
        class="pda-note pda-note-center"
      >
        Menampilkan 200 dari {{ visibleItems.length }} item. Gunakan scan untuk
        mempercepat.
      </div>
    </template>

    <!-- ── Modal sesi baru ─────────────────────────────────────────── -->
    <a-modal
      v-model:open="createOpen"
      :confirm-loading="creating"
      cancel-text="Batal"
      ok-text="Buat Sesi"
      title="Sesi Stock Opname Baru"
      wrap-class-name="pda-modal"
      @ok="createSession"
    >
      <div class="pda-form">
        <label class="pda-form-label">Tanggal</label>
        <input v-model="createTanggal" class="pda-date-input" type="date" />

        <label class="pda-form-label">Cakupan</label>
        <div class="pda-chip-row">
          <button
            class="pda-chip"
            :class="{ 'pda-chip-active': createJenis === 'semua' }"
            type="button"
            @click="createJenis = 'semua'"
          >
            Semua Lokasi
          </button>
          <button
            class="pda-chip"
            :class="{ 'pda-chip-active': createJenis === 'lokasi' }"
            type="button"
            @click="createJenis = 'lokasi'"
          >
            Lokasi Tertentu
          </button>
        </div>

        <template v-if="createJenis === 'lokasi'">
          <label class="pda-form-label">Lokasi</label>
          <a-select
            v-model:value="createLokasi"
            allow-clear
            placeholder="Pilih lokasi"
            show-search
          >
            <a-select-option
              v-for="loc in locations"
              :key="loc"
              :value="loc"
            >
              {{ loc }}
            </a-select-option>
          </a-select>
        </template>

        <label class="pda-form-label">Catatan (opsional)</label>
        <textarea
          v-model="createCatatan"
          class="pda-textarea"
          placeholder="Contoh: opname akhir bulan"
          rows="2"
        ></textarea>
      </div>
    </a-modal>
  </div>
</template>

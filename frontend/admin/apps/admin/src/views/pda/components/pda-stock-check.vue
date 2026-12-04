<script lang="ts" setup>
/**
 * Cek Stock Barang (Mode PDA).
 * Satu kolom scan menerima kode lokasi, SKU, atau barcode. Hasil menampilkan
 * detail lengkap: total stok, stok minimum, status, dan rincian per batch/lokasi.
 */
import { computed, onMounted, ref } from 'vue';

import { IconifyIcon } from '@vben/icons';

import { notification } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclQuery } from '#/api/warehouse';
import {
  groupStockBySku,
  stockExpiringCount,
  stockLowCount,
  type StockGroup,
} from '#/utils/warehouse-stock';

import {
  feedback,
  fmtNum,
  norm,
  num,
  type StockRow,
  stockStatus,
  stockStatusClass,
} from '../use-pda';
import PdaScanInput from './pda-scan-input.vue';

type Mode = 'detail' | 'idle' | 'location' | 'notfound' | 'results';

const loading = ref(true);
const rows = ref<StockRow[]>([]);
const query = ref('');
const lastQuery = ref('');
const mode = ref<Mode>('idle');
const selectedKey = ref('');
const selectedLocation = ref('');
const scanRef = ref<any>(null);

const groups = computed(() => groupStockBySku(rows.value));

const locations = computed(() =>
  [
    ...new Set(
      rows.value
        .map((r) => String(r.lokasi ?? '').trim())
        .filter(Boolean),
    ),
  ].sort((a, b) => a.localeCompare(b, 'id')),
);

const summary = computed(() => ({
  jenis: groups.value.length,
  unit: groups.value.reduce((s, g) => s + g.total, 0),
  rendah: stockLowCount(groups.value),
  exp: stockExpiringCount(groups.value, 30),
  lokasi: locations.value.length,
}));

const selectedGroup = computed<null | StockGroup>(
  () => groups.value.find((g) => g.key === selectedKey.value) ?? null,
);

const locationGroups = computed(() =>
  groups.value.filter((g) =>
    g.rows.some((r) => norm(r.lokasi) === norm(selectedLocation.value)),
  ),
);

const locationUnit = computed(() =>
  locationGroups.value.reduce((s, g) => {
    const atLoc = g.rows.filter(
      (r) => norm(r.lokasi) === norm(selectedLocation.value),
    );
    return s + atLoc.reduce((a, r) => a + num(r.stok), 0);
  }, 0),
);

const searchGroups = computed(() => {
  const q = norm(lastQuery.value);
  if (!q) return [];
  return groups.value
    .filter(
      (g) =>
        norm(g.sku).includes(q) ||
        norm(g.nama).includes(q) ||
        norm(g.barcode).includes(q) ||
        norm(g.kategori).includes(q) ||
        g.rows.some(
          (r) => norm(r.lokasi).includes(q) || norm(r.batch).includes(q),
        ),
    )
    .slice(0, 40);
});

const lowGroups = computed(() =>
  groups.value
    .filter((g) => g.minRef > 0 && g.total <= g.minRef)
    .sort((a, b) => a.total - b.total)
    .slice(0, 8),
);

function groupRows(group: StockGroup): StockRow[] {
  return [...group.rows].sort(
    (a, b) =>
      String(a.lokasi ?? '').localeCompare(String(b.lokasi ?? '')) ||
      String(a.batch ?? '').localeCompare(String(b.batch ?? '')),
  );
}

function expClass(exp?: null | string): string {
  if (!exp) return '';
  const d = dayjs(String(exp).slice(0, 10));
  if (!d.isValid()) return '';
  const diff = d.diff(dayjs().startOf('day'), 'day');
  if (diff < 0) return 'pda-exp-expired';
  if (diff <= 30) return 'pda-exp-soon';
  return '';
}

function expLabel(exp?: null | string): string {
  if (!exp) return '';
  const d = dayjs(String(exp).slice(0, 10));
  if (!d.isValid()) return '';
  const diff = d.diff(dayjs().startOf('day'), 'day');
  if (diff < 0) return 'Expired';
  if (diff <= 30) return `${diff} hari`;
  return '';
}

function openGroup(key: string) {
  selectedKey.value = key;
  mode.value = 'detail';
  feedback(true);
}

function openLocation(loc: string) {
  selectedLocation.value = loc;
  mode.value = 'location';
  feedback(true);
}

function back() {
  mode.value = 'idle';
  selectedKey.value = '';
  selectedLocation.value = '';
  query.value = '';
  lastQuery.value = '';
  setTimeout(() => scanRef.value?.focus(), 80);
}

function handleScan(value: string) {
  const raw = String(value ?? '').trim();
  if (!raw) return;
  const key = norm(raw);
  lastQuery.value = raw;
  query.value = '';

  const bySku = groups.value.find((g) => norm(g.sku) === key);
  if (bySku) {
    openGroup(bySku.key);
    return;
  }

  const byBarcode = groups.value.find(
    (g) =>
      norm(g.barcode) === key ||
      g.rows.some((r) => norm(r.barcode) === key),
  );
  if (byBarcode) {
    openGroup(byBarcode.key);
    return;
  }

  const byLocation = locations.value.find((l) => norm(l) === key);
  if (byLocation) {
    openLocation(byLocation);
    return;
  }

  if (searchGroups.value.length === 1) {
    openGroup(searchGroups.value[0]!.key);
    return;
  }

  mode.value = searchGroups.value.length ? 'results' : 'notfound';
  feedback(searchGroups.value.length > 0);
}

async function load() {
  loading.value = true;
  try {
    rows.value = await fclQuery<StockRow>('stock', {
      select: '*',
      order: 'sku.asc',
      limit: 20_000,
    });
  } catch (err: any) {
    notification.error({
      message: 'Cek Stock',
      description: err?.message || 'Gagal memuat data stok',
    });
  } finally {
    loading.value = false;
    setTimeout(() => scanRef.value?.focus(), 150);
  }
}

onMounted(() => void load());
</script>

<template>
  <div class="pda-view">
    <div class="pda-view-head">
      <div>
        <div class="pda-view-title">Cek Stock Barang</div>
        <div class="pda-view-sub">
          Scan lokasi, SKU, atau barcode untuk melihat detail stok
        </div>
      </div>
      <a-button class="pda-ghost-btn" size="small" @click="load">
        <IconifyIcon icon="lucide:refresh-cw" />
      </a-button>
    </div>

    <PdaScanInput
      ref="scanRef"
      v-model="query"
      button-text="Cari"
      placeholder="Scan / ketik lokasi, SKU, atau barcode"
      @scan="handleScan"
    />

    <div v-if="loading" class="pda-loading">
      <a-spin size="large" />
      <span>Memuat data stok…</span>
    </div>

    <!-- ── Ringkasan awal ───────────────────────────────────────────── -->
    <template v-else-if="mode === 'idle'">
      <div class="pda-stat-grid">
        <div class="pda-stat">
          <div class="pda-stat-label">Jenis SKU</div>
          <div class="pda-stat-value">{{ summary.jenis }}</div>
        </div>
        <div class="pda-stat pda-stat-ok">
          <div class="pda-stat-label">Total Unit</div>
          <div class="pda-stat-value">{{ fmtNum(summary.unit) }}</div>
        </div>
        <div class="pda-stat pda-stat-warn">
          <div class="pda-stat-label">Stok Rendah</div>
          <div class="pda-stat-value">{{ summary.rendah }}</div>
        </div>
        <div class="pda-stat pda-stat-danger">
          <div class="pda-stat-label">Segera Exp</div>
          <div class="pda-stat-value">{{ summary.exp }}</div>
        </div>
      </div>

      <div class="pda-section-title">
        Lokasi
        <span class="pda-section-count">{{ summary.lokasi }}</span>
      </div>
      <div class="pda-chip-wrap">
        <button
          v-for="loc in locations.slice(0, 30)"
          :key="loc"
          class="pda-chip"
          type="button"
          @click="openLocation(loc)"
        >
          <IconifyIcon icon="lucide:map-pin" />
          {{ loc }}
        </button>
        <span v-if="!locations.length" class="pda-muted">
          Belum ada data lokasi.
        </span>
      </div>

      <template v-if="lowGroups.length">
        <div class="pda-section-title">Perlu restock</div>
        <div class="pda-list">
          <button
            v-for="g in lowGroups"
            :key="g.key"
            class="pda-card pda-result-row"
            type="button"
            @click="openGroup(g.key)"
          >
            <div class="pda-result-main">
              <div class="pda-result-name">{{ g.nama }}</div>
              <div class="pda-result-meta">{{ g.sku }} · {{ g.kategori }}</div>
            </div>
            <div class="pda-result-side">
              <span class="pda-badge" :class="stockStatusClass(stockStatus(g.total, g.minRef))">
                {{ stockStatus(g.total, g.minRef) }}
              </span>
              <div class="pda-result-qty">
                {{ fmtNum(g.total) }} {{ g.satuan }}
              </div>
            </div>
          </button>
        </div>
      </template>
    </template>

    <!-- ── Hasil pencarian ─────────────────────────────────────────── -->
    <template v-else-if="mode === 'results'">
      <div class="pda-subhead">
        <button class="pda-back" type="button" @click="back">
          <IconifyIcon icon="lucide:arrow-left" />
        </button>
        <div>
          <div class="pda-subhead-title">Hasil pencarian</div>
          <div class="pda-subhead-sub">
            "{{ lastQuery }}" · {{ searchGroups.length }} hasil
          </div>
        </div>
      </div>
      <div class="pda-list">
        <button
          v-for="g in searchGroups"
          :key="g.key"
          class="pda-card pda-result-row"
          type="button"
          @click="openGroup(g.key)"
        >
          <div class="pda-result-main">
            <div class="pda-result-name">{{ g.nama }}</div>
            <div class="pda-result-meta">
              {{ g.sku }} · {{ g.kategori }} · {{ g.hint }}
            </div>
          </div>
          <div class="pda-result-side">
            <span
              class="pda-badge"
              :class="stockStatusClass(stockStatus(g.total, g.minRef))"
            >
              {{ stockStatus(g.total, g.minRef) }}
            </span>
            <div class="pda-result-qty">
              {{ fmtNum(g.total) }} {{ g.satuan }}
            </div>
          </div>
        </button>
      </div>
    </template>

    <!-- ── Detail SKU ──────────────────────────────────────────────── -->
    <template v-else-if="mode === 'detail' && selectedGroup">
      <div class="pda-subhead">
        <button class="pda-back" type="button" @click="back">
          <IconifyIcon icon="lucide:arrow-left" />
        </button>
        <div>
          <div class="pda-subhead-title">Detail Barang</div>
          <div class="pda-subhead-sub">{{ selectedGroup.sku }}</div>
        </div>
      </div>

      <div class="pda-card pda-detail-head">
        <div class="pda-detail-title">{{ selectedGroup.nama }}</div>
        <div class="pda-detail-tags">
          <span
            class="pda-badge"
            :class="
              stockStatusClass(
                stockStatus(selectedGroup.total, selectedGroup.minRef),
              )
            "
          >
            {{ stockStatus(selectedGroup.total, selectedGroup.minRef) }}
          </span>
          <span class="pda-tag">{{ selectedGroup.kategori }}</span>
          <span class="pda-tag">{{ selectedGroup.satuan || '-' }}</span>
        </div>
        <div class="pda-detail-meta">
          <div>
            <span>SKU</span>
            <strong>{{ selectedGroup.sku }}</strong>
          </div>
          <div>
            <span>Barcode</span>
            <strong>{{ selectedGroup.barcode || '-' }}</strong>
          </div>
        </div>
      </div>

      <div class="pda-stat-grid pda-stat-grid-3">
        <div class="pda-stat pda-stat-ok">
          <div class="pda-stat-label">Total Stok</div>
          <div class="pda-stat-value">{{ fmtNum(selectedGroup.total) }}</div>
        </div>
        <div class="pda-stat">
          <div class="pda-stat-label">Stok Min</div>
          <div class="pda-stat-value">{{ fmtNum(selectedGroup.minRef) }}</div>
        </div>
        <div class="pda-stat">
          <div class="pda-stat-label">Batch</div>
          <div class="pda-stat-value">{{ selectedGroup.rows.length }}</div>
        </div>
      </div>

      <div class="pda-section-title">Rincian batch &amp; lokasi</div>
      <div class="pda-list">
        <div
          v-for="r in groupRows(selectedGroup)"
          :key="String(r.id)"
          class="pda-card pda-batch"
        >
          <div class="pda-batch-head">
            <div class="pda-batch-loc">
              <IconifyIcon icon="lucide:map-pin" />
              {{ r.lokasi || 'Tanpa lokasi' }}
            </div>
            <div class="pda-batch-qty">
              {{ fmtNum(r.stok) }} {{ r.satuan || selectedGroup.satuan }}
            </div>
          </div>
          <div class="pda-batch-meta">
            <span>Batch: {{ r.batch || '-' }}</span>
            <span>Min: {{ fmtNum(r.stokMin) }}</span>
            <span v-if="r.expDate" class="pda-exp" :class="expClass(r.expDate)">
              Exp: {{ String(r.expDate).slice(0, 10) }}
              <template v-if="expLabel(r.expDate)">
                · {{ expLabel(r.expDate) }}
              </template>
            </span>
          </div>
        </div>
      </div>
    </template>

    <!-- ── Detail lokasi ───────────────────────────────────────────── -->
    <template v-else-if="mode === 'location'">
      <div class="pda-subhead">
        <button class="pda-back" type="button" @click="back">
          <IconifyIcon icon="lucide:arrow-left" />
        </button>
        <div>
          <div class="pda-subhead-title">Lokasi {{ selectedLocation }}</div>
          <div class="pda-subhead-sub">
            {{ locationGroups.length }} jenis · {{ fmtNum(locationUnit) }} unit
          </div>
        </div>
      </div>

      <div class="pda-list">
        <button
          v-for="g in locationGroups"
          :key="g.key"
          class="pda-card pda-result-row"
          type="button"
          @click="openGroup(g.key)"
        >
          <div class="pda-result-main">
            <div class="pda-result-name">{{ g.nama }}</div>
            <div class="pda-result-meta">{{ g.sku }} · {{ g.kategori }}</div>
          </div>
          <div class="pda-result-side">
            <span
              class="pda-badge"
              :class="stockStatusClass(stockStatus(g.total, g.minRef))"
            >
              {{ stockStatus(g.total, g.minRef) }}
            </span>
            <div class="pda-result-qty">
              {{ fmtNum(g.total) }} {{ g.satuan }}
            </div>
          </div>
        </button>
        <div v-if="!locationGroups.length" class="pda-empty">
          <IconifyIcon icon="lucide:package-search" />
          <div>Tidak ada barang pada lokasi ini.</div>
        </div>
      </div>
    </template>

    <!-- ── Tidak ditemukan ─────────────────────────────────────────── -->
    <template v-else-if="mode === 'notfound'">
      <div class="pda-empty pda-empty-lg">
        <IconifyIcon icon="lucide:search-x" />
        <div class="pda-empty-title">Kode tidak ditemukan</div>
        <div class="pda-muted">
          "{{ lastQuery }}" tidak cocok dengan lokasi, SKU, maupun barcode.
        </div>
        <a-button class="pda-action-btn" @click="back">
          Coba lagi
        </a-button>
      </div>
    </template>
  </div>
</template>

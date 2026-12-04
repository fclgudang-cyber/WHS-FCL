<script lang="ts" setup>
/**
 * Beranda Mode PDA — daftar karyawan beserta jam absensi pada tanggal terpilih.
 * Data diambil dari tabel yang sama dengan menu Absensi Karyawan.
 */
import { computed, onMounted, onUnmounted, ref } from 'vue';

import { IconifyIcon } from '@vben/icons';

import { notification } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclQuery } from '#/api/warehouse';

import { type AbsenRow, type KaryawanRow, norm, timeOnly } from '../use-pda';

const loading = ref(true);
const karyawan = ref<KaryawanRow[]>([]);
const absen = ref<AbsenRow[]>([]);
const tanggal = ref(dayjs().format('YYYY-MM-DD'));
const search = ref('');
const divisiFilter = ref('');
const now = ref(dayjs());

let clockTimer: ReturnType<typeof setInterval> | null = null;

function isResigned(k: KaryawanRow): boolean {
  return /resign/i.test(String(k.status ?? ''));
}

const activeKaryawan = computed(() =>
  karyawan.value.filter((k) => !isResigned(k)),
);

const divisiOptions = computed(() =>
  [
    ...new Set(
      activeKaryawan.value
        .map((k) => String(k.divisi ?? '').trim())
        .filter(Boolean),
    ),
  ].sort((a, b) => a.localeCompare(b, 'id')),
);

function absenOf(k: KaryawanRow): AbsenRow[] {
  const tgl = tanggal.value;
  return absen.value
    .filter((a) => {
      const samePerson =
        String(a.karyawanId ?? '') === String(k.id) ||
        (norm(a.fingerprintId) &&
          norm(a.fingerprintId) === norm(k.fingerprintId)) ||
        norm(a.nama) === norm(k.nama);
      return samePerson && String(a.tanggal ?? '').slice(0, 10) === tgl;
    })
    .sort((a, b) => String(a.jam ?? '').localeCompare(String(b.jam ?? '')));
}

interface HomeRow {
  id: string;
  nama: string;
  divisi: string;
  jabatan: string;
  fingerprintId: string;
  jamMasuk: string;
  jamPulang: string;
  status: string;
}

const rows = computed<HomeRow[]>(() =>
  activeKaryawan.value.map((k) => {
    const list = absenOf(k);
    const masuk = list.find(
      (r) => String(r.tipe).toUpperCase() === 'IN',
    );
    const pulang = [...list]
      .reverse()
      .find((r) => String(r.tipe).toUpperCase() === 'OUT');
    let status = 'Belum Absen';
    if (masuk && pulang) status = 'Hadir';
    else if (masuk) status = 'Belum Pulang';
    return {
      id: String(k.id),
      nama: k.nama ?? '-',
      divisi: k.divisi ?? '-',
      jabatan: k.jabatan ?? '-',
      fingerprintId: k.fingerprintId ?? '',
      jamMasuk: timeOnly(masuk?.jam),
      jamPulang: timeOnly(pulang?.jam),
      status,
    };
  }),
);

const filtered = computed(() => {
  const q = norm(search.value);
  const div = norm(divisiFilter.value);
  return rows.value.filter((r) => {
    if (div && norm(r.divisi) !== div) return false;
    if (!q) return true;
    return [r.nama, r.divisi, r.jabatan, r.fingerprintId].some((v) =>
      norm(v).includes(q),
    );
  });
});

const summary = computed(() => {
  const list = filtered.value;
  return {
    total: list.length,
    hadir: list.filter((r) => r.status === 'Hadir').length,
    pulang: list.filter((r) => r.status === 'Belum Pulang').length,
    belum: list.filter((r) => r.status === 'Belum Absen').length,
  };
});

function statusClass(status: string): string {
  if (status === 'Hadir') return 'pda-badge-ok';
  if (status === 'Belum Pulang') return 'pda-badge-warn';
  return 'pda-badge-danger';
}

function initials(name: string): string {
  const parts = String(name ?? '')
    .trim()
    .split(/\s+/)
    .filter(Boolean);
  if (!parts.length) return '?';
  if (parts.length === 1) return parts[0]!.slice(0, 2).toUpperCase();
  return (parts[0]![0]! + parts[parts.length - 1]![0]!).toUpperCase();
}

async function load(silent = false) {
  if (!silent) loading.value = true;
  try {
    const [k, a] = await Promise.all([
      fclQuery<KaryawanRow>('karyawan', {
        select: '*',
        order: 'nama.asc',
        limit: 5000,
      }),
      fclQuery<AbsenRow>('absensikaryawan', {
        select: '*',
        order: 'tanggal.desc,jam.desc',
        limit: 30000,
      }),
    ]);
    karyawan.value = k;
    absen.value = a;
  } catch (err: any) {
    notification.error({
      message: 'Absensi Karyawan',
      description: err?.message || 'Gagal memuat data absensi',
    });
  } finally {
    if (!silent) loading.value = false;
  }
}

onMounted(() => {
  void load();
  clockTimer = setInterval(() => {
    now.value = dayjs();
  }, 30_000);
});

onUnmounted(() => {
  if (clockTimer) clearInterval(clockTimer);
});
</script>

<template>
  <div class="pda-view">
    <div class="pda-view-head">
      <div>
        <div class="pda-view-title">Absensi Karyawan</div>
        <div class="pda-view-sub">
          {{ now.format('dddd, DD MMMM YYYY') }} ·
          {{ now.format('HH:mm') }} WIB
        </div>
      </div>
      <a-button class="pda-ghost-btn" size="small" @click="load(true)">
        <IconifyIcon icon="lucide:refresh-cw" />
      </a-button>
    </div>

    <div class="pda-toolbar">
      <input
        v-model="tanggal"
        class="pda-date-input"
        type="date"
      />
      <a-input
        v-model:value="search"
        allow-clear
        class="pda-search"
        placeholder="Cari nama / divisi / jabatan"
      >
        <template #prefix>
          <IconifyIcon icon="lucide:search" />
        </template>
      </a-input>
    </div>

    <a-select
      v-model:value="divisiFilter"
      allow-clear
      class="pda-select"
      placeholder="Semua divisi"
      size="middle"
    >
      <a-select-option
        v-for="d in divisiOptions"
        :key="d"
        :value="d"
      >
        {{ d }}
      </a-select-option>
    </a-select>

    <div class="pda-stat-grid">
      <div class="pda-stat">
        <div class="pda-stat-label">Total</div>
        <div class="pda-stat-value">{{ summary.total }}</div>
      </div>
      <div class="pda-stat pda-stat-ok">
        <div class="pda-stat-label">Hadir</div>
        <div class="pda-stat-value">{{ summary.hadir }}</div>
      </div>
      <div class="pda-stat pda-stat-warn">
        <div class="pda-stat-label">Belum Pulang</div>
        <div class="pda-stat-value">{{ summary.pulang }}</div>
      </div>
      <div class="pda-stat pda-stat-danger">
        <div class="pda-stat-label">Belum Absen</div>
        <div class="pda-stat-value">{{ summary.belum }}</div>
      </div>
    </div>

    <div v-if="loading" class="pda-loading">
      <a-spin size="large" />
      <span>Memuat data absensi…</span>
    </div>

    <div v-else class="pda-list">
      <div
        v-for="row in filtered"
        :key="row.id"
        class="pda-card pda-person"
      >
        <div class="pda-avatar">{{ initials(row.nama) }}</div>
        <div class="pda-person-main">
          <div class="pda-person-name">{{ row.nama }}</div>
          <div class="pda-person-meta">
            {{ row.jabatan }} · {{ row.divisi }}
          </div>
          <div class="pda-person-times">
            <span class="pda-time">
              <IconifyIcon icon="lucide:log-in" />
              {{ row.jamMasuk || '—' }}
            </span>
            <span class="pda-time">
              <IconifyIcon icon="lucide:log-out" />
              {{ row.jamPulang || '—' }}
            </span>
          </div>
        </div>
        <span class="pda-badge" :class="statusClass(row.status)">
          {{ row.status }}
        </span>
      </div>

      <div v-if="!filtered.length" class="pda-empty">
        <IconifyIcon icon="lucide:users" />
        <div>Tidak ada karyawan yang cocok dengan filter.</div>
      </div>
    </div>
  </div>
</template>

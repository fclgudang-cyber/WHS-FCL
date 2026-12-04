<script lang="ts" setup>
/**
 * Beranda Mode PDA — daftar karyawan beserta jam absensi pada tanggal terpilih.
 * Data diambil dari tabel yang sama dengan menu Absensi Karyawan.
 */
import { computed, onMounted, onUnmounted, ref } from 'vue';

import { IconifyIcon } from '@vben/icons';
import { useUserStore } from '@vben/stores';

import { notification } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclQuery } from '#/api/warehouse';

import {
  type AbsenRow,
  isOffShift,
  type KaryawanRow,
  norm,
  normShift,
  type RosterRow,
  type ShiftSetting,
  shiftSettingFor,
  timeOnly,
  toMinutes,
} from '../use-pda';

const loading = ref(true);
const karyawan = ref<KaryawanRow[]>([]);
const absen = ref<AbsenRow[]>([]);
const shiftSettings = ref<ShiftSetting[]>([]);
const roster = ref<RosterRow[]>([]);
const tanggal = ref(dayjs().format('YYYY-MM-DD'));
const search = ref('');
const divisiFilter = ref('');
const now = ref(dayjs());

const userStore = useUserStore();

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

// ── Profil pengguna yang sedang login ────────────────────────────────────────
const NON_WORK_SHIFTS = new Set(['ALFA', 'CUTI', 'IJIN', 'LIBUR', 'SAKIT']);
const SHIFT_STATUS_LABEL: Record<string, string> = {
  ALFA: 'Alfa',
  CUTI: 'Cuti',
  IJIN: 'Izin',
  LIBUR: 'Libur',
  SAKIT: 'Sakit',
};

const userNames = computed(() => {
  const u: any = userStore.userInfo ?? {};
  return [u.realname, u.nama, u.nickname, u.username]
    .map((v) => norm(v))
    .filter(Boolean);
});

const me = computed<KaryawanRow | null>(() => {
  const names = userNames.value;
  if (!names.length) return null;
  const exact = activeKaryawan.value.find((k) =>
    names.includes(norm(k.nama)),
  );
  if (exact) return exact;
  // Cadangan: samakan nama tanpa spasi (mis. "Why Mikdad" vs "WhyMikdad").
  const compactNames = names.map((n) => n.replace(/\s+/g, ''));
  return (
    activeKaryawan.value.find((k) => {
      const key = norm(k.nama).replace(/\s+/g, '');
      return key.length >= 4 && compactNames.includes(key);
    }) ?? null
  );
});

const myName = computed(() => {
  if (me.value?.nama) return me.value.nama;
  const u: any = userStore.userInfo ?? {};
  return (
    String(u.realname || u.nama || u.nickname || u.username || '').trim() ||
    'Pengguna'
  );
});

const myProfile = computed(() => {
  const k = me.value;
  const date = tanggal.value;
  const list = k ? absenOf(k) : [];
  const masuk = list.find((r) => String(r.tipe).toUpperCase() === 'IN');
  const pulang = [...list]
    .reverse()
    .find((r) => String(r.tipe).toUpperCase() === 'OUT');

  const bulan = date.slice(0, 7);
  const hari = Number(date.slice(8, 10));
  const rosterRow = k
    ? roster.value.find(
        (r) =>
          String(r.Bulan ?? '').startsWith(bulan) &&
          norm(r.Nama) === norm(k.nama),
      )
    : undefined;
  const shift = k ? normShift(rosterRow?.[String(hari)]) : '';
  const off = isOffShift(shift);
  const setting = shiftSettingFor(
    shiftSettings.value,
    shift,
    String(k?.divisi ?? ''),
  );

  let status = 'Belum Absen';
  if (!k) status = 'Belum Terhubung';
  else if (off) status = 'Libur';
  else if (!shift) status = 'Tidak Dijadwalkan';
  else if (NON_WORK_SHIFTS.has(shift))
    status = SHIFT_STATUS_LABEL[shift] ?? shift;
  else if (masuk && pulang) status = 'Hadir';
  else if (masuk) status = 'Belum Pulang';

  if (
    k &&
    masuk &&
    !off &&
    !NON_WORK_SHIFTS.has(shift) &&
    setting?.jamMasuk
  ) {
    const aktual = toMinutes(masuk.jam);
    const setelan = toMinutes(setting.jamMasuk);
    const toleransi = Number(setting.toleransiMenit ?? 0);
    if (
      Number.isFinite(aktual) &&
      Number.isFinite(setelan) &&
      aktual > setelan + toleransi
    ) {
      status = 'Terlambat';
    }
  }

  const shiftLabel = !shift
    ? 'Tanpa shift'
    : off
      ? 'Libur / OFF'
      : setting?.namaJadwal ||
        SHIFT_STATUS_LABEL[shift] ||
        (shift === 'PAGI'
          ? 'Shift Pagi'
          : shift === 'MALAM'
            ? 'Shift Malam'
            : shift);
  const jamShift =
    setting?.jamMasuk && setting?.jamPulang
      ? `${setting.jamMasuk} – ${setting.jamPulang}`
      : '';

  return {
    nama: myName.value,
    divisi: k?.divisi || '-',
    jabatan: k?.jabatan || '-',
    shift,
    shiftLabel,
    jamShift,
    jamMasuk: timeOnly(masuk?.jam),
    jamPulang: timeOnly(pulang?.jam),
    status,
  };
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

function profileStatusClass(status: string): string {
  if (status === 'Hadir') return 'pda-badge-ok';
  if (status === 'Terlambat') return 'pda-badge-warn';
  if (
    status === 'Belum Pulang' ||
    status === 'Libur' ||
    status === 'Tidak Dijadwalkan' ||
    status === 'Cuti' ||
    status === 'Sakit' ||
    status === 'Izin'
  ) {
    return 'pda-badge-info';
  }
  return 'pda-badge-danger';
}

function shiftClass(shift: string): string {
  if (shift === 'PAGI') return 'pda-shift-pagi';
  if (shift === 'MALAM') return 'pda-shift-malam';
  if (!shift || shift === 'OFF') return 'pda-shift-off';
  return 'pda-shift-other';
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
    const [k, a, sh, ro] = await Promise.all([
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
      fclQuery<ShiftSetting>('jadwalshift', { select: '*', limit: 1000 }),
      fclQuery<RosterRow>('jadwalroster', { select: '*', limit: 20000 }),
    ]);
    karyawan.value = k;
    absen.value = a;
    shiftSettings.value = sh;
    roster.value = ro;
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

    <!-- ── Profil user yang login ──────────────────────────────────── -->
    <div class="pda-profile">
      <div class="pda-profile-head">
        <div class="pda-profile-avatar">{{ initials(myProfile.nama) }}</div>
        <div class="pda-profile-main">
          <div class="pda-profile-label">Profil Saya · {{ tanggal }}</div>
          <div class="pda-profile-name">{{ myProfile.nama }}</div>
          <div class="pda-profile-meta">
            {{ myProfile.jabatan }} · {{ myProfile.divisi }}
          </div>
        </div>
        <span
          class="pda-badge"
          :class="profileStatusClass(myProfile.status)"
        >
          {{ myProfile.status }}
        </span>
      </div>

      <div class="pda-profile-shift">
        <span class="pda-badge pda-shift" :class="shiftClass(myProfile.shift)">
          <IconifyIcon icon="lucide:clock" />
          {{ myProfile.shiftLabel }}
        </span>
        <span v-if="myProfile.jamShift" class="pda-profile-hours">
          {{ myProfile.jamShift }}
        </span>
      </div>

      <div class="pda-profile-times">
        <div class="pda-profile-time">
          <span>
            <IconifyIcon icon="lucide:log-in" />
            Jam Masuk
          </span>
          <strong>{{ myProfile.jamMasuk || '—' }}</strong>
        </div>
        <div class="pda-profile-time">
          <span>
            <IconifyIcon icon="lucide:log-out" />
            Jam Pulang
          </span>
          <strong>{{ myProfile.jamPulang || '—' }}</strong>
        </div>
      </div>

      <div v-if="!me" class="pda-profile-note">
        <IconifyIcon icon="lucide:info" />
        Profil belum terhubung ke master Karyawan. Absensi & shift tampil
        otomatis bila nama user sama dengan nama karyawan.
      </div>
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

<script lang="ts" setup>
/**
 * Absensi Log — catatan mentah ATTLOG dari mesin fingerprint (ADMS).
 * Sumber: fcl_adms_log (request mentah /iclock/cdata), dipetakan ke master Karyawan.
 */
import { computed, onMounted, ref, watch } from 'vue';

import { Page } from '@vben/common-ui';
import { LucideDownload, LucideRefreshCw } from '@vben/icons';

import { notification } from 'ant-design-vue';
import dayjs from 'dayjs';
import * as XLSX from 'xlsx';

import { fclQuery } from '#/api/warehouse';
import FclPagination from '#/components/warehouse/warehouse-pagination.vue';

interface AdmsLog {
  id: string;
  method?: string;
  query?: string;
  body?: string;
  ip?: string;
  createdAt?: string;
}
interface Karyawan {
  id: string;
  nama?: string;
  divisi?: string;
  fingerprintId?: string;
}
interface LogRow {
  id: string;
  tanggal: string;
  jam: string;
  fpId: string;
  nama: string;
  divisi: string;
  device: string;
  ip: string;
  verifyRaw: string;
  verify: string;
  state: string;
}

const loading = ref(true);
const rawLogs = ref<AdmsLog[]>([]);
const karyawan = ref<Karyawan[]>([]);
const dari = ref(dayjs().format('YYYY-MM-DD'));
const sampai = ref(dayjs().format('YYYY-MM-DD'));
const cari = ref('');
const deviceFilter = ref('');
const stateFilter = ref('');
const verifyFilter = ref('');
const page = ref(1);
const pageSize = ref(20);

function norm(v: unknown): string { return String(v ?? '').trim().toLowerCase(); }

// VerifyMode memakai bitmask ZKTeco:
// 1 = Sidik Jari, 2 = Kartu, 4 = Password, 8 = Wajah (Face).
// Misalnya 15 = Sidik Jari + Kartu + Password + Wajah.
function verifyBits(v: string): number {
  const n = Number(String(v ?? '').trim());
  return Number.isFinite(n) ? n : 0;
}
function verifyLabel(v: string): string {
  const n = verifyBits(v);
  if (!n) return '0 (Password)';
  const parts: string[] = [];
  if (n & 1) parts.push('Sidik Jari');
  if (n & 2) parts.push('Kartu');
  if (n & 4) parts.push('Password');
  if (n & 8) parts.push('Wajah');
  if (!parts.length) parts.push(String(n));
  return `${n} (${parts.join(' + ')})`;
}

const allRows = computed<LogRow[]>(() => {
  const byFp = new Map<string, Karyawan>();
  const byName = new Map<string, Karyawan>();
  karyawan.value.forEach((k) => {
    const fp = String(k.fingerprintId ?? '').trim();
    if (fp && fp !== '0') byFp.set(fp, k);
    const nama = norm(k.nama);
    if (nama) byName.set(nama, k);
  });

  const out: LogRow[] = [];
  rawLogs.value.forEach((log) => {
    if (!String(log.query ?? '').includes('ATTLOG')) return;
    let sn = '';
    try { sn = new URLSearchParams(String(log.query ?? '')).get('SN') ?? ''; } catch { sn = ''; }
    String(log.body ?? '').split('\n').forEach((line, i) => {
      if (!line.trim()) return;
      const f = line.split('\t');
      if (f.length < 4) return;
      const ts = String(f[1] ?? '').trim().replace('T', ' ');
      if (ts.length < 16) return;
      const id = String(f[0] ?? '').trim();
      const stateRaw = String(f[2] ?? '').trim();
      const m = byFp.get(id) ?? byName.get(norm(id));
      out.push({
        id: `${log.id}-${i}`,
        tanggal: ts.slice(0, 10),
        jam: ts.slice(11, 19),
        fpId: id,
        nama: m?.nama ?? '',
        divisi: m?.divisi ?? '',
        device: sn,
        ip: String(log.ip ?? ''),
        verifyRaw: String(f[3] ?? '').trim(),
        verify: verifyLabel(String(f[3] ?? '').trim()),
        state: stateRaw === '1' ? 'OUT' : 'IN',
      });
    });
  });
  return out.sort((a, b) => `${b.tanggal} ${b.jam}`.localeCompare(`${a.tanggal} ${a.jam}`));
});

const deviceOptions = computed(() =>
  [...new Set(allRows.value.map((r) => r.device).filter(Boolean))].sort((a, b) => a.localeCompare(b)),
);

const filtered = computed(() => {
  const q = norm(cari.value);
  return allRows.value.filter((r) => {
    if (dari.value && r.tanggal < dari.value) return false;
    if (sampai.value && r.tanggal > sampai.value) return false;
    if (deviceFilter.value && r.device !== deviceFilter.value) return false;
    if (stateFilter.value && r.state !== stateFilter.value) return false;
    if (verifyFilter.value && !(verifyBits(r.verifyRaw) & Number(verifyFilter.value))) return false;
    return !q || [r.fpId, r.nama, r.divisi, r.device].some((v) => norm(v).includes(q));
  });
});
const paged = computed(() => filtered.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value));

async function load(silent = false) {
  if (!silent) loading.value = true;
  try {
    const [logs, kars] = await Promise.all([
      fclQuery<AdmsLog>('fcl_adms_log', { select: '*', order: 'createdAt.desc', limit: 50000 }),
      fclQuery<Karyawan>('karyawan', { select: '*', limit: 5000 }),
    ]);
    rawLogs.value = logs || [];
    karyawan.value = kars || [];
  } catch (err: any) {
    console.error('[warehouse/absensi-log]', err);
    notification.error({ message: 'Absensi Log', description: err?.message || 'Gagal memuat log' });
  } finally {
    if (!silent) loading.value = false;
  }
}

function exportExcel() {
  const lines: any[][] = [
    ['Tanggal', 'Jam', 'ID', 'Nama Karyawan', 'Divisi', 'Device', 'Verify', 'State'],
    ...filtered.value.map((r) => [r.tanggal, r.jam, r.fpId, r.nama, r.divisi, r.device, r.verify, r.state]),
  ];
  const ws = XLSX.utils.aoa_to_sheet(lines);
  ws['!cols'] = [{ wch: 12 }, { wch: 10 }, { wch: 8 }, { wch: 28 }, { wch: 14 }, { wch: 20 }, { wch: 18 }, { wch: 10 }];
  const wb = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(wb, ws, 'Absensi Log');
  XLSX.writeFile(wb, `absensi-log-${dari.value}-sd-${sampai.value}.xlsx`);
}

watch([dari, sampai, cari, deviceFilter, stateFilter, verifyFilter], () => { page.value = 1; });
onMounted(() => load());
</script>

<template>
  <Page auto-content-height>
    <div class="al-root">
      <div class="al-head">
        <div class="al-title">Absensi Log</div>
        <div class="al-actions">
          <input v-model="dari" type="date" class="al-input" title="Dari tanggal" />
          <span class="al-sep">s/d</span>
          <input v-model="sampai" type="date" class="al-input" title="Sampai tanggal" />
          <select v-model="deviceFilter" class="al-input">
            <option value="">Semua Device</option>
            <option v-for="d in deviceOptions" :key="d" :value="d">{{ d }}</option>
          </select>
          <select v-model="stateFilter" class="al-input">
            <option value="">Semua State</option>
            <option value="IN">IN (Masuk)</option>
            <option value="OUT">OUT (Pulang)</option>
          </select>
          <select v-model="verifyFilter" class="al-input">
            <option value="">Semua Verify</option>
            <option value="1">Sidik Jari</option>
            <option value="2">Kartu</option>
            <option value="4">Password</option>
            <option value="8">Wajah (Face)</option>
          </select>
          <input v-model="cari" class="al-input al-search" placeholder="Cari ID / nama..." />
          <button class="al-btn" @click="load()"><LucideRefreshCw :size="13" /> Refresh</button>
          <button class="al-btn al-btn-accent" @click="exportExcel"><LucideDownload :size="13" /> Export</button>
        </div>
      </div>
      <div class="al-hint">
        Menampilkan <b>{{ filtered.length }}</b> log dari mesin fingerprint · rentang {{ dari }} s/d {{ sampai }}
      </div>
      <div class="al-table-wrap">
        <table class="al-table">
          <thead>
            <tr>
              <th>TANGGAL</th><th>JAM</th><th>ID</th><th>NAMA KARYAWAN</th>
              <th>DIVISI</th><th>DEVICE</th><th>VERIFY</th><th>STATE</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in (paged as any[])" :key="r.id">
              <td>{{ r.tanggal }}</td>
              <td>{{ r.jam }}</td>
              <td><span class="al-badge al-fp">{{ r.fpId }}</span></td>
              <td class="al-name">{{ r.nama || '-' }}</td>
              <td><span class="al-badge">{{ r.divisi || '-' }}</span></td>
              <td><span :title="r.ip">{{ r.device || r.ip || '-' }}</span></td>
              <td>{{ r.verify || '-' }}</td>
              <td>
                <span class="al-state" :class="r.state === 'IN' ? 'al-in' : 'al-out'">{{ r.state }}</span>
              </td>
            </tr>
            <tr v-if="!paged.length"><td colspan="8" class="al-empty">Tidak ada log pada rentang tanggal ini.</td></tr>
          </tbody>
        </table>
      </div>
      <FclPagination v-model:page="page" v-model:page-size="pageSize" :total="filtered.length" />
    </div>
  </Page>
</template>

<style scoped>
.al-root { display: flex; flex-direction: column; gap: 10px; }
.al-head { display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap; padding: 12px; background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; }
.al-title { font-size: 14px; font-weight: 800; color: hsl(var(--foreground)); }
.al-actions { display: flex; gap: 6px; align-items: center; flex-wrap: wrap; }
.al-sep { font-size: 11px; color: hsl(var(--muted-foreground)); }
.al-input { height: 32px; padding: 2px 9px; border-radius: 6px; border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); font-size: 11px; outline: none; }
.al-input:focus { border-color: hsl(var(--primary)); }
.al-search { width: 180px; }
.al-btn { display: inline-flex; align-items: center; justify-content: center; gap: 5px; border: 1px solid hsl(var(--border)); background: hsl(var(--muted)); color: hsl(var(--foreground)); font-size: 11px; font-weight: 700; padding: 6px 11px; border-radius: 6px; cursor: pointer; height: 32px; white-space: nowrap; }
.al-btn-accent { background: hsl(var(--warning)); border-color: hsl(var(--warning)); color: hsl(var(--warning-foreground)); }
.al-hint { font-size: 11px; color: hsl(var(--muted-foreground)); }
.al-hint b { color: hsl(var(--primary)); }
.al-table-wrap { overflow-x: auto; background: hsl(var(--card)); border: 1px solid hsl(var(--border)); border-radius: 8px; }
.al-table { width: 100%; min-width: 900px; border-collapse: collapse; font-size: 11px; }
.al-table th { background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); font-size: 10px; font-weight: 800; text-align: left; padding: 8px 10px; border-bottom: 1px solid hsl(var(--border)); white-space: nowrap; }
.al-table td { padding: 8px 10px; border-bottom: 1px solid hsl(var(--border)); color: hsl(var(--foreground)); }
.al-table tbody tr:nth-child(even) { background: hsl(var(--muted) / 0.4); }
.al-name { font-weight: 800; }
.al-badge { display: inline-block; font-size: 10px; font-weight: 700; padding: 2px 7px; border-radius: 999px; background: hsl(var(--muted)); color: hsl(var(--muted-foreground)); white-space: nowrap; }
.al-fp { font-family: monospace; }
.al-state { font-size: 10px; font-weight: 800; padding: 3px 10px; border-radius: 999px; }
.al-in { background: hsl(var(--success) / 0.16); color: hsl(var(--success)); }
.al-out { background: hsl(200 70% 50% / 0.16); color: hsl(200 90% 72%); }
.al-empty { text-align: center; color: hsl(var(--muted-foreground)); padding: 24px 8px; }
</style>

<script lang="ts" setup>
/**
 * Kas Gudang - daftar transaksi kas masuk/keluar gudang.
 * Layout mengikuti desain FCL: satu kartu berjudul "Kas Gudang" dengan tombol
 * "+ Tambah Transaksi", tabel transaksi, dan aksi Hapus per baris.
 */
import { computed, onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { useUserStore } from '@vben/stores';

import { message, Modal, notification } from 'ant-design-vue';
import dayjs from 'dayjs';

import { fclDelete, fclInsert, fclQuery, formatRp } from '#/api/warehouse';

interface KasRow {
  id: string;
  tanggal?: null | string;
  tipe?: null | string;
  keterangan?: null | string;
  nominal?: null | number | string;
  buktiUrl?: null | string;
  createdBy?: null | string;
  createdAt?: null | string;
}

const userStore = useUserStore();
const rows = ref<KasRow[]>([]);
const loading = ref(true);
const saving = ref(false);
const modalOpen = ref(false);

const form = reactive({
  tanggal: dayjs().format('YYYY-MM-DD') as string,
  tipe: 'OUT',
  keterangan: '',
  nominal: undefined as number | undefined,
  buktiUrl: '',
});

const BULAN = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'Mei',
  'Jun',
  'Jul',
  'Agu',
  'Sep',
  'Okt',
  'Nov',
  'Des',
];

function fmtTanggal(v: unknown): string {
  const d = dayjs(String(v ?? ''));
  return d.isValid() ? `${d.date()} ${BULAN[d.month()]} ${d.year()}` : '-';
}

function tipeLabel(tipe: unknown): string {
  return String(tipe ?? '').toUpperCase() === 'IN' ? 'Masuk' : 'Keluar';
}

// Input nominal memakai pemisah ribuan titik: 20000 -> "20.000".
function formatRibuan(value: number | string | undefined): string {
  const digits = String(value ?? '').replaceAll(/\D/g, '');
  return digits.replaceAll(/\B(?=(\d{3})+(?!\d))/g, '.');
}
function parseRibuan(value: string | undefined): string {
  return String(value ?? '').replaceAll('.', '');
}

function namaAkun(): string {
  const u: any = userStore.userInfo ?? {};
  return String(u.realname || u.nama || u.username || u.nickname || '').trim();
}

const totalMasuk = computed(() =>
  rows.value
    .filter((r) => String(r.tipe ?? '').toUpperCase() === 'IN')
    .reduce((sum, r) => sum + Number(r.nominal ?? 0), 0),
);
const totalKeluar = computed(() =>
  rows.value
    .filter((r) => String(r.tipe ?? '').toUpperCase() !== 'IN')
    .reduce((sum, r) => sum + Number(r.nominal ?? 0), 0),
);

async function load() {
  loading.value = true;
  try {
    rows.value = await fclQuery<KasRow>('kasgudang', {
      select: '*',
      order: 'tanggal.desc,createdAt.desc',
      limit: 1000,
    });
  } catch (error: any) {
    notification.error({
      message: 'Kas Gudang',
      description: error?.message || 'Gagal memuat data',
    });
  } finally {
    loading.value = false;
  }
}

onMounted(load);

function openCreate() {
  form.tanggal = dayjs().format('YYYY-MM-DD');
  form.tipe = 'OUT';
  form.keterangan = '';
  form.nominal = undefined;
  form.buktiUrl = '';
  modalOpen.value = true;
}

async function simpan() {
  if (!form.tanggal) {
    message.warning('Tanggal wajib diisi');
    return;
  }
  if (!form.nominal || Number(form.nominal) <= 0) {
    message.warning('Nominal wajib diisi');
    return;
  }
  saving.value = true;
  try {
    await fclInsert('kasgudang', [
      {
        tanggal: form.tanggal,
        tipe: form.tipe,
        keterangan: form.keterangan.trim(),
        nominal: String(form.nominal),
        buktiUrl: form.buktiUrl.trim(),
        createdBy: namaAkun(),
        createdAt: dayjs().format('YYYY-MM-DDTHH:mm:ss'),
      },
    ]);
    notification.success({
      message: 'Kas Gudang',
      description: 'Transaksi tersimpan',
    });
    modalOpen.value = false;
    await load();
  } catch (error: any) {
    notification.error({
      message: 'Kas Gudang',
      description: error?.message || 'Gagal menyimpan transaksi',
    });
  } finally {
    saving.value = false;
  }
}

function hapus(row: KasRow) {
  Modal.confirm({
    title: 'Hapus transaksi?',
    content: `Hapus "${row.keterangan || tipeLabel(row.tipe)}" sebesar ${formatRp(row.nominal)}? Data tidak dapat dikembalikan.`,
    okText: 'Hapus',
    okType: 'danger',
    cancelText: 'Batal',
    async onOk() {
      try {
        await fclDelete('kasgudang', row.id);
        notification.success({
          message: 'Kas Gudang',
          description: 'Transaksi terhapus',
        });
        await load();
      } catch (error: any) {
        notification.error({
          message: 'Kas Gudang',
          description: error?.message || 'Gagal menghapus transaksi',
        });
      }
    },
  });
}
</script>

<template>
  <Page auto-content-height>
    <div class="kg-card">
      <div class="kg-head">
        <div class="kg-title">Kas Gudang</div>
        <div class="kg-head-right">
          <div class="kg-summary">
            <span>
              Masuk <b class="kg-in">{{ formatRp(totalMasuk) }}</b>
            </span>
            <span>
              Keluar <b class="kg-out">{{ formatRp(totalKeluar) }}</b>
            </span>
            <span>
              Saldo
              <b>{{ formatRp(totalMasuk - totalKeluar) }}</b>
            </span>
          </div>
          <button class="kg-btn kg-btn-primary" @click="openCreate">
            + Tambah Transaksi
          </button>
        </div>
      </div>

      <div class="kg-table-wrap">
        <table class="kg-table">
          <thead>
            <tr>
              <th>TANGGAL</th>
              <th>TIPE</th>
              <th>KETERANGAN</th>
              <th class="r">NOMINAL</th>
              <th>BUKTI</th>
              <th>INPUT BY</th>
              <th class="c">AKSI</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows" :key="row.id">
              <td class="kg-nowrap">{{ fmtTanggal(row.tanggal) }}</td>
              <td>{{ tipeLabel(row.tipe) }}</td>
              <td class="kg-ket">{{ row.keterangan || '-' }}</td>
              <td class="r kg-nominal">{{ formatRp(row.nominal) }}</td>
              <td>
                <a
                  v-if="row.buktiUrl"
                  :href="String(row.buktiUrl)"
                  target="_blank"
                  rel="noopener"
                >
                  Lihat
                </a>
                <span v-else>-</span>
              </td>
              <td>{{ row.createdBy || '-' }}</td>
              <td class="c">
                <button class="kg-btn kg-btn-danger" @click="hapus(row)">
                  Hapus
                </button>
              </td>
            </tr>
            <tr v-if="rows.length === 0">
              <td colspan="7" class="kg-empty">
                {{ loading ? 'Memuat...' : 'Belum ada transaksi kas gudang.' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <a-modal
      v-model:open="modalOpen"
      title="Tambah Transaksi Kas Gudang"
      :confirm-loading="saving"
      ok-text="Simpan"
      cancel-text="Batal"
      width="520px"
      @ok="simpan"
    >
      <a-form layout="vertical" class="kg-form">
        <div class="kg-form-row">
          <a-form-item label="Tanggal *" required>
            <a-date-picker
              v-model:value="form.tanggal"
              value-format="YYYY-MM-DD"
              style="width: 100%"
            />
          </a-form-item>
          <a-form-item label="Tipe *" required>
            <a-select
              v-model:value="form.tipe"
              :options="[
                { label: 'Masuk', value: 'IN' },
                { label: 'Keluar', value: 'OUT' },
              ]"
            />
          </a-form-item>
        </div>
        <a-form-item label="Keterangan">
          <a-input
            v-model:value="form.keterangan"
            placeholder="Contoh: Forklift, uang bensin..."
          />
        </a-form-item>
        <a-form-item label="Nominal (Rp) *" required>
          <a-input-number
            v-model:value="form.nominal"
            :formatter="formatRibuan"
            :min="0"
            :parser="parseRibuan"
            :precision="0"
            style="width: 100%"
            placeholder="20.000"
          />
        </a-form-item>
        <a-form-item label="Bukti (link foto/struk)">
          <a-input v-model:value="form.buktiUrl" placeholder="https://..." />
        </a-form-item>
        <div class="kg-input-by">
          Input by: <b>{{ namaAkun() || '-' }}</b>
        </div>
      </a-form>
    </a-modal>
  </Page>
</template>

<style scoped>
.kg-card {
  border: 1px solid hsl(var(--border));
  border-radius: 10px;
  background: hsl(var(--card));
  overflow: hidden;
}
.kg-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 14px 18px;
  border-bottom: 1px solid hsl(var(--border));
}
.kg-title {
  font-size: 15px;
  font-weight: 800;
}
.kg-head-right {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
}
.kg-summary {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  font-size: 11px;
  color: hsl(var(--muted-foreground));
}
.kg-summary b {
  color: hsl(var(--foreground));
}
.kg-summary .kg-in {
  color: hsl(var(--success));
}
.kg-summary .kg-out {
  color: hsl(var(--destructive));
}
.kg-btn {
  border: 0;
  border-radius: 7px;
  padding: 8px 14px;
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
  color: #fff;
}
.kg-btn-primary {
  background: #f97316;
}
.kg-btn-primary:hover {
  background: #ea6a0d;
}
.kg-btn-danger {
  background: #ef4444;
  padding: 6px 14px;
}
.kg-btn-danger:hover {
  background: #dc2626;
}
.kg-table-wrap {
  max-height: calc(100vh - 230px);
  overflow: auto;
}
.kg-table {
  width: 100%;
  min-width: 860px;
  border-collapse: collapse;
  font-size: 12px;
}
.kg-table th {
  position: sticky;
  top: 0;
  z-index: 1;
  background: hsl(var(--muted));
  color: hsl(var(--muted-foreground));
  text-align: left;
  padding: 11px 16px;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.04em;
}
.kg-table td {
  padding: 12px 16px;
  border-top: 1px solid hsl(var(--border));
}
.kg-table tbody tr:hover {
  background: hsl(var(--muted) / 0.45);
}
.kg-nowrap {
  white-space: nowrap;
}
.kg-ket {
  max-width: 320px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.kg-nominal {
  font-weight: 700;
  white-space: nowrap;
}
.kg-table .r {
  text-align: right;
}
.kg-table .c {
  text-align: center;
}
.kg-empty {
  text-align: center;
  color: hsl(var(--muted-foreground));
  padding: 30px !important;
}
.kg-form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.kg-input-by {
  font-size: 11px;
  color: hsl(var(--muted-foreground));
}
@media (max-width: 720px) {
  .kg-form-row {
    grid-template-columns: 1fr;
  }
}
</style>

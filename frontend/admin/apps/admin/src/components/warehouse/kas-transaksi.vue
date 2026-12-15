<script lang="ts" setup>
/**
 * Tabel transaksi kas FCL (Kas Gudang / Team Building).
 * Satu kartu dengan judul + tombol tambah, ringkasan masuk/keluar/saldo,
 * tabel transaksi, dan aksi hapus per baris.
 */
import { computed, onMounted, reactive, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { useUserStore } from '@vben/stores';

import { message, Modal, notification } from 'ant-design-vue';
import dayjs from 'dayjs';
import * as XLSX from 'xlsx';

import {
  fclDelete,
  fclInsert,
  fclPatch,
  fclQuery,
  formatRp,
} from '#/api/warehouse';

import {
  kasTemplateExample,
  kasTemplateHeader,
  parseKasSheet,
} from './kas-import';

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

const props = withDefaults(
  defineProps<{
    buktiPlaceholder?: string;
    defaultTipe?: string;
    hasBukti?: boolean;
    keteranganPlaceholder?: string;
    table: string;
    /** Pilihan tipe; opsi pertama dianggap transaksi masuk (menambah saldo). */
    tipeOptions: Array<{ label: string; value: string }>;
    title: string;
  }>(),
  {
    defaultTipe: '',
    hasBukti: false,
    keteranganPlaceholder: '',
    buktiPlaceholder: 'https://...',
  },
);

const userStore = useUserStore();
const rows = ref<KasRow[]>([]);
const loading = ref(true);
const saving = ref(false);
const modalOpen = ref(false);
const editingId = ref<null | string>(null);
const importInput = ref<HTMLInputElement | null>(null);

const form = reactive({
  tanggal: dayjs().format('YYYY-MM-DD') as string,
  tipe: '',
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
  const value = String(tipe ?? '');
  const found = props.tipeOptions.find((option) => option.value === value);
  return found?.label ?? (value || '-');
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

/** Nilai tipe untuk transaksi masuk (opsi pertama). */
const masukValue = computed(() => props.tipeOptions[0]?.value ?? 'IN');
const labelMasuk = computed(() => props.tipeOptions[0]?.label ?? 'Masuk');
const labelKeluar = computed(() => props.tipeOptions[1]?.label ?? 'Keluar');

const totalMasuk = computed(() =>
  rows.value
    .filter((r) => String(r.tipe ?? '') === masukValue.value)
    .reduce((sum, r) => sum + Number(r.nominal ?? 0), 0),
);
const totalKeluar = computed(() =>
  rows.value
    .filter((r) => String(r.tipe ?? '') !== masukValue.value)
    .reduce((sum, r) => sum + Number(r.nominal ?? 0), 0),
);

async function load() {
  loading.value = true;
  try {
    rows.value = await fclQuery<KasRow>(props.table, {
      select: '*',
      order: 'tanggal.desc,createdAt.desc',
      limit: 1000,
    });
  } catch (error: any) {
    notification.error({
      message: props.title,
      description: error?.message || 'Gagal memuat data',
    });
  } finally {
    loading.value = false;
  }
}

onMounted(load);

function openCreate() {
  editingId.value = null;
  form.tanggal = dayjs().format('YYYY-MM-DD');
  form.tipe = props.defaultTipe || props.tipeOptions[0]?.value || '';
  form.keterangan = '';
  form.nominal = undefined;
  form.buktiUrl = '';
  modalOpen.value = true;
}

/** Isi form dengan baris yang dipilih agar bisa diperbaiki. */
function openEdit(row: KasRow) {
  editingId.value = String(row.id);
  const tanggal = String(row.tanggal ?? '').slice(0, 10);
  if (/^\d{4}-\d{2}-\d{2}$/.test(tanggal)) {
    form.tanggal = tanggal;
  } else {
    const parsed = dayjs(tanggal);
    form.tanggal = parsed.isValid()
      ? parsed.format('YYYY-MM-DD')
      : dayjs().format('YYYY-MM-DD');
  }
  form.tipe = String(row.tipe ?? props.tipeOptions[0]?.value ?? '');
  form.keterangan = String(row.keterangan ?? '');
  const nominal = Number(row.nominal ?? 0);
  form.nominal = Number.isFinite(nominal) && nominal > 0 ? nominal : undefined;
  form.buktiUrl = String(row.buktiUrl ?? '');
  modalOpen.value = true;
}

const TEMPLATE_EXAMPLE_NOTE = 'Baris contoh boleh dihapus sebelum import.';

function downloadTemplate() {
  const header = kasTemplateHeader(props.hasBukti);
  const example = kasTemplateExample(props.tipeOptions, props.hasBukti);
  const ws = XLSX.utils.aoa_to_sheet([header, example]);
  ws['!cols'] = header.map(() => ({ wch: 22 }));
  const wb = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(wb, ws, props.title.slice(0, 31));
  XLSX.writeFile(wb, `template-${props.table}.xlsx`);
  message.success(`Template diunduh. ${TEMPLATE_EXAMPLE_NOTE}`);
}

async function importExcel(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  try {
    const name = file.name.toLowerCase();
    const wb = name.endsWith('.csv')
      ? XLSX.read(await file.text(), { type: 'string' })
      : XLSX.read(await file.arrayBuffer(), { type: 'array' });
    const firstSheet = wb.SheetNames[0];
    const ws = firstSheet ? wb.Sheets[firstSheet] : undefined;
    if (!ws) throw new Error('File tidak punya sheet');

    const aoa = XLSX.utils.sheet_to_json<any[]>(ws, {
      header: 1,
      defval: '',
      raw: false,
      blankrows: false,
    });
    const parsed = aoa.map((r) =>
      (Array.isArray(r) ? r : []).map((c) =>
        c === null || c === undefined ? '' : String(c).trim(),
      ),
    );

    const { rows: imported, skipped } = parseKasSheet(
      parsed,
      props.tipeOptions,
      props.hasBukti,
    );

    if (imported.length === 0) {
      notification.warning({
        message: props.title,
        description: skipped
          ? `${skipped} baris tidak valid (tanggal/tipe/nominal).`
          : 'Tidak ada baris valid di file.',
      });
      return;
    }

    const by = namaAkun();
    const now = dayjs().format('YYYY-MM-DDTHH:mm:ss');
    // Kirim bertahap agar request tidak terlalu besar.
    const BATCH = 200;
    for (let i = 0; i < imported.length; i += BATCH) {
      await fclInsert(
        props.table,
        imported.slice(i, i + BATCH).map((row) => ({
          tanggal: row.tanggal,
          tipe: row.tipe,
          keterangan: row.keterangan,
          nominal: row.nominal,
          ...(props.hasBukti ? { buktiUrl: row.buktiUrl ?? '' } : {}),
          createdBy: by,
          createdAt: now,
        })),
      );
    }

    notification.success({
      message: props.title,
      description: `${imported.length} baris diimpor${skipped ? `, ${skipped} baris dilewati` : ''}`,
    });
    await load();
  } catch (error: any) {
    notification.error({
      message: props.title,
      description: error?.message || 'Gagal mengimpor file',
    });
  } finally {
    input.value = '';
  }
}

async function simpan() {
  if (!form.tanggal) {
    message.warning('Tanggal wajib diisi');
    return;
  }
  if (!form.tipe) {
    message.warning('Tipe wajib dipilih');
    return;
  }
  if (!form.nominal || Number(form.nominal) <= 0) {
    message.warning('Nominal wajib diisi');
    return;
  }
  saving.value = true;
  try {
    const payload: Record<string, any> = {
      tanggal: form.tanggal,
      tipe: form.tipe,
      keterangan: form.keterangan.trim(),
      nominal: String(form.nominal),
    };
    if (props.hasBukti) {
      payload.buktiUrl = form.buktiUrl.trim();
    }
    await (editingId.value
      ? fclPatch(props.table, editingId.value, payload)
      : fclInsert(props.table, [
          {
            ...payload,
            createdBy: namaAkun(),
            createdAt: dayjs().format('YYYY-MM-DDTHH:mm:ss'),
          },
        ]));
    notification.success({
      message: props.title,
      description: editingId.value
        ? 'Transaksi diperbarui'
        : 'Transaksi tersimpan',
    });
    modalOpen.value = false;
    await load();
  } catch (error: any) {
    notification.error({
      message: props.title,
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
        await fclDelete(props.table, row.id);
        notification.success({
          message: props.title,
          description: 'Transaksi terhapus',
        });
        await load();
      } catch (error: any) {
        notification.error({
          message: props.title,
          description: error?.message || 'Gagal menghapus transaksi',
        });
      }
    },
  });
}
</script>

<template>
  <Page auto-content-height>
    <div class="kt-card">
      <div class="kt-head">
        <div class="kt-title">{{ title }}</div>
        <div class="kt-head-right">
          <div class="kt-summary">
            <span>
              {{ labelMasuk }}
              <b class="kt-in">{{ formatRp(totalMasuk) }}</b>
            </span>
            <span>
              {{ labelKeluar }}
              <b class="kt-out">{{ formatRp(totalKeluar) }}</b>
            </span>
            <span>
              Saldo
              <b>{{ formatRp(totalMasuk - totalKeluar) }}</b>
            </span>
          </div>
          <button class="kt-btn kt-btn-ghost" @click="downloadTemplate">
            Template Excel
          </button>
          <button class="kt-btn kt-btn-ghost" @click="importInput?.click()">
            Import Excel
          </button>
          <input
            ref="importInput"
            class="kt-hidden"
            type="file"
            accept=".xlsx,.xls,.xlsm,.csv"
            @change="importExcel"
          />
          <button class="kt-btn kt-btn-primary" @click="openCreate">
            + Tambah Transaksi
          </button>
        </div>
      </div>

      <div class="kt-table-wrap">
        <table class="kt-table">
          <thead>
            <tr>
              <th>TANGGAL</th>
              <th>TIPE</th>
              <th>KETERANGAN</th>
              <th class="r">NOMINAL</th>
              <th v-if="hasBukti">BUKTI</th>
              <th>INPUT BY</th>
              <th class="c">AKSI</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows" :key="row.id">
              <td class="kt-nowrap">{{ fmtTanggal(row.tanggal) }}</td>
              <td>{{ tipeLabel(row.tipe) }}</td>
              <td class="kt-ket">{{ row.keterangan || '-' }}</td>
              <td class="r kt-nominal">{{ formatRp(row.nominal) }}</td>
              <td v-if="hasBukti">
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
              <td class="c kt-actions">
                <button class="kt-btn kt-btn-ghost" @click="openEdit(row)">
                  Edit
                </button>
                <button class="kt-btn kt-btn-danger" @click="hapus(row)">
                  Hapus
                </button>
              </td>
            </tr>
            <tr v-if="rows.length === 0">
              <td :colspan="hasBukti ? 7 : 6" class="kt-empty">
                {{ loading ? 'Memuat...' : 'Belum ada transaksi.' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <a-modal
      v-model:open="modalOpen"
      :title="`${editingId ? 'Edit' : 'Tambah'} Transaksi ${title}`"
      :confirm-loading="saving"
      ok-text="Simpan"
      cancel-text="Batal"
      width="520px"
      @ok="simpan"
    >
      <a-form layout="vertical" class="kt-form">
        <div class="kt-form-row">
          <a-form-item label="Tanggal *" required>
            <a-date-picker
              v-model:value="form.tanggal"
              value-format="YYYY-MM-DD"
              style="width: 100%"
            />
          </a-form-item>
          <a-form-item label="Tipe *" required>
            <a-select v-model:value="form.tipe" :options="tipeOptions" />
          </a-form-item>
        </div>
        <a-form-item label="Keterangan">
          <a-input
            v-model:value="form.keterangan"
            :placeholder="keteranganPlaceholder"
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
        <a-form-item v-if="hasBukti" label="Bukti (link foto/struk)">
          <a-input
            v-model:value="form.buktiUrl"
            :placeholder="buktiPlaceholder"
          />
        </a-form-item>
        <div class="kt-input-by">
          Input by: <b>{{ namaAkun() || '-' }}</b>
        </div>
      </a-form>
    </a-modal>
  </Page>
</template>

<style scoped>
.kt-card {
  border: 1px solid hsl(var(--border));
  border-radius: 10px;
  background: hsl(var(--card));
  overflow: hidden;
}
.kt-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 14px 18px;
  border-bottom: 1px solid hsl(var(--border));
}
.kt-title {
  font-size: 15px;
  font-weight: 800;
}
.kt-head-right {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
}
.kt-summary {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  font-size: 11px;
  color: hsl(var(--muted-foreground));
}
.kt-summary b {
  color: hsl(var(--foreground));
}
.kt-summary .kt-in {
  color: hsl(var(--success));
}
.kt-summary .kt-out {
  color: hsl(var(--destructive));
}
.kt-btn {
  border: 0;
  border-radius: 7px;
  padding: 8px 14px;
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
  color: #fff;
}
.kt-btn-primary {
  background: #f97316;
}
.kt-btn-primary:hover {
  background: #ea6a0d;
}
.kt-btn-ghost {
  background: hsl(var(--muted));
  border: 1px solid hsl(var(--border));
  color: hsl(var(--foreground));
  padding: 6px 14px;
}
.kt-btn-ghost:hover {
  background: hsl(var(--muted) / 0.7);
}
.kt-hidden {
  display: none;
}
.kt-actions {
  display: flex;
  gap: 6px;
  justify-content: center;
}
.kt-btn-danger {
  background: #ef4444;
  padding: 6px 14px;
}
.kt-btn-danger:hover {
  background: #dc2626;
}
.kt-table-wrap {
  max-height: calc(100vh - 230px);
  overflow: auto;
}
.kt-table {
  width: 100%;
  min-width: 860px;
  border-collapse: collapse;
  font-size: 12px;
}
.kt-table th {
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
.kt-table td {
  padding: 12px 16px;
  border-top: 1px solid hsl(var(--border));
}
.kt-table tbody tr:hover {
  background: hsl(var(--muted) / 0.45);
}
.kt-nowrap {
  white-space: nowrap;
}
.kt-ket {
  max-width: 320px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.kt-nominal {
  font-weight: 700;
  white-space: nowrap;
}
.kt-table .r {
  text-align: right;
}
.kt-table .c {
  text-align: center;
}
.kt-empty {
  text-align: center;
  color: hsl(var(--muted-foreground));
  padding: 30px !important;
}
.kt-form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.kt-input-by {
  font-size: 11px;
  color: hsl(var(--muted-foreground));
}
@media (max-width: 720px) {
  .kt-form-row {
    grid-template-columns: 1fr;
  }
}
</style>

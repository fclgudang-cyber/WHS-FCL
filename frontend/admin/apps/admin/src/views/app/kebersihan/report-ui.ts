import { reactive, ref } from 'vue';

import { message } from 'ant-design-vue';
import dayjs from 'dayjs';

import {
  defaultChecklistItems,
  fmtTgl,
  namaAkun,
  nowTimeStr,
  openPdfPreview,
  parseArr,
  pdfLoading,
  reportFotos,
  reportItems,
  reports,
  tickets,
  todayStr,
  type ReportRow,
} from './kebersihan-core';
import {
  generateBlankChecklistPdfBlob,
  generateRecapPdfBlob,
  generateReportPdfBlob,
  reportPdfFilename,
} from './kebersihan-pdf';

export const reportFormOpen = ref(false);
export const reportDetailOpen = ref(false);
export const detailReportId = ref('');
export const detailReport = ref<ReportRow | null>(null);
export const reviewCatatan = ref('');
export const reportSaving = ref(false);
export const blankOpen = ref(false);
export const blankJenis = ref<'Kebersihan' | 'Maintenance'>('Kebersihan');
export const blankGenerating = ref(false);

export const reportForm = reactive<Record<string, any>>({
  id: '',
  jenis: 'Kebersihan',
  nomor: '',
  tanggal: todayStr(),
  jam: nowTimeStr(),
  petugas: '',
  warehouseId: '',
  areaId: '',
  catatan: '',
  foto: [],
  entries: [],
  status: 'Draft',
});

export function resetReportEntries(jenis: string) {
  reportForm.entries = defaultChecklistItems(jenis);
}

export function openReportForm(jenis: 'Kebersihan' | 'Maintenance' = 'Kebersihan', existing?: ReportRow) {
  Object.assign(reportForm, {
    id: '',
    jenis,
    nomor: '',
    tanggal: todayStr(),
    jam: nowTimeStr(),
    petugas: namaAkun.value,
    warehouseId: '',
    areaId: '',
    catatan: '',
    foto: [] as string[],
    entries: [] as any[],
    status: 'Draft',
  });
  if (existing) {
    Object.assign(reportForm, {
      id: String(existing.id),
      jenis: existing.jenis || jenis,
      nomor: existing.nomor || '',
      tanggal: existing.tanggal || todayStr(),
      jam: existing.jam || nowTimeStr(),
      petugas: existing.petugas || namaAkun.value,
      warehouseId: String(existing.warehouseId || ''),
      areaId: String(existing.areaId || ''),
      catatan: existing.catatan || '',
      foto: reportFotos(existing),
      entries: reportItems(existing).map((e) => ({
        ...e,
        catatan: e.catatan || '',
        foto: Array.isArray(e.foto) ? [...e.foto] : [],
        status: e.status || 'OK',
      })),
      status: existing.status || 'Draft',
    });
  } else {
    reportForm.entries = defaultChecklistItems(jenis);
  }
  reportFormOpen.value = true;
}

export function openReportDetail(r: ReportRow) {
  detailReportId.value = String(r.id);
  detailReport.value = r;
  reviewCatatan.value = String(r.catatanSupervisor || '');
  reportDetailOpen.value = true;
}

export function syncDetailReport() {
  const found = reports.value.find((r) => String(r.id) === String(detailReportId.value));
  if (found) {
    detailReport.value = found;
    reviewCatatan.value = String(found.catatanSupervisor || '');
  }
}

export async function previewReportPdf(r: ReportRow) {
  pdfLoading.value = true;
  try {
    const blob = await generateReportPdfBlob(r);
    openPdfPreview(blob, reportPdfFilename(r));
  } catch (err: any) {
    message.error(err?.message || 'Gagal membuat PDF');
  } finally {
    pdfLoading.value = false;
  }
}

export async function openRecapPdfData(
  title: string,
  label: string,
  reps: ReportRow[],
  tiks: any[],
  monthly: any[] = [],
  filename?: string,
): Promise<void> {
  pdfLoading.value = true;
  try {
    const blob = await generateRecapPdfBlob(title, label, reps, tiks, monthly);
    openPdfPreview(blob, filename || `${title.replace(/\s+/g, '_')}_${dayjs().format('YYYYMMDD')}.pdf`);
  } catch (err: any) {
    message.error(err?.message || 'Gagal membuat PDF rekap');
  } finally {
    pdfLoading.value = false;
  }
}

export async function openRecapPdfRange(
  title: string,
  label: string,
  from: string,
  to: string,
): Promise<void> {
  const reps = reports.value.filter((r) => {
    const t = String(r.tanggal || '').slice(0, 10);
    return t >= from && t <= to;
  });
  const tiks = tickets.value.filter((t) => {
    const d = String(t.tanggal || '').slice(0, 10);
    return d >= from && d <= to;
  });
  return openRecapPdfData(title, label, reps, tiks, [], `${title.replace(/\s+/g, '_')}_${from}.pdf`);
}

export function openRecapPdf(period: 'bulanan' | 'harian' | 'mingguan') {
  let start = dayjs();
  let end = dayjs();
  if (period === 'mingguan') {
    start = dayjs().startOf('week');
    end = dayjs().endOf('week');
  } else if (period === 'bulanan') {
    start = dayjs().startOf('month');
    end = dayjs().endOf('month');
  }
  const from = start.format('YYYY-MM-DD');
  const to = end.format('YYYY-MM-DD');
  const title = period === 'harian' ? 'Rekap Harian' : period === 'mingguan' ? 'Rekap Mingguan' : 'Rekap Bulanan';
  const label = period === 'harian' ? fmtTgl(from) : `${fmtTgl(from)} - ${fmtTgl(to)}`;
  return openRecapPdfRange(title, label, from, to);
}

export async function generateBlankChecklist(): Promise<void> {
  blankGenerating.value = true;
  try {
    const jenis = blankJenis.value;
    const master = parseArr<any>([]);
    void master;
    const items = defaultChecklistItems(jenis).map((i) => i.nama);
    const blob = await generateBlankChecklistPdfBlob(jenis, items);
    blankOpen.value = false;
    openPdfPreview(blob, `Ceklist_Kosong_${jenis}.pdf`);
  } catch (err: any) {
    message.error(err?.message || 'Gagal membuat ceklist kosong');
  } finally {
    blankGenerating.value = false;
  }
}

/**
 * Parser import Instruksi Lembur (format sama dengan hasil Export).
 *
 * Satu baris = satu karyawan; baris dengan tanggal + judul + keterangan yang
 * sama dikelompokkan menjadi satu instruksi.
 */

import { toIsoDate, toNumber } from '#/utils/sheet';

export interface LemburImportDetail {
  nama: string;
  divisi: string;
  divisiTujuan: string;
  shift: string;
  jamKerja: string;
  jamLembur: string;
  totalJam: string;
}

export interface LemburImportGroup {
  tanggal: string;
  judul: string;
  keterangan: string;
  details: LemburImportDetail[];
}

export interface ParseLemburResult {
  groups: LemburImportGroup[];
  /** Baris non-kosong tanpa tanggal/judul/nama. */
  skipped: number;
}

export function parseLemburSheet(matrix: string[][]): ParseLemburResult {
  if (matrix.length === 0) return { groups: [], skipped: 0 };

  const headerIndex = Math.max(
    0,
    matrix.findIndex((row) =>
      row.some((cell) => /^TANGGAL$/i.test(String(cell ?? '').trim())),
    ),
  );
  const header = (matrix[headerIndex] ?? []).map((cell) =>
    String(cell ?? '')
      .trim()
      .toUpperCase(),
  );
  const col = (re: RegExp, fallback: number) => {
    const i = header.findIndex((cell) => re.test(cell));
    return i === -1 ? fallback : i;
  };

  // Urutan default mengikuti hasil Export.
  const colTanggal = col(/^TANGGAL/, 0);
  const colJudul = col(/^JUDUL/, 1);
  const colKeterangan = col(/^KETERANGAN/, 2);
  const colNama = col(/^NAMA/, 4);
  const colDivisi = col(/^DIVISI(?!\s*TUJUAN)/, 5);
  const colTujuan = col(/^DIVISI\s*TUJUAN/, 6);
  const colShift = col(/^SHIFT/, 7);
  const colJamKerja = col(/^JAM KERJA/, 8);
  const colJamLembur = col(/^JAM LEMBUR/, 9);
  const colTotal = col(/^TOTAL/, 10);

  const groups = new Map<string, LemburImportGroup>();
  let skipped = 0;

  for (const row of matrix.slice(headerIndex + 1)) {
    if (!row.some((cell) => String(cell ?? '').trim())) continue;

    const tanggal = toIsoDate(row[colTanggal]);
    const judul = String(row[colJudul] ?? '').trim();
    const nama = String(row[colNama] ?? '').trim();
    if (!tanggal || !judul || !nama) {
      skipped += 1;
      continue;
    }

    const keterangan = String(row[colKeterangan] ?? '').trim();
    const key = `${tanggal}|${judul.toLowerCase()}|${keterangan.toLowerCase()}`;
    let group = groups.get(key);
    if (!group) {
      group = { tanggal, judul, keterangan, details: [] };
      groups.set(key, group);
    }

    const jamKerja = toNumber(row[colJamKerja]);
    const jamLembur = toNumber(row[colJamLembur]);
    const totalJam = toNumber(row[colTotal]) || jamKerja + jamLembur;
    group.details.push({
      nama,
      divisi: String(row[colDivisi] ?? '').trim(),
      divisiTujuan: String(row[colTujuan] ?? '').trim(),
      shift: String(row[colShift] ?? '').trim(),
      jamKerja: String(jamKerja),
      jamLembur: String(jamLembur),
      totalJam: String(totalJam),
    });
  }

  return { groups: [...groups.values()], skipped };
}

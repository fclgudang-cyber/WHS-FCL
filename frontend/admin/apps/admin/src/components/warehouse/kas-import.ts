/**
 * Import/template transaksi kas FCL (Kas Gudang & Team Building).
 *
 * Template memakai header berbahasa Indonesia; saat import, kolom dicari dari
 * header (bukan posisi tetap) dan nilai yang tidak valid dilewati.
 */

import { toIsoDate } from '#/utils/sheet';

export { toIsoDate } from '#/utils/sheet';

export interface KasTipeOption {
  label: string;
  value: string;
}

export interface ParsedKasRow {
  tanggal: string;
  tipe: string;
  keterangan: string;
  nominal: string;
  buktiUrl?: string;
}

export interface ParseKasResult {
  rows: ParsedKasRow[];
  /** Baris non-kosong yang tidak masuk karena tanggal/tipe/nominal tidak valid. */
  skipped: number;
}

/** Normalisasi nominal: "Rp 20.000", "20.000,50", 20000 → angka. */
export function toNominal(value: unknown): number {
  const raw = String(value ?? '').trim();
  if (!raw) return 0;
  const cleaned = raw.replaceAll(/[^\d,.-]/g, '');
  if (!cleaned) return 0;

  if (cleaned.includes(',')) {
    // Koma = desimal, titik = ribuan.
    return Number(cleaned.replaceAll('.', '').replace(',', '.'));
  }
  const parts = cleaned.split('.');
  if (parts.length > 2 || (parts.length === 2 && parts[1]?.length === 3)) {
    // Hanya titik ribuan: 20.000 / 1.250.000.
    return Number(parts.join(''));
  }
  return Number(cleaned);
}

/** Cocokkan label ("Masuk") atau nilai ("IN") ke nilai tipe kanonik. */
export function normalizeTipe(
  value: unknown,
  options: KasTipeOption[],
): string {
  const s = String(value ?? '').trim();
  if (!s) return '';
  const found = options.find(
    (option) =>
      option.value.toLowerCase() === s.toLowerCase() ||
      option.label.toLowerCase() === s.toLowerCase(),
  );
  return found?.value ?? '';
}

/** Header template sesuai konfigurasi halaman. */
export function kasTemplateHeader(hasBukti: boolean): string[] {
  return [
    'Tanggal',
    'Tipe',
    'Keterangan',
    'Nominal',
    ...(hasBukti ? ['Bukti (URL)'] : []),
  ];
}

/** Contoh baris pada template. */
export function kasTemplateExample(
  options: KasTipeOption[],
  hasBukti: boolean,
): Array<number | string> {
  return [
    '2026-12-15',
    options[1]?.label ?? options[0]?.label ?? '',
    'Contoh: Forklift',
    20_000,
    ...(hasBukti ? ['https://contoh.com/struk.jpg'] : []),
  ];
}

/**
 * Ubah matrix sheet menjadi baris transaksi siap simpan.
 * Header dikenali lewat nama kolom; jika tidak ada, dipakai urutan default.
 */
export function parseKasSheet(
  parsed: string[][],
  options: KasTipeOption[],
  hasBukti: boolean,
): ParseKasResult {
  if (parsed.length === 0) return { rows: [], skipped: 0 };

  const headerIndex = Math.max(
    0,
    parsed.findIndex((row) =>
      row.some((cell) => /TANGGAL/i.test(String(cell ?? ''))),
    ),
  );
  const header = (parsed[headerIndex] ?? []).map((cell) =>
    String(cell ?? '')
      .trim()
      .toUpperCase(),
  );
  const findCol = (re: RegExp, fallback: number) => {
    const i = header.findIndex((cell) => re.test(cell));
    return i === -1 ? fallback : i;
  };

  const tanggalCol = findCol(/^TANGGAL/, 0);
  const tipeCol = findCol(/^TIPE/, 1);
  const ketCol = findCol(/^KETERANGAN/, 2);
  const nominalCol = findCol(/^NOMINAL/, 3);
  const buktiCol = hasBukti ? findCol(/^BUKTI/, 4) : -1;

  const rows: ParsedKasRow[] = [];
  let skipped = 0;

  for (const row of parsed.slice(headerIndex + 1)) {
    if (!row.some((cell) => String(cell ?? '').trim())) continue;

    const tanggal = toIsoDate(row[tanggalCol]);
    const tipe = normalizeTipe(row[tipeCol], options);
    const nominal = toNominal(row[nominalCol]);
    if (!tanggal || !tipe || !(nominal > 0)) {
      skipped += 1;
      continue;
    }

    const parsedRow: ParsedKasRow = {
      tanggal,
      tipe,
      keterangan: String(row[ketCol] ?? '').trim(),
      nominal: String(nominal),
    };
    if (hasBukti) {
      parsedRow.buktiUrl = String(row[buktiCol] ?? '').trim();
    }
    rows.push(parsedRow);
  }

  return { rows, skipped };
}

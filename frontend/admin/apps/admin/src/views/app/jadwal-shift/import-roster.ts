/**
 * Parser import Excel/CSV Jadwal Shift.
 *
 * Kolom dideteksi dari baris header (bukan posisi tetap), karena file dari
 * sistem lain sering punya kolom tambahan atau urutan hari yang berbeda -
 * mis. hari 31 di kolom paling kiri - sehingga hari 1 bisa tertukar.
 */

/** Ambil nomor hari (1-31) dari sel header, mis. "Sen 1", "1 Des", "2026-12-01". */
export function dayFromHeader(text: unknown): number | undefined {
  const s = String(text ?? '').trim();
  if (!s) return undefined;

  // Tanggal ISO: 2026-12-01 → hari = 01.
  const iso = s.match(/^(\d{4})-(\d{1,2})-(\d{1,2})/);
  if (iso) return Number(iso[3]);

  // Tanggal dd/mm/yyyy (atau mm/dd bila angka pertama <= 12 dan kedua > 12).
  const dmy = s.match(/^(\d{1,2})[/.](\d{1,2})[/.](\d{2,4})$/);
  if (dmy) {
    const a = Number(dmy[1]);
    const b = Number(dmy[2]);
    if (a > 12) return a;
    if (b > 12) return b;
    return a;
  }

  const candidates = (s.match(/\d{1,4}/g) ?? [])
    .map(Number)
    .filter((n) => n >= 1 && n <= 31);
  if (candidates.length === 0) return undefined;
  if (candidates.length === 1) return candidates[0];
  // "Sen 1 Des" dsb: pakai angka hari terakhir.
  return candidates.at(-1);
}

/** Kunci pencocokan nama: rapikan spasi ganda/non-breaking dan huruf kecil. */
export function normalizeRosterName(name: unknown): string {
  return String(name ?? '')
    .replaceAll('\u00A0', ' ')
    .replaceAll(/\s+/g, ' ')
    .trim()
    .toLowerCase();
}

/**
 * Ubah matrix sheet menjadi baris roster (key: nama lowercase).
 * Satu karyawan = satu baris; baris dengan nama sama yang muncul belakangan
 * menimpa yang sebelumnya.
 */
export function parseRosterSheet(
  parsed: string[][],
  days: number[],
  month: string,
): Map<string, Record<string, string>> {
  // Baris header = baris pertama yang punya sel "NAMA"; kalau tidak ada,
  // anggap baris pertama adalah header.
  const headerIndex = Math.max(
    0,
    parsed.findIndex((r) => r.some((c) => /NAMA/i.test(String(c ?? '')))),
  );
  const header = (parsed[headerIndex] ?? []).map((c) => String(c ?? ''));

  const findCol = (re: RegExp, fallback: number) => {
    const i = header.findIndex((c) => re.test(c));
    return i === -1 ? fallback : i;
  };
  const nameCol = findCol(/NAMA/i, 0);
  const jabCol = findCol(/JABATAN/i, 1);
  const divCol = findCol(/DIVISI/i, 2);

  // Hari → indeks kolom. Dipakai bila header memuat nomor hari, termasuk
  // file yang hanya berisi sebagian bulan (mis. tanggal 21-30).
  const dayCols = new Map<number, number>();
  header.forEach((h, i) => {
    if (i <= divCol) return;
    const day = dayFromHeader(h);
    if (day !== undefined && !dayCols.has(day)) dayCols.set(day, i);
  });
  const useHeaderDays = dayCols.size > 0;

  const incoming = new Map<string, Record<string, string>>();
  parsed
    .slice(headerIndex + 1)
    .filter((c) => String(c[nameCol] ?? '').trim())
    .forEach((c) => {
      const nama = String(c[nameCol] ?? '').trim();
      const row: Record<string, string> = {
        Bulan: month,
        Nama: nama,
        Jabatan: String(c[jabCol] ?? '').trim(),
        Divisi: String(c[divCol] ?? '').trim(),
      };
      days.forEach((d, i) => {
        if (useHeaderDays) {
          const col = dayCols.get(d);
          // Hari yang tidak ditemukan di header tidak ditimpa.
          if (col !== undefined) row[String(d)] = String(c[col] ?? '').trim();
        } else {
          row[String(d)] = String(c[divCol + 1 + i] ?? '').trim();
        }
      });
      incoming.set(normalizeRosterName(nama), row);
    });

  return incoming;
}

/**
 * Susun payload PATCH/INSERT dari hasil import.
 *
 * Aturan penting: sel kosong pada file **tidak** menghapus jadwal yang sudah
 * ada. Contoh: import tanggal 21-30 tidak boleh mengosongkan tanggal 1-20.
 * Nilai yang sama dengan data lama juga dilewati agar tidak ada update sia-sia.
 */
export function buildRosterPatch(
  incoming: Record<string, string>,
  existing?: Record<string, any>,
): Record<string, string> {
  const patch: Record<string, string> = {};
  for (const [key, raw] of Object.entries(incoming)) {
    const value = String(raw ?? '').trim();
    if (!value) continue;
    if (
      existing &&
      String(existing[key] ?? '')
        .trim()
        .toLowerCase() === value.toLowerCase()
    )
      continue;
    patch[key] = value;
  }
  return patch;
}

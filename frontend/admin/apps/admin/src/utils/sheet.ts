/** Normalisasi tanggal dari sel Excel/CSV ke YYYY-MM-DD. */
export function toIsoDate(value: unknown): string {
  const s = String(value ?? '').trim();
  if (!s) return '';

  const iso = s.match(/^(\d{4})-(\d{1,2})-(\d{1,2})/);
  if (iso) {
    const month = String(Number(iso[2])).padStart(2, '0');
    const day = String(Number(iso[3])).padStart(2, '0');
    return `${iso[1]}-${month}-${day}`;
  }

  const dmy = s.match(/^(\d{1,2})[/\-.](\d{1,2})[/\-.](\d{2,4})$/);
  if (dmy) {
    let year = Number(dmy[3]);
    if (year < 100) year += year > 50 ? 1900 : 2000;
    const a = Number(dmy[1]);
    const b = Number(dmy[2]);
    // dd/mm/yyyy (Indonesia); jika angka pertama > 12 atau kedua > 12,
    // posisi hari/bulan bisa dipastikan.
    const day = a > 12 || b <= 12 ? a : b;
    const month = day === a ? b : a;
    if (day > 31 || month > 12) return '';
    return `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
  }

  return '';
}

/** Angka dari sel Excel: "8", "8,5", "8.5" → 8 / 8.5. */
export function toNumber(value: unknown): number {
  const raw = String(value ?? '').trim();
  if (!raw) return 0;
  const n = Number(raw.replace(',', '.'));
  return Number.isFinite(n) ? n : 0;
}

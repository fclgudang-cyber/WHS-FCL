/**
 * Daftar divisi unik tanpa duplikat beda huruf besar/kecil.
 *
 * Data divisi berasal dari beberapa sumber dengan penulisan berbeda
 * ("Consumable" di master Karyawan, "CONSUMABLE" di Laporan Kerja), sehingga
 * dibandingkan tanpa membedakan huruf besar/kecil dan ditampilkan huruf besar.
 */
export function uniqueDivisions(values: Iterable<unknown>): string[] {
  const set = new Set<string>();
  for (const value of values) {
    String(value ?? '')
      .split(/[,/;|]+/)
      .map((part) => part.trim().toUpperCase())
      .filter(Boolean)
      .forEach((part) => set.add(part));
  }
  return [...set].sort((a, b) => a.localeCompare(b, 'id'));
}

/** Bandingkan nama divisi tanpa membedakan huruf besar/kecil dan spasi. */
export function sameDivisi(a: unknown, b: unknown): boolean {
  return (
    String(a ?? '')
      .trim()
      .toUpperCase() ===
    String(b ?? '')
      .trim()
      .toUpperCase()
  );
}

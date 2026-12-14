/**
 * Perhitungan sinkronisasi Instruksi Perbantu & Pengurangan ke Laporan Kerja.
 *
 * Dipisah dari halaman agar aturannya bisa diuji: satu detail instruksi bisa
 * menambah orang/jam di divisi tujuan (perbantuan) sekaligus mengurangi di
 * divisi asal, atau murni mengurangi (tipe Pengurangan).
 */

export interface Agg {
  perbantuan: number;
  names: string[];
  jamPerbantuan: number;
  pengurangan: number;
  jamPengurangan: number;
}

export function norm(v: unknown): string {
  return String(v ?? '')
    .replaceAll(/\s+/g, ' ')
    .trim()
    .toUpperCase();
}

// Kunci pembanding divisi: abaikan spasi & tanda baca sehingga
// "MARKET PLACE", "MARKET-PLACE", dan "MARKETPLACE" dianggap sama.
export function divKey(v: unknown): string {
  return norm(v).replaceAll(/[^A-Z0-9]/g, '');
}

// Pecah nilai divisi gabungan ("A / B, C") menjadi token unik.
export function divisionTokens(v: unknown): string[] {
  return [
    ...new Set(
      String(v ?? '')
        .split(/[,/;|]+/)
        .map((t) => norm(t))
        .filter(Boolean),
    ),
  ];
}

// Divisi tujuan = divisiTujuan, fallback ke divisi karyawan bila kosong.
export function targetTokens(d: any): string[] {
  const t = divisionTokens(d.divisiTujuan);
  return t.length > 0 ? t : divisionTokens(d.divisi);
}

// Divisi asal karyawan (yang dipinjamkan).
export function originTokens(d: any): string[] {
  return divisionTokens(d.divisi);
}

// Token divisi asal yang bukan bagian dari divisi tujuan.
// Hanya token ini yang dikurangi (pengurangan) di Laporan Kerja.
export function originOnlyTokens(d: any): string[] {
  const targets = new Set(targetTokens(d).map((t) => divKey(t)));
  return originTokens(d).filter((t) => !targets.has(divKey(t)));
}

export function isPengurang(d: any): boolean {
  return /pengurang/i.test(String(d.tipe));
}

export function detailJam(d: any): number {
  return Number(d.jamPerbantuan ?? d.totalJam ?? 0);
}

// Divisi yang terdampak oleh satu detail instruksi: tujuan (ditambah) + asal (dikurangi).
export function affectedDivisi(d: any): string[] {
  return [...new Set([...originOnlyTokens(d), ...targetTokens(d)])];
}

// Jam pengurangan divisi asal selalu mengikuti (sinkron dengan) jam perbantuan.
// Jadi bila perbantuan 4 jam, jam pengurangan divisi asal juga 4 jam.
export function jamPenguranganAsal(jam: number): number {
  return jam;
}

// Jam pengurangan per baris: tipe Pengurangan memakai jamPengurangan,
// perbantuan memakai jam divisi asal yang mengikuti jam perbantuan.
export function penguranganJam(d: any): number {
  if (isPengurang(d)) {
    return Number(d.jamPengurangan ?? d.totalJam ?? 0);
  }
  if (originOnlyTokens(d).length > 0) {
    return jamPenguranganAsal(detailJam(d));
  }
  return 0;
}

export const emptyAgg = (): Agg => ({
  perbantuan: 0,
  names: [],
  jamPerbantuan: 0,
  pengurangan: 0,
  jamPengurangan: 0,
});

/**
 * Hitung perbantuan & pengurangan untuk satu baris Laporan Kerja.
 * Divisi pada laporan bisa gabungan ("GUDANG, DRIVER"), sehingga pencocokan
 * memakai token + kunci yang dinormalisasi (bukan perbandingan teks mentah).
 * Setiap detail dihitung paling banyak satu kali per baris.
 */
export function aggForRow(list: any[], rowKeys: Set<string>): Agg | null {
  const perbantuan = list.filter(
    (d) =>
      !isPengurang(d) && targetTokens(d).some((t) => rowKeys.has(divKey(t))),
  );
  const pengurangan = list.filter((d) => {
    if (isPengurang(d)) {
      return targetTokens(d).some((t) => rowKeys.has(divKey(t)));
    }
    return originOnlyTokens(d).some((t) => rowKeys.has(divKey(t)));
  });
  if (perbantuan.length === 0 && pengurangan.length === 0) return null;
  return {
    perbantuan: perbantuan.length,
    names: perbantuan.map((d) => String(d.nama ?? '').trim()).filter(Boolean),
    jamPerbantuan: perbantuan.reduce((s, d) => s + detailJam(d), 0),
    pengurangan: pengurangan.length,
    jamPengurangan: pengurangan.reduce((s, d) => s + penguranganJam(d), 0),
  };
}

export function recalcLaporan(row: any, agg: Agg | null): Record<string, any> {
  const tl = Number(row.totalTeamLeader ?? 0);
  const st = Number(row.totalStaff ?? 0);
  const ad = Number(row.totalAdmin ?? 0);
  const phl = Number(row.totalPHL ?? 0);
  const lembur = Number(row.jamLembur ?? 0);
  const jamPHL = Number(row.jamKerjaPHL ?? 0);
  const pb = Number(agg?.perbantuan ?? 0);
  const pg = Number(agg?.pengurangan ?? 0);
  const jpb = Number(agg?.jamPerbantuan ?? 0);
  const jpg = Number(agg?.jamPengurangan ?? 0);
  const jamNormal = (tl + st + ad) * 8;
  const totalJam = jamNormal + lembur + jpb + jamPHL - jpg;
  const totalOrang = Math.max(0, tl + st + ad + phl + pb - pg);
  return {
    perbantuan: String(pb),
    perbantuanNames: agg?.names.join(', ') ?? '',
    jamPerbantuan: String(jpb),
    pengurangan: String(pg),
    jamPengurangan: String(jpg),
    totalOrang: String(totalOrang),
    totalJamKerja: String(Math.round(totalJam * 10) / 10),
    totalKecukupanJamKerja: String(jamNormal),
    totalKesesuaian: String(Math.round((totalJam - jamNormal) * 10) / 10),
    autoHitung: 'Ya',
  };
}

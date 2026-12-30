/**
 * Master registry of every feature that can be granted through
 * "Position → Hak Akses".
 *
 * A code listed here is usable in three places:
 *  - route `meta.authority` (menu / page visibility)
 *  - `v-access="'<code>'"` (button / element visibility)
 *  - `sys_positions.permissions` (granted to a position)
 *
 * Rule of thumb: the UI stays open for accounts without a position (they fall
 * back to their role codes), and becomes strict as soon as a position with a
 * non-empty `permissions` list is assigned to the user.
 */

export interface PermissionOption {
  /** Permission code stored in `sys_positions.permissions`. */
  code: string;
  /** Human readable Indonesian label shown in the picker. */
  label: string;
}

export interface PermissionGroup {
  key: string;
  label: string;
  description?: string;
  items: PermissionOption[];
}

export const PERMISSION_GROUPS: PermissionGroup[] = [
  {
    key: 'dashboard',
    label: 'Dashboard',
    items: [
      { code: 'warehouse:dashboard', label: 'Dashboard' },
      {
        code: 'warehouse:dashboard:saldoGudang',
        label: 'Dashboard — Saldo Gudang',
      },
      {
        code: 'warehouse:dashboard:saldoTeamBuilding',
        label: 'Dashboard — Saldo Team Building',
      },
      { code: 'warehouse:dashboard:kasMasuk', label: 'Dashboard — Kas Masuk' },
      { code: 'warehouse:dashboard:kasKeluar', label: 'Dashboard — Kas Keluar' },
    ],
  },
  {
    key: 'inventory',
    label: 'Inventaris & Logistik',
    description: 'Stock, opname, inbound, order, dan aset gudang',
    items: [
      { code: 'warehouse:stock', label: 'Stock Barang' },
      {
        code: 'warehouse:stock:tambahBarang',
        label: 'Stock — Tambah Barang',
      },
      {
        code: 'warehouse:stock:tambahkanKeStok',
        label: 'Stock — Tambahkan ke Stok',
      },
      { code: 'warehouse:stock:edit', label: 'Stock — Edit' },
      { code: 'warehouse:stock:hapus', label: 'Stock — Hapus' },
      {
        code: 'warehouse:stock:templateExcel',
        label: 'Stock — Template Excel',
      },
      { code: 'warehouse:stock:importExcel', label: 'Stock — Import Excel' },
      { code: 'warehouse:stockOpname', label: 'Stock Opname' },
      { code: 'warehouse:inbound', label: 'Inbound' },
      { code: 'warehouse:retur', label: 'Retur' },
      { code: 'warehouse:order', label: 'Order' },
      { code: 'warehouse:bookingMobil', label: 'Booking Mobil' },
      { code: 'warehouse:assetWarehouse', label: 'Asset Warehouse' },
      { code: 'warehouse:analisis', label: 'Analisis Stock' },
    ],
  },
  {
    key: 'finance',
    label: 'Keuangan',
    description: 'Kas gudang, pengeluaran, petty cash, dan klaim',
    items: [
      { code: 'warehouse:kasGudang', label: 'Kas Gudang' },
      { code: 'warehouse:teamBuilding', label: 'Team Building' },
      { code: 'warehouse:expense', label: 'Pengeluaran' },
      { code: 'warehouse:pettyCash', label: 'Petty Cash' },
      {
        code: 'warehouse:pettyCash:lihatSaldoPeriode',
        label: 'Petty Cash — Lihat Saldo Periode',
      },
      {
        code: 'warehouse:pettyCash:sisaSaldo',
        label: 'Petty Cash — Sisa Saldo',
      },
      { code: 'warehouse:pettyCashKategori', label: 'Kategori Petty Cash' },
      { code: 'warehouse:klaim', label: 'Klaim Paket' },
    ],
  },
  {
    key: 'opm',
    label: 'Organisasi & SDM',
    description: 'Karyawan, absensi, jadwal shift, dan laporan kerja',
    items: [
      { code: 'warehouse:karyawan', label: 'Karyawan' },
      { code: 'warehouse:absensiKaryawan', label: 'Absensi Karyawan' },
      { code: 'warehouse:jadwalShift', label: 'Jadwal Shift' },
      { code: 'warehouse:laporanKerja', label: 'Laporan Kerja' },
      { code: 'warehouse:grafikLaporan', label: 'Grafik Laporan' },
      { code: 'warehouse:instruksiLembur', label: 'Instruksi Lembur' },
      {
        code: 'warehouse:instruksiPerbantu',
        label: 'Instruksi Perbantu & Pengurangan',
      },
      { code: 'warehouse:ijin', label: 'Ijin & Cuti' },
      { code: 'warehouse:lembur', label: 'Lembur' },
      {
        code: 'warehouse:kebersihan',
        label: 'Report Warehouse & Maintenance',
      },
      {
        code: 'warehouse:kebersihan:petugas',
        label: 'Report Warehouse — Petugas / Pelapor',
      },
      {
        code: 'warehouse:kebersihan:teknisi',
        label: 'Report Warehouse — Teknisi',
      },
      {
        code: 'warehouse:kebersihan:supervisor',
        label: 'Report Warehouse — Supervisor',
      },
      {
        code: 'warehouse:kebersihan:admin',
        label: 'Report Warehouse — Admin (Pengaturan)',
      },
      {
        code: 'warehouse:kebersihan:security',
        label: 'Report Warehouse — Security',
      },
      { code: 'sys:positions', label: 'Kelola Position' },
      { code: 'sys:users', label: 'Kelola Pengguna' },
    ],
  },
  {
    key: 'documentation',
    label: 'Dokumentasi',
    items: [{ code: 'warehouse:sop', label: 'SOP' }],
  },
  {
    key: 'integration',
    label: 'Integrasi',
    description: 'Perangkat fingerprint dan WhatsApp Gateway',
    items: [
      {
        code: 'warehouse:fingerprintWebhook',
        label: 'Webhook Fingerprint X900',
      },
      {
        code: 'warehouse:whatsappGateway',
        label: 'WhatsApp Gateway (GoWA)',
      },
    ],
  },
  {
    key: 'system',
    label: 'Sistem',
    description: 'Halaman administrasi sistem',
    items: [
      { code: 'sys:menus', label: 'Manajemen Menu' },
      { code: 'sys:dict', label: 'Kamus Data' },
      { code: 'sys:files', label: 'Manajemen File' },
      { code: 'sys:tasks', label: 'Async Tasks' },
      { code: 'sys:loginPolicies', label: 'Kebijakan Login' },
      { code: 'sys:languages', label: 'Bahasa' },
      { code: 'sys:pengumuman', label: 'Pengumuman' },
    ],
  },
];

/** Flat list of every known permission code. */
export const ALL_PERMISSION_CODES: string[] = PERMISSION_GROUPS.flatMap(
  (group) => group.items.map((item) => item.code),
);

/** Fast lookup of known codes (used to drop stale codes from old records). */
export const PERMISSION_CODE_SET: Set<string> = new Set(ALL_PERMISSION_CODES);

/**
 * Check whether a route authority list is satisfied by the user's codes.
 *
 * Fail-open rules (to avoid locking out an account):
 *  - route without `authority` → allowed
 *  - user with no resolved code at all → allowed
 */
export function hasAnyAuthority(
  authority: string[] | undefined,
  codes: Iterable<string>,
): boolean {
  if (!authority || authority.length === 0) {
    return true;
  }
  const codeSet = codes instanceof Set ? codes : new Set(codes);
  if (codeSet.size === 0) {
    return true;
  }
  return authority.some((code) => codeSet.has(code));
}

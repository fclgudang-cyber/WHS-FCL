import { describe, expect, it } from 'vitest';

import {
  buildRosterPatch,
  dayFromHeader,
  normalizeRosterName,
  parseRosterSheet,
} from '../import-roster';

const DAYS_31 = Array.from({ length: 31 }, (_, i) => i + 1);
const MONTH = '2026-12';

/** Header standar template: 3 kolom identitas + nama hari. */
function headerFor(days: number[]): string[] {
  return ['Nama Karyawan', 'Jabatan', 'Divisi', ...days.map((d) => `Sen ${d}`)];
}

describe('dayFromHeader', () => {
  it('mengenali nama hari + angka', () => {
    expect(dayFromHeader('Sen 1')).toBe(1);
    expect(dayFromHeader('Selasa 12')).toBe(12);
  });

  it('mengenali tanggal Indonesia, ISO, dan dd/mm/yyyy', () => {
    expect(dayFromHeader('1 Des')).toBe(1);
    expect(dayFromHeader('2026-12-01')).toBe(1);
    expect(dayFromHeader('01/12/2026')).toBe(1);
    expect(dayFromHeader('12/25/2026')).toBe(25);
  });

  it('mengabaikan header tanpa angka hari', () => {
    expect(dayFromHeader('Nama Karyawan')).toBeUndefined();
    expect(dayFromHeader('Desember 2026')).toBeUndefined();
    expect(dayFromHeader('')).toBeUndefined();
  });
});

describe('parseRosterSheet', () => {
  it('membaca template standar', () => {
    const data = Array.from({ length: 31 }, (_, i) => (i === 0 ? 'Pagi' : ''));
    const incoming = parseRosterSheet(
      [headerFor(DAYS_31), ['Akbar', 'Staff', 'Gudang', ...data]],
      DAYS_31,
      MONTH,
    );

    const row = incoming.get('akbar');
    expect(row?.['1']).toBe('Pagi');
    expect(row?.Bulan).toBe(MONTH);
    expect(row?.Divisi).toBe('Gudang');
  });

  it('tetap benar saat ada kolom tambahan di depan', () => {
    const data = Array.from({ length: 31 }, (_, i) => (i === 0 ? 'Pagi' : ''));
    const incoming = parseRosterSheet(
      [
        ['No', ...headerFor(DAYS_31)],
        ['1', 'Akbar', 'Staff', 'Gudang', ...data],
      ],
      DAYS_31,
      MONTH,
    );

    expect(incoming.get('akbar')?.['1']).toBe('Pagi');
  });

  it('tidak menukar hari saat kolom hari urut menurun (31..1)', () => {
    const descending = [...DAYS_31].reverse();
    // Data mengikuti urutan header: nilai "Pagi" ada di kolom hari 1 (paling kanan).
    const data = descending.map((d) => {
      if (d === 1) return 'Pagi';
      if (d === 31) return 'Malam';
      return '';
    });
    const incoming = parseRosterSheet(
      [headerFor(descending), ['Akbar', 'Staff', 'Gudang', ...data]],
      DAYS_31,
      MONTH,
    );

    const row = incoming.get('akbar');
    // Regresi: sebelumnya hari 1 menerima nilai kolom paling kiri (hari 31 = Malam).
    expect(row?.['1']).toBe('Pagi');
    expect(row?.['31']).toBe('Malam');
  });

  it('memakai header tanggal penuh', () => {
    const header = [
      'Nama Karyawan',
      'Jabatan',
      'Divisi',
      ...DAYS_31.map((d) => `2026-12-${String(d).padStart(2, '0')}`),
    ];
    const data = Array.from({ length: 31 }, (_, i) => (i === 0 ? 'Pagi' : ''));
    const incoming = parseRosterSheet(
      [header, ['Akbar', 'Staff', 'Gudang', ...data]],
      DAYS_31,
      MONTH,
    );

    expect(incoming.get('akbar')?.['1']).toBe('Pagi');
  });

  it('fallback ke posisi kolom bila header tanpa angka hari', () => {
    const data = Array.from({ length: 31 }, (_, i) => (i === 0 ? 'Pagi' : ''));
    const incoming = parseRosterSheet(
      [
        [
          'Nama Karyawan',
          'Jabatan',
          'Divisi',
          ...Array.from({ length: 31 }, () => ''),
        ],
        ['Akbar', 'Staff', 'Gudang', ...data],
      ],
      DAYS_31,
      MONTH,
    );

    expect(incoming.get('akbar')?.['1']).toBe('Pagi');
  });

  it('mengabaikan baris tanpa nama dan menimpa nama ganda dengan baris terakhir', () => {
    const incoming = parseRosterSheet(
      [
        headerFor(DAYS_31),
        ['', 'Staff', 'Gudang'],
        ['Akbar', 'Staff', 'Gudang', 'Pagi'],
        ['AKBAR', 'Leader', 'Gudang', 'Malam'],
      ],
      DAYS_31,
      MONTH,
    );

    expect(incoming.size).toBe(1);
    expect(incoming.get('akbar')?.Jabatan).toBe('Leader');
    expect(incoming.get('akbar')?.['1']).toBe('Malam');
  });

  it('membaca file sebagian hari (21-30) memakai nomor hari di header', () => {
    const days = [21, 22, 23, 24, 25, 26, 27, 28, 29, 30];
    const header = [
      'Nama Karyawan',
      'Jabatan',
      'Divisi',
      ...days.map((d) => `Sen ${d}`),
    ];
    const data = days.map((d) => {
      if (d === 21) return 'Pagi';
      if (d === 30) return 'Malam';
      return '';
    });
    const incoming = parseRosterSheet(
      [header, ['Akbar', 'Staff', 'Gudang', ...data]],
      DAYS_31,
      MONTH,
    );

    const row = incoming.get('akbar');
    expect(row?.['21']).toBe('Pagi');
    expect(row?.['30']).toBe('Malam');
    // Hari yang tidak ada di file tidak diberi nilai (tidak ikut dikosongkan).
    expect(row?.['1']).toBeUndefined();
    expect(row?.['20']).toBeUndefined();
  });
});

describe('buildRosterPatch', () => {
  it('tidak mengosongkan jadwal lama saat sel file kosong', () => {
    const existing = {
      id: '1',
      Bulan: MONTH,
      Nama: 'Akbar',
      Jabatan: 'Staff',
      Divisi: 'Gudang',
      '1': 'Pagi',
      '2': 'Malam',
      '21': 'OFF',
    };
    const incoming = {
      Bulan: MONTH,
      Nama: 'Akbar',
      Jabatan: 'Staff',
      Divisi: 'Gudang',
      '1': '',
      '2': '',
      '21': 'Pagi',
      '22': 'Malam',
    };

    const patch = buildRosterPatch(incoming, existing);
    expect(patch).toEqual({ '21': 'Pagi', '22': 'Malam' });
  });

  it('melewati update yang tidak mengubah data', () => {
    const existing = { Bulan: MONTH, Nama: 'Akbar', '1': 'pagi' };
    const patch = buildRosterPatch(
      { Bulan: MONTH, Nama: 'Akbar', '1': 'PAGI' },
      existing,
    );
    expect(patch).toEqual({});
  });

  it('baris baru memuat semua nilai yang tidak kosong', () => {
    const patch = buildRosterPatch({
      Bulan: MONTH,
      Nama: 'Baru',
      Jabatan: '',
      Divisi: 'Gudang',
      '21': 'Pagi',
      '22': '',
    });
    expect(patch).toEqual({
      Bulan: MONTH,
      Nama: 'Baru',
      Divisi: 'Gudang',
      '21': 'Pagi',
    });
  });
});

describe('normalizeRosterName', () => {
  it('merapikan spasi ganda dan non-breaking space', () => {
    expect(normalizeRosterName('  Akbar\u00A0  Pratama  ')).toBe(
      'akbar pratama',
    );
  });
});

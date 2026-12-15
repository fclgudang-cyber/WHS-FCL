import { describe, expect, it } from 'vitest';

import {
  kasTemplateExample,
  kasTemplateHeader,
  normalizeTipe,
  parseKasSheet,
  toIsoDate,
  toNominal,
} from '../kas-import';

const KAS_OPTIONS = [
  { label: 'Masuk', value: 'IN' },
  { label: 'Keluar', value: 'OUT' },
];
const TB_OPTIONS = [
  { label: 'Pemasukan', value: 'Pemasukan' },
  { label: 'Pengeluaran', value: 'Pengeluaran' },
];

describe('toIsoDate', () => {
  it('menerima ISO dan dd/mm/yyyy', () => {
    expect(toIsoDate('2026-12-01')).toBe('2026-12-01');
    expect(toIsoDate('1/12/2026')).toBe('2026-12-01');
    expect(toIsoDate('01-12-2026')).toBe('2026-12-01');
  });

  it('menganggap angka > 12 sebagai hari', () => {
    expect(toIsoDate('12/25/2026')).toBe('2026-12-25');
    expect(toIsoDate('25/12/2026')).toBe('2026-12-25');
  });

  it('menolak nilai kosong/tidak valid', () => {
    expect(toIsoDate('')).toBe('');
    expect(toIsoDate('Pagi')).toBe('');
  });
});

describe('toNominal', () => {
  it('membaca format rupiah Indonesia', () => {
    expect(toNominal('Rp 20.000')).toBe(20_000);
    expect(toNominal('1.250.000')).toBe(1_250_000);
    expect(toNominal('20.000,50')).toBe(20_000.5);
    expect(toNominal(20_000)).toBe(20_000);
    expect(toNominal('')).toBe(0);
  });
});

describe('normalizeTipe', () => {
  it('menerima label maupun nilai kanonik', () => {
    expect(normalizeTipe('Masuk', KAS_OPTIONS)).toBe('IN');
    expect(normalizeTipe('in', KAS_OPTIONS)).toBe('IN');
    expect(normalizeTipe('Pemasukan', TB_OPTIONS)).toBe('Pemasukan');
  });

  it('mengembalikan kosong untuk tipe tak dikenal', () => {
    expect(normalizeTipe('Entah', KAS_OPTIONS)).toBe('');
    expect(normalizeTipe('', KAS_OPTIONS)).toBe('');
  });
});

describe('parseKasSheet', () => {
  const header = ['Tanggal', 'Tipe', 'Keterangan', 'Nominal', 'Bukti (URL)'];

  it('membaca baris valid dan melewati yang tidak valid', () => {
    const { rows, skipped } = parseKasSheet(
      [
        header,
        ['15/12/2026', 'Keluar', 'Forklift', 'Rp 50.000', 'https://a.jpg'],
        ['2026-12-14', 'Masuk', 'Kesalahan kirim', '1.080.000', ''],
        ['', 'Keluar', 'Tanpa tanggal', '10.000', ''],
        ['2026-12-13', 'Entah', 'Tipe salah', '10.000', ''],
        ['2026-12-12', 'Keluar', 'Nominal nol', '0', ''],
        [],
      ],
      KAS_OPTIONS,
      true,
    );

    expect(skipped).toBe(3);
    expect(rows).toHaveLength(2);
    expect(rows[0]).toStrictEqual({
      tanggal: '2026-12-15',
      tipe: 'OUT',
      keterangan: 'Forklift',
      nominal: '50000',
      buktiUrl: 'https://a.jpg',
    });
    expect(rows[1]?.tanggal).toBe('2026-12-14');
    expect(rows[1]?.tipe).toBe('IN');
  });

  it('mencari kolom dari header, bukan posisi', () => {
    const { rows } = parseKasSheet(
      [
        ['No', 'Nominal', 'Keterangan', 'Tipe', 'Tanggal'],
        ['1', '20.000', 'Bensin', 'Keluar', '2026-12-01'],
      ],
      KAS_OPTIONS,
      false,
    );

    expect(rows[0]).toStrictEqual({
      tanggal: '2026-12-01',
      tipe: 'OUT',
      keterangan: 'Bensin',
      nominal: '20000',
    });
  });

  it('tidak menyertakan bukti bila halaman tidak punya kolom bukti', () => {
    const { rows } = parseKasSheet(
      [
        ['Tanggal', 'Tipe', 'Keterangan', 'Nominal'],
        ['2026-12-01', 'Pemasukan', 'Dana', '100.000'],
      ],
      TB_OPTIONS,
      false,
    );

    expect(rows[0]).toStrictEqual({
      tanggal: '2026-12-01',
      tipe: 'Pemasukan',
      keterangan: 'Dana',
      nominal: '100000',
    });
  });
});

describe('template', () => {
  it('header mengikuti kolom bukti', () => {
    expect(kasTemplateHeader(true)).toStrictEqual([
      'Tanggal',
      'Tipe',
      'Keterangan',
      'Nominal',
      'Bukti (URL)',
    ]);
    expect(kasTemplateHeader(false)).toStrictEqual([
      'Tanggal',
      'Tipe',
      'Keterangan',
      'Nominal',
    ]);
  });

  it('contoh baris memakai opsi tipe halaman', () => {
    const example = kasTemplateExample(TB_OPTIONS, false);
    expect(example).toHaveLength(4);
    expect(example[1]).toBe('Pengeluaran');
    expect(example[3]).toBe(20_000);
  });
});

import { describe, expect, it } from 'vitest';

import { parseLemburSheet } from '../import-lembur';

const HEADER = [
  'TANGGAL',
  'JUDUL INSTRUKSI',
  'KETERANGAN',
  'DIBUAT OLEH',
  'NAMA',
  'DIVISI',
  'DIVISI TUJUAN',
  'SHIFT',
  'JAM KERJA',
  'JAM LEMBUR',
  'TOTAL JAM',
];

describe('parseLemburSheet', () => {
  it('mengelompokkan baris dengan instruksi yang sama', () => {
    const { groups, skipped } = parseLemburSheet([
      HEADER,
      [
        '2026-12-15',
        'Packing',
        'Catatan',
        'MKD',
        'Akbar',
        'Consumable',
        '',
        'Pagi',
        '8',
        '2',
        '10',
      ],
      [
        '2026-12-15',
        'Packing',
        'Catatan',
        'MKD',
        'Dita',
        'Consumable',
        '',
        'Pagi',
        '8',
        '3',
        '11',
      ],
    ]);

    expect(skipped).toBe(0);
    expect(groups).toHaveLength(1);
    expect(groups[0]?.details).toHaveLength(2);
    expect(groups[0]?.details[1]).toStrictEqual({
      nama: 'Dita',
      divisi: 'Consumable',
      divisiTujuan: '',
      shift: 'Pagi',
      jamKerja: '8',
      jamLembur: '3',
      totalJam: '11',
    });
  });

  it('memisahkan instruksi dengan judul/keterangan berbeda', () => {
    const { groups } = parseLemburSheet([
      HEADER,
      ['2026-12-15', 'Packing', 'A', '', 'Akbar', '', '', '', '8', '2', '10'],
      ['2026-12-15', 'Packing', 'B', '', 'Akbar', '', '', '', '8', '2', '10'],
      ['2026-12-15', 'Loading', 'A', '', 'Akbar', '', '', '', '8', '2', '10'],
    ]);

    expect(groups).toHaveLength(3);
  });

  it('menerima tanggal dd/mm/yyyy dan angka desimal koma', () => {
    const { groups } = parseLemburSheet([
      HEADER,
      ['15/12/2026', 'Packing', '', '', 'Akbar', '', '', '', '8', '1,5', ''],
    ]);

    expect(groups[0]?.tanggal).toBe('2026-12-15');
    expect(groups[0]?.details[0]?.jamLembur).toBe('1.5');
    // Total kosong → dihitung dari jam kerja + jam lembur.
    expect(groups[0]?.details[0]?.totalJam).toBe('9.5');
  });

  it('melewati baris tanpa tanggal, judul, atau nama', () => {
    const { groups, skipped } = parseLemburSheet([
      HEADER,
      ['', 'Packing', '', '', 'Akbar', '', '', '', '8', '2', '10'],
      ['2026-12-15', '', '', '', 'Akbar', '', '', '', '8', '2', '10'],
      ['2026-12-15', 'Packing', '', '', '', '', '', '', '8', '2', '10'],
      ['2026-12-15', 'Packing', '', '', 'Dita', '', '', '', '8', '2', '10'],
    ]);

    expect(skipped).toBe(3);
    expect(groups).toHaveLength(1);
  });

  it('mencari kolom dari header, bukan posisi', () => {
    const { groups } = parseLemburSheet([
      ['NAMA', 'TANGGAL', 'JUDUL INSTRUKSI', 'JAM LEMBUR'],
      ['Akbar', '2026-12-15', 'Packing', '2'],
    ]);

    expect(groups[0]?.details[0]).toMatchObject({
      nama: 'Akbar',
      jamLembur: '2',
      totalJam: '2',
    });
  });
});

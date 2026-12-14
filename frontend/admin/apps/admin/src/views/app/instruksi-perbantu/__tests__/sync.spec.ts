import { describe, expect, it } from 'vitest';

import { aggForRow, divKey, penguranganJam, recalcLaporan } from '../sync';

const penguranganRow = (overrides: Record<string, any> = {}) => ({
  nama: 'Akbar',
  divisi: 'GUDANG',
  divisiTujuan: 'GUDANG',
  tipe: 'Pengurangan',
  jamPerbantuan: '0',
  jamPengurangan: '4',
  totalJam: '4',
  ...overrides,
});

const perbantuanRow = (overrides: Record<string, any> = {}) => ({
  nama: 'Akbar',
  divisi: 'CONSUMABLE',
  divisiTujuan: 'MARKETPLACE',
  tipe: 'Perbantuan',
  jamPerbantuan: '8',
  jamPengurangan: '8',
  totalJam: '8',
  ...overrides,
});

describe('sinkron instruksi perbantu ke laporan kerja', () => {
  it('menghitung pengurangan murni pada divisi tujuan', () => {
    const agg = aggForRow([penguranganRow()], new Set([divKey('GUDANG')]));

    expect(agg).not.toBeNull();
    expect(agg?.perbantuan).toBe(0);
    expect(agg?.pengurangan).toBe(1);
    expect(agg?.jamPengurangan).toBe(4);
  });

  it('memakai divisi asal bila divisi tujuan pengurangan kosong', () => {
    const row = penguranganRow({ divisiTujuan: '' });
    const agg = aggForRow([row], new Set([divKey('GUDANG')]));

    expect(agg?.pengurangan).toBe(1);
    expect(penguranganJam(row)).toBe(4);
  });

  it('tidak menghitung pengurangan di divisi lain', () => {
    const agg = aggForRow([penguranganRow()], new Set([divKey('MARKETPLACE')]));
    expect(agg).toBeNull();
  });

  it('perbantuan menambah divisi tujuan dan mengurangi divisi asal', () => {
    const target = aggForRow(
      [perbantuanRow()],
      new Set([divKey('MARKETPLACE')]),
    );
    expect(target?.perbantuan).toBe(1);
    expect(target?.jamPerbantuan).toBe(8);
    expect(target?.pengurangan).toBe(0);

    const origin = aggForRow(
      [perbantuanRow()],
      new Set([divKey('CONSUMABLE')]),
    );
    expect(origin?.perbantuan).toBe(0);
    expect(origin?.pengurangan).toBe(1);
    expect(origin?.jamPengurangan).toBe(8);
  });

  it('mencocokkan nama divisi yang beda spasi/tanda baca', () => {
    const agg = aggForRow(
      [
        penguranganRow({
          divisi: 'Market Place',
          divisiTujuan: 'Market Place',
        }),
      ],
      new Set([divKey('MARKETPLACE')]),
    );
    expect(agg?.pengurangan).toBe(1);
  });

  it('mengurangi jam & orang pada baris laporan', () => {
    const agg = aggForRow([penguranganRow()], new Set([divKey('GUDANG')]));
    const patch = recalcLaporan({ totalStaff: 2, jamLembur: 0 }, agg);

    expect(patch.pengurangan).toBe('1');
    expect(patch.jamPengurangan).toBe('4');
    expect(patch.totalOrang).toBe('1'); // 2 staff - 1 pengurangan
    expect(patch.totalJamKerja).toBe('12'); // 2 x 8 jam - 4 jam
    expect(patch.autoHitung).toBe('Ya');
  });
});

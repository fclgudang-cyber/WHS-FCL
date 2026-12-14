import { describe, expect, it } from 'vitest';

import { sameDivisi, uniqueDivisions } from '../divisi';

describe('uniqueDivisions', () => {
  it('menggabungkan divisi yang beda huruf besar/kecil', () => {
    expect(
      uniqueDivisions(['Consumable', 'CONSUMABLE', ' consumable ']),
    ).toEqual(['CONSUMABLE']);
  });

  it('memecah divisi gabungan dan mengurutkan hasilnya', () => {
    expect(uniqueDivisions(['Marketplace / Consumable', 'INBOUND'])).toEqual([
      'CONSUMABLE',
      'INBOUND',
      'MARKETPLACE',
    ]);
  });

  it('mengabaikan nilai kosong', () => {
    expect(uniqueDivisions([null, undefined, '', '  ', 'Gudang'])).toEqual([
      'GUDANG',
    ]);
  });
});

describe('sameDivisi', () => {
  it('membandingkan tanpa membedakan huruf besar/kecil dan spasi', () => {
    expect(sameDivisi('Consumable', ' CONSUMABLE ')).toBe(true);
    expect(sameDivisi('Consumable', 'Marketplace')).toBe(false);
  });
});

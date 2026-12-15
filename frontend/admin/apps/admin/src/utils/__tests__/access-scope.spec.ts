import { afterEach, describe, expect, it } from 'vitest';

import { hasFeatureAccess, setPositionAccessActive } from '../access-scope';

afterEach(() => setPositionAccessActive(false));

describe('hasFeatureAccess', () => {
  it('terbuka untuk akun tanpa Position (fallback role, kompatibel)', () => {
    setPositionAccessActive(false);
    expect(hasFeatureAccess([], 'warehouse:dashboard:saldoGudang')).toBe(true);
  });

  it('ketat saat akun dibatasi Position', () => {
    setPositionAccessActive(true);
    expect(
      hasFeatureAccess(
        ['warehouse:dashboard'],
        'warehouse:dashboard:saldoGudang',
      ),
    ).toBe(false);
    expect(
      hasFeatureAccess(
        ['warehouse:dashboard:saldoGudang'],
        'warehouse:dashboard:saldoGudang',
      ),
    ).toBe(true);
  });
});

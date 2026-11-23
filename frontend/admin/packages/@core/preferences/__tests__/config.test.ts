import { describe, expect, it } from 'vitest';

import { defaultPreferences } from '../src/config';

describe('defaultPreferences immutability test', () => {
  // Create a snapshot to ensure the default config object is not modified
  it('should not modify the config object', () => {
    expect(defaultPreferences).toMatchSnapshot();
  });
});

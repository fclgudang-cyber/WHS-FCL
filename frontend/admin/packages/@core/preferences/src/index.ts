import type { Preferences } from './types';

import { preferencesManager } from './preferences';

// Preferences (with a hierarchical structure)
const preferences: Preferences =
  preferencesManager.getPreferences.apply(preferencesManager);

// Update preferences
const updatePreferences =
  preferencesManager.updatePreferences.bind(preferencesManager);

// Reset preferences
const resetPreferences =
  preferencesManager.resetPreferences.bind(preferencesManager);

const clearPreferencesCache =
  preferencesManager.clearCache.bind(preferencesManager);

// Initialize preferences
const initPreferences =
  preferencesManager.initPreferences.bind(preferencesManager);

export {
  clearPreferencesCache,
  initPreferences,
  preferences,
  preferencesManager,
  resetPreferences,
  updatePreferences,
};

export * from './constants';
export type * from './types';
export * from './use-preferences';

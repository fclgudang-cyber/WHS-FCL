import { preferences } from '@vben/preferences';

/**
 * Whether dark mode is enabled
 */
export function isDarkMode() {
  return preferences.theme.mode === 'dark';
}

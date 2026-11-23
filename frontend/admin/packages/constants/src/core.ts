/**
 * @zh_CN Login page URL
 */
export const LOGIN_PATH = '/auth/login';

/**
 * Normalisasi homePath lama agar tidak mengarah ke route /fcl/* yang sudah diganti.
 */
export function normalizeHomePath(path?: string | null): string {
  const value = String(path ?? '').trim();
  if (!value.startsWith('/') || value.startsWith('/fcl/')) {
    return DEFAULT_HOME_PATH;
  }
  return value;
}

/**
 * @zh_CN Default home page URL
 */
export const DEFAULT_HOME_PATH = '/warehouse/dashboard';

/**
 * Language option type
 */
export interface LanguageOption {
  label: string;
  value: 'en-US' | 'id-ID';
}

/**
 * Supported languages
 */
export const SUPPORT_LANGUAGES: LanguageOption[] = [
  {
    label: 'English',
    value: 'en-US',
  },
  {
    label: 'Indonesia',
    value: 'id-ID',
  },
];

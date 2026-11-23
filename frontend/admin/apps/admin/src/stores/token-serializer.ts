/**
 * AUD9-M5: Construct and inject the encrypted token serializer for the access store.
 *
 * Before persisting, the accessToken/refreshToken fields are encrypted with AES-CBC (the key reuses VITE_AES_KEY,
 * the same source as password encryption), and decrypted after reading. Other fields (accessCodes/expireTime) remain in plaintext.
 * If decryption fails, set null to force a re-login.
 *
 * This module runs in the admin app (which declares the crypto-js dependency) and is injected via
 * setTokenSerializer exposed by @vben/stores, so the @vben/stores shared package does not need to depend directly on any crypto library.
 */
import CryptoJS from 'crypto-js';

import { setTokenSerializer, type TokenSerializer } from '@vben/stores';

const AES_KEY = import.meta.env.VITE_AES_KEY ?? '';

function encField(plain: string): string {
  return CryptoJS.AES.encrypt(plain, CryptoJS.enc.Utf8.parse(AES_KEY), {
    iv: CryptoJS.enc.Utf8.parse(AES_KEY),
    mode: CryptoJS.mode.CBC,
    padding: CryptoJS.pad.Pkcs7,
  }).toString();
}

function decField(cipher: string): string {
  return CryptoJS.AES.decrypt(cipher, CryptoJS.enc.Utf8.parse(AES_KEY), {
    iv: CryptoJS.enc.Utf8.parse(AES_KEY),
    mode: CryptoJS.mode.CBC,
    padding: CryptoJS.pad.Pkcs7,
  }).toString(CryptoJS.enc.Utf8);
}

/**
 * Inject the encrypted serializer. Must be called before the access store is first instantiated.
 * If there is no AES key, skip injection (keep the default plaintext serializer).
 */
export function setupTokenSerializer(): void {
  if (!AES_KEY) return;
  const serializer: TokenSerializer = {
    serialize(data: any): string {
      const clone = JSON.parse(JSON.stringify(data));
      if (typeof clone?.accessToken === 'string' && clone.accessToken) {
        clone.accessToken = encField(clone.accessToken);
      }
      if (typeof clone?.refreshToken === 'string' && clone.refreshToken) {
        clone.refreshToken = encField(clone.refreshToken);
      }
      return JSON.stringify(clone);
    },
    deserialize(data: string): any {
      const parsed = JSON.parse(data);
      if (typeof parsed?.accessToken === 'string' && parsed.accessToken) {
        try {
          parsed.accessToken = decField(parsed.accessToken);
        } catch {
          parsed.accessToken = null;
        }
      }
      if (typeof parsed?.refreshToken === 'string' && parsed.refreshToken) {
        try {
          parsed.refreshToken = decField(parsed.refreshToken);
        } catch {
          parsed.refreshToken = null;
        }
      }
      return parsed;
    },
  };
  setTokenSerializer(serializer);
}

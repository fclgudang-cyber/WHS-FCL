import type { MenuRecordRaw } from '@vben-core/typings';
import type { RouteRecordRaw } from 'vue-router';

import { acceptHMRUpdate, defineStore } from 'pinia';

/**
 * Token persistence serializer interface.
 *
 * AUD9-M5: Encrypt the token field when persisting the access store, so the value written to localStorage is ciphertext rather than plaintext.
 * Since @vben/stores is a shared package with no dependency on any crypto library, the encryption/decryption implementation is injected by each app at startup
 * via {@link setTokenSerializer} (e.g., the admin app injects an AES-CBC implementation based on VITE_AES_KEY).
 * Plaintext JSON is used by default; a warning is logged only in development to flag a missing injection.
 */
export interface TokenSerializer {
  serialize: (data: any) => string;
  deserialize: (data: string) => any;
}

const plainSerializer: TokenSerializer = {
  serialize: (data) => JSON.stringify(data),
  deserialize: (data) => JSON.parse(data),
};

let tokenSerializer: TokenSerializer = plainSerializer;

/**
 * Inject the token persistence serializer.
 * It must be called before the access store is first instantiated (useAccessStore()),
 * otherwise the first hydration still uses the plaintext default serializer.
 */
export function setTokenSerializer(s: TokenSerializer): void {
  tokenSerializer = s;
}

/**
 * @zh_CN Access token type
 */
type AccessToken = null | string;

/**
 * @zh_CN Access permission state definitions
 */
interface AccessState {
  /**
   * Permission codes
   */
  accessCodes: string[];
  /**
   * List of accessible menus
   */
  accessMenus: MenuRecordRaw[];
  /**
   * List of accessible routes
   */
  accessRoutes: RouteRecordRaw[];
  /**
   * Login accessToken
   */
  accessToken: AccessToken;
  /**
   * accessToken expiration timestamp
   */
  accessTokenExpireTime?: number;
  /**
   * Whether permissions have been checked
   */
  isAccessChecked: boolean;
  /**
   * Whether the login has expired
   */
  loginExpired: boolean;

  /**
   * Login accessToken
   */
  refreshToken: AccessToken;

  /**
   * refreshToken expiration timestamp
   */
  refreshTokenExpireTime?: number;
}

/**
 * @zh_CN Access permission state management
 */
export const useAccessStore = defineStore('core-access', {
  actions: {
    $reset() {
      this.accessToken = null;
      this.refreshToken = null;
      this.accessCodes = [];
      this.accessMenus = [];
      this.accessRoutes = [];
      this.isAccessChecked = false;
      this.loginExpired = false;
      this.accessTokenExpireTime = undefined;
      this.refreshTokenExpireTime = undefined;
    },
    /**
     * @zh_CN Check whether accessToken has expired
     */
    checkAccessTokenExpired(): boolean {
      if (!this.accessTokenExpireTime) {
        return true;
      }
      const now = Date.now();
      return now >= this.accessTokenExpireTime;
    },
    /**
     * @zh_CN Check whether refreshToken has expired
     */
    checkRefreshTokenExpired(): boolean {
      if (!this.refreshTokenExpireTime) {
        return true;
      }
      const now = Date.now();
      return now >= this.refreshTokenExpireTime;
    },
    setAccessCodes(codes: string[]) {
      this.accessCodes = codes;
    },
    setAccessMenus(menus: MenuRecordRaw[]) {
      this.accessMenus = menus;
    },
    setAccessRoutes(routes: RouteRecordRaw[]) {
      this.accessRoutes = routes;
    },
    setAccessToken(token: AccessToken) {
      this.accessToken = token;
    },
    setAccessTokenExpireTime(accessTokenExpireTime: number) {
      this.accessTokenExpireTime = accessTokenExpireTime;
    },
    setIsAccessChecked(isAccessChecked: boolean) {
      this.isAccessChecked = isAccessChecked;
    },

    setLoginExpired(loginExpired: boolean) {
      this.loginExpired = loginExpired;
    },

    setRefreshToken(token: AccessToken) {
      this.refreshToken = token;
    },

    setRefreshTokenExpireTime(refreshTokenExpireTime: number) {
      this.refreshTokenExpireTime = refreshTokenExpireTime;
    },
  },
  persist: {
    // Persistence
    pick: [
      'accessToken',
      'refreshToken',
      'accessCodes',
      'refreshTokenExpireTime',
      'accessTokenExpireTime',
    ],
    // AUD9-M5: The encrypt/decrypt serializer injected via setTokenSerializer (looked up at call time),
    // plaintext JSON by default. Each app should inject an encryption implementation at startup.
    serializer: {
      serialize: (data: any) => tokenSerializer.serialize(data),
      deserialize: (data: string) => tokenSerializer.deserialize(data),
    },
  },
  state: (): AccessState => ({
    accessCodes: [],
    accessMenus: [],
    accessRoutes: [],
    accessToken: null,
    accessTokenExpireTime: undefined,
    isAccessChecked: false,
    loginExpired: false,
    refreshToken: null,
    refreshTokenExpireTime: undefined,
  }),
});

// Fix hot reload issues
const hot = import.meta.hot;
if (hot) {
  hot.accept(acceptHMRUpdate(useAccessStore, hot));
}

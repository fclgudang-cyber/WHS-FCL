import type { Recordable, UserInfo } from '@vben/types';

import { ref } from 'vue';

import { LOGIN_PATH, normalizeHomePath } from '@vben/constants';
import { preferences } from '@vben/preferences';
import { resetAllStores, useAccessStore, useUserStore } from '@vben/stores';

import { notification } from 'ant-design-vue';
import CryptoJS from 'crypto-js';
import { defineStore } from 'pinia';

import {
  fetchMyPermissionCode,
  fetchUserProfile,
  loginMutation,
  logoutMutation,
  refreshTokenMutation,
} from '#/api/composables';
import { $t } from '#/locales';
import { queryClient } from '#/plugins/vue-query';
import { router } from '#/router';
import { setCaptchaHeaders } from '#/transport/rest';
import { globalSSEClient } from '#/transport/sse';

type RefreshTokenFunc = () => Promise<string> | string;

const ACCESS_TOKEN_REFRESH_INTERVAL = 90 * 60 * 1000; // 1.5 hours
const REFRESH_TOKEN_REFRESH_INTERVAL = 12 * 60 * 60 * 1000; // 12 hours

let refreshTimer: null | ReturnType<typeof setTimeout> = null;
let refreshCallback: null | RefreshTokenFunc = null;

let isReauthenticating = false;

/**
 * Authentication state management
 */
export const useAuthStore = defineStore('auth', () => {
  const accessStore = useAccessStore();
  const userStore = useUserStore();

  const loginLoading = ref(false);

  /**
   * Encrypt data
   * @param data Data to be encrypted
   * @param key Encryption key
   * @param iv Initialization vector
   */
  function encryptData(data: string, key: string, iv: string): string {
    const keyHex = CryptoJS.enc.Utf8.parse(key);
    const ivHex = CryptoJS.enc.Utf8.parse(iv);
    const encrypted = CryptoJS.AES.encrypt(data, keyHex, {
      iv: ivHex,
      mode: CryptoJS.mode.CBC,
      padding: CryptoJS.pad.Pkcs7,
    });
    return encrypted.toString();
  }

  /**
   * Encrypt the password
   * @param password Plaintext password
   */
  function encryptPassword(password: string): string {
    const key = import.meta.env.VITE_AES_KEY;
    if (!key) {
      throw new Error('VITE_AES_KEY is not set in environment');
    }
    return encryptData(password, key, key);
  }

  /**
   * Handle the login operation asynchronously
   * Asynchronously handle the login process
   * @param params Login form data
   * @param onSuccess
   */
  async function authLogin(
    params: Recordable<any>,
    onSuccess?: () => Promise<void> | void,
  ): Promise<{ userInfo: null | UserInfo } | null> {
    // Asynchronously handle the user login operation and obtain the accessToken
    let userInfo: null | UserInfo = null;
    try {
      loginLoading.value = true;

      // If the form carries a captcha, first set the one-time Header (consumed by transport.unary)
      if (params.captchaId && params.captchaValue) {
        setCaptchaHeaders(params.captchaId, params.captchaValue);
      }

      const resp = await loginMutation.execute({
        username: params.username,
        password: encryptPassword(params.password),
        tenant_code: params.tenant_code,
        grant_type: 'password',
      });

      const accessToken = (resp as any).access_token;
      const refresh_token = (resp as any).refresh_token;
      let expiresAt = (resp as any).expires_in;
      let refreshExpiresAt = (resp as any).refresh_expires_in;

      const expiresAtSec = Number(expiresAt);
      expiresAt =
        !Number.isFinite(expiresAtSec) || expiresAtSec <= 0
          ? Date.now() + ACCESS_TOKEN_REFRESH_INTERVAL
          : Date.now() + Math.floor(expiresAtSec * 1000);

      const refreshExpiresAtSec = Number(refreshExpiresAt);
      refreshExpiresAt =
        !Number.isFinite(refreshExpiresAtSec) || refreshExpiresAtSec <= 0
          ? Date.now() + REFRESH_TOKEN_REFRESH_INTERVAL
          : Date.now() + Math.floor(refreshExpiresAtSec * 1000);

      // If the accessToken was obtained successfully
      if (accessToken) {
        accessStore.setAccessToken(accessToken);
        accessStore.setAccessTokenExpireTime(expiresAt);

        if (refresh_token) {
          accessStore.setRefreshToken(refresh_token);
          accessStore.setRefreshTokenExpireTime(refreshExpiresAt);
          startRefreshTimer();
        }

        // Fetch user information and store it in accessStore
        const [fetchUserInfoResult, fetchAccessCodeResult] = await Promise.all([
          fetchUserInfo(),
          fetchAccessCodes(),
        ]);

        // console.log('fetchUserInfoResult', fetchUserInfoResult);

        userInfo = fetchUserInfoResult;
        if (!userInfo) {
          throw new Error($t('authentication.loginFailedDesc'));
        }

        userStore.setUserInfo(userInfo);
        accessStore.setAccessCodes(fetchAccessCodeResult.codes ?? []);

        if (accessStore.loginExpired) {
          accessStore.setLoginExpired(false);
        } else {
          onSuccess
            ? await onSuccess?.()
            : await router.push(normalizeHomePath(userInfo.homePath));
        }

        if (userInfo?.realname) {
          notification.success({
            description: `${$t('authentication.loginSuccessDesc')}:${userInfo?.realname}`,
            duration: 3,
            message: $t('authentication.loginSuccess'),
          });
        }
      }
    } catch (error) {
      await _doLogout();

      // Handle login errors
      // request() may throw an Error instance or a plain response data object (with a message field)
      const errorMsg =
        error instanceof Error
          ? error.message
          : (error as any)?.message || $t('authentication.loginFailedDesc');

      notification.error({
        message: $t('authentication.loginFailed'),
        description: errorMsg,
      });
      return null;
    } finally {
      loginLoading.value = false;
    }

    return {
      userInfo,
    };
  }

  /**
   * User logout
   * @param redirect Whether to redirect to the login page
   */
  async function logout(redirect: boolean = true) {
    try {
      if (accessStore.accessToken !== null && accessStore.accessToken !== '') {
        await logoutMutation.execute(undefined);
      }
    } catch {
      // Ignore errors
    }

    await _doLogout(redirect);
  }

  /**
   * Perform the logout operation
   * @param redirect Whether to redirect to the login page
   */
  async function _doLogout(redirect: boolean = true) {
    // Stop the scheduled refresh
    _stopRefreshTimer();

    resetAllStores();

    // resetAllStores may restore the token from persistence, so it must be cleared again
    accessStore.setAccessToken(null);
    accessStore.setRefreshToken(null);
    accessStore.setLoginExpired(false);

    // Clear the queryClient cache to prevent query results polluted during logout
    // (e.g. getMe returning null due to 401 being cached by fetchQuery) from hitting stale data on the next login
    queryClient.clear();

    globalSSEClient.close();

    loginLoading.value = false;

    // If the current page is the login page, do nothing
    if (router.currentRoute.value.path === LOGIN_PATH) return;

    // Include the current route address when redirecting to the login page
    await router.replace({
      path: LOGIN_PATH,
      query: redirect
        ? {
            redirect: encodeURIComponent(router.currentRoute.value.fullPath),
          }
        : {},
    });
  }

  /**
   * Refresh the access token
   */
  async function refreshToken(): Promise<string> {
    if (!accessStore.refreshToken) {
      await reauthenticate();
      return '';
    }

    try {
      const resp = await refreshTokenMutation.execute(
        accessStore.refreshToken ?? '',
      );

      const newAccessToken = (resp as any).access_token;
      const newRefreshToken = (resp as any).refresh_token;

      let expiresIn = (resp as any).expires_in;
      let refreshExpiresIn = (resp as any).refresh_expires_in;

      const expiresInSec = Number(expiresIn);
      expiresIn =
        !Number.isFinite(expiresInSec) || expiresInSec <= 0
          ? Date.now() + ACCESS_TOKEN_REFRESH_INTERVAL
          : Date.now() + Math.floor(expiresInSec * 1000);

      const refreshExpiresInSec = Number(refreshExpiresIn);
      refreshExpiresIn =
        !Number.isFinite(refreshExpiresInSec) || refreshExpiresInSec <= 0
          ? Date.now() + REFRESH_TOKEN_REFRESH_INTERVAL
          : Date.now() + Math.floor(refreshExpiresInSec * 1000);

      accessStore.setAccessTokenExpireTime(expiresIn);
      accessStore.setRefreshTokenExpireTime(refreshExpiresIn);

      accessStore.setAccessToken(newAccessToken ?? null);
      accessStore.setRefreshToken(newRefreshToken ?? null);

      // After the token is refreshed successfully, reconnect SSE with the new token
      _reconnectSSEServer();

      return newAccessToken ?? '';
    } catch (error) {
      console.error('failed to refresh access token', error);
      await reauthenticate();
      return '';
    }
  }

  /**
   * Re-authenticate
   */
  async function reauthenticate(): Promise<void> {
    if (isReauthenticating) {
      return;
    }
    isReauthenticating = true;

    try {
      console.warn('Access token or refresh token is invalid or expired.');

      // Stop the scheduled refresh and clear the callback to prevent further refresh requests
      _stopRefreshTimer();

      // First record whether the access check was completed on entry, to decide the subsequent modal/logout strategy.
      // It must be read before setIsAccessChecked(false), otherwise the condition is always false,
      // making the modal-mode branch dead code and causing all expired sessions to go through _doLogout.
      const wasAccessChecked = accessStore.isAccessChecked;

      accessStore.setAccessToken(null);
      accessStore.setRefreshToken(null);
      accessStore.setIsAccessChecked(false);
      accessStore.setAccessCodes([]);

      if (preferences.app.loginExpiredMode === 'modal' && wasAccessChecked) {
        accessStore.setLoginExpired(true);
      } else {
        // In non-modal mode, clean up directly and redirect to the login page
        // Note: do not call logout(), because logout() calls the backend logout API,
        // but the token is already expired, so the backend returns 401 and triggers another interceptor loop
        await _doLogout();
      }
    } finally {
      isReauthenticating = false;
    }
  }

  /**
   * Fetch user information
   */
  async function fetchUserInfo() {
    try {
      return (await fetchUserProfile()) as unknown as UserInfo;
    } catch (error) {
      console.error('fetchUserInfo failed:', error);
      await _doLogout();
      return null;
    }
  }

  /**
   * Get user permission codes
   */
  async function fetchAccessCodes() {
    return await fetchMyPermissionCode();
  }

  /**
   * Start the scheduled refresh
   * @param cb Refresh callback function
   */
  function _startRefreshTimer(cb?: RefreshTokenFunc): void {
    _stopRefreshTimer();

    if (cb) refreshCallback = cb;
    if (!refreshCallback) return;

    const SAFETY_BUFFER_MS = 5 * 60 * 1000; // Start refreshing 5 minutes before the access token expires
    const MIN_INTERVAL_MS = 3 * 1000; // Minimum 3s (avoid an immediate retry storm)
    const MAX_INTERVAL_MS = ACCESS_TOKEN_REFRESH_INTERVAL; // Upper limit

    const computeNextInterval = (): number => {
      const now = Date.now();

      const accessExpire = accessStore.accessTokenExpireTime ?? 0;
      const refreshExpire = accessStore.refreshTokenExpireTime ?? 0;

      // If the refresh token has expired or is about to expire, prefer reauthenticate (handle it as soon as possible)
      const refreshRemaining = refreshExpire - now;
      if (refreshExpire && refreshRemaining <= SAFETY_BUFFER_MS) {
        // Let schedule trigger a short delay to handle reauthenticate (or reauthenticate directly)
        return MIN_INTERVAL_MS;
      }

      // Calculate the next refresh based on the access token
      const accessRemaining = accessExpire - now;
      if (!accessExpire || accessRemaining <= 0) {
        // access token expired or missing -> re-authenticate immediately
        return MIN_INTERVAL_MS;
      }

      // If the access token is within the safety buffer (<= SAFETY_BUFFER_MS), refresh as soon as possible
      if (accessRemaining <= SAFETY_BUFFER_MS) {
        return MIN_INTERVAL_MS;
      }

      // Otherwise, choose to trigger at a fraction of the remaining time (e.g. 80% of the remaining time after subtracting the buffer)
      return Math.floor(
        Math.max(
          MIN_INTERVAL_MS,
          Math.min(MAX_INTERVAL_MS, (accessRemaining - SAFETY_BUFFER_MS) * 0.8),
        ),
      );
    };

    const schedule = async () => {
      try {
        // Do two more checks before each trigger:
        // 1) Is there still a refresh token (if not, reauthenticate)
        // 2) If the refresh token is about to expire, reauthenticate directly
        const now = Date.now();
        const refreshExpire = accessStore.refreshTokenExpireTime ?? 0;
        if (!accessStore.refreshToken) {
          await reauthenticate();
          return;
        }
        if (refreshExpire && refreshExpire - now <= SAFETY_BUFFER_MS) {
          // refresh token within the buffer period or expired -> handle by re-authenticating
          await reauthenticate();
          return;
        }

        // Try to refresh the access token
        await refreshCallback?.();
      } catch (error) {
        console.error('scheduled refreshToken refresh failed', error);
        // After a refresh failure, reauthenticate() is usually called inside refreshToken()
      } finally {
        if (refreshCallback) {
          const next = computeNextInterval();
          refreshTimer = globalThis.setTimeout(schedule, next);
        }
      }
    };

    // First schedule (based on the current access token expiration time)
    refreshTimer = globalThis.setTimeout(schedule, computeNextInterval());
  }

  /**
   * Stop the timer
   */
  function _stopRefreshTimer(): void {
    if (refreshTimer !== null) {
      globalThis.clearTimeout(refreshTimer);
      refreshTimer = null;
      // Clear the callback to prevent accidental triggers later
      refreshCallback = null;
    }
  }

  function startRefreshTimer() {
    _startRefreshTimer(refreshToken);
  }

  async function getUserPermissionCodes() {
    let userPermissionCodes: string[] = [];

    if (userStore.userInfo === null || accessStore.accessCodes === null) {
      const [fetchUserInfoResult, fetchAccessCodeResult] = await Promise.all([
        fetchUserInfo(),
        fetchAccessCodes(),
      ]);
      if (fetchUserInfoResult === null || fetchAccessCodeResult === null) {
        console.warn(
          'setupAccessGuard failed fetch user info:',
          fetchUserInfoResult,
        );
        return false;
      }
      userStore.setUserInfo(fetchUserInfoResult);

      const roles = fetchUserInfoResult
        ? (fetchUserInfoResult.roles ?? [])
        : [];
      const codes = fetchAccessCodeResult
        ? (fetchAccessCodeResult.codes ?? [])
        : [];
      userPermissionCodes = [...roles, ...codes];
      accessStore.setAccessCodes(userPermissionCodes);
    } else {
      userPermissionCodes = [
        ...(userStore.userInfo.roles || []),
        ...accessStore.accessCodes,
      ];
    }

    // Kompatibilitas: database lama belum punya sys:platform_admin / sys:tenant_manager.
    // Akun dengan permission warehouse:* tetap dianggap bisa mengakses modul utama.
    if (userPermissionCodes.some((code) => String(code).startsWith('warehouse:'))) {
      for (const code of ['sys:platform_admin', 'sys:tenant_manager']) {
        if (!userPermissionCodes.includes(code)) userPermissionCodes.push(code);
      }
    }

    startRefreshTimer();

    _connectSSEServer();

    return userPermissionCodes;
  }

  /**
   * Connect to the SSE server
   * Inject the accessToken into the request header instead of passing it via URL query parameters
   */
  function _connectSSEServer() {
    const targetSseUrl = `${import.meta.env.VITE_GLOB_SSE_URL}?stream=${encodeURIComponent(accessStore.accessToken ?? '')}`;

    const token = accessStore.accessToken ?? '';
    globalSSEClient.setHeaders({ Authorization: `Bearer ${token}` });
    globalSSEClient.connect(targetSseUrl);
  }

  /**
   * Reconnect SSE with the new token (close the old connection → update credentials → reconnect)
   * Applies to scenarios where the credentials carried by the SSE connection have expired after a token refresh
   */
  function _reconnectSSEServer(): void {
    const accessStore = useAccessStore();

    const token = accessStore.accessToken ?? '';
    const targetSseUrl = `${import.meta.env.VITE_GLOB_SSE_URL}?stream=${encodeURIComponent(token)}`;

    globalSSEClient.setHeaders({ Authorization: `Bearer ${token}` });
    globalSSEClient.reconnect(targetSseUrl);
  }

  function $reset() {
    loginLoading.value = false;
    _stopRefreshTimer();
  }

  return {
    $reset,
    authLogin,
    fetchUserInfo,
    fetchAccessCodes,
    loginLoading,
    logout,
    refreshToken,
    reauthenticate,
    startRefreshTimer,
    getUserPermissionCodes,
  };
});

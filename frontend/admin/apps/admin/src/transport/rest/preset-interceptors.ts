import type { RequestClient } from './request-client';
import type { MakeErrorMessageFn, ResponseInterceptorConfig } from './types';

import axios from 'axios';

import { getDefaultErrorMsg } from './utils';

/**
 * Authentication response interceptor: handles 401 errors, supports automatic token refresh and re-authentication
 * @param client Request client instance
 * @param doReAuthenticate Re-authentication function, returns Promise<void>
 * @param doRefreshToken Token refresh function, returns Promise<string>, with the new token on success
 * @param enableRefreshToken Whether token refresh is enabled
 * @param formatToken Function that formats the token, accepting a raw token string and returning the formatted token string (e.g. adding a "Bearer " prefix); if null is returned, the Authorization header is not set
 * @returns Response interceptor configuration object
 */
export const authenticateResponseInterceptor = ({
  client,
  doReAuthenticate,
  doRefreshToken,
  enableRefreshToken,
  formatToken,
}: {
  client: RequestClient;
  doReAuthenticate: () => Promise<void>;
  doRefreshToken: () => Promise<string>;
  enableRefreshToken: boolean;
  formatToken: (token: string) => null | string;
}): ResponseInterceptorConfig => {
  return {
    rejected: async (error) => {
      const { config, response } = error;

      // Determine whether it is a 401 authentication error: HTTP 401 or business-layer code=401
      const isHttp401 = response?.status === 401;
      const isBiz401 =
        response?.status >= 200 &&
        response?.status < 400 &&
        response?.data?.code === 401;

      // Not 401 -> throw directly and let the error interceptor handle it
      if (!isHttp401 && !isBiz401) {
        throw error;
      }

      // The token refresh request itself returned 401 -> refresh_token is invalid, re-authenticate directly
      // Avoid deadlock by queueing the refresh request (the queue waits for refresh to finish, but refresh itself is in the queue)
      const isRefreshTokenRequest =
        config.url?.includes('/refresh-token') ||
        config.url?.includes('/refresh_token');

      // The login request returned 401 -> wrong password or invalid credentials, a business error
      // Throw directly without triggering token refresh / re-authentication logic,
      // letting the error pass normally to the caller (authLogin's catch) for handling
      const isLoginRequest =
        config.url?.includes('/login') && !isRefreshTokenRequest;

      if (isLoginRequest) {
        throw error;
      }

      // Check whether the refreshToken feature is enabled
      // If it is not enabled or this is already a retry request, go directly to re-login
      if (
        !enableRefreshToken ||
        config.__isRetryRequest ||
        isRefreshTokenRequest
      ) {
        await doReAuthenticate();
        // Mark the error as already handled by the authentication interceptor

        throw Object.assign(error, {
          __handledByAuthInterceptor: true,
        });
      }

      // If a token refresh is in progress, queue the request and wait for the refresh to complete
      if (client.isRefreshing) {
        return new Promise((resolve) => {
          client.refreshTokenQueue.push((newToken: string) => {
            config.headers.Authorization = formatToken(newToken);
            resolve(client.request(config.url, { ...config }));
          });
        });
      }

      // Mark the start of the token refresh
      client.isRefreshing = true;
      // Mark the current request as a retry to avoid an infinite loop
      config.__isRetryRequest = true;

      try {
        const newToken = await doRefreshToken();

        // doRefreshToken returning an empty string means the refresh failed (refreshToken caught the error internally),
        // reauthenticate has already been executed, so the original request should not be retried with an empty token
        if (!newToken) {
          throw new Error('Refresh token returned empty');
        }

        // Process the queued requests
        client.refreshTokenQueue.forEach((callback) => callback(newToken));
        // Clear the queue
        client.refreshTokenQueue = [];

        return client.request(error.config.url, { ...error.config });
      } catch (refreshError) {
        // If the token refresh fails, handle the error (e.g. force logout or redirect to the login page)
        client.refreshTokenQueue.forEach((callback) => callback(''));
        client.refreshTokenQueue = [];

        console.error('Refresh token failed:', refreshError);

        await doReAuthenticate();

        // Mark the error as already handled by the authentication interceptor and do not continue throwing it, to avoid triggering the error message interceptor
        const handledError = Object.assign(
          new Error('Authentication required'),
          {
            __handledByAuthInterceptor: true,
          },
        );
        throw handledError;
      } finally {
        client.isRefreshing = false;
      }
    },
  };
};

/**
 * Error message interceptor: extract the error text and invoke the callback
 * @param makeErrorMessage Error message callback function
 * @param getErrorMsg Function to get the error message, defaults to getDefaultErrorMsg
 * @returns Response interceptor configuration object
 */
export const errorMessageResponseInterceptor = (
  makeErrorMessage?: MakeErrorMessageFn,
  getErrorMsg: (error: unknown) => string = getDefaultErrorMsg,
): ResponseInterceptorConfig => {
  return {
    rejected: (error: unknown) => {
      // Do not handle cancelled requests
      if (axios.isCancel(error)) {
        return Promise.reject(error);
      }

      // Errors already handled by the authentication interceptor are not shown in a popup
      if (
        error &&
        typeof error === 'object' &&
        '__handledByAuthInterceptor' in error
      ) {
        return Promise.reject(error);
      }

      // Get the error message uniformly and show a popup
      const msg = getErrorMsg(error);
      makeErrorMessage?.(msg, error);

      return Promise.reject(error);
    },
  };
};

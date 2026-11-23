/**
 * This file can be adjusted as needed according to business logic
 */
import type { HttpResponse } from '@vben/request';

import { useAppConfig } from '@vben/hooks';
import { preferences } from '@vben/preferences';
import {
  authenticateResponseInterceptor,
  errorMessageResponseInterceptor,
  RequestClient,
} from '@vben/request';
import { useAccessStore } from '@vben/stores';

import { message } from 'ant-design-vue';

import { useAuthStore } from '#/stores';

const { apiURL } = useAppConfig(import.meta.env, import.meta.env.PROD);

/**
 * Default request ID generator
 */
function defaultIdGenerator(): string {
  try {
    // Prefer the standard API
    const rnd = (globalThis as any)?.crypto?.randomUUID?.();
    if (typeof rnd === 'string' && rnd.length > 0) return rnd;
  } catch {
    // ignore
  }
  // Fallback
  return Math.random().toString(36).slice(2) + Date.now().toString(36);
}

function createRequestClient(baseURL: string) {
  const client = new RequestClient({
    baseURL,
  });

  /**
   * Re-authentication logic
   */
  async function doReAuthenticate() {
    const authStore = useAuthStore();
    await authStore.reauthenticate();
  }

  /**
   * Token refresh logic
   */
  async function doRefreshToken() {
    const authStore = useAuthStore();
    return await authStore.refreshToken();
  }

  /**
   * Format the token
   * @param token
   */
  function formatToken(token: null | string) {
    return token ? `Bearer ${token}` : null;
  }

  // Request header handling
  client.addRequestInterceptor({
    fulfilled: async (config) => {
      const accessStore = useAccessStore();

      const requestId = config.headers['X-Request-ID'] || defaultIdGenerator();
      (config as any)._requestId = requestId;

      config.headers.Authorization = formatToken(accessStore.accessToken);
      config.headers['Accept-Language'] = preferences.app.locale;
      config.headers['X-Request-ID'] = requestId;
      config.headers['X-Requested-With'] = 'XMLHttpRequest';
      return config;
    },
  });

  // Response data destructuring
  client.addResponseInterceptor({
    fulfilled: (response) => {
      const { data: responseData, status } = response;

      // TODO Customize according to Kratos

      if (status >= 200 && status < 400) {
        return responseData;
      }

      const { code } = responseData as HttpResponse;
      if (code !== null) {
        throw Object.assign({}, responseData, { responseData });
      }

      console.error('parse HttpResponse failed!', response);
      throw Object.assign({}, response, { response });
    },
  });

  // Handling of token expiry
  client.addResponseInterceptor(
    authenticateResponseInterceptor({
      client,
      doReAuthenticate,
      doRefreshToken,
      enableRefreshToken: preferences.app.enableRefreshToken,
      formatToken,
    }),
  );

  // Generic error handling; if the error handling logic above is not entered, it will come here
  client.addResponseInterceptor(
    errorMessageResponseInterceptor(async (msg: string, error) => {
      // This can be customized for your business: you can use the information in error for custom handling, showing different messages based on different codes instead of directly using message.error to show msg
      // The current mock API returns the error field as error or message
      const responseData = error?.response?.data ?? {};
      const errorMessage = responseData?.error ?? responseData?.message ?? '';
      // If there is no error message, a message is shown based on the status code
      await message.error(errorMessage || msg);
    }),
  );

  return client;
}

export const requestClient = createRequestClient(apiURL);

export const baseRequestClient = new RequestClient({ baseURL: apiURL });

type Request = {
  body: null | string;
  method: string;
  path: string;
};

export type Paging = { page?: number; pageSize?: number } | undefined;

/**
 * Generic request handler
 */
export function requestClientRequestHandler({ path, method, body }: Request) {
  return requestClient.request(path, {
    method,
    data: body,
  } as any);
}

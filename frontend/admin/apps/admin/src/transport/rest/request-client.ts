import type {
  AxiosInstance,
  AxiosRequestConfig,
  AxiosResponse,
  CreateAxiosDefaults,
} from 'axios';

import type {
  RequestClientCallbacks,
  RequestClientOptions,
  RequestContentType,
} from './types';

import axios from 'axios';
import { defu as merge } from 'defu';

import { FileDownloader } from './modules/downloader';
import { InterceptorManager } from './modules/interceptor';
import { FileUploader } from './modules/uploader';
import {
  authenticateResponseInterceptor,
  errorMessageResponseInterceptor,
} from './preset-interceptors';
import { bindMethods, defaultIdGenerator, getDefaultErrorMsg } from './utils';

class RequestClient {
  // ==========================
  // Static singleton management
  // ==========================
  private static _instance: null | RequestClient = null; // eslint-disable-line no-use-before-define

  private readonly instance: AxiosInstance;
  public addRequestInterceptor: InterceptorManager['addRequestInterceptor'];

  public addResponseInterceptor: InterceptorManager['addResponseInterceptor'];
  public download: FileDownloader['download'];
  // Whether the token is being refreshed
  public isRefreshing = false;
  // Token refresh queue
  public refreshTokenQueue: ((token: string) => void)[] = [];

  public upload: FileUploader['upload'];

  /**
   * Constructor: create the Axios instance and register interceptors
   * @param options - Axios request configuration
   * @param callbacks - Business callback interface (token, authentication, error handling), injected by the application layer
   */
  constructor(
    options: RequestClientOptions = {},
    callbacks?: RequestClientCallbacks,
  ) {
    // Merge the default configuration with the passed-in configuration
    const defaultConfig: CreateAxiosDefaults<RequestContentType> = {
      headers: {
        'Content-Type': 'application/json;charset=utf-8' as RequestContentType,
      },
      // timeout: 10_000,
    };
    const { ...axiosConfig } = options;
    const requestConfig = merge(axiosConfig, defaultConfig);
    this.instance = axios.create(requestConfig);

    bindMethods(this);

    // Instantiate the interceptor manager
    const interceptorManager = new InterceptorManager(this.instance);
    this.addRequestInterceptor =
      interceptorManager.addRequestInterceptor.bind(interceptorManager);
    this.addResponseInterceptor =
      interceptorManager.addResponseInterceptor.bind(interceptorManager);

    // Instantiate the file uploader
    const fileUploader = new FileUploader(this);
    this.upload = fileUploader.upload.bind(fileUploader);
    // Instantiate the file downloader
    const fileDownloader = new FileDownloader(this);
    this.download = fileDownloader.download.bind(fileDownloader);

    // ==========================
    // Register built-in interceptors
    // ==========================
    if (callbacks) {
      this.setupInterceptors(callbacks);
    }
  }

  /**
   * Get the global singleton
   */
  static getInstance(): RequestClient {
    if (!RequestClient._instance) {
      throw new Error(
        'RequestClient not initialized. Call RequestClient.init() during bootstrap.',
      );
    }
    return RequestClient._instance;
  }

  /**
   * Initialize the global singleton (called once during bootstrap)
   */
  static init(baseURL: string, callbacks: RequestClientCallbacks) {
    RequestClient._instance = new RequestClient({ baseURL }, callbacks);
  }

  /**
   * Format the token
   */
  private formatToken(token: null | string) {
    return token ? `Bearer ${token}` : null;
  }

  /**
   * Register all built-in interceptors
   */
  private setupInterceptors(callbacks: RequestClientCallbacks) {
    this.useTokenInterceptor(callbacks);
    this.useRequestIdInterceptor();
    this.useLocaleInterceptor(callbacks);
    this.useResponseDataInterceptor();
    this.useAuthInterceptor(callbacks);
    this.useErrorMessageInterceptor(callbacks);
  }

  /**
   * 401 authentication interceptor: automatically refresh the Token or redirect to the login page
   */
  private useAuthInterceptor(callbacks: RequestClientCallbacks) {
    this.addResponseInterceptor(
      authenticateResponseInterceptor({
        client: this,
        doReAuthenticate: async () => {
          console.warn('Token expired, redirecting to login...');
          if (callbacks.onReAuthenticate) {
            await callbacks.onReAuthenticate();
          } else {
            console.error(
              'onReAuthenticate callback not set. Call RequestClient.init() during bootstrap.',
            );
          }
        },
        doRefreshToken: async () => {
          if (callbacks.refreshToken) {
            return await callbacks.refreshToken();
          }
          return '';
        },
        enableRefreshToken: true,
        formatToken: this.formatToken.bind(this),
      }),
    );
  }

  /**
   * Unified error message interceptor: extract the error text and invoke the callback
   */
  private useErrorMessageInterceptor(callbacks: RequestClientCallbacks) {
    this.addResponseInterceptor(
      errorMessageResponseInterceptor((msg: string) => {
        callbacks.onError?.(msg);
      }, callbacks.getErrorMsg ?? getDefaultErrorMsg),
    );
  }

  /**
   * Request interceptor: inject Accept-Language
   */
  private useLocaleInterceptor(callbacks: RequestClientCallbacks) {
    this.addRequestInterceptor({
      fulfilled: (config) => {
        if (callbacks.getLocale) {
          config.headers['Accept-Language'] = callbacks.getLocale();
        }
        return config as never;
      },
    });
  }

  /**
   * Request interceptor: inject X-Request-ID and the XMLHttpRequest marker
   */
  private useRequestIdInterceptor() {
    this.addRequestInterceptor({
      fulfilled: (config) => {
        const requestId =
          config.headers['X-Request-ID'] || defaultIdGenerator();
        (config as any)._requestId = requestId;
        config.headers['X-Request-ID'] = requestId;
        config.headers['X-Requested-With'] = 'XMLHttpRequest';
        return config as never;
      },
    });
  }

  /**
   * Response interceptor: destructure the response data (return only the data part)
   */
  private useResponseDataInterceptor() {
    this.addResponseInterceptor({
      fulfilled: (response) => {
        const { data: responseData, status } = response;

        if (status >= 200 && status < 400) {
          // When the business-layer code=401, construct an error and throw it for the authentication interceptor to handle
          if (
            responseData &&
            typeof responseData === 'object' &&
            'code' in responseData &&
            (responseData as any).code === 401
          ) {
            const error: any = new Error(
              (responseData as any).message || 'Unauthorized',
            );
            error.response = response;
            error.config = response.config;
            return Promise.reject(error);
          }

          return responseData;
        }

        throw Object.assign({}, responseData, { response });
      },
    });
  }

  /**
   * Request interceptor: inject the Authorization Token
   */
  private useTokenInterceptor(callbacks: RequestClientCallbacks) {
    this.addRequestInterceptor({
      fulfilled: (config) => {
        if (callbacks.getToken) {
          const token = callbacks.getToken();
          config.headers.Authorization = this.formatToken(token);
        }
        return config as never;
      },
    });
  }

  /**
   * DELETE request method
   */
  public delete<T = never>(
    url: string,
    config?: AxiosRequestConfig,
  ): Promise<T> {
    return this.request<T>(url, { ...config, method: 'DELETE' });
  }

  /**
   * GET request method
   */
  public get<T = never>(url: string, config?: AxiosRequestConfig): Promise<T> {
    return this.request<T>(url, { ...config, method: 'GET' });
  }

  /**
   * POST request method
   */
  public post<T = never>(
    url: string,
    data?: never,
    config?: AxiosRequestConfig,
  ): Promise<T> {
    return this.request<T>(url, { ...config, data, method: 'POST' });
  }

  /**
   * PUT request method
   */
  public put<T = never>(
    url: string,
    data?: never,
    config?: AxiosRequestConfig,
  ): Promise<T> {
    return this.request<T>(url, { ...config, data, method: 'PUT' });
  }

  /**
   * Generic request method
   */
  public async request<T>(url: string, config: AxiosRequestConfig): Promise<T> {
    try {
      const response: AxiosResponse<T> = await this.instance({
        url,
        ...config,
      });
      return response as T;
    } catch (error: unknown) {
      // Errors already handled by the authentication interceptor (e.g. token expiry redirect to login)
      // must be thrown as-is, preserving the __handledByAuthInterceptor marker,
      // to avoid the error.response.data conversion below stripping the marker and causing the caller to misjudge
      if (
        error &&
        typeof error === 'object' &&
        '__handledByAuthInterceptor' in error
      ) {
        throw error;
      }
      // @ts-expect-error Ignore type checking
      throw error.response ? error.response.data : error;
    }
  }
}

export { RequestClient };

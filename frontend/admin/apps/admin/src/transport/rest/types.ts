import type {
  AxiosResponse,
  CreateAxiosDefaults,
  InternalAxiosRequestConfig,
} from 'axios';

type RequestResponse<T = any> = AxiosResponse<T>;

type RequestContentType =
  | 'application/json;charset=utf-8'
  | 'application/octet-stream;charset=utf-8'
  | 'application/x-www-form-urlencoded;charset=utf-8'
  | 'multipart/form-data;charset=utf-8';

type RequestClientOptions = CreateAxiosDefaults;

interface RequestInterceptorConfig {
  fulfilled?: (
    config: InternalAxiosRequestConfig,
  ) =>
    | InternalAxiosRequestConfig<any>
    | Promise<InternalAxiosRequestConfig<any>>;
  rejected?: (error: any) => any;
}

interface ResponseInterceptorConfig<T = any> {
  fulfilled?: (
    response: AxiosResponse<T>,
  ) => AxiosResponse | Promise<AxiosResponse>;
  rejected?: (error: any) => any;
}

type MakeErrorMessageFn = (message: string, error: any) => void;

interface HttpResponse {
  code: number;
  reason: string;
  message: string;
  metadata: object;
}

/**
 * Request client callback interface
 * Concrete implementations are injected by the application layer (bootstrap); the infrastructure layer is unaware of business logic
 */
interface RequestClientCallbacks {
  /** Get the current access token */
  getToken: () => null | string;
  /** Get the current locale identifier (e.g. zh-CN, en-US) */
  getLocale?: () => string;
  /** Refresh the token and return the new access token */
  refreshToken: () => Promise<string>;
  /** Handling when the Token is completely invalid (logout + redirect to login page) */
  onReAuthenticate: (redirect?: boolean) => Promise<void>;
  /** Error message handling (popup, toast, etc.) */
  onError?: (message: string) => void;
  /** Extract a user-friendly error message from the error object (can be integrated with i18n) */
  getErrorMsg?: (error: unknown) => string;
}

export type {
  HttpResponse,
  MakeErrorMessageFn,
  RequestClientCallbacks,
  RequestClientOptions,
  RequestContentType,
  RequestInterceptorConfig,
  RequestResponse,
  ResponseInterceptorConfig,
};

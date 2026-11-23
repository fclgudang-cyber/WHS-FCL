/**
 * ApiClient singleton
 *
 * The generated code provides a unified ApiClient, which sends requests via the ClientTransport interface.
 * Here we adapt the existing requestApi (an axios-based RequestClient) to ClientTransport,
 * preserving all existing logic such as token injection, error interception, and automatic refresh.
 */
import {
  type ClientTransport,
  createApiClient,
} from '#/api/generated/admin/service/v1';
import { consumeCaptchaHeaders, requestApi } from '#/transport/rest';

const transport: ClientTransport = {
  unary(path, method, body, _meta) {
    // Consume the captcha header set by the auth store before login (one-time; cleared after reading)
    const headers = consumeCaptchaHeaders() ?? undefined;
    return requestApi({ body, headers, method, path });
  },
  serverStream(path, _meta) {
    // SSE streams are managed independently by the transport/sse module and should not be called here
    throw new Error(`serverStream not supported via ApiClient: ${path}`);
  },
  byteStream(path, _meta) {
    // google.api.HttpBody streams are not supported via this transport
    throw new Error(`byteStream not supported via ApiClient: ${path}`);
  },
  duplexStream(path, _meta) {
    throw new Error(`duplexStream not supported via ApiClient: ${path}`);
  },
};

export const apiClient = createApiClient(transport);

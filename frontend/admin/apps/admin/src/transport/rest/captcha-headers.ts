/**
 * Temporarily store the captcha Header that needs to be carried with login requests.
 *
 * Backend login validates the captcha via HTTP headers (X-Captcha-Id / X-Captcha-Value),
 * but the generated ApiClient cannot carry per-request headers. A module-level holder
 * is used here as a side channel: it is set by the auth store before calling loginMutation.execute,
 * and cleared as soon as transport.unary consumes it (one-time use).
 */
let pendingCaptchaHeaders: Record<string, string> | null = null;

export function setCaptchaHeaders(id: string, value: string) {
  pendingCaptchaHeaders = {
    'X-Captcha-Id': id,
    'X-Captcha-Value': value,
  };
}

export function consumeCaptchaHeaders(): Record<string, string> | null {
  const headers = pendingCaptchaHeaders;
  pendingCaptchaHeaders = null;
  return headers;
}

import type { HttpResponse } from './types';

/**
 * Create the update mask string
 * @param keys - Array of field key names
 * @returns Comma-separated string
 */
export function makeUpdateMask(keys: string[]): string {
  return [...keys, 'id'].join(',');
}

/**
 * Default request ID generator
 */
export function defaultIdGenerator(): string {
  try {
    // Prefer the standard API
    const rnd = (
      globalThis as unknown as { crypto?: { randomUUID?: () => string } }
    )?.crypto?.randomUUID?.();
    if (typeof rnd === 'string' && rnd.length > 0) return rnd;
  } catch {
    // ignore
  }
  // Fallback
  return Math.random().toString(36).slice(2) + Date.now().toString(36);
}

/**
 * Default error message extraction (does not depend on i18n, pure logic fallback)
 * By priority: reason → message → status code → fallback
 * For i18n translation, inject via RequestClientCallbacks.getErrorMsg
 */
export function getDefaultErrorMsg(error: unknown): string {
  // Network error
  const errStr = String(error ?? '');
  if (errStr.includes('Network Error')) {
    return 'Network Error';
  }

  // Timeout
  if (
    error &&
    typeof error === 'object' &&
    'message' in error &&
    String(error.message).includes('timeout')
  ) {
    return 'Request Timeout';
  }

  // Get the data returned by the backend
  const resData =
    error &&
    typeof error === 'object' &&
    'response' in error &&
    error.response &&
    typeof error.response === 'object' &&
    'data' in error.response
      ? (error.response.data as HttpResponse)
      : undefined;

  if (!resData) {
    return 'Unknown Error';
  }

  const { reason, message, code } = resData;

  // 1. Prefer reason
  if (reason) {
    return reason;
  }

  // 2. Use the backend message
  if (message?.trim()) {
    return message.trim();
  }

  // 3. Use code
  if (code) {
    return `Error ${code}`;
  }

  // 4. Fallback
  return 'Unknown Error';
}

export function bindMethods<T extends object>(instance: T): void {
  const prototype = Object.getPrototypeOf(instance);
  const propertyNames = Object.getOwnPropertyNames(prototype);

  propertyNames.forEach((propertyName) => {
    const descriptor = Object.getOwnPropertyDescriptor(prototype, propertyName);
    const propertyValue = instance[propertyName as keyof T];

    if (
      typeof propertyValue === 'function' &&
      propertyName !== 'constructor' &&
      descriptor &&
      !descriptor.get &&
      !descriptor.set
    ) {
      instance[propertyName as keyof T] = propertyValue.bind(instance);
    }
  });
}

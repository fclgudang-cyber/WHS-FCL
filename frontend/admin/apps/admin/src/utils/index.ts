/**
 * Deep clone a value, supporting objects, arrays, Map, Set, Date, RegExp and other types, and handling circular references.
 * @param value
 */
export function deepClone<T>(value: T): T {
  // Try the native structuredClone, but fall back to a hand-written implementation if it throws
  if (typeof (globalThis as any).structuredClone === 'function') {
    try {
      return (globalThis as any).structuredClone(value);
    } catch {
      // structuredClone cannot clone certain types (e.g. Vue reactive proxies, DOM nodes, window, etc.)
      // Fall back to a hand-written deep copy
    }
  }

  const seen = new WeakMap<any, any>();

  const _clone = (v: any): any => {
    if (v === null || typeof v !== 'object') return v;
    if (v instanceof Date) return new Date(v.getTime());
    if (v instanceof RegExp) return new RegExp(v.source, v.flags);
    if (v instanceof Map) {
      if (seen.has(v)) return seen.get(v);
      const m = new Map();
      seen.set(v, m);
      for (const [k, val] of v) m.set(_clone(k), _clone(val));
      return m;
    }
    if (v instanceof Set) {
      if (seen.has(v)) return seen.get(v);
      const s = new Set();
      seen.set(v, s);
      for (const item of v) s.add(_clone(item));
      return s;
    }
    if (seen.has(v)) return seen.get(v);

    if (Array.isArray(v)) {
      const arr: any[] = [];
      seen.set(v, arr);
      for (let i = 0; i < v.length; i++) arr[i] = _clone(v[i]);
      return arr;
    }

    const obj: any = Object.create(Object.getPrototypeOf(v));
    seen.set(v, obj);
    for (const key of Reflect.ownKeys(v)) {
      obj[key as any] = _clone((v as any)[key as any]);
    }
    return obj;
  };

  return _clone(value);
}

/**
 * Convert an amount in cents to a string in dollars, with two decimal places.
 * @param cents - Amount in cents
 */
export function centToDollar(cents: number): string {
  return (cents / 100).toFixed(2);
}

/**
 * Convert a size in bytes to a string in GB, with two decimal places.
 * @param bytes
 */
export function bytesToGB(bytes: number): string {
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

/**
 * Format a byte count into the closest readable unit (B/KB/MB/GB/TB/PB)
 * @param bytes Byte count
 * @param decimals Number of decimal places to keep, defaults to 2
 * @returns Formatted string (e.g. "2.50 MB", "1.80 GB")
 */
export function formatBytes(bytes: number, decimals: number = 2): string {
  // Handle the special case of 0
  if (bytes === 0) return '0 B';

  // Define the conversion base (1024) and the unit list
  const k = 1024;
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];

  // Calculate the most appropriate unit index
  const i = Math.floor(Math.log(bytes) / Math.log(k));

  // Handle values exceeding the largest unit (PB)
  const unitIndex = Math.min(i, units.length - 1);

  // Calculate the value in the corresponding unit and keep the specified decimal places
  const value = (bytes / k ** unitIndex).toFixed(decimals);

  // Return the formatted string
  return `${value} ${units[unitIndex]}`;
}

/**
 * Extract all valid numbers from an array or object (primitive number type, excluding NaN/Infinity)
 * @returns An array containing only valid numbers
 */
export function filterNumbers(arr: unknown[]): number[] {
  if (!Array.isArray(arr)) {
    throw new TypeError('input must be an Array');
  }

  const is_valid_number = (value: unknown): value is number => {
    return (
      typeof value === 'number' && // Must be a primitive number type
      Object.prototype.toString.call(value) === '[object Number]' && // Exclude number wrapper objects (new Number())
      !Number.isNaN(value) && // Exclude NaN
      Number.isFinite(value) // Exclude Infinity
    );
  };

  return arr.filter((element) => is_valid_number(element));
}

/**
 * URL safety utility (fix for AUD9-M2)
 *
 * Determine whether a URL can be safely used in href/src produced by the editor.
 * Only http(s), protocol-relative (//), and site-internal relative paths/anchors are allowed;
 * dangerous protocols such as javascript:/data:/vbscript:/file: are rejected to prevent stored XSS in rich text.
 */
const SAFE_HREF_REGEXP = /^(?:https?:\/\/|\/\/|[/?#]|[^:/?#]+$)/i;

export function isSafeHref(url: string | null | undefined): boolean {
  if (!url) return false;
  // Explicitly reject dangerous protocols (double safeguard)
  if (/^\s*(javascript|data|vbscript|file):/i.test(url)) return false;
  return SAFE_HREF_REGEXP.test(url);
}

/**
 * Keep only genuine leaf IDs from the permission tree checked set (antd tree checks include half-checked parent nodes,
 * and submitting them directly would create permission items for parent nodes too). Here the leaf set is intersected with checkedKeys.
 */
export function extractLeafIds(checkedKeys: unknown[], treeData: any[]): number[] {
  if (!Array.isArray(checkedKeys) || !Array.isArray(treeData)) return [];
  const leafIds = new Set<number>();
  const collect = (nodes: any[]) => {
    for (const node of nodes) {
      if (node.children && node.children.length > 0) {
        collect(node.children);
      } else if (typeof node.key === 'number' && !isNaN(node.key)) {
        leafIds.add(node.key);
      }
    }
  };
  collect(treeData);
  return checkedKeys
    .filter((v): v is number => typeof v === 'number' && !isNaN(v) && leafIds.has(v))
    .map((v) => Number(v));
}

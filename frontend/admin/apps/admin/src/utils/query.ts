/**
 * Query operator types
 */
export type QueryOperator =
  | 'contains'
  | 'endswith'
  | 'eq'
  | 'exact'
  | 'gt'
  | 'gte'
  | 'icontains'
  | 'iendswith'
  | 'iexact'
  | 'in'
  | 'iregex'
  | 'isnull'
  | 'istartswith'
  | 'lt'
  | 'lte'
  | 'ne'
  | 'nin'
  | 'not'
  | 'not_in'
  | 'not_isnull'
  | 'range'
  | 'regex'
  | 'search'
  | 'startswith';

/**
 * Date/time operator types
 */
export type DateOperator =
  | 'date'
  | 'day'
  | 'iso_week_day'
  | 'iso_year'
  | 'minute'
  | 'month'
  | 'quarter'
  | 'second'
  | 'time'
  | 'week'
  | 'week_day'
  | 'year';

/**
 * Base condition object: keys are "field" or "field__operator", values are of any type
 */
export type BaseQueryCondition = Record<
  string,
  (number | string)[] | boolean | number | string
>;

/**
 * Logical combination node: supports $and/$or nesting
 */
export interface LogicalQueryNode {
  $and?: (BaseQueryCondition | LogicalQueryNode)[];
  $or?: (BaseQueryCondition | LogicalQueryNode)[];
}

/**
 * Complete Query type: compatible with simple arrays / complex nested objects
 *
 * @example Usage example
 * const complexQuery: QueryRule = {
 *   $and: [
 *     { deptId: 1 },
 *     {
 *       $or: [
 *         { entryTime__gte: "2024-01-01" },
 *         { userName__icontains: "Zhang" }
 *       ]
 *     },
 *     { status: "active" }
 *   ]
 * };
 */
export type QueryRule =
  | (BaseQueryCondition | LogicalQueryNode)[]
  | LogicalQueryNode;

/**
 * Determine whether it is a plain object
 * @param v
 */
function isPlainObject(v: any): v is Record<string, any> {
  return Object.prototype.toString.call(v) === '[object Object]';
}

/**
 * Clean the query rule object, removing null, undefined and empty string values
 * @param obj Query rule object
 */
export function cleanQueryRule(obj: any): any {
  if (obj === null || obj === undefined || obj === '') {
    return undefined;
  }

  const t = typeof obj;
  if (t === 'number' || t === 'boolean' || t === 'string') {
    return obj;
  }

  if (Array.isArray(obj)) {
    const arr = obj
      .map((v) => cleanQueryRule(v))
      .filter((v) => v !== undefined);
    return arr.length === 0 ? undefined : arr;
  }

  // Recurse only into plain objects; Date/RegExp/class instances are kept as-is
  if (isPlainObject(obj)) {
    const entries = Object.entries(obj)
      .map(([k, v]) => [k, cleanQueryRule(v)] as [string, any])
      .filter(([_, v]) => v !== undefined);
    const result = Object.fromEntries(entries);
    return Object.keys(result).length === 0 ? undefined : result;
  }

  // Non-plain objects (Date/RegExp/class instances, etc.) are returned directly
  return obj;
}

/**
 * Remove null and undefined values from an object
 * @param obj
 */
export const removeNullUndefined = (obj: any) =>
  Object.fromEntries(
    Object.entries(obj).filter(
      ([_, v]) => v !== null && v !== undefined && v !== '',
    ),
  );

/**
 * Create the JSON filter string for list queries
 * @param formValues Query form values
 * @param needCleanTenant Whether tenant fields need to be cleaned
 */
export function makeQueryString(
  formValues?: null | object,
  needCleanTenant: boolean = false,
): string | undefined {
  if (formValues === null || formValues === undefined) {
    return undefined;
  }

  // Remove empty values
  const cleaned: any = removeNullUndefined(formValues);

  if (cleaned === undefined) return undefined;

  // If it is an array, handle it directly as an array
  if (Array.isArray(cleaned)) {
    return cleaned.length === 0 ? undefined : JSON.stringify(cleaned);
  }

  // Filter out empty objects
  if (Object.keys(cleaned).length === 0) {
    return undefined;
  }

  if (needCleanTenant) {
    // Remove tenant-related fields tenant_id and tenantId
    // eslint-disable-next-line @typescript-eslint/no-unused-vars
    const { tenant_id, tenantId, ...rest } = cleaned as Record<string, any>;

    // Filter out empty objects
    if (Object.keys(rest).length === 0) {
      return undefined;
    }

    return JSON.stringify(rest);
  }

  // By default, return the JSON string of the entire cleaned object
  return JSON.stringify(cleaned);
}

/**
 * Create a filter string conforming to the Google AIP-160 specification for list queries
 * @param filterValues
 */
export function makeFilterString(
  filterValues?: null | object,
): string | undefined {
  if (filterValues === null || filterValues === undefined) {
    return undefined;
  }

  // Remove empty values
  filterValues = removeNullUndefined(filterValues);
}

/**
 * Create the sort string
 * @param orderBy
 */
export function makeOrderBy(orderBy?: null | string[]): string | undefined {
  if (orderBy === undefined || orderBy === null) {
    orderBy = ['-created_at'];
  }
  return JSON.stringify(orderBy) ?? undefined;
}

/**
 * Omit specified keys from an object and return a new object
 * @example Usage example
 * const original = { a: 1, b: 2, c: 3 };
 * const result = omit(original, ['b', 'c']);
 * // result is { a: 1 }
 * @param obj Original object
 * @param keys Key or array of keys to omit
 */
export function omit<T extends Record<string, any>, K extends string>(
  obj: null | T | undefined,
  keys: K | K[],
): Omit<T, K> {
  if (obj === null || typeof obj !== 'object') return obj as any;
  const result = { ...obj } as Record<string, any>;
  const keysArr = Array.isArray(keys) ? keys : [keys];
  for (const key of keysArr) {
    if (Object.prototype.hasOwnProperty.call(result, key)) {
      // eslint-disable-next-line @typescript-eslint/no-dynamic-delete
      delete result[key];
    }
  }
  return result as Omit<T, K>;
}

// Global common pagination query class
export class PaginationQuery {
  fieldMask?: null | string | string[];
  formValues?: null | Record<string, unknown>;
  isTenantUser: boolean = false;
  orderBy?: null | string[];

  paging?: { page?: number; pageSize?: number };

  constructor(data?: Partial<PaginationQuery>) {
    if (data) {
      this.paging = data.paging;
      this.formValues = data.formValues;
      this.fieldMask = data.fieldMask;
      this.orderBy = data.orderBy;
      this.isTenantUser = data?.isTenantUser ?? false;
    }
  }

  /**
   * Create the sort string
   * @param orderBy - Array of sort fields
   * @returns JSON string or undefined
   */
  private static makeOrderBy(orderBy?: null | string[]): string | undefined {
    if (orderBy === undefined) {
      orderBy = ['-created_at'];
    }
    if (orderBy === null) {
      orderBy = ['-created_at'];
    }
    return JSON.stringify(orderBy) ?? undefined;
  }

  /**
   * Create the JSON filter string for list queries
   * @param formValues - Query form values
   * @param needCleanTenant - Whether tenant fields need to be cleaned
   * @returns JSON string or undefined
   */
  private static makeQueryString(
    formValues?: null | Record<string, unknown>,
    needCleanTenant: boolean = false,
  ): string | undefined {
    if (formValues === null || formValues === undefined) {
      return undefined;
    }

    // Remove empty values
    const cleaned = this.removeNullUndefined(formValues);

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
      const { tenant_id, tenantId, ...rest } = cleaned as Record<
        string,
        unknown
      >;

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
   * Remove null and undefined values from an object
   * @param obj - Object to be cleaned
   * @returns The cleaned object
   */
  private static removeNullUndefined<T extends Record<string, unknown>>(
    obj: T,
  ): Partial<T> {
    return Object.fromEntries(
      Object.entries(obj).filter(
        ([_, v]) => v !== null && v !== undefined && v !== '',
      ),
    ) as Partial<T>;
  }

  // Directly generate the pagination_PagingRequest required by the backend
  toRawParams() {
    return {
      page: this.paging?.page,
      pageSize: this.paging?.pageSize,
      noPaging: this.noPaging,
      fieldMask: this.formattedFieldMask,
      orderBy: this.orderByString,
      query: this.queryString,
      sorting: undefined,
      offset: undefined,
      limit: undefined,
      token: undefined,
      filter: undefined,
      filterExpr: undefined,
    };
  }

  // Automatically format fieldMask
  private get formattedFieldMask(): string | undefined {
    if (!this.fieldMask) return undefined;

    // Array → comma-separated
    if (Array.isArray(this.fieldMask)) {
      return this.fieldMask.filter(Boolean).join(',');
    }

    // Return strings directly
    return this.fieldMask.trim() || undefined;
  }

  // Whether to disable pagination
  get noPaging(): boolean {
    return !this.paging?.page && !this.paging?.pageSize;
  }

  // Generate the orderBy string
  get orderByString(): string | undefined {
    return PaginationQuery.makeOrderBy(this.orderBy);
  }

  // Generate the query string
  get queryString(): string | undefined {
    return PaginationQuery.makeQueryString(this.formValues, this.isTenantUser);
  }
}

/**
 * Pagination query result type
 */
export type PaginationResult<T> = {
  items: T[]; // Data items
  total: number; // Total count
};

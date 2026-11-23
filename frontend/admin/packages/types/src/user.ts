import type { BasicUserInfo } from '@vben-core/typings';

/** User information */
interface UserInfo extends BasicUserInfo {
  /**
   * User description
   */
  description: string;

  /**
   * Home page address
   */
  homePath: string;

  /**
   * accessToken
   */
  token: string;

  /**
   * Tenant id
   */
  tenantId: number;
}

export type { UserInfo };

import { computed, ref } from 'vue';

import { acceptHMRUpdate, defineStore } from 'pinia';

interface BasicUserInfo {
  [key: string]: any;

  /**
   * Avatar
   */
  avatar: string;
  /**
   * User id
   */
  id: number;

  /**
   * User nickname
   */
  nickname: string;
  /**
   * User real name
   */
  realname: string;
  /**
   * User roles
   */
  roles?: string[];
  /**
   * Tenant id
   */
  tenantId: number;
  /**
   * Username
   */
  username: string;
}

export type AccessState = {
  userInfo: BasicUserInfo | null;
  userRoles: string[];
};

/**
 * @zh_CN User information
 */
export const useUserStore = defineStore('core-user', () => {
  const userInfo = ref<AccessState['userInfo']>(null);
  const userRoles = ref<AccessState['userRoles']>([]);

  function setUserInfo(info: BasicUserInfo | null) {
    userInfo.value = info;
    setUserRoles(info?.roles ?? []);
  }

  function setUserRoles(roles: string[]) {
    userRoles.value = roles;
  }

  const tenantId = computed(() => userInfo.value?.tenantId ?? null);
  const isLoggedIn = computed(() => userInfo.value !== null);

  /**
   * @zh_CN Determine whether the current user is a tenant user
   */
  function isTenantUser(): boolean {
    return (
      tenantId.value !== null &&
      tenantId.value !== undefined &&
      tenantId.value > 0
    );
  }

  function $reset() {}

  return {
    $reset,
    isLoggedIn,
    isTenantUser,
    setUserInfo,
    setUserRoles,
    tenantId,
    userInfo,
    userRoles,
  };
});

// Fix hot reload issues
const hot = import.meta.hot;
if (hot) {
  hot.accept(acceptHMRUpdate(useUserStore, hot));
}

import { defineStore } from 'pinia';

import {
  fetchListPermissionGroups,
  fetchListPermissions,
  type permissionservicev1_ListPermissionGroupResponse as ListPermissionGroupResponse,
  type permissionservicev1_ListPermissionResponse as ListPermissionResponse,
  PaginationQuery,
} from '#/api';

/**
 * Permission view state interface
 */
interface PermissionViewState {
  loading: boolean; // Loading state
  needReloadGroupList: boolean; // Whether the group list needs to be reloaded
  needReloadPermissionList: boolean; // Whether the permission list needs to be reloaded

  currentGroupId: null | number; // Currently selected group ID
  groupList: ListPermissionGroupResponse; // Permission group list
  permList: ListPermissionResponse; // Permission list
}

/**
 * Permission view state
 */
export const usePermissionViewStore = defineStore('permission-view', {
  state: (): PermissionViewState => ({
    currentGroupId: null,
    loading: false,
    needReloadGroupList: false,
    needReloadPermissionList: false,
    groupList: { items: [], total: 0 },
    permList: { items: [], total: 0 },
  }),

  actions: {
    /**
     * Fetch the group list
     */
    async fetchGroupList(
      currentPage: number,
      pageSize: number,
      formValues: any,
    ) {
      this.loading = true;
      try {
        this.groupList = await fetchListPermissionGroups(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues,
          }),
        );
        return this.groupList;
      } catch (error) {
        console.error('failed to fetch permission groups:', error);
        this.resetGroupList();
      } finally {
        this.loading = false;
      }

      return this.groupList;
    },

    /**
     * Fetch the permission list by group ID
     * @param groupId Group ID
     * @param currentPage
     * @param pageSize
     * @param formValues
     */
    async fetchPermissionList(
      groupId: null | number,
      currentPage: number,
      pageSize: number,
      formValues: any,
    ) {
      if (!groupId) {
        this.resetPermissionList();
        return this.permList;
      }

      this.loading = true;
      try {
        this.permList = await fetchListPermissions(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues: {
              ...formValues,
              group_id: groupId.toString(),
            },
          }),
        );
      } catch (error) {
        console.error(`failed to fetch permissions of group [${groupId}]:`, error);
        this.resetPermissionList();
      } finally {
        this.loading = false;
      }

      return this.permList;
    },

    /**
     * Set the currently selected group ID and refresh the permission list accordingly
     * @param groupId Group ID
     */
    async setCurrentGroupId(groupId: number) {
      this.currentGroupId = groupId; // Update the currently selected group ID
      this.needReloadPermissionList = true;
    },

    resetGroupList() {
      this.groupList = { items: [], total: 0 };
    },

    resetPermissionList() {
      this.permList = { items: [], total: 0 };
    },

    reloadGroupList() {
      this.groupList = { items: [], total: 0 };
      this.permList = { items: [], total: 0 };
      this.currentGroupId = 0;
      this.needReloadGroupList = true;
      this.needReloadPermissionList = true;
    },
  },
});

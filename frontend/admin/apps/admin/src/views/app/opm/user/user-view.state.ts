import { defineStore } from 'pinia';

import {
  fetchListUsers,
  type identityservicev1_ListUserResponse as ListUserResponse,
  PaginationQuery,
} from '#/api';

interface UserViewState {
  loading: boolean;
  userList: ListUserResponse;
}

export const useUserViewStore = defineStore('user-view', {
  state: (): UserViewState => ({
    loading: false,
    userList: { items: [], total: 0 } as unknown as ListUserResponse,
  }),

  actions: {
    async fetchUserList(
      currentPage: number,
      pageSize: number,
      formValues: any,
    ): Promise<ListUserResponse> {
      this.loading = true;
      try {
        this.userList = await fetchListUsers(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues: { ...formValues },
          }),
        );
      } catch (error) {
        console.error('failed to fetch users:', error);
        this.resetUserList();
      } finally {
        this.loading = false;
      }
      return this.userList;
    },

    resetUserList() {
      this.userList = { items: [], total: 0 } as unknown as ListUserResponse;
    },
  },
});

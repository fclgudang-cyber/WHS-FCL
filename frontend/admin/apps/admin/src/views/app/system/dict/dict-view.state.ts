import { preferences } from '@vben/preferences';

import { defineStore } from 'pinia';

import {
  type dictservicev1_DictEntry as DictEntry,
  fetchListDictEntries,
  fetchListDictTypes,
  fetchListLanguages,
  type dictservicev1_ListDictEntryResponse as ListDictEntryResponse,
  type dictservicev1_ListDictTypeResponse as ListDictTypeResponse,
  type dictservicev1_ListLanguageResponse as ListLanguageResponse,
  PaginationQuery,
} from '#/api';

/**
 * Dictionary view state interface
 */
interface DictViewState {
  loading: boolean; // Loading state

  currentTypeId: null | number; // Currently selected dictionary type ID
  typeList: ListDictTypeResponse; // Dictionary type list
  entryList: ListDictEntryResponse; // Dictionary entry list
  languageList: ListLanguageResponse; // Language list
}

/**
 * Dictionary view state
 */
export const useDictViewStore = defineStore('dict-view', {
  state: (): DictViewState => ({
    currentTypeId: null,
    loading: false,
    typeList: { items: [], total: 0 },
    entryList: { items: [], total: 0 },
    languageList: { items: [], total: 0 },
  }),

  actions: {
    /**
     * Fetch the language list
     * @param currentPage
     * @param pageSize
     * @param formValues
     */
    async fetchLanguageList(
      currentPage: number,
      pageSize: number,
      formValues: any,
    ) {
      this.loading = true;
      try {
        this.languageList = await fetchListLanguages(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues,
            orderBy: ['sortOrder'],
          }),
        );

        await this.setCurrentTypeId(null);

        return this.languageList;
      } catch (error) {
        console.error('failed to fetch language list:', error);
        this.resetTypeList();
      } finally {
        this.loading = false;
      }

      return this.languageList;
    },

    /**
     * Fetch the dictionary type list
     */
    async fetchTypeList(
      currentPage: number,
      pageSize: number,
      formValues: any,
    ) {
      this.loading = true;
      try {
        this.typeList = await fetchListDictTypes(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues,
          }),
        );

        await this.setCurrentTypeId(null);

        return this.typeList;
      } catch (error) {
        console.error('failed to fetch dict type list:', error);
        this.resetTypeList();
      } finally {
        this.loading = false;
      }

      return this.typeList;
    },

    /**
     * Fetch the dictionary entry list by dictionary type ID
     * @param typeId Dictionary type ID
     * @param currentPage
     * @param pageSize
     * @param formValues
     */
    async fetchEntryList(
      typeId: null | number,
      currentPage: number,
      pageSize: number,
      formValues: any,
    ) {
      if (!typeId) {
        this.resetEntryList(); // Clear the sub-list when there is no dictionary type ID
        return this.entryList;
      }

      this.loading = true;
      try {
        this.entryList = await fetchListDictEntries(
          new PaginationQuery({
            paging: { page: currentPage, pageSize },
            formValues: {
              ...formValues,
              type_id: typeId.toString(),
            },
          }),
        );
      } catch (error) {
        console.error(`failed to fetch dict entries of type [${typeId}]:`, error);
        this.resetEntryList();
      } finally {
        this.loading = false;
      }

      return this.entryList;
    },

    /**
     * Triggered when a dictionary type is clicked: set the current dictionary type ID + refresh the entry list
     * @param typeId Dictionary type ID
     */
    async setCurrentTypeId(typeId: null | number) {
      this.currentTypeId = typeId; // Update the currently selected dictionary type ID
    },

    resetTypeList() {
      this.typeList = { items: [], total: 0 };
    },

    resetEntryList() {
      this.entryList = { items: [], total: 0 };
    },
  },
});

export function getEntryLabel(row: DictEntry) {
  const currentI18n = row.i18n?.[preferences.app.locale];
  if (currentI18n === undefined) {
    return '';
  }
  return currentI18n.entryLabel;
}

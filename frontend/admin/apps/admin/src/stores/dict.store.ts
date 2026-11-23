import { ref } from 'vue';

import { i18n } from '@vben/locales';

import { defineStore } from 'pinia';

import {
  fetchListDictEntries,
  fetchListDictTypes,
  PaginationQuery,
} from '#/api';
import { type dictservicev1_DictEntry } from '#/api';

export const useDictStore = defineStore('dict', () => {
  const dictEntryCache = ref<Record<string, dictservicev1_DictEntry[]>>({});

  /**
   * Get all dictionary entries
   */
  async function fetchAllDictEntries() {
    if (
      dictEntryCache &&
      dictEntryCache.value &&
      Object.keys(dictEntryCache.value).length > 0
    ) {
      return;
    }

    const types = await fetchListDictTypes(new PaginationQuery({}));

    const result = await fetchListDictEntries(new PaginationQuery({}));
    const items = result?.items || [];
    for (const item of items) {
      const typeCode = types?.items?.find(
        (type) => type.id === item.typeId,
      )?.typeCode;

      if (!typeCode) {
        continue;
      }
      if (dictEntryCache.value[typeCode]) {
        dictEntryCache.value[typeCode].push(item);
        continue;
      }
      dictEntryCache.value[typeCode] = [item];
    }
  }

  /**
   * Get and cache the list of dictionary entries for the specified typeCode
   */
  function getDictEntriesByTypeCode(typeCode: string) {
    if (dictEntryCache.value[typeCode]) {
      return dictEntryCache.value[typeCode];
    }
    return [];
  }

  function getDictEntriesOptionsByTypeCode(typeCode: string) {
    const options = getDictEntriesByTypeCode(typeCode);
    return options.map((option) => ({
      label: getDictEntryLabel(option),
      value: option.entryValue,
    }));
  }

  function $reset() {}

  return {
    $reset,

    dictEntryCache,
    fetchAllDictEntries,
    getDictEntriesByTypeCode,
    getDictEntriesOptionsByTypeCode,
  };
});

/**
 * Get the dictionary entry label
 */
export function getDictEntryLabel(row: dictservicev1_DictEntry) {
  const currentI18n = row.i18n?.[i18n.global.locale.value];
  if (currentI18n === undefined) {
    return '';
  }
  return currentI18n.entryLabel;
}

/**
 * Get the dictionary entry label by dictionary entry value
 * @param value
 * @param dictEntries
 */
export function getDictEntryLabelByValue(
  value?: string,
  dictEntries?: dictservicev1_DictEntry[],
): string {
  if (value === undefined) {
    return '';
  }
  if (dictEntries === undefined) {
    return value;
  }
  const dictEnt = dictEntries.find((entry) => entry.entryValue === value);
  if (!dictEnt) {
    return value;
  }
  return getDictEntryLabel(dictEnt) || value;
}

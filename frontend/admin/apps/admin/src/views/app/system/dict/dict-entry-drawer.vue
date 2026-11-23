<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm, z } from '#/adapter/form';
import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  type dictservicev1_DictEntryI18n as DictEntryI18n,
  type dictservicev1_DictType as DictType,
  enableBoolList,
  fetchListDictTypes,
  makeUpdateMask,
  PaginationQuery,
} from '#/api';
import { useDictViewStore } from '#/views/app/system/dict/dict-view.state';

const dictViewStore = useDictViewStore();

const data = ref();

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.dict.dictEntry') })
    : $t('ui.modal.update', { moduleName: $t('page.dict.dictEntry') }),
);
// const isCreate = computed(() => data.value?.create);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  // Shared by all form items, can be overridden individually within the form
  commonConfig: {
    // All form items
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'ApiSelect',
      fieldName: 'typeId',
      label: $t('page.dict.typeId'),
      rules: 'required',
      defaultValue: dictViewStore.currentTypeId,
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        showSearch: true,
        allowClear: false,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: DictType[]) => {
          return data.map((item: DictType) => ({
            label: item.typeName,
            value: item.id,
          }));
        },
        api: async () => {
          const result = await fetchListDictTypes(
            new PaginationQuery({ formValues: { is_enabled: 'true' } }),
          );
          return result.items;
        },
      },
    },
    {
      component: 'Input',
      fieldName: 'entryValue',
      label: $t('page.dict.entryValue'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: z.string().min(1, { message: $t('ui.formRules.required') }),
    },
    {
      component: 'InputNumber',
      fieldName: 'numericValue',
      label: $t('page.dict.numericValue'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'InputNumber',
      fieldName: 'sortOrder',
      defaultValue: 1,
      label: $t('ui.table.sortOrder'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'RadioGroup',
      fieldName: 'isEnabled',
      label: $t('ui.table.status'),
      defaultValue: true,
      rules: 'selectRequired',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        class: 'flex flex-wrap', // If there are too many options, add a class to wrap automatically
        options: enableBoolList,
      },
    },
  ],
});

const gridOptions: VxeGridProps<DictEntryI18n> = {
  height: 'auto',
  stripe: true,
  toolbarConfig: {
    custom: false,
    export: false,
    import: false,
    refresh: false,
    zoom: false,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
    isCurrent: true,
  },
  editConfig: {
    mode: 'row',
    trigger: 'click',
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        const gridData = [];
        const language = await dictViewStore.fetchLanguageList(
          page.currentPage,
          page.pageSize,
          formValues,
        );

        const i18nMap = (data.value?.row?.i18n ?? {}) as Record<
          string,
          { description?: string; entryLabel?: string }
        >;

        for (const lang of language.items || []) {
          const languageCode = lang.languageCode || '';
          if (languageCode === '') {
            continue;
          }

          gridData.push({
            languageCode,
            languageName: lang.nativeName,
            entryLabel: i18nMap[languageCode]?.entryLabel ?? '',
            description: i18nMap[languageCode]?.description ?? '',
          });
        }

        return { items: gridData, total: gridData.length };
      },
    },
  },

  columns: [
    {
      title: $t('page.dict.languageCode'),
      field: 'languageCode',
      fixed: 'left',
      width: 85,
    },
    {
      title: $t('page.dict.languageName'),
      field: 'languageName',
      width: 85,
    },
    {
      title: $t('page.dict.entryLabel'),
      field: 'entryLabel',
      editRender: { name: 'input' },
    },
    {
      title: $t('ui.table.description'),
      field: 'description',
      editRender: { name: 'input' },
    },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 140,
    },
  ],
};

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions });

// Close guard: unify mask/ESC/X/cancel, confirm dirty data first (docs/form_drawer_close_guard.md)
const closeGuard = useFormCloseGuard(baseFormApi);

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose: () => closeGuard.onBeforeClose(),
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {

    // Validate the input data
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    // Set the loading bar to the loading state
    setLoading(true);

    // Get form data
    const values = await baseFormApi.getValues();


    try {
      await (data.value?.create
        ? apiClient.dictEntryService.Create({ data: { ...values } as any })
        : apiClient.dictEntryService.Update({
            id: data.value.row.id,
            data: { ...values } as any,
            updateMask: makeUpdateMask(Object.keys(values)),
          }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
      closeGuard.markClean();
    } catch {
      notification.error({
        message: data.value?.create
          ? $t('ui.notification.create_failed')
          : $t('ui.notification.update_failed'),
      });
    } finally {
      // Close the window
      drawerApi.close();
      setLoading(false);
    }
  },

  async onOpenChange(isOpen: boolean) {
    if (isOpen) {
      // Get the passed-in data
      data.value = drawerApi.getData<Record<string, any>>();

      // Set values for the form
      if (data.value.row === undefined) {
        baseFormApi.setValues({ typeId: dictViewStore.currentTypeId });
      } else {
        data.value.row.typeId = dictViewStore.currentTypeId;
        await baseFormApi.setValues(data.value?.row);
      }
      await closeGuard.syncBaseline();

      setLoading(false);

    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}

function hasEditStatus(row: DictEntryI18n) {
  return gridApi.grid?.isEditByRow(row);
}

function editRowEvent(row: DictEntryI18n) {
  gridApi.grid?.setEditRow(row);
}

async function saveRowEvent(row: DictEntryI18n) {
  await gridApi.grid?.clearEdit();

  // Ensure data.value and data.value.row exist to prevent a TypeError in create mode
  if (!data.value || !data.value.row) {
    notification.error({
      message: $t('ui.notification.save_failed'),
    });
    return;
  }

  if (row.languageCode !== undefined) {
    if (!data.value.row.i18n) {
      data.value.row.i18n = {};
    }
    data.value.row.i18n[row.languageCode] = {
      languageCode: row.languageCode,
      entryLabel: row.entryLabel,
      description: row.description,
    };
  }

  gridApi.setLoading(true);

  try {
    const values = await baseFormApi.getValues();
    const finalValues = { ...values, i18n: data.value.row.i18n };
    await apiClient.dictEntryService.Update({
      id: data.value.row.id,
      data: { ...finalValues } as any,
      // i18n is related child-table data handled separately by the back end, not a column of sys_dict_entry;
      // including it in updateMask would trigger "column does not exist" or an accidental update, so it must be excluded.
      updateMask: makeUpdateMask(
        Object.keys(finalValues).filter((k) => k !== 'i18n'),
      ),
    });

    notification.success({
      message: $t('ui.notification.save_success'),
    });
  } catch {
    notification.error({
      message: $t('ui.notification.update_failed'),
    });
    return;
  } finally {
    gridApi.setLoading(false);
    await gridApi.reload();
  }
}

const cancelRowEvent = (_row: DictEntryI18n) => {
  gridApi.grid?.clearEdit();
};
</script>

<template>
  <Drawer :title="getTitle" class="w-full max-w-[800px]">
    <BaseForm class="mx-0" />
    <Grid>
      <template #action="{ row }">
        <template v-if="hasEditStatus(row)">
          <a-button type="link" @click="saveRowEvent(row)">
            {{ $t('ui.button.save') }}
          </a-button>
          <a-button type="link" @click="cancelRowEvent(row)">
            {{ $t('ui.button.cancel') }}
          </a-button>
        </template>
        <template v-else>
          <a-button type="link" @click="editRowEvent(row)">
            {{ $t('ui.button.edit') }}
          </a-button>
        </template>
      </template>
    </Grid>
  </Drawer>
</template>

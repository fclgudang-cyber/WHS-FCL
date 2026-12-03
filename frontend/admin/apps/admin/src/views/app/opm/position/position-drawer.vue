<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  apiClient,
  makeUpdateMask,
  positionTypeList,
  statusList,
} from '#/api';

const data = ref();

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.position.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.position.moduleName') }),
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
      component: 'Input',
      fieldName: 'name',
      label: $t('page.position.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.position.code'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.position.type'),
      defaultValue: 'REGULAR',
      rules: 'selectRequired',
      componentProps: {
        options: positionTypeList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'InputNumber',
      fieldName: 'headcount',
      label: $t('page.position.headcount'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
        defaultValue: 1,
      },
      rules: 'required',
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
      rules: 'required',
    },
    {
      component: 'RadioGroup',
      fieldName: 'status',
      label: $t('ui.table.status'),
      defaultValue: 'ON',
      rules: 'selectRequired',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        class: 'flex flex-wrap', // If there are too many options, add a class to wrap automatically
        options: statusList,
      },
    },
    {
      component: 'Textarea',
      fieldName: 'description',
      label: $t('page.position.description'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Textarea',
      fieldName: 'remark',
      label: $t('ui.table.remark'),
    },
    {
      component: 'CheckboxGroup',
      fieldName: 'permissions',
      label: 'Hak Akses',
      componentProps: {
        options: [
          { label: 'Stock barang - Tambah Barang', value: 'warehouse:stock:tambahBarang' },
          { label: 'Stock barang - Tambahkan ke Stok', value: 'warehouse:stock:tambahkanKeStok' },
          { label: 'Stock barang - Edit', value: 'warehouse:stock:edit' },
          { label: 'Stock barang - Hapus', value: 'warehouse:stock:hapus' },
          { label: 'Stock barang - Template Excel', value: 'warehouse:stock:templateExcel' },
          { label: 'Stock barang - Import Excel', value: 'warehouse:stock:importExcel' },
          { label: 'Petty Cash - Lihat Saldo Periode', value: 'warehouse:pettyCash:lihatSaldoPeriode' },
          { label: 'Petty Cash - Sisa Saldo', value: 'warehouse:pettyCash:sisaSaldo' },
        ],
      },
    },
  ],
});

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

    setLoading(true);

    // Get form data
    const values = await baseFormApi.getValues();

    // Backend `identityservicev1_Position` kini punya field `permissions`.
    const positionValues = values as Record<string, any>;

    try {
      await (data.value?.create
        ? apiClient.positionService.Create({ data: positionValues })
        : apiClient.positionService.Update({
            id: data.value.row.id,
            data: positionValues,
            updateMask: makeUpdateMask(
              Object.keys(positionValues).filter((k) => !['code'].includes(k)),
            ),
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
      drawerApi.close();
      setLoading(false);
    }
  },

  async onOpenChange(isOpen) {
    if (isOpen) {
      // Get the passed-in data
      data.value = drawerApi.getData<Record<string, any>>();

      // Set values for the form
      await baseFormApi.setValues(data.value?.row);
      await closeGuard.syncBaseline();

      setLoading(false);
    }
  },
});

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}
</script>

<template>
  <Drawer :title="getTitle">
    <BaseForm />
  </Drawer>
</template>

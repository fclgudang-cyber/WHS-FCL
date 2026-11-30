<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm, z } from '#/adapter/form';
import {
  apiClient,
  fetchListPositions,
  genderList,
  makeUpdateMask,
  PaginationQuery,
  type identityservicev1_Position as Position,
  userStatusList,
} from '#/api';
import { fclQuery } from '#/api/warehouse';

const data = ref();

const positionList = ref<Position[]>([]);
const karyawanOptions = ref<Array<{ label: string; value: string }>>([]);

async function loadKaryawan() {
  try {
    const rows = await fclQuery<{ nama?: string | null }>('karyawan', {
      select: 'nama',
      order: 'nama.asc',
      limit: 2000,
    });
    karyawanOptions.value = [...new Set(rows
      .map((k) => String(k.nama ?? '').trim())
      .filter(Boolean))].map((n) => ({ label: n, value: n }));
  } catch {
    karyawanOptions.value = [];
  }
}

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.user.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.user.moduleName') }),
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
      fieldName: 'username',
      label: $t('page.user.table.username'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: z.string().min(1, { message: $t('ui.formRules.required') }),
      dependencies: {
        disabled: () => !data.value?.create,
        triggerFields: ['username'],
      },
    },
    {
      component: 'VbenInputPassword',
      fieldName: 'password',
      label: $t('page.user.table.password'),
      componentProps: {
        passwordStrength: true,
        placeholder: $t('ui.placeholder.input'),
      },
      rules: z.string().min(1, { message: $t('ui.formRules.required') }),
      dependencies: {
        disabled: () => !data.value?.create,
        triggerFields: ['username'],
      },
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'positionIds',
      label: $t('page.user.form.position'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        showSearch: true,
        allowClear: true,
        multiple: true,
        api: async () => {
          const result = await fetchListPositions(
            new PaginationQuery({
              formValues: { status: 'ON' },
            }),
          );
          positionList.value = result.items ?? [];
          return result.items;
        },
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: { name: string; path: string }[]) => {
          return data.map((item: Position) => ({
            label: item.name,
            value: item.id,
          }));
        },
      },
    },

    {
      component: 'Select',
      fieldName: 'gender',
      label: $t('page.user.table.gender'),
      defaultValue: 'SECRET',
      componentProps: {
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
        options: genderList,
        placeholder: $t('ui.placeholder.select'),
      },
    },

    {
      component: 'Input',
      fieldName: 'nickname',
      label: $t('page.user.table.nickname'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Select',
      fieldName: 'realname',
      label: $t('page.user.table.realname'),
      componentProps: {
        options: karyawanOptions,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        showSearch: true,
        filterOption: (input: string, option: any) =>
          String(option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
        // Saat buat akun baru, nickname mengikuti nama karyawan yang dipilih.
        onChange: (value: string) => {
          if (data.value?.create && value) baseFormApi.setValues({ nickname: value });
        },
      },
    },
    {
      component: 'Input',
      fieldName: 'mobile',
      label: $t('page.user.table.mobile'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },

    {
      component: 'RadioGroup',
      fieldName: 'status',
      label: $t('ui.table.status'),
      defaultValue: 'NORMAL',
      rules: 'selectRequired',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        class: 'flex flex-wrap', // If there are too many options, add a class to wrap automatically
        options: userStatusList,
      },
    },

    {
      component: 'Textarea',
      fieldName: 'remark',
      label: $t('ui.table.remark'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
});

const [Drawer, drawerApi] = useVbenDrawer({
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

    // Get form data. `password` belongs to CreateUserRequest.password, not User.data,
    // and empty email/mobile must stay null so the unique (tenant_id, email/mobile)
    // indexes do not reject a second account with blank values.
    const values = await baseFormApi.getValues();
    const { password, ...rest } = values;
    const dataPayload: Record<string, any> = { ...rest };
    if (typeof dataPayload.email !== 'string' || !dataPayload.email.trim()) {
      delete dataPayload.email;
    }
    if (typeof dataPayload.mobile !== 'string' || !dataPayload.mobile.trim()) {
      delete dataPayload.mobile;
    }

    try {
      await (data.value?.create
        ? apiClient.userService.Create({
            data: dataPayload as any,
            password,
          })
        : apiClient.userService.Update({
            id: data.value.row.id,
            data: dataPayload as any,
            // Username is immutable after creation and is excluded from the update mask.
            updateMask: makeUpdateMask(
              Object.keys(dataPayload).filter((k) => k !== 'username'),
            ),
          }));

      notification.success({
        message: data.value?.create
          ? $t('ui.notification.create_success')
          : $t('ui.notification.update_success'),
      });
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

  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      void loadKaryawan();
      // Get the passed-in data
      data.value = drawerApi.getData<Record<string, any>>();

      // Set values for the form
      if (data.value.row !== undefined) {
        baseFormApi.setValues(data.value?.row);
      }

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

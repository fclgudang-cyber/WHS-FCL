<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  apiClient,
  makeUpdateMask,
  type identityservicev1_Position as Position,
} from '#/api';
import { fclQuery } from '#/api/warehouse';

import { createUserFormSchema } from './user-form-schema';

const data = ref();

const positionList = ref<Position[]>([]);
const karyawanOptions = ref<Array<{ label: string; value: string }>>([]);

async function loadKaryawan() {
  try {
    const rows = await fclQuery<{ nama?: null | string }>('karyawan', {
      select: 'nama',
      order: 'nama.asc',
      limit: 2000,
    });
    karyawanOptions.value = [
      ...new Set(rows.map((k) => String(k.nama ?? '').trim()).filter(Boolean)),
    ].map((n) => ({ label: n, value: n }));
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
  schema: createUserFormSchema({
    data,
    getFormApi: () => baseFormApi,
    karyawanOptions,
    positionList,
  }),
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

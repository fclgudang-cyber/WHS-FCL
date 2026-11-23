<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import { apiClient, makeUpdateMask } from '#/api';

const data = ref();

const getTitle = computed(() =>
  data.value?.create
    ? $t('page.language.button.create')
    : $t('page.language.button.update'),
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
      fieldName: 'languageName',
      label: $t('page.language.languageName'),
      rules: 'required',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'languageCode',
      label: $t('page.language.languageCode'),
      rules: 'required',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'nativeName',
      label: $t('page.language.nativeName'),
      rules: 'required',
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
      component: 'Switch',
      fieldName: 'isEnabled',
      defaultValue: true,
      label: $t('page.language.isEnabled'),
      componentProps: {
        class: 'w-auto',
      },
    },
    {
      component: 'Switch',
      fieldName: 'isDefault',
      defaultValue: false,
      label: $t('page.language.isDefault'),
      componentProps: {
        class: 'w-auto',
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

    // Set the loading bar to the loading state
    setLoading(true);

    // Get form data
    const values = await baseFormApi.getValues();


    try {
      await (data.value?.create
        ? apiClient.languageService.Create({ data: { ...values } })
        : apiClient.languageService.Update({
            id: data.value.row.id,
            data: { ...values },
            updateMask: makeUpdateMask(
              Object.keys(values).filter((k) =>
                !['languageCode'].includes(k),
              ),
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
      if (data.value.row !== undefined) {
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
</script>

<template>
  <Drawer :title="getTitle">
    <BaseForm />
  </Drawer>
</template>

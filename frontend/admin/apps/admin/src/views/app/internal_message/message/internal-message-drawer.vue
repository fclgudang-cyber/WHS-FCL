<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';
import { StorageManager } from '@vben-core/shared/cache';

import { notification } from 'ant-design-vue';

import { EditorType } from '#/adapter/component/Editor';
import { useVbenForm } from '#/adapter/form';
import {
  apiClient,
  fetchListMessageCategories,
  type internal_messageservicev1_InternalMessage as InternalMessage,
  internalMessageStatusList,
  internalMessageTypeList,
  makeUpdateMask,
  PaginationQuery,
  type internal_messageservicev1_SendMessageRequest as SendMessageRequest,
  uploadMediaAsset,
} from '#/api';

const storageManager = new StorageManager({
  prefix: 'internal_message',
});

const storageKeyMessage = 'message';

const data = ref();

const getTitle = computed(() =>
  data.value?.create
    ? $t('page.internalMessage.drawer.create')
    : $t('page.internalMessage.drawer.update'),
);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  commonConfig: {
    formItemClass: 'col-span-2 md:col-span-1',
  },
  wrapperClass: 'grid-cols-2 gap-x-4',

  schema: [
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.internalMessage.status'),
      defaultValue: 'DRAFT',
      componentProps: {
        class: 'w-full',
        placeholder: $t('ui.placeholder.select'),
        options: internalMessageStatusList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        showSearch: true,
      },
      rules: 'selectRequired',
    },
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.internalMessage.type'),
      defaultValue: 'NOTIFICATION',
      componentProps: {
        class: 'w-full',
        placeholder: $t('ui.placeholder.select'),
        options: internalMessageTypeList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        showSearch: true,
      },
      rules: 'selectRequired',
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'categoryId',
      label: $t('page.internalMessage.categoryId'),
      rules: 'selectRequired',
      formItemClass: 'col-span-2 md:col-span-2',
      componentProps: {
        class: 'w-full',
        placeholder: $t('ui.placeholder.select'),
        numberToString: true,
        showSearch: true,
        treeDefaultExpandAll: true,
        childrenField: 'children',
        labelField: 'name',
        valueField: 'id',
        treeNodeFilterProp: 'label',
        api: async () => {
          const result = await fetchListMessageCategories(
            new PaginationQuery({
              formValues: { is_enabled: 'true' },
            }),
          );
          return result.items;
        },
      },
    },
    {
      component: 'Input',
      fieldName: 'title',
      label: $t('page.internalMessage.title'),
      rules: 'required',
      formItemClass: 'col-span-2 md:col-span-2',
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      // Rich text is a complex control; per the convention the label is placed above in a full-width row (form-item-label-top, see styles at the bottom)
      component: 'Editor',
      fieldName: 'content',
      defaultValue: '',
      label: $t('page.internalMessage.content'),
      formItemClass: 'col-span-2 md:col-span-2 form-item-label-top',
      componentProps: {
        height: 500,
        placeholder: $t('ui.editor.please_input_content'),
        editorType: EditorType.RICH_TEXT,
        uploadImage: handleUploadImage,
      },
    },
  ],
});

// Close guard: unify overlay/ESC/X/cancel, confirm before discarding dirty data (docs/form_drawer_close_guard.md)
const closeGuard = useFormCloseGuard(baseFormApi);

const [Drawer, drawerApi] = useVbenDrawer({
  onBeforeClose: () => closeGuard.onBeforeClose(),
  onCancel() {
    drawerApi.close();
  },

  async onConfirm() {

    // Validate the entered data
    const validate = await baseFormApi.validate();
    if (!validate.valid) {
      return;
    }

    setLoading(true);

    // Get the form data
    const values = await baseFormApi.getValues();


    try {
      await (data.value?.create
        ? apiClient.internalMessageService.SendMessage({
            ...values,
            targetAll: true,
          } as SendMessageRequest)
        : apiClient.internalMessageService.UpdateMessage({
            id: data.value.row.id,
            data: values,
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

  onOpenChange(isOpen: boolean) {
    if (isOpen) {
      void onOpenDrawer();
    } else {
      onCloseDrawer();
    }
  },
});

async function onOpenDrawer() {
  // Get the passed-in data
  data.value = drawerApi.getData<Record<string, any>>();

  if (data.value?.create) {
    data.value.row = storageManager.getItem<InternalMessage>(storageKeyMessage);
  }

  // Set values on the form
  await baseFormApi.setValues(data.value?.row);
  await closeGuard.syncBaseline();

  setLoading(false);
}

async function onCloseDrawer() {
  if (data.value?.create) {
    // Get the form data
    const values = await baseFormApi.getValues();
    storageManager.setItem(storageKeyMessage, values);
  }
}

function setLoading(loading: boolean) {
  drawerApi.setState({ confirmLoading: loading });
}

async function handleUploadImage(file: File): Promise<string> {
  try {
    const resp = await uploadMediaAsset({}, file);
    return (resp as any).objectName || '';
  } catch (error) {
    console.error('Image upload failed:', error);
    return '';
  }
}
</script>

<template>
  <Drawer :title="getTitle" class="w-full max-w-[800px]">
    <BaseForm class="mx-4" />
  </Drawer>
</template>

<style scoped>
/* Convention for complex controls (rich text editor): the label occupies its own row, left-aligned, with 8px spacing from the control.
   !important is used to override the form-field template's flex-row/justify-end/inline labelWidth */
:deep(.form-item-label-top) {
  flex-direction: column !important;
  align-items: stretch !important;
}

:deep(.form-item-label-top > label) {
  width: 100% !important;
  justify-content: flex-start !important;
  margin-right: 0 !important;
  margin-bottom: 8px;
}
</style>

<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  apiClient,
  buildMenuTree,
  buildPermissionGroupTree,
  fetchListMenus,
  fetchListPermissionGroups,
  makeUpdateMask,
  PaginationQuery,
  statusList,
} from '#/api';
import { deepClone, extractLeafIds } from '#/utils';

import PermissionCheckTree from './permission-check-tree.vue';

const data = ref();

// Menu check tree data: fetched when the drawer opens; on submit, use treeData for leaf intersection/numeric filtering,
// stripping the keys of parent nodes (menu directories) to prevent parent IDs from mixing into the submission due to parent-child linkage.
const menuTreeData = ref<any[]>([]);
const menuTreeLoading = ref(false);

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.permission.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.permission.moduleName') }),
);

/** Menu tree → check tree nodes (key = menu ID, title = meta.title falling back to name) */
function toMenuCheckTree(menus: any[]): any[] {
  return (menus ?? []).map((menu) => ({
    key: Number(menu.id),
    title: menu.meta?.title || menu.name || '',
    ...(Array.isArray(menu.children) && menu.children.length > 0
      ? { children: toMenuCheckTree(menu.children) }
      : {}),
  }));
}

async function loadMenuTree() {
  menuTreeLoading.value = true;
  try {
    const res = await fetchListMenus(
      new PaginationQuery({ formValues: { status: 'ON' } }),
    );
    menuTreeData.value = toMenuCheckTree(buildMenuTree(res.items ?? []));
  } catch (error) {
    console.error('load menu tree failed', error);
    menuTreeData.value = [];
  } finally {
    menuTreeLoading.value = false;
  }
}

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
      label: $t('page.permission.name'),
      rules: 'required',
      componentProps() {
        return {
          placeholder: $t('ui.placeholder.input'),
          allowClear: true,
        };
      },
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.permission.code'),
      rules: 'required',
      componentProps() {
        return {
          placeholder: $t('ui.placeholder.input'),
          allowClear: true,
        };
      },
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'groupId',
      label: $t('page.permission.groupId'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        class: 'w-full',
        showSearch: true,
        treeDefaultExpandAll: true,
        numberToString: false,
        allowClear: true,
        childrenField: 'children',
        labelField: 'name',
        valueField: 'id',
        treeNodeFilterProp: 'label',
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: any) => {
          return buildPermissionGroupTree(data);
        },
        api: async () => {
          const fieldValue = baseFormApi.form.values;
          const result = await fetchListPermissionGroups(
            new PaginationQuery({
              formValues: {
                parentId: fieldValue.groupId,
                status: 'ON',
              },
            }),
          );
          return result.items;
        },
      },
    },
    {
      component: 'RadioGroup',
      fieldName: 'status',
      defaultValue: 'ON',
      label: $t('ui.table.status'),
      rules: 'selectRequired',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        class: 'flex flex-wrap', // If there are too many options, add a class to wrap automatically
        options: statusList,
      },
    },
    {
      component: PermissionCheckTree,
      fieldName: 'menuIds',
      componentProps: () => ({
        title: $t('page.permission.menuIds'),
        emptyText: $t('page.permission.menuIdsPlaceholder'),
        treeData: menuTreeData.value,
        loading: menuTreeLoading.value,
      }),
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

    // @ts-ignore JSON.stringify
    const finalValues = deepClone(values);

    if (
      finalValues.menuIds !== null &&
      Array.isArray(finalValues.menuIds) &&
      finalValues.menuIds.length > 0
    ) {
      finalValues.menuIds = extractLeafIds(values.menuIds, menuTreeData.value);
    }


    try {
      await (data.value?.create
        ? apiClient.permissionService.Create({
            data: { ...finalValues } as any,
          })
        : apiClient.permissionService.Update({
            id: data.value.row.id,
            data: { ...finalValues } as any,
            updateMask: makeUpdateMask(
              Object.keys(finalValues).filter((k) =>
                !['code', 'menuIds'].includes(k),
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

      // Load the menu check tree (fetched when the drawer opens)
      loadMenuTree();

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

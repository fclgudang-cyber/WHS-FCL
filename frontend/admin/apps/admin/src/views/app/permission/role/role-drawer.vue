<script lang="ts" setup>
import { computed, ref } from 'vue';

import { useVbenDrawer } from '@vben/common-ui';
import { useFormCloseGuard } from '#/composables/use-form-close-guard';
import { $t } from '@vben/locales';

import { notification } from 'ant-design-vue';

import { useVbenForm } from '#/adapter/form';
import {
  apiClient,
  buildPermissionTree,
  fetchListPermissionGroups,
  fetchListPermissions,
  makeUpdateMask,
  PaginationQuery,
  type permissionservicev1_PermissionGroup as PermissionGroup,
  statusList,
} from '#/api';
import { deepClone, filterNumbers } from '#/utils';

const data = ref();
const groups = ref<PermissionGroup[]>([]);

const getTitle = computed(() =>
  data.value?.create
    ? $t('ui.modal.create', { moduleName: $t('page.role.moduleName') })
    : $t('ui.modal.update', { moduleName: $t('page.role.moduleName') }),
);
// const isCreate = computed(() => data.value?.create);

const [BaseForm, baseFormApi] = useVbenForm({
  showDefaultActions: false,
  // Shared by all form items, can be overridden individually within the form
  commonConfig: {
    // The React baseline drawer uses a 120px label column; widened to 130 here so "Field Permissions (User)" fits on one line
    labelWidth: 130,
    // All form items
    componentProps: {
      class: 'w-full',
    },
  },
  schema: [
    {
      component: 'Input',
      fieldName: 'name',
      label: $t('page.role.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Input',
      fieldName: 'code',
      label: $t('page.role.code'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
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
        min: 0,
        precision: 0,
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
      label: $t('ui.table.description'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'ApiTree',
      fieldName: 'permissions',
      componentProps: {
        title: $t('page.role.permissions'),
        showSearch: true,
        // Consistent with the React permission tree: expand all by default after data is loaded
        treeDefaultExpandAll: true,
        loadingSlot: 'suffixIcon',
        childrenField: 'children',
        labelField: 'title',
        valueField: 'key',
        resultField: 'items',
        api: async () => {
          const groupData = await fetchListPermissionGroups(
            new PaginationQuery({
              formValues: { status: 'ON' },
            }),
          );
          groups.value = groupData.items ?? [];

          return await fetchListPermissions(
            new PaginationQuery({
              formValues: { status: 'ON' },
            }),
          );
        },
        afterFetch: (data: any) => {
          return buildPermissionTree(groups.value, data.items);
        },
      },
    },
    {
      // Field permissions: checked = hidden for users with this role (blacklist semantics).
      // Values match the json_name of each back-end resource proto field exactly.
      // Multi-resource grouping aligns with the React-side ROLE_FIELD_RESOURCES registry (currently User/Role).
      component: 'CheckboxGroup',
      fieldName: 'userHiddenFields',
      defaultValue: [],
      label: $t('page.role.fieldPerm.userTitle'),
      help: $t('page.role.fieldPerm.hint'),
      componentProps: {
        options: [
          { label: $t('page.role.fieldPerm.field.email'), value: 'email' },
          { label: $t('page.role.fieldPerm.field.mobile'), value: 'mobile' },
          { label: $t('page.role.fieldPerm.field.telephone'), value: 'telephone' },
          { label: $t('page.role.fieldPerm.field.address'), value: 'address' },
          { label: $t('page.role.fieldPerm.field.region'), value: 'region' },
          { label: $t('page.role.fieldPerm.field.lastLoginAt'), value: 'lastLoginAt' },
          { label: $t('page.role.fieldPerm.field.lastLoginIp'), value: 'lastLoginIp' },
        ],
      },
    },
    {
      component: 'CheckboxGroup',
      fieldName: 'roleHiddenFields',
      defaultValue: [],
      label: $t('page.role.fieldPerm.roleTitle'),
      componentProps: {
        options: [
          {
            label: $t('page.role.fieldPerm.field.permissions'),
            value: 'permissions',
          },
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
    // @ts-ignore JSON.stringify
    const finalValues = deepClone(values);

    if (
      finalValues.permissions !== null &&
      Array.isArray(finalValues.permissions) &&
      finalValues.permissions.length > 0
    ) {
      finalValues.permissions = filterNumbers(values.permissions);
    }

    // Only the SELECTED_UNITS level submits the authorized unit set (including the clear case);
    // other levels omit this field so the back end keeps the existing set unchanged.
    if (finalValues.dataScope === 'SELECTED_UNITS') {
      finalValues.orgUnits = Array.isArray(values.orgUnits)
        ? filterNumbers(values.orgUnits)
        : [];
    } else {
      delete finalValues.orgUnits;
    }

    // Field permissions are always submitted with the form (including the clear case): what you see in the drawer is the final saved state.
    // userHiddenFields/roleHiddenFields are form-only intermediate fields, not Role proto fields;
    // they must be converted into the fieldPermissions multi-resource array and removed before submission.
    finalValues.fieldPermissions = (
      [
        ['User', finalValues.userHiddenFields],
        ['Role', finalValues.roleHiddenFields],
      ] as const
    )
      .filter(([, fields]) => Array.isArray(fields) && fields.length > 0)
      .map(([resource, fields]) => ({
        resource,
        hiddenFields: fields.filter((v: unknown) => typeof v === 'string'),
      }));
    delete finalValues.userHiddenFields;
    delete finalValues.roleHiddenFields;


    try {
      await (data.value?.create
        ? apiClient.roleService.Create({ data: { ...finalValues } as any })
        : apiClient.roleService.Update({
            id: data.value.row.id,
            data: { ...finalValues } as any,
            updateMask: makeUpdateMask(
              Object.keys(finalValues).filter((k) =>
                !['code', 'permissions'].includes(k),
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

      // Set values for the form. Note: setValues must be called only once — calling it twice clears the
      // values just set by the first call (vee-validate setValues is non-merging), so the field permission
      // intermediate state userHiddenFields/roleHiddenFields is merged into the same call.
      const row = data.value?.row;
      const findHiddenFields = (resource: string) => {
        const entry = Array.isArray(row?.fieldPermissions)
          ? row.fieldPermissions.find((e: any) => e?.resource === resource)
          : undefined;
        return Array.isArray(entry?.hiddenFields)
          ? entry.hiddenFields.filter((v: any) => typeof v === 'string')
          : [];
      };
      await baseFormApi.setValues({
        ...(row ?? {}),
        userHiddenFields: findHiddenFields('User'),
        roleHiddenFields: findHiddenFields('Role'),
      });
      await closeGuard.syncBaseline();

      // setLoading(true);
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

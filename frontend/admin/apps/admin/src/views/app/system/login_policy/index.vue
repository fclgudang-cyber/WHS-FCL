<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucideTrash2 } from '@vben/icons';

import { notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  fetchListLoginPolicies,
  type authenticationservicev1_LoginPolicy as LoginPolicy,
  loginPolicyMethodList,
  loginPolicyMethodToColor,
  loginPolicyMethodToName,
  loginPolicyTypeList,
  loginPolicyTypeToColor,
  loginPolicyTypeToName,
  PaginationQuery,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableAddButton from '#/components/TableAddButton.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import LoginPolicyDrawer from './login-policy-drawer.vue';

const formOptions: VbenFormProps = {
  // Expanded by default
  collapsed: false,
  // Controls whether the form shows the collapse button
  showCollapseButton: false,
  // Whether to submit the form when pressing Enter
  submitOnEnter: true,
  schema: [
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.loginPolicy.type'),
      componentProps: {
        options: loginPolicyTypeList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'method',
      label: $t('page.loginPolicy.method'),
      componentProps: {
        options: loginPolicyMethodList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<LoginPolicy> = {
  toolbarConfig: {
    custom: true,
    export: true,
    // import: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
  },
  stripe: true,

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        // console.log('query:', filters, form, formValues);

        return await fetchListLoginPolicies(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },

  columns: [
    { title: $t('ui.table.seq'), type: 'seq', width: 50 },
    { title: $t('page.loginPolicy.targetId'), field: 'targetId' },
    {
      title: $t('page.loginPolicy.type'),
      field: 'type',
      slots: { default: 'type' },
    },
    {
      title: $t('page.loginPolicy.method'),
      field: 'method',
      slots: { default: 'method' },
    },
    { title: $t('page.loginPolicy.value'), field: 'value' },
    { title: $t('page.loginPolicy.reason'), field: 'reason' },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 140,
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

const exportFetcher = (page: number, pageSize: number) =>
  fetchListLoginPolicies(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // Connect the extracted component
  connectedComponent: LoginPolicyDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // Reload grid data when closed
      gridApi.reload();
    }
  },
});

/* Open the modal */
function openDrawer(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });

  drawerApi.open();
}

/* create */
function handleCreate() {
  console.log('create');
  openDrawer(true);
}

/* edit */
function handleEdit(row: any) {
  console.log('edit', row);
  openDrawer(false, row);
}

/* delete */
async function handleDelete(row: any) {
  console.log('delete', row);

  try {
    await apiClient.loginPolicyService.Delete({ id: row.id });

    notification.success({
      message: $t('ui.notification.delete_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.delete_failed'),
    });
  }
}

/* Action column descriptors: edit inline, delete via Popconfirm confirmation (≤3 all inline; the pattern is applied uniformly by TableActions) */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.loginPolicy.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.loginPolicy')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="login-policies" />
        <TableAddButton @click="handleCreate" />
      </template>
      <template #type="{ row }">
        <a-tag :color="loginPolicyTypeToColor(row.type)">
          {{ loginPolicyTypeToName(row.type) }}
        </a-tag>
      </template>
      <template #method="{ row }">
        <a-tag :color="loginPolicyMethodToColor(row.method)">
          {{ loginPolicyMethodToName(row.method) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>

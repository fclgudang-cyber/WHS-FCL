<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFilePenLine, LucideTrash2 } from '@vben/icons';

import { notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  fetchListInternalMessages,
  fetchListMessageCategories,
  type internal_messageservicev1_InternalMessage as InternalMessage,
  internalMessageStatusColor,
  internalMessageStatusLabel,
  internalMessageStatusList,
  internalMessageTypeColor,
  internalMessageTypeLabel,
  internalMessageTypeList,
  PaginationQuery,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableAddButton from '#/components/TableAddButton.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import InternalMessageDrawer from './internal-message-drawer.vue';

const formOptions: VbenFormProps = {
  // Expanded by default
  collapsed: false,
  // Whether to show the collapse button on the form
  showCollapseButton: false,
  // Whether to submit the form when Enter is pressed
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'title',
      label: $t('page.internalMessage.title'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.internalMessage.status'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: internalMessageStatusList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        showSearch: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'type',
      label: $t('page.internalMessage.type'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: internalMessageTypeList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        showSearch: true,
      },
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'category_id',
      label: $t('page.internalMessage.categoryId'),
      componentProps: {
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
  ],
};

const gridOptions: VxeGridProps<InternalMessage> = {
  toolbarConfig: {
    custom: true,
    export: true,
    // import: true,
    refresh: true,
    zoom: true,
  },
  height: 'auto',
  exportConfig: {},
  pagerConfig: {
    enabled: false,
  },
  rowConfig: {
    isHover: true,
  },
  stripe: true,

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        return await fetchListInternalMessages(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
          }),
        );
      },
    },
  },

  columns: [
    {
      title: $t('page.internalMessage.title'),
      field: 'title',
    },
    {
      title: $t('page.internalMessage.categoryName'),
      field: 'categoryName',
    },
    {
      title: $t('page.internalMessage.status'),
      field: 'status',
      slots: { default: 'status' },
    },
    {
      title: $t('page.internalMessage.type'),
      field: 'type',
      slots: { default: 'type' },
    },
    {
      title: $t('page.internalMessage.senderName'),
      field: 'senderName',
    },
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
  fetchListInternalMessages(new PaginationQuery({ paging: { page, pageSize } }));
const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // Connect the extracted component
  connectedComponent: InternalMessageDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // Reload the table data when closed
      gridApi.reload();
    }
  },
});

/* Open the modal window */
function openDrawer(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });

  drawerApi.open();
}

/* Create */
function handleCreate() {
  openDrawer(true);
}

/* Edit */
function handleEdit(row: any) {
  openDrawer(false, row);
}

/* Delete */
async function handleDelete(row: any) {
  try {
    await apiClient.internalMessageService.DeleteMessage({ id: row.id });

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

/* Action column descriptors: edit inline, delete with Popconfirm confirmation (≤3 all inline; the convention is enforced uniformly by TableActions) */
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
          moduleName: $t('page.internalMessage.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.internalMessage.internalMessage')">
      <template #toolbar-tools>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="im-messages" />
        <TableAddButton @click="handleCreate" />
      </template>
      <template #status="{ row }">
        <a-tag :color="internalMessageStatusColor(row.status)">
          {{ internalMessageStatusLabel(row.status) }}
        </a-tag>
      </template>
      <template #type="{ row }">
        <a-tag :color="internalMessageTypeColor(row.type)">
          {{ internalMessageTypeLabel(row.type) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>

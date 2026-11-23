<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideCirclePlay, LucideCircleStop, LucideFilePenLine, LucidePause, LucidePlay, LucideRotateCcw, LucideRotateCw, LucideTrash2 } from '@vben/icons';

import { Modal, notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  type taskservicev1_ControlTaskRequest_ControlType as ControlTaskRequest_ControlType,
  enableList,
  fetchListTasks,
  fetchListTaskTypeNames,
  makeUpdateMask,
  PaginationQuery,
  type taskservicev1_Task as Task,
  taskTypeList,
  taskTypeToColor,
  taskTypeToName,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableAddButton from '#/components/TableAddButton.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import TaskDrawer from './task-drawer.vue';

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
      label: $t('page.task.type'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        options: taskTypeList,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },

    {
      component: 'ApiSelect',
      fieldName: 'typeName',
      label: $t('page.task.typeName'),
      componentProps: {
        allowClear: true,
        showSearch: true,
        placeholder: $t('ui.placeholder.select'),
        api: async () => {
          const result = await fetchListTaskTypeNames();
          return result.typeNames;
        },
        afterFetch: (data: { name: string; path: string }[]) => {
          return data.map((item: any) => ({
            label: item,
            value: item,
          }));
        },
      },
    },
    {
      component: 'Select',
      fieldName: 'enable',
      label: $t('ui.table.status'),
      componentProps: {
        options: enableList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<Task> = {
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

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        console.log('query:', formValues);

        return await fetchListTasks(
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
    { title: $t('page.task.type'), field: 'type', slots: { default: 'type' } },
    { title: $t('page.task.typeName'), field: 'typeName' },
    { title: $t('page.task.taskPayload'), field: 'taskPayload' },
    { title: $t('page.task.cronSpec'), field: 'cronSpec' },
    {
      title: $t('page.task.enable'),
      field: 'enable',
      slots: { default: 'enable' },
      width: 95,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 140,
    },
    { title: $t('ui.table.remark'), field: 'remark' },
    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 280,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListTasks(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // Connect the extracted component
  connectedComponent: TaskDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // Reload grid data when closed
      gridApi.reload();
    }
  },
});

/* Open the modal */
function openModal(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });

  drawerApi.open();
}

/* create */
function handleCreate() {
  console.log('create');

  openModal(true);
}

async function handleRestartAllTask() {
  console.log('restart all tasks');

  try {
    await apiClient.taskService.RestartAllTask({});

    notification.success({
      message: $t('ui.notification.operation_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  }
}

async function handleStartAllTask() {
  console.log('start all tasks');

  try {
    await apiClient.taskService.StartAllTask({});

    notification.success({
      message: $t('ui.notification.operation_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  }
}

async function handleStopAllTask() {
  console.log('stop all tasks');

  try {
    await apiClient.taskService.StopAllTask({});

    notification.success({
      message: $t('ui.notification.operation_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  }
}

/**
 * Control a task
 * @param typeName Task type name
 * @param controlType Control type
 */
async function controlTask(
  typeName: string,
  controlType: ControlTaskRequest_ControlType,
) {
  try {
    await apiClient.taskService.ControlTask({
      typeName,
      controlType,
    });

    notification.success({
      message: $t('ui.notification.operation_success'),
    });

    await gridApi.reload();
  } catch {
    notification.error({
      message: $t('ui.notification.operation_failed'),
    });
  }
}

async function handleStartTask(row: any) {
  await controlTask(row.typeName, 'Start');
}

async function handleStopTask(row: any) {
  await controlTask(row.typeName, 'Stop');
}

async function handleRestartTask(row: any) {
  await controlTask(row.typeName, 'Restart');
}

/* Restart/delete in the "More" dropdown use Modal confirmation (Popconfirm does not fit in the dropdown) */
function confirmRestartTask(row: any) {
  Modal.confirm({
    title: $t('page.task.text.do_you_want_restart_task', {
      moduleName: $t('page.task.moduleName'),
    }),
    okText: $t('ui.button.ok'),
    cancelText: $t('ui.button.cancel'),
    onOk: () => handleRestartTask(row),
  });
}

function confirmDeleteTask(row: any) {
  Modal.confirm({
    title: $t('ui.text.do_you_want_delete', {
      moduleName: $t('page.task.moduleName'),
    }),
    okText: $t('ui.button.ok'),
    cancelText: $t('ui.button.cancel'),
    okType: 'danger',
    onOk: () => handleDelete(row),
  });
}

/* edit */
function handleEdit(row: any) {
  console.log('edit', row);
  openModal(false, row);
}

/* Action column descriptors: only the first 3 are inline (edit/start/stop); restart/delete overflow into "More",
   where Popconfirm does not fit so the component automatically falls back to Modal.confirm (confirmRestart/confirmDelete).
   The row parameter is passed back by the component on click (onClick(row)), so only a static description is needed here. */
function buildRowActions(): TableAction[] {
  return [
    {
      key: 'edit',
      label: $t('common.edit'),
      icon: h(LucideFilePenLine),
      onClick: handleEdit,
    },
    {
      key: 'start',
      label: $t('page.task.button.start'),
      icon: h(LucideCirclePlay),
      success: true,
      confirm: {
        title: $t('page.task.text.do_you_want_start_task', {
          moduleName: $t('page.task.moduleName'),
        }),
      },
      onClick: handleStartTask,
    },
    {
      key: 'stop',
      label: $t('page.task.button.stop'),
      icon: h(LucideCircleStop),
      danger: true,
      confirm: {
        title: $t('page.task.text.do_you_want_stop_task', {
          moduleName: $t('page.task.moduleName'),
        }),
      },
      onClick: handleStopTask,
    },
    {
      key: 'restart',
      label: $t('page.task.button.restart'),
      icon: h(LucideRotateCcw),
      confirm: {
        title: $t('page.task.text.do_you_want_restart_task', {
          moduleName: $t('page.task.moduleName'),
        }),
      },
      onClick: confirmRestartTask,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.task.moduleName'),
        }),
      },
      onClick: confirmDeleteTask,
    },
  ];
}

/* delete */
async function handleDelete(row: any) {
  console.log('delete', row);

  try {
    await apiClient.taskService.Delete({ id: row.id });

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

/* Change status */
async function handleEnableChanged(row: any, checked: boolean) {
  console.log('handleStatusChanged', row.enable, checked);

  row.pending = true;
  row.enable = checked;

  try {
    await apiClient.taskService.Update({
      id: row.id,
      data: { enable: row.enable },
      updateMask: makeUpdateMask(['enable']),
    });

    await controlTask(row.typeName, row.enable ? 'Start' : 'Stop');

    notification.success({
      message: $t('ui.notification.update_status_success'),
    });
  } catch {
    notification.error({
      message: $t('ui.notification.update_status_failed'),
    });
  } finally {
    row.pending = false;
  }
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.task')">
      <template #toolbar-tools>
        <a-popconfirm
          :cancel-text="$t('ui.button.cancel')"
          :ok-text="$t('ui.button.ok')"
          :title="
            $t('page.task.text.do_you_want_start_all_task', {
              moduleName: $t('page.task.moduleName'),
            })
          "
          @confirm="handleStartAllTask()"
        >
          <a-button class="ghost-btn-success-outline mr-2" :icon="h(LucidePlay)">
            {{ $t('page.task.button.startAll') }}
          </a-button>
        </a-popconfirm>

        <a-popconfirm
          :cancel-text="$t('ui.button.cancel')"
          :ok-text="$t('ui.button.ok')"
          :title="
            $t('page.task.text.do_you_want_stop_all_task', {
              moduleName: $t('page.task.moduleName'),
            })
          "
          @confirm="handleStopAllTask()"
        >
          <a-button class="ghost-btn-danger-outline mr-2" :icon="h(LucidePause)">
            {{ $t('page.task.button.stopAll') }}
          </a-button>
        </a-popconfirm>

        <a-popconfirm
          :cancel-text="$t('ui.button.cancel')"
          :ok-text="$t('ui.button.ok')"
          :title="
            $t('page.task.text.do_you_want_restart_all_task', {
              moduleName: $t('page.task.moduleName'),
            })
          "
          @confirm="handleRestartAllTask()"
        >
          <a-button class="ghost-btn-warning-outline mr-2" :icon="h(LucideRotateCw)">
            {{ $t('page.task.button.restartAll') }}
          </a-button>
        </a-popconfirm>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="tasks" />
        <TableAddButton @click="handleCreate" />
      </template>

      <template #enable="{ row }">
        <a-switch
          :checked="row.enable === true"
          :loading="row.pending"
          :checked-children="$t('ui.switch.active')"
          :un-checked-children="$t('ui.switch.inactive')"
          @change="
            (checked: any) => handleEnableChanged(row, checked as boolean)
          "
        />
      </template>
      <template #type="{ row }">
        <a-tag :color="taskTypeToColor(row.type)">
          {{ taskTypeToName(row.type) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>

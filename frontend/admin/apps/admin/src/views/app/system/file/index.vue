<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { LucideFileDownload, LucideTrash2 } from '@vben/icons';

import { notification, Upload } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  downloadFile,
  fetchListFiles,
  type storageservicev1_File as File,
  ossProviderColor,
  ossProviderLabel,
  PaginationQuery,
  uploadFile,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableExportButton from '#/components/TableExportButton.vue';

import FileDrawer from './file-drawer.vue';

const formOptions: VbenFormProps = {
  // Expanded by default
  collapsed: false,
  // Controls whether the form shows the collapse button
  showCollapseButton: false,
  // Whether to submit the form when pressing Enter
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'saveFileName',
      label: $t('page.file.saveFileName'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<File> = {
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

        return await fetchListFiles(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: page.pageSize },
            formValues,
            orderBy: ['-created_at'],
          }),
        );
      },
    },
  },

  columns: [
    { title: $t('ui.table.seq'), field: 'id', width: 50 },
    { title: $t('page.file.fileName'), field: 'fileName' },
    { title: $t('page.file.saveFileName'), field: 'saveFileName' },
    { title: $t('page.file.fileDirectory'), field: 'fileDirectory' },
    {
      title: $t('page.file.size'),
      field: 'sizeFormat',
    },
    {
      title: $t('page.file.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 140,
    },
    {
      title: $t('page.file.provider'),
      field: 'provider',
      fixed: 'right',
      slots: { default: 'provider' },
      width: 90,
    },
    {
      title: $t('page.file.createdAt'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 180,
    },
  ],
};

const exportFetcher = (page: number, pageSize: number) =>
  fetchListFiles(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer] = useVbenDrawer({
  // Connect the extracted component
  connectedComponent: FileDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // Reload grid data when closed
      gridApi.reload();
    }
  },
});

async function handleUploadFile(options: any) {
  const { file, onSuccess, onError, onProgress } = options;

  try {
    const res = await uploadFile(
      'images',
      'temp',
      file,
      'post',
      (progressEvent: any) => {
        // Upload progress: axios progressEvent provides loaded/total; convert to the { percent } required by antd Upload
        if (
          onProgress &&
          progressEvent &&
          progressEvent.total > 0 &&
          progressEvent.loaded <= progressEvent.total
        ) {
          const percent = Math.round(
            (progressEvent.loaded / progressEvent.total) * 100,
          );
          try {
            onProgress({ percent });
          } catch {
            // Ignore errors inside the callback
          }
        }
      },
    );

    onSuccess?.(res ?? {}, file);

    await gridApi.reload();

    notification.success({
      message: $t('ui.notification.upload_success'),
    });
  } catch (error) {
    console.error('file upload failed', error);

    try {
      onError?.(error, file);
    } catch {}

    notification.error({
      message: $t('ui.notification.upload_failed'),
    });
  }
}

function handleDownloadFile(row: any) {
  console.log('download file', row);
  downloadFile(row.id, true);
}

/* delete */
async function handleDelete(row: any) {
  console.log('delete', row);

  try {
    await apiClient.fileService.Delete({ id: row.id });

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
      icon: h(LucideFileDownload),
      onClick: handleDownloadFile,
    },
    {
      key: 'delete',
      label: $t('common.delete'),
      icon: h(LucideTrash2),
      danger: true,
      confirm: {
        title: $t('ui.text.do_you_want_delete', {
          moduleName: $t('page.file.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.system.file')">
      <template #toolbar-tools>
        <Upload :multiple="false" :custom-request="handleUploadFile">
          <a-button class="mr-2" type="primary">
            {{ $t('page.file.button.upload') }}
          </a-button>
        </Upload>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="files" />
      </template>
      <template #provider="{ row }">
        <a-tag :color="ossProviderColor(row.provider)">
          {{ ossProviderLabel(row.provider) }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>

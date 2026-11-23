<script lang="ts" setup>
import type { VxeGridProps } from '#/adapter/vxe-table';

import { h } from 'vue';

import { Page, useVbenDrawer, type VbenFormProps } from '@vben/common-ui';
import { IconifyIcon, LucideFilePenLine, LucideTrash2 } from '@vben/icons';

import { Icon } from '@iconify/vue';
import { notification } from 'ant-design-vue';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  fetchListMenus,
  type permissionservicev1_Menu as Menu,
  menuTypeToColor,
  menuTypeToName,
  PaginationQuery,
  statusList,
  statusToColor,
  statusToName,
} from '#/api';
import { $t } from '#/locales';
import TableActions from '#/components/TableActions.vue';
import type { TableAction } from '#/components/TableActions.vue';
import TableAddButton from '#/components/TableAddButton.vue';
import TableExportButton from '#/components/TableExportButton.vue';
import { getRandomColor } from '#/utils/color';

import MenuDrawer from './menu-drawer.vue';


/**
 * Front-end filtering of menu title keywords.
 * Titles cannot be searched on the server: meta.title stores an i18n key or source-language text, and only the
 * front end knows the translated text users see; go-crud also has a flaw binding filter values for meta.* JSONB paths
 * (the value is dropped to an empty string, making CONTAINS always true / EQ always false), so we match on the front end
 * using "what you see is what you search": translated text + original text + route name via contains; matched rows are
 * kept with their ancestor chain so vxe's treeConfig.transform can rebuild the tree.
 */
function filterMenusByTitle(items: Menu[], keyword?: string): Menu[] {
  const kw = (keyword ?? '').trim().toLowerCase();
  if (!kw) return items;
  const byId = new Map<number, Menu>(
    items.map((item) => [item.id as number, item]),
  );
  const keep = new Set<number>();
  for (const item of items) {
    const title = item.meta?.title ?? '';
    const haystack = [$t(title), title, item.name ?? '']
      .join('\n')
      .toLowerCase();
    if (!haystack.includes(kw)) continue;
    keep.add(item.id as number);
    let parentId = item.parentId;
    while (parentId != null && !keep.has(parentId)) {
      keep.add(parentId);
      parentId = byId.get(parentId)?.parentId;
    }
  }
  return items.filter((item) => keep.has(item.id as number));
}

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
      fieldName: 'name',
      label: $t('page.menu.name'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('ui.table.status'),
      componentProps: {
        options: statusList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
  ],
};

const gridOptions: VxeGridProps<Menu> = {
  toolbarConfig: {
    custom: true,
    export: true,
    // import: true,
    refresh: true,
    zoom: true,
  },
  exportConfig: {},
  pagerConfig: {
    enabled: false,
  },
  rowConfig: {
    isHover: true,
  },

  stripe: true,
  height: 'auto',

  treeConfig: {
    parentField: 'parentId',
    rowField: 'id',
    transform: true,
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        // Titles are filtered on the front end (see filterMenusByTitle); the server only receives status;
        // Maximize pageSize to ensure all rows are within the front-end filter scope
        const resp = await fetchListMenus(
          new PaginationQuery({
            paging: { page: page.currentPage, pageSize: 1000 },
            formValues: {
              status: formValues.status,
            },
            orderBy: ['id'],
          }),
        );
        const items = filterMenusByTitle(resp.items ?? [], formValues.name);
        return { ...resp, items, total: items.length };
      },
    },
  },

  columns: [
    {
      title: $t('page.menu.name'),
      field: 'meta.title',
      slots: { default: 'title' },
      width: 180,
      fixed: 'left',
      align: 'left',
      treeNode: true,
    },
    {
      title: $t('page.menu.type'),
      field: 'type',
      slots: { default: 'type' },
      width: 95,
    },
    {
      title: $t('page.menu.authority'),
      field: 'meta.authority',
      align: 'left',
      slots: { default: 'authority' },
    },
    { title: $t('page.menu.path'), field: 'path', align: 'left' },
    { title: $t('page.menu.component'), field: 'component', align: 'left' },
    {
      title: $t('ui.table.status'),
      field: 'status',
      slots: { default: 'status' },
      width: 95,
    },
    { title: $t('ui.table.sortOrder'), field: 'meta.order', width: 70 },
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
  fetchListMenus(new PaginationQuery({ paging: { page, pageSize } }));

const [Grid, gridApi] = useVbenVxeGrid({ gridOptions, formOptions });

const [Drawer, drawerApi] = useVbenDrawer({
  // Connect the extracted component
  connectedComponent: MenuDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // Reload grid data when closed
      gridApi.reload();
    }
  },
});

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
    await apiClient.menuService.Delete({ id: row.id });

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

const expandAll = () => {
  gridApi.grid?.setAllTreeExpand(true);
};

const collapseAll = () => {
  gridApi.grid?.setAllTreeExpand(false);
};

function normalizeAuthority(authority: unknown): string[] {
  if (Array.isArray(authority)) return authority;
  if (typeof authority === 'string') {
    return authority
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean);
  }
  return [];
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
          moduleName: $t('page.menu.moduleName'),
        }),
      },
      onClick: handleDelete,
    },
  ];
}
</script>

<template>
  <Page auto-content-height>
    <Grid :table-title="$t('menu.permission.menu')">
      <template #toolbar-tools>
        <a-button class="mr-2" @click="expandAll">
          {{ $t('ui.tree.expand_all') }}
        </a-button>
        <a-button class="mr-2" @click="collapseAll">
          {{ $t('ui.tree.collapse_all') }}
        </a-button>
        <TableExportButton :fetcher="exportFetcher" :columns="gridOptions.columns" filename="menus" />
        <TableAddButton @click="handleCreate" />
      </template>
      <template #title="{ row }">
        <div class="flex w-full items-center gap-1">
          <div class="size-5 flex-shrink-0">
            <IconifyIcon
              v-if="row.type === 'button'"
              icon="carbon:security"
              class="size-full"
            />
            <IconifyIcon
              v-else-if="row.meta?.icon"
              :icon="row.meta?.icon || 'carbon:circle-dash'"
              class="size-full"
            />
          </div>
          <span class="flex-auto">{{ $t(row.meta?.title) }}</span>
          <div class="items-center justify-end"></div>
        </div>
      </template>
      <template #icon="{ row }">
        <Icon
          v-if="row.meta.icon !== undefined"
          :icon="row.meta.icon"
          class="mr-1 size-4 flex-shrink-0"
        />
      </template>
      <template #status="{ row }">
        <a-tag :color="statusToColor(row.status)">
          {{ statusToName(row.status) }}
        </a-tag>
      </template>
      <template #type="{ row }">
        <a-tag :color="menuTypeToColor(row.type)">
          {{ menuTypeToName(row.type) }}
        </a-tag>
      </template>
      <template #authority="{ row }">
        <a-tag
          v-for="auth in normalizeAuthority(row.meta?.authority)"
          :key="auth"
          class="mb-1 mr-1"
          :style="{
            backgroundColor: getRandomColor(auth),
            color: '#333',
            border: 'none',
          }"
        >
          {{ auth }}
        </a-tag>
      </template>
      <template #action="{ row }">
        <TableActions :row="row" :actions="buildRowActions()" />
      </template>
    </Grid>
    <Drawer />
  </Page>
</template>

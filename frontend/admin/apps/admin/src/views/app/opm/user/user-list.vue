<script lang="ts" setup>
import type { VxeGridListeners, VxeGridProps } from '#/adapter/vxe-table';

import { h, ref } from 'vue';

import { useVbenDrawer, useVbenModal, type VbenFormProps } from '@vben/common-ui';
import {
  LucideFilePenLine,
  LucideInfo,
  LucideKeyRound,
  LucideTrash2,
} from '@vben/icons';

import { message, Modal, notification } from 'ant-design-vue';
import * as XLSX from 'xlsx';

import { useVbenVxeGrid } from '#/adapter/vxe-table';
import {
  apiClient,
  fetchListPositions,
  fetchListRoles,
  fetchListUsers,
  genderToColor,
  genderToName,
  PaginationQuery,
  type identityservicev1_User as User,
  userStatusList,
  userStatusToColor,
  userStatusToName,
} from '#/api';
import { $t } from '#/locales';
import { router } from '#/router';
import { getRandomColor } from '#/utils/color';
import { useUserViewStore } from '#/views/app/opm/user/user-view.state';

import EditPasswordModal from './detail/components/edit-password-modal.vue';
import UserDrawer from './user-drawer.vue';

const userViewStore = useUserViewStore();

const formOptions: VbenFormProps = {
  // Expanded by default
  collapsed: true,
  // Controls whether the form shows the collapse button
  showCollapseButton: true,
  // Whether to submit the form when pressing Enter
  submitOnEnter: true,
  schema: [
    {
      component: 'Input',
      fieldName: 'username',
      label: $t('page.user.form.username'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'realname',
      label: $t('page.user.form.realname'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Input',
      fieldName: 'mobile',
      label: $t('page.user.form.mobile'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
    {
      component: 'Select',
      fieldName: 'status',
      label: $t('page.user.form.status'),
      componentProps: {
        options: userStatusList,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
      },
    },
    {
      component: 'ApiSelect',
      fieldName: 'roleId',
      label: $t('page.user.form.role'),
      componentProps: {
        allowClear: true,
        showSearch: true,
        placeholder: $t('ui.placeholder.select'),
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: { name: string; path: string }[]) => {
          return data.map((item: any) => ({
            label: item.name,
            value: item.id,
          }));
        },
        api: async () => {
          const result = await fetchListRoles(
            new PaginationQuery({
              formValues: {
                status: 'ON',
                type__not: 'TEMPLATE',
              },
            }),
          );
          return result.items;
        },
      },
    },
    {
      component: 'ApiSelect',
      fieldName: 'positionId',
      label: $t('page.user.form.position'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        showSearch: true,
        alwaysLoad: true,
        immediate: true,
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: { name: string; path: string }[]) => {
          return data.map((item: any) => ({
            label: item.name,
            value: item.id,
          }));
        },
        api: async () => {
          const result = await fetchListPositions(
            new PaginationQuery({
              formValues: {
                status: 'ON',
              },
            }),
          );
          return result.items;
        },
      },
    },
  ],
};

const gridOptions: VxeGridProps<User> = {
  height: 'auto',
  stripe: true,
  autoResize: true,
  toolbarConfig: {
    custom: true,
    export: true,
    import: false,
    refresh: true,
    zoom: true,
  },
  exportConfig: {},
  pagerConfig: {},
  rowConfig: {
    isHover: true,
    resizable: true,
  },
  resizableConfig: {},
  tooltipConfig: {
    showAll: true,
    enterable: true,
    contentMethod: ({ column, row }) => {
      const { field } = column;
      if (field === 'roleNames') {
        return `${row[field]}`;
      }
      // Other cells use the default behavior
      return null;
    },
  },

  proxyConfig: {
    ajax: {
      query: async ({ page }, formValues) => {
        // console.log('query:', filters, form, formValues);
        return userViewStore.fetchUserList(
          page.currentPage,
          page.pageSize,
          formValues,
        );
      },
    },
  },

  columns: [
    { title: $t('ui.table.seq'), type: 'seq', width: 50 },
    { title: $t('page.user.table.username'), field: 'username', width: 120 },
    { title: $t('page.user.table.realname'), field: 'realname', width: 100 },
    { title: $t('page.user.table.nickname'), field: 'nickname', width: 100 },
    { title: $t('page.user.table.email'), field: 'email', width: 160 },
    { title: $t('page.user.table.mobile'), field: 'mobile', width: 130 },
    {
      title: $t('page.user.table.positionId'),
      field: 'positionNames',
      slots: { default: 'position' },
      width: 130,
    },
    {
      title: $t('page.user.table.roleId'),
      field: 'roleNames',
      slots: { default: 'role' },
      width: 100,
      showOverflow: 'tooltip',
    },
    {
      title: $t('page.user.table.status'),
      field: 'status',
      width: 95,
      slots: { default: 'status' },
    },
    {
      title: $t('page.user.table.lastLoginAt'),
      field: 'lastLoginAt',
      formatter: 'formatDateTime',
      width: 160,
    },
    {
      title: $t('ui.table.createdAt'),
      field: 'createdAt',
      formatter: 'formatDateTime',
      width: 160,
    },
    { title: $t('ui.table.remark'), field: 'remark', width: 250 },

    {
      title: $t('ui.table.action'),
      field: 'action',
      fixed: 'right',
      slots: { default: 'action' },
      width: 160,
    },
  ],
};

const gridEvents: VxeGridListeners<User> = {
  cellDblclick: ({ row }) => {
    // console.log(`cell-click: ${row.id}`);
    handleDetail(row);
  },
};

const [Grid, gridApi] = useVbenVxeGrid({
  gridOptions,
  formOptions,
  gridEvents,
});

const [Drawer, drawerApi] = useVbenDrawer({
  // Connect the extracted component
  connectedComponent: UserDrawer,

  onOpenChange(isOpen: boolean) {
    if (!isOpen) {
      // Reload grid data when closed
      gridApi.reload();
    }
  },
});

// Ganti password akun langsung dari kolom aksi.
const [PasswordModal, passwordModalApi] = useVbenModal({
  connectedComponent: EditPasswordModal,
});

function handleEditPassword(row: any) {
  passwordModalApi.setData({ userId: row.id }).open();
}

/* Open the modal */
function openDrawer(create: boolean, row?: any) {
  drawerApi.setData({
    create,
    row,
  });

  drawerApi.open();
}

// ==================== Import akun dari Excel ====================
const importOpen = ref(false);
const importing = ref(false);
const importRows = ref<Record<string, string>[]>([]);
const importFileName = ref('');
const importColumns = [
  'username', 'password', 'realname', 'nickname', 'email', 'mobile', 'status',
];

function downloadTemplate() {
  const ws = XLSX.utils.aoa_to_sheet([
    importColumns,
    ['operator1', 'rahasia123', 'Operator Gudang', 'Operator', 'operator@fcl.local', '08123456789', 'NORMAL'],
  ]);
  const wb = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(wb, ws, 'Users');
  XLSX.writeFile(wb, 'template-akun-user.xlsx');
  message.success('Template berhasil diunduh');
}

async function pickImportFile(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  importFileName.value = file.name;
  try {
    const isCsv = /\.csv$/i.test(file.name);
    const wb = isCsv
      ? XLSX.read(await file.text(), { type: 'string' })
      : XLSX.read(await file.arrayBuffer(), { type: 'array' });
    const name = wb.SheetNames[0];
    if (!name || !wb.Sheets[name]) throw new Error('File tidak punya sheet');
    const matrix = XLSX.utils.sheet_to_json<string[]>(wb.Sheets[name], { header: 1, defval: '' });
    if (matrix.length < 2) throw new Error('File kosong atau tidak ada baris data');
    const headers = (matrix[0] ?? []).map((v) => String(v ?? '').trim().toLowerCase());
    importRows.value = matrix.slice(1)
      .filter((r) => Array.isArray(r) && r.some((v) => String(v ?? '').trim()))
      .map((r) => {
        const row: Record<string, string> = {};
        headers.forEach((key, i) => {
          if (key) row[key] = String(r[i] ?? '').trim();
        });
        return row;
      });
    message.success(`${importRows.value.length} baris terbaca`);
  } catch (err: any) {
    importRows.value = [];
    notification.error({ message: 'Gagal membaca file', description: err?.message });
  }
}

async function submitImport() {
  const rows = importRows.value.filter((r) => {
    const username = String(r.username ?? '').trim();
    const password = String(r.password ?? '').trim();
    return username.length > 0 && password.length > 0;
  });
  if (!rows.length) {
    message.warning('Tidak ada baris valid (username & password wajib)');
    return;
  }
  importing.value = true;
  let ok = 0;
  let skipped = 0;
  const failed: string[] = [];
  // Import ulang aman: username yang sudah ada dilewati.
  const existingUsernames = new Set<string>();
  try {
    const current = await fetchListUsers(new PaginationQuery({ paging: { page: 1, pageSize: 10000 } }));
    (current.items ?? []).forEach((u: any) => {
      const name = String(u.username ?? '').trim().toLowerCase();
      if (name) existingUsernames.add(name);
    });
  } catch {
    /* abaikan kalau gagal memuat daftar user */
  }
  // email & mobile punya index unik di DB. Template lama sering mengisi nilai
  // yang sama untuk semua baris, jadi duplikat dibuat unik/dikosongkan di sini.
  const usedEmails = new Set<string>();
  const usedMobiles = new Set<string>();
  try {
    for (const r of rows) {
      try {
        const uname = String(r.username).trim();
        const ukey = uname.toLowerCase();
        if (existingUsernames.has(ukey)) {
          skipped++;
          continue;
        }
        existingUsernames.add(ukey);

        const statusRaw = String(r.status ?? '').trim().toLowerCase();
        // User status enum is NORMAL/DISABLED. Accept the old ON/OFF template values too.
        const status =
          statusRaw === 'off' || statusRaw === 'disabled' || statusRaw === '0'
            ? 'DISABLED'
            : 'NORMAL';

        const data: Record<string, any> = {
          username: String(r.username).trim(),
          status,
        };
        const realname = String(r.realname ?? '').trim();
        const nickname = String(r.nickname ?? '').trim();
        const email = String(r.email ?? '').trim();
        const mobile = String(r.mobile ?? '').trim();
        if (realname) data.realname = realname;
        if (nickname) data.nickname = nickname;
        // Email harus unik: kalau kosong/duplikat, generate dari username.
        const emailKey = email.toLowerCase();
        if (emailKey && !usedEmails.has(emailKey)) {
          data.email = email;
          usedEmails.add(emailKey);
        } else {
          const generated = `${data.username}@user.local`;
          data.email = generated;
          usedEmails.add(generated.toLowerCase());
        }
        // Mobile juga unik: duplikat/kosong dibiarkan NULL.
        const mobileKey = mobile.replace(/\D/g, '');
        if (mobileKey && !usedMobiles.has(mobileKey)) {
          data.mobile = mobile;
          usedMobiles.add(mobileKey);
        }

        await apiClient.userService.Create({
          data: data as any,
          password: String(r.password).trim(),
        });
        ok++;
      } catch (err: any) {
        failed.push(`${r.username}: ${err?.message ?? 'gagal'}`);
      }
    }
    notification.success({
      message: 'Import selesai',
      description: `${ok} akun dibuat, ${skipped} dilewati (sudah ada), ${failed.length} gagal`,
    });
    if (failed.length) {
      Modal.warning({ title: `${failed.length} akun gagal`, content: failed.slice(0, 10).join('\n'), width: 480 });
    }
    if (ok > 0) {
      importOpen.value = false;
      importRows.value = [];
      await gridApi.reload();
    }
  } finally {
    importing.value = false;
  }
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
    await apiClient.userService.Delete({ id: row.id });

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

/* Details */
function handleDetail(row: any) {
  router.push(`/opm/users/detail/${row.id}`);
}


</script>

<template>
  <Grid :table-title="$t('menu.opm.user')">
    <template #toolbar-tools>
      <a-button size="small" @click="downloadTemplate">Template Excel</a-button>
      <a-button size="small" @click="importOpen = true">Import Excel</a-button>
      <a-button type="primary" size="small" @click="handleCreate">
        {{ $t('page.user.button.create') }}
      </a-button>
    </template>
    <template #status="{ row }">
      <a-tag :color="userStatusToColor(row.status)">
        {{ userStatusToName(row.status) }}
      </a-tag>
    </template>
    <template #gender="{ row }">
      <a-tag :color="genderToColor(row.gender)">
        {{ genderToName(row.gender) }}
      </a-tag>
    </template>
    <template #role="{ row }">
      <div>
        <a-tag
          v-for="role in row.roleNames"
          :key="role"
          class="mb-1 mr-1"
          :style="{
            backgroundColor: getRandomColor(role), // Random background color
            color: '#333', // Dark text (suited for a light background)
            border: 'none', // Optional: remove the border for a cleaner look
          }"
        >
          {{ role }}
        </a-tag>
      </div>
    </template>
    <template #position="{ row }">
      <div>
        <a-tag
          v-for="position in row.positionNames"
          :key="position"
          class="mb-1 mr-1"
          :style="{
            backgroundColor: getRandomColor(position), // Random background color
            color: '#333', // Dark text (suited for a light background)
            border: 'none', // Optional: remove the border for a cleaner look
          }"
        >
          {{ position }}
        </a-tag>
      </div>
    </template>
    <template #action="{ row }">
      <a-button
        type="link"
        :icon="h(LucideInfo)"
        @click.stop="handleDetail(row)"
      />

      <a-button
        type="link"
        :icon="h(LucideKeyRound)"
        :title="$t('page.user.button.editPassword')"
        @click.stop="handleEditPassword(row)"
      />

      <a-button
        type="link"
        :icon="h(LucideFilePenLine)"
        @click.stop="handleEdit(row)"
      />
      <a-popconfirm
        :cancel-text="$t('ui.button.cancel')"
        :ok-text="$t('ui.button.ok')"
        :title="
          $t('ui.text.do_you_want_delete', {
            moduleName: $t('page.user.moduleName'),
          })
        "
        @confirm="handleDelete(row)"
      >
        <a-button danger type="link" :icon="h(LucideTrash2)" />
      </a-popconfirm>
    </template>
  </Grid>
  <Drawer />
  <PasswordModal />

  <a-modal
    v-model:open="importOpen"
    title="Import Akun dari Excel"
    :width="720"
    ok-text="Import"
    cancel-text="Batal"
    :confirm-loading="importing"
    @ok="submitImport"
  >
    <div class="import-info">
      <p>
        Kolom: <b>username</b>, <b>password</b>, <b>realname</b>,
        <b>nickname</b>, <b>email</b>, <b>mobile</b>, <b>status</b> (NORMAL/DISABLED, ON/OFF juga diterima).
        Username &amp; password wajib. Email &amp; mobile boleh kosong;
        email duplikat otomatis dibuat unik dari username, mobile duplikat dikosongkan.
      </p>
      <a-button size="small" @click="downloadTemplate">Download Template</a-button>
    </div>
    <input type="file" accept=".xlsx,.xls,.csv" @change="pickImportFile" />
    <div v-if="importFileName" class="import-file">
      {{ importFileName }} · {{ importRows.length }} baris
    </div>
    <div v-if="importRows.length" class="import-preview">
      <table>
        <thead>
          <tr><th v-for="c in importColumns" :key="c">{{ c }}</th></tr>
        </thead>
        <tbody>
          <tr v-for="(r, i) in importRows.slice(0, 8)" :key="i">
            <td v-for="c in importColumns" :key="c">{{ r[c] || '-' }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </a-modal>
</template>

<style scoped>
.import-info {
  background: hsl(var(--muted) / 0.5);
  padding: 10px;
  border-radius: 8px;
  margin-bottom: 10px;
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.import-info p { margin: 0; }
.import-file { margin-top: 8px; font-size: 12px; font-weight: 700; }
.import-preview { margin-top: 10px; max-height: 260px; overflow: auto; border: 1px solid hsl(var(--border)); border-radius: 8px; }
.import-preview table { width: 100%; border-collapse: collapse; font-size: 11px; }
.import-preview th,
.import-preview td { padding: 5px 7px; text-align: left; border-bottom: 1px solid hsl(var(--border)); }
.import-preview th { background: hsl(var(--muted) / 0.6); }
</style>

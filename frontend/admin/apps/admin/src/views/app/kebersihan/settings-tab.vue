<script lang="ts" setup>
/** Tab Pengaturan (Admin): kelola warehouse, area, aset, item ceklist, dan pengguna. */
import { computed, reactive, ref } from 'vue';

import { LucideFilePenLine, LucidePlus, LucideRefreshCw, LucideTrash2 } from '@vben/icons';

import { message } from 'ant-design-vue';

import {
  activeKaryawan,
  areas,
  areasByWh,
  asets,
  ceklistItems,
  confirmDelete,
  deleteSetting,
  saveSetting,
  syncUsersFromKaryawan,
  users,
  warehouses,
  type SettingEntity,
} from './kebersihan-core';

const settingSubTab = ref<SettingEntity>('warehouse');
const settingModalOpen = ref(false);
const settingSaving = ref(false);
const settingEntity = ref<SettingEntity>('warehouse');
const settingForm = reactive<Record<string, any>>({});
const syncingUsers = ref(false);

const entityLabels: Record<SettingEntity, string> = {
  warehouse: 'Warehouse',
  area: 'Area',
  aset: 'Aset',
  item: 'Item Ceklist',
  pengguna: 'Pengguna',
};

function defaultsFor(entity: SettingEntity): Record<string, any> {
  if (entity === 'warehouse') {
    return { nama: '', kode: '', alamat: '', status: 'Aktif' };
  }
  if (entity === 'area') {
    return { warehouseId: '', nama: '', kategori: '', urutan: '', status: 'Aktif' };
  }
  if (entity === 'aset') {
    return { warehouseId: '', areaId: '', nama: '', kode: '', kategori: '', lokasi: '', status: 'Aktif' };
  }
  if (entity === 'item') {
    return { jenis: 'Kebersihan', nama: '', urutan: '', aktif: '1' };
  }
  return { nama: '', peran: 'Petugas', warehouseId: '', kontak: '', aktif: '1', karyawanId: '' };
}

function openSettingForm(entity: SettingEntity, row?: Record<string, any>) {
  settingEntity.value = entity;
  for (const k of Object.keys(settingForm)) delete settingForm[k];
  const base = defaultsFor(entity);
  Object.assign(settingForm, base);
  if (row) {
    settingForm.id = row.id;
    for (const k of Object.keys(base)) {
      if (row[k] !== undefined && row[k] !== null) {
        settingForm[k] = String(row[k]);
      }
    }
    if (entity === 'item' || entity === 'pengguna') {
      settingForm.aktif = String(row.aktif ?? '1') === '0' ? '0' : '1';
    }
  }
  settingModalOpen.value = true;
}

const settingAreaOptions = computed(() => areasByWh(settingForm.warehouseId));

function onSettingWhChange() {
  settingForm.areaId = '';
}

function onPenggunaKaryawanChange() {
  const k = activeKaryawan.value.find((item) => String(item.id) === String(settingForm.karyawanId));
  if (!k) return;
  settingForm.nama = String(k.nama || '');
  settingForm.kontak = String(k.telepon || k.email || '');
}

async function handleSyncKaryawan() {
  syncingUsers.value = true;
  try {
    const res = await syncUsersFromKaryawan();
    message.success(`Sinkron selesai: ${res.added} pengguna ditambahkan, ${res.updated} diperbarui`);
  } catch (err: any) {
    message.warning(err?.message || 'Gagal sinkron dengan data Karyawan');
  } finally {
    syncingUsers.value = false;
  }
}

async function submitSetting() {
  settingSaving.value = true;
  try {
    await saveSetting(settingEntity.value, { ...settingForm });
    settingModalOpen.value = false;
    message.success(`${entityLabels[settingEntity.value]} berhasil disimpan`);
  } catch (err: any) {
    message.warning(err?.message || 'Gagal menyimpan data');
  } finally {
    settingSaving.value = false;
  }
}

function handleDelete(entity: SettingEntity, row: Record<string, any>) {
  confirmDelete(
    `Hapus ${entityLabels[entity]}?`,
    `${row.nama || ''} akan dihapus permanen.`,
    async () => {
      await deleteSetting(entity, row);
    },
  );
}

function whName(id: unknown): string {
  return warehouses.value.find((w) => String(w.id) === String(id))?.nama || '-';
}
function areaName(id: unknown): string {
  return areas.value.find((a) => String(a.id) === String(id))?.nama || '-';
}
</script>

<template>
  <div class="kb-tab-body">
    <div class="kb-subtabs">
      <button type="button" :class="{ active: settingSubTab === 'warehouse' }" @click="settingSubTab = 'warehouse'">
        Warehouse ({{ warehouses.length }})
      </button>
      <button type="button" :class="{ active: settingSubTab === 'area' }" @click="settingSubTab = 'area'">
        Area ({{ areas.length }})
      </button>
      <button type="button" :class="{ active: settingSubTab === 'aset' }" @click="settingSubTab = 'aset'">
        Aset ({{ asets.length }})
      </button>
      <button type="button" :class="{ active: settingSubTab === 'item' }" @click="settingSubTab = 'item'">
        Item Ceklist ({{ ceklistItems.length }})
      </button>
      <button type="button" :class="{ active: settingSubTab === 'pengguna' }" @click="settingSubTab = 'pengguna'">
        Pengguna ({{ users.length }})
      </button>
    </div>

    <div class="kb-toolbar">
      <div>
        <div class="kb-toolbar-title">Pengaturan {{ entityLabels[settingSubTab] }}</div>
        <div class="kb-muted">Data master untuk Report Warehouse &amp; Maintenance.</div>
      </div>
      <div class="kb-toolbar-actions">
        <button
          v-if="settingSubTab === 'pengguna'"
          type="button"
          class="kb-btn"
          :disabled="syncingUsers"
          @click="handleSyncKaryawan"
        >
          <LucideRefreshCw :size="14" /> {{ syncingUsers ? 'Menyinkronkan...' : 'Sinkron dari Karyawan' }}
        </button>
        <button type="button" class="kb-btn kb-btn-primary" @click="openSettingForm(settingSubTab)">
          <LucidePlus :size="14" /> Tambah {{ entityLabels[settingSubTab] }}
        </button>
      </div>
    </div>

    <!-- Warehouse -->
    <div v-if="settingSubTab === 'warehouse'" class="kb-table-wrap">
      <table class="kb-table">
        <thead>
          <tr><th>Nama</th><th>Kode</th><th>Alamat</th><th>Status</th><th>Aksi</th></tr>
        </thead>
        <tbody>
          <tr v-for="row in warehouses" :key="row.id">
            <td><b>{{ row.nama }}</b></td>
            <td>{{ row.kode || '-' }}</td>
            <td>{{ row.alamat || '-' }}</td>
            <td><span class="kb-badge" :class="row.status === 'Nonaktif' ? 'gray' : 'green'">{{ row.status || 'Aktif' }}</span></td>
            <td class="kb-table-actions">
              <button type="button" class="kb-btn kb-btn-sm" @click="openSettingForm('warehouse', row)"><LucideFilePenLine :size="13" /> Edit</button>
              <button type="button" class="kb-btn kb-btn-sm kb-btn-danger" @click="handleDelete('warehouse', row)"><LucideTrash2 :size="13" /></button>
            </td>
          </tr>
          <tr v-if="!warehouses.length"><td colspan="5" class="kb-empty">Belum ada data.</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Area -->
    <div v-else-if="settingSubTab === 'area'" class="kb-table-wrap">
      <table class="kb-table">
        <thead>
          <tr><th>Warehouse</th><th>Nama Area</th><th>Kategori</th><th>Urutan</th><th>Status</th><th>Aksi</th></tr>
        </thead>
        <tbody>
          <tr v-for="row in areas" :key="row.id">
            <td>{{ whName(row.warehouseId) }}</td>
            <td><b>{{ row.nama }}</b></td>
            <td>{{ row.kategori || '-' }}</td>
            <td>{{ row.urutan || '-' }}</td>
            <td><span class="kb-badge" :class="row.status === 'Nonaktif' ? 'gray' : 'green'">{{ row.status || 'Aktif' }}</span></td>
            <td class="kb-table-actions">
              <button type="button" class="kb-btn kb-btn-sm" @click="openSettingForm('area', row)"><LucideFilePenLine :size="13" /> Edit</button>
              <button type="button" class="kb-btn kb-btn-sm kb-btn-danger" @click="handleDelete('area', row)"><LucideTrash2 :size="13" /></button>
            </td>
          </tr>
          <tr v-if="!areas.length"><td colspan="6" class="kb-empty">Belum ada data.</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Aset -->
    <div v-else-if="settingSubTab === 'aset'" class="kb-table-wrap">
      <table class="kb-table">
        <thead>
          <tr><th>Warehouse</th><th>Area</th><th>Nama Aset</th><th>Kode</th><th>Kategori</th><th>Lokasi</th><th>Status</th><th>Aksi</th></tr>
        </thead>
        <tbody>
          <tr v-for="row in asets" :key="row.id">
            <td>{{ whName(row.warehouseId) }}</td>
            <td>{{ areaName(row.areaId) }}</td>
            <td><b>{{ row.nama }}</b></td>
            <td>{{ row.kode || '-' }}</td>
            <td>{{ row.kategori || '-' }}</td>
            <td>{{ row.lokasi || '-' }}</td>
            <td><span class="kb-badge" :class="row.status === 'Nonaktif' ? 'gray' : 'green'">{{ row.status || 'Aktif' }}</span></td>
            <td class="kb-table-actions">
              <button type="button" class="kb-btn kb-btn-sm" @click="openSettingForm('aset', row)"><LucideFilePenLine :size="13" /> Edit</button>
              <button type="button" class="kb-btn kb-btn-sm kb-btn-danger" @click="handleDelete('aset', row)"><LucideTrash2 :size="13" /></button>
            </td>
          </tr>
          <tr v-if="!asets.length"><td colspan="8" class="kb-empty">Belum ada data.</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Item ceklist -->
    <div v-else-if="settingSubTab === 'item'" class="kb-table-wrap">
      <table class="kb-table">
        <thead>
          <tr><th>Jenis</th><th>Nama Item</th><th>Urutan</th><th>Aktif</th><th>Aksi</th></tr>
        </thead>
        <tbody>
          <tr v-for="row in ceklistItems" :key="row.id">
            <td><span class="kb-badge indigo">{{ row.jenis }}</span></td>
            <td><b>{{ row.nama }}</b></td>
            <td>{{ row.urutan || '-' }}</td>
            <td><span class="kb-badge" :class="String(row.aktif ?? '1') === '0' ? 'gray' : 'green'">{{ String(row.aktif ?? '1') === '0' ? 'Nonaktif' : 'Aktif' }}</span></td>
            <td class="kb-table-actions">
              <button type="button" class="kb-btn kb-btn-sm" @click="openSettingForm('item', row)"><LucideFilePenLine :size="13" /> Edit</button>
              <button type="button" class="kb-btn kb-btn-sm kb-btn-danger" @click="handleDelete('item', row)"><LucideTrash2 :size="13" /></button>
            </td>
          </tr>
          <tr v-if="!ceklistItems.length"><td colspan="5" class="kb-empty">Belum ada data.</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Pengguna -->
    <div v-else class="kb-table-wrap">
      <table class="kb-table">
        <thead>
          <tr><th>Nama</th><th>Peran</th><th>Warehouse</th><th>Kontak</th><th>Aktif</th><th>Aksi</th></tr>
        </thead>
        <tbody>
          <tr v-for="row in users" :key="row.id">
            <td><b>{{ row.nama }}</b><span v-if="row.karyawanId" class="kb-badge gray" style="margin-left: 6px">Karyawan</span></td>
            <td><span class="kb-badge indigo">{{ row.peran }}</span></td>
            <td>{{ whName(row.warehouseId) }}</td>
            <td>{{ row.kontak || '-' }}</td>
            <td><span class="kb-badge" :class="String(row.aktif ?? '1') === '0' ? 'gray' : 'green'">{{ String(row.aktif ?? '1') === '0' ? 'Nonaktif' : 'Aktif' }}</span></td>
            <td class="kb-table-actions">
              <button type="button" class="kb-btn kb-btn-sm" @click="openSettingForm('pengguna', row)"><LucideFilePenLine :size="13" /> Edit</button>
              <button type="button" class="kb-btn kb-btn-sm kb-btn-danger" @click="handleDelete('pengguna', row)"><LucideTrash2 :size="13" /></button>
            </td>
          </tr>
          <tr v-if="!users.length"><td colspan="6" class="kb-empty">Belum ada data.</td></tr>
        </tbody>
      </table>
    </div>

    <a-modal
      v-model:open="settingModalOpen"
      :footer="null"
      :width="620"
      wrap-class-name="kb-modal-wrap"
      :title="`${settingForm.id ? 'Edit' : 'Tambah'} ${entityLabels[settingEntity]}`"
    >
      <div class="kb-form">
        <!-- Warehouse -->
        <template v-if="settingEntity === 'warehouse'">
          <div class="kb-field">
            <label>Nama Warehouse <span class="kb-req">*</span></label>
            <input v-model="settingForm.nama" class="kb-input" />
          </div>
          <div class="kb-grid-2">
            <div class="kb-field">
              <label>Kode</label>
              <input v-model="settingForm.kode" class="kb-input" placeholder="WH-01" />
            </div>
            <div class="kb-field">
              <label>Status</label>
              <select v-model="settingForm.status" class="kb-input">
                <option value="Aktif">Aktif</option>
                <option value="Nonaktif">Nonaktif</option>
              </select>
            </div>
          </div>
          <div class="kb-field">
            <label>Alamat</label>
            <textarea v-model="settingForm.alamat" class="kb-input kb-textarea" rows="2" />
          </div>
        </template>

        <!-- Area -->
        <template v-else-if="settingEntity === 'area'">
          <div class="kb-field">
            <label>Warehouse <span class="kb-req">*</span></label>
            <select v-model="settingForm.warehouseId" class="kb-input">
              <option value="">— Pilih Warehouse —</option>
              <option v-for="w in warehouses" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
            </select>
          </div>
          <div class="kb-grid-2">
            <div class="kb-field">
              <label>Nama Area <span class="kb-req">*</span></label>
              <input v-model="settingForm.nama" class="kb-input" placeholder="Loading Dock" />
            </div>
            <div class="kb-field">
              <label>Kategori</label>
              <input v-model="settingForm.kategori" class="kb-input" placeholder="Dock / Penyimpanan" />
            </div>
            <div class="kb-field">
              <label>Urutan</label>
              <input v-model="settingForm.urutan" type="number" class="kb-input" />
            </div>
            <div class="kb-field">
              <label>Status</label>
              <select v-model="settingForm.status" class="kb-input">
                <option value="Aktif">Aktif</option>
                <option value="Nonaktif">Nonaktif</option>
              </select>
            </div>
          </div>
        </template>

        <!-- Aset -->
        <template v-else-if="settingEntity === 'aset'">
          <div class="kb-grid-2">
            <div class="kb-field">
              <label>Warehouse <span class="kb-req">*</span></label>
              <select v-model="settingForm.warehouseId" class="kb-input" @change="onSettingWhChange">
                <option value="">— Pilih Warehouse —</option>
                <option v-for="w in warehouses" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
              </select>
            </div>
            <div class="kb-field">
              <label>Area</label>
              <select v-model="settingForm.areaId" class="kb-input">
                <option value="">— Pilih Area —</option>
                <option v-for="a in settingAreaOptions" :key="a.id" :value="String(a.id)">{{ a.nama }}</option>
              </select>
            </div>
          </div>
          <div class="kb-field">
            <label>Nama Aset <span class="kb-req">*</span></label>
            <input v-model="settingForm.nama" class="kb-input" placeholder="Forklift Toyota 2.5T" />
          </div>
          <div class="kb-grid-2">
            <div class="kb-field">
              <label>Kode</label>
              <input v-model="settingForm.kode" class="kb-input" />
            </div>
            <div class="kb-field">
              <label>Kategori</label>
              <input v-model="settingForm.kategori" class="kb-input" />
            </div>
            <div class="kb-field">
              <label>Lokasi</label>
              <input v-model="settingForm.lokasi" class="kb-input" />
            </div>
            <div class="kb-field">
              <label>Status</label>
              <select v-model="settingForm.status" class="kb-input">
                <option value="Aktif">Aktif</option>
                <option value="Nonaktif">Nonaktif</option>
              </select>
            </div>
          </div>
        </template>

        <!-- Item -->
        <template v-else-if="settingEntity === 'item'">
          <div class="kb-grid-2">
            <div class="kb-field">
              <label>Jenis</label>
              <select v-model="settingForm.jenis" class="kb-input">
                <option value="Kebersihan">Kebersihan</option>
                <option value="Maintenance">Maintenance</option>
                <option value="Security">Security</option>
              </select>
            </div>
            <div class="kb-field">
              <label>Urutan</label>
              <input v-model="settingForm.urutan" type="number" class="kb-input" />
            </div>
          </div>
          <div class="kb-field">
            <label>Nama Item <span class="kb-req">*</span></label>
            <input v-model="settingForm.nama" class="kb-input" placeholder="Lantai bersih dan kering" />
          </div>
          <div class="kb-field">
            <label>Status</label>
            <select v-model="settingForm.aktif" class="kb-input">
              <option value="1">Aktif</option>
              <option value="0">Nonaktif</option>
            </select>
          </div>
        </template>

        <!-- Pengguna -->
        <template v-else>
          <div class="kb-field">
            <label>Singkron dengan Karyawan</label>
            <select v-model="settingForm.karyawanId" class="kb-input" @change="onPenggunaKaryawanChange">
              <option value="">— Pilih Karyawan (opsional) —</option>
              <option v-for="k in activeKaryawan" :key="k.id" :value="String(k.id)">
                {{ k.nama }}{{ k.divisi ? ` — ${k.divisi}` : '' }}{{ k.jabatan ? ` / ${k.jabatan}` : '' }}
              </option>
            </select>
            <div class="kb-muted" style="margin-top: 4px; font-size: 11px">
              Pilih karyawan untuk mengisi Nama &amp; Kontak otomatis dari master Karyawan.
            </div>
          </div>
          <div class="kb-field">
            <label>Nama <span class="kb-req">*</span></label>
            <input v-model="settingForm.nama" class="kb-input" />
          </div>
          <div class="kb-grid-2">
            <div class="kb-field">
              <label>Peran</label>
              <select v-model="settingForm.peran" class="kb-input">
                <option value="Petugas">Petugas / Pelapor</option>
                <option value="Security">Security</option>
                <option value="Teknisi">Teknisi</option>
                <option value="Supervisor">Supervisor</option>
                <option value="Admin">Admin</option>
              </select>
            </div>
            <div class="kb-field">
              <label>Warehouse</label>
              <select v-model="settingForm.warehouseId" class="kb-input">
                <option value="">— Pilih Warehouse —</option>
                <option v-for="w in warehouses" :key="w.id" :value="String(w.id)">{{ w.nama }}</option>
              </select>
            </div>
            <div class="kb-field">
              <label>Kontak</label>
              <input v-model="settingForm.kontak" class="kb-input" />
            </div>
            <div class="kb-field">
              <label>Status</label>
              <select v-model="settingForm.aktif" class="kb-input">
                <option value="1">Aktif</option>
                <option value="0">Nonaktif</option>
              </select>
            </div>
          </div>
        </template>

        <div class="kb-modal-footer">
          <button type="button" class="kb-btn" @click="settingModalOpen = false">Batal</button>
          <button type="button" class="kb-btn kb-btn-primary" :disabled="settingSaving" @click="submitSetting">Simpan</button>
        </div>
      </div>
    </a-modal>
  </div>
</template>

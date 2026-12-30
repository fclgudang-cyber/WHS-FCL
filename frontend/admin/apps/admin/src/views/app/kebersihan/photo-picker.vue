<script lang="ts" setup>
/**
 * PhotoPicker — unggah foto kamera/galeri (JPG/PNG, maks 5 MB, kompres otomatis),
 * mendukung preview, hapus, dan ganti. Maksimal `max` foto (default 5).
 */
import { ref } from 'vue';

import { message } from 'ant-design-vue';

import { fclUploadFile } from '#/api/warehouse';

const props = withDefaults(
  defineProps<{
    disabled?: boolean;
    hint?: string;
    label?: string;
    max?: number;
    min?: number;
    modelValue?: string[];
  }>(),
  { disabled: false, hint: '', label: '', max: 5, min: 0, modelValue: () => [] },
);

const emit = defineEmits<{
  'update:modelValue': [value: string[]];
}>();

const galleryInput = ref<HTMLInputElement | null>(null);
const cameraInput = ref<HTMLInputElement | null>(null);
const replaceIndex = ref<number | null>(null);
const uploading = ref(false);
const previewUrl = ref('');

function loadImage(file: File): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file);
    const img = new Image();
    img.onload = () => {
      URL.revokeObjectURL(url);
      resolve(img);
    };
    img.onerror = () => {
      URL.revokeObjectURL(url);
      reject(new Error('Gambar tidak dapat dibaca'));
    };
    img.src = url;
  });
}

async function compressImage(file: File): Promise<File> {
  const img = await loadImage(file);
  let width = img.naturalWidth || img.width;
  let height = img.naturalHeight || img.height;
  const maxDim = 1280;
  const scale = Math.min(1, maxDim / Math.max(width, height));
  width = Math.max(1, Math.round(width * scale));
  height = Math.max(1, Math.round(height * scale));

  const canvas = document.createElement('canvas');
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext('2d');
  if (!ctx) throw new Error('Browser tidak mendukung kompresi gambar');
  ctx.fillStyle = '#ffffff';
  ctx.fillRect(0, 0, width, height);
  ctx.drawImage(img, 0, 0, width, height);

  const qualities = [0.82, 0.7, 0.58, 0.45];
  let blob: Blob | null = null;
  for (const q of qualities) {
    blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', q));
    if (blob && blob.size <= 3.5 * 1024 * 1024) break;
  }
  if (!blob) throw new Error('Gagal mengompres gambar');
  const base = (file.name || 'foto').replace(/\.[^.]+$/, '');
  return new File([blob], `${base}.jpg`, { type: 'image/jpeg' });
}

function openGallery(index: number | null = null) {
  if (props.disabled) return;
  if (index === null && props.modelValue.length >= props.max) {
    message.warning(`Maksimal ${props.max} foto`);
    return;
  }
  replaceIndex.value = index;
  galleryInput.value?.click();
}

function openCamera() {
  if (props.disabled) return;
  if (props.modelValue.length >= props.max) {
    message.warning(`Maksimal ${props.max} foto`);
    return;
  }
  replaceIndex.value = null;
  cameraInput.value?.click();
}

async function onFileChange(e: Event, replace = false) {
  const input = e.target as HTMLInputElement;
  const files = Array.from(input.files ?? []);
  input.value = '';
  if (!files.length) return;
  uploading.value = true;
  try {
    let urls = [...props.modelValue];
    for (const raw of files) {
      const type = (raw.type || '').toLowerCase();
      if (type !== 'image/jpeg' && type !== 'image/png') {
        message.warning('Hanya foto JPG atau PNG yang diperbolehkan');
        continue;
      }
      if (raw.size > 5 * 1024 * 1024) {
        message.warning(`Ukuran ${raw.name || 'foto'} melebihi 5 MB`);
        continue;
      }
      const compressed = await compressImage(raw);
      const fd = new FormData();
      fd.append('file', compressed, compressed.name);
      fd.append('folder', 'kebersihan');
      const res = await fclUploadFile<{ url?: string }>(fd);
      if (!res?.url) throw new Error('URL foto tidak diterima');
      if (replace && replaceIndex.value !== null) {
        urls[replaceIndex.value] = res.url;
        replaceIndex.value = null;
      } else {
        if (urls.length >= props.max) {
          message.warning(`Maksimal ${props.max} foto`);
          break;
        }
        urls.push(res.url);
      }
    }
    emit('update:modelValue', urls);
  } catch (err: any) {
    message.error(err?.message || 'Gagal mengunggah foto');
  } finally {
    uploading.value = false;
  }
}

function removeAt(index: number) {
  if (props.disabled) return;
  const urls = [...props.modelValue];
  urls.splice(index, 1);
  emit('update:modelValue', urls);
}
</script>

<template>
  <div class="pp-root">
    <div class="pp-head">
      <span class="pp-label">{{ label || 'Foto' }}</span>
      <span class="pp-count" :class="{ warn: min > 0 && modelValue.length < min }">
        {{ modelValue.length }}/{{ max }}<template v-if="min > 0"> · min {{ min }}</template>
      </span>
    </div>
    <div v-if="hint" class="pp-hint">{{ hint }}</div>
    <div class="pp-grid">
      <div v-for="(url, idx) in modelValue" :key="url + idx" class="pp-thumb">
        <img :src="url" alt="Foto" class="pp-img" @click="previewUrl = url" />
        <div v-if="!disabled" class="pp-actions">
          <button type="button" class="pp-act" title="Ganti foto" @click="openGallery(idx)">Ganti</button>
          <button type="button" class="pp-act del" title="Hapus foto" @click="removeAt(idx)">Hapus</button>
        </div>
      </div>
      <div v-if="uploading" class="pp-add pp-loading">Mengunggah…</div>
    </div>
    <div v-if="!disabled" class="pp-btns">
      <button type="button" class="pp-btn" :disabled="uploading" @click="openCamera">📷 Kamera</button>
      <button type="button" class="pp-btn" :disabled="uploading" @click="openGallery()">🖼️ Galeri</button>
    </div>
    <input ref="cameraInput" type="file" accept="image/jpeg,image/png" capture="environment" class="pp-hidden" @change="onFileChange($event, false)" />
    <input ref="galleryInput" type="file" accept="image/jpeg,image/png" multiple class="pp-hidden" @change="onFileChange($event, true)" />

    <div v-if="previewUrl" class="pp-preview" @click="previewUrl = ''">
      <img :src="previewUrl" alt="Preview" class="pp-preview-img" />
      <button type="button" class="pp-preview-close" @click.stop="previewUrl = ''">Tutup</button>
    </div>
  </div>
</template>

<style scoped>
.pp-root { margin-top: 4px; }
.pp-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
.pp-label { font-size: 12px; font-weight: 600; color: hsl(var(--foreground)); }
.pp-count { font-size: 11px; color: hsl(var(--muted-foreground)); }
.pp-count.warn { color: #d97706; font-weight: 700; }
.pp-hint { font-size: 11px; color: hsl(var(--muted-foreground)); margin-top: 2px; }
.pp-grid { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 6px; }
.pp-thumb { position: relative; width: 88px; height: 88px; border-radius: 10px; overflow: hidden; border: 1px solid hsl(var(--border)); background: hsl(var(--muted)); }
.pp-img { width: 100%; height: 100%; object-fit: cover; cursor: zoom-in; display: block; }
.pp-actions { position: absolute; inset: auto 0 0 0; display: flex; gap: 2px; background: rgba(0,0,0,.62); padding: 2px; }
.pp-act { flex: 1; border: 0; background: transparent; color: #fff; font-size: 9px; padding: 3px 0; cursor: pointer; }
.pp-act.del { color: #fecaca; }
.pp-add { width: 88px; height: 88px; border-radius: 10px; border: 1px dashed hsl(var(--border)); display: flex; align-items: center; justify-content: center; font-size: 11px; color: hsl(var(--muted-foreground)); }
.pp-btns { display: flex; gap: 8px; margin-top: 8px; flex-wrap: wrap; }
.pp-btn { border: 1px solid hsl(var(--border)); background: hsl(var(--background)); color: hsl(var(--foreground)); border-radius: 8px; padding: 6px 10px; font-size: 12px; cursor: pointer; }
.pp-btn:disabled { opacity: .6; cursor: wait; }
.pp-hidden { display: none; }
.pp-preview { position: fixed; inset: 0; z-index: 4000; background: rgba(0,0,0,.8); display: flex; align-items: center; justify-content: center; padding: 16px; }
.pp-preview-img { max-width: 100%; max-height: 88vh; border-radius: 8px; }
.pp-preview-close { position: absolute; top: 16px; right: 16px; border: 0; border-radius: 8px; padding: 8px 14px; background: #fff; color: #111; font-weight: 600; cursor: pointer; }
</style>

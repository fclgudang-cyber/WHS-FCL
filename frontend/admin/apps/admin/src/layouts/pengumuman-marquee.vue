<script lang="ts" setup>
/**
 * Pengumuman Text Berjalan (marquee) — menampilkan pengumuman aktif
 * dari tabel `pengumuman` (dikelola di Fitur Admin → Pengumuman).
 */
import { computed, onMounted, ref } from 'vue';

import dayjs from 'dayjs';

import { fclQuery } from '#/api/warehouse';

interface Pengumuman {
  id: string;
  text?: string;
  aktif?: string;
  mulai?: string;
  selesai?: string;
}

const items = ref<Pengumuman[]>([]);

async function load() {
  try {
    items.value = await fclQuery<Pengumuman>('pengumuman', { select: '*', limit: 1000 });
  } catch {
    items.value = [];
  }
}

function isOff(v: unknown): boolean {
  return ['tidak', 'false', '0', 'off', 'no', 'nonaktif'].includes(String(v ?? '').trim().toLowerCase());
}

const active = computed(() => {
  const now = dayjs();
  return items.value.filter((p) => {
    if (isOff(p.aktif)) return false;
    if (!String(p.text ?? '').trim()) return false;
    if (p.mulai && dayjs(p.mulai).isValid() && now.isBefore(dayjs(p.mulai))) return false;
    if (p.selesai && dayjs(p.selesai).isValid() && now.isAfter(dayjs(p.selesai))) return false;
    return true;
  });
});

const track = computed(() => active.value.map((p) => String(p.text).trim()).join('   •   '));

onMounted(load);
</script>

<template>
  <div v-if="track" class="pengumuman-marquee" role="marquee" aria-label="Pengumuman">
    <div class="pengumuman-track"><span>{{ track }}</span></div>
  </div>
</template>

<style scoped>
.pengumuman-marquee {
  width: 100%;
  overflow: hidden;
  white-space: nowrap;
  background: hsl(var(--primary));
  color: hsl(var(--primary-foreground));
  font-size: 12px;
  font-weight: 700;
  padding: 5px 0;
}
.pengumuman-track {
  display: inline-block;
  will-change: transform;
  animation: pengumuman-scroll 25s linear infinite;
}
.pengumuman-marquee:hover .pengumuman-track { animation-play-state: paused; }
@keyframes pengumuman-scroll {
  from { transform: translateX(100vw); }
  to { transform: translateX(-100%); }
}
</style>

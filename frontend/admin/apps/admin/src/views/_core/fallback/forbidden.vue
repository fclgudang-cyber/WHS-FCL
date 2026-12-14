<script lang="ts" setup>
import { Fallback } from '@vben/common-ui';
import { VbenButton } from '@vben-core/shadcn-ui';

import { useAuthStore } from '#/stores';

defineOptions({ name: 'Fallback403' });

const authStore = useAuthStore();
</script>

<template>
  <Fallback
    status="403"
    description="Akun Anda belum diberi hak akses fitur. Hubungi Admin untuk mengatur Hak Akses pada Position Anda."
  >
    <template #action>
      <VbenButton size="lg" @click="authStore.logout()">Keluar</VbenButton>
    </template>
  </Fallback>
</template>

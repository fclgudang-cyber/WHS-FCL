<script setup lang="ts">
import { computed, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { formatDateTime } from '@vben/utils';

import { Avatar, Descriptions, DescriptionsItem } from 'ant-design-vue';

import {
  fetchUser,
  genderToColor,
  genderToName,
  type identityservicev1_User as User,
} from '#/api';
import { getCharColor, getRandomColor } from '#/utils/color';

const props = defineProps({
  userId: { type: Number, default: undefined },
});

const data = ref<User>();

// Get the first letter (defaults to '?')
const getFirstChar = computed(() => {
  if (!data.value?.username) return '?';
  return data.value.username.slice(0, 1).toUpperCase();
});

// Generate a fixed random color based on the first letter
const getAvatarColor = () => {
  return getCharColor(getFirstChar.value);
};

/**
 * Reload user information
 */
async function reload() {
  if (props.userId) {
    data.value = await fetchUser({ id: props.userId });
  }
}

reload();
</script>

<template>
  <Page>
    <!-- Basic info card -->
    <div class="basic-info-container">
      <!-- Avatar and status -->
      <div class="avatar-section">
        <Avatar
          :src="data?.avatar ?? ''"
          class="avatar"
          :style="!data?.avatar ? { backgroundColor: getAvatarColor() } : {}"
        >
          <!-- When the avatar fails to load / there is no avatar, show the name's first letter with placeholder styling -->
          <span class="avatar-placeholder">
            {{ data?.username?.substring(0, 1) || '?' }}
          </span>
        </Avatar>
      </div>

      <!-- Detailed information list -->
      <Descriptions class="info-list">
        <DescriptionsItem :label="$t('page.user.detail.desc.username')">
          {{ data?.username }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.realname')">
          {{ data?.realname }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.nickname')">
          {{ data?.nickname }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.gender')">
          <a-tag :color="genderToColor(data?.gender)">
            {{ genderToName(data?.gender) }}
          </a-tag>
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.roleNames')">
          <a-tag
            v-for="role in data?.roleNames"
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
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.mobile')">
          {{ data?.mobile }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.email')">
          {{ data?.email }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.region')">
          {{ data?.region }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.address')">
          {{ data?.address }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.tenantName')">
          {{ data?.tenantName }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.positionName')">
          <a-tag
            v-for="position in data?.positionNames"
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
        </DescriptionsItem>
        <DescriptionsItem :label="$t('ui.table.createdAt')">
          {{ formatDateTime(data?.createdAt ?? '') }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.lastLoginAt')">
          {{ data?.lastLoginAt }}
        </DescriptionsItem>
        <DescriptionsItem :label="$t('page.user.detail.desc.lastLoginIp')">
          {{ data?.lastLoginIp }}
        </DescriptionsItem>
      </Descriptions>
    </div>
  </Page>
</template>

<style scoped>
.basic-info-container {
  display: flex;
  flex-wrap: wrap; /* Auto wrap on small screens */
  gap: 32px; /* Spacing between the avatar and the info */
  padding: 24px;
}

.avatar-section {
  display: flex;
  flex-direction: column;
  gap: 16px;
  align-items: center;
}

.avatar {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 140px;
  height: 140px;
  overflow: hidden; /* Prevent the avatar or text from overflowing the circle */
  border-radius: 50%; /* Ensure a perfect circle (some components may not be circular by default) */
}

/* First-letter placeholder style: fill the container and center */
.avatar-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;

  /* Fill the entire avatar container */
  width: 100%;
  height: 100%;
  font-size: 85px;
  font-weight: 700;
  line-height: 1; /* Eliminate the vertical offset caused by line height */
  color: #fff;
  text-transform: uppercase; /* Convert to uppercase uniformly for a neater look */
}

.status-badge {
  padding: 4px 12px;
  font-size: 14px;
}

.info-list {
  flex: 1;
  min-width: 400px; /* Prevent squeezing on small screens */
}

/* Description item style optimization */
:deep(.ant-descriptions-item) {
  padding: 12px 0;
}

:deep(.ant-descriptions-item-label) {
  width: 120px;
  font-weight: 500;
}

.mt-4 {
  margin-top: 16px;
}
</style>

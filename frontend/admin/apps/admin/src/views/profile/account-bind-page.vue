<script lang="ts" setup>
import { Page } from '@vben/common-ui';
import { IconifyIcon } from '@vben/icons';

import { List } from 'ant-design-vue';

const ListItem = List.Item;
const ListItemMeta = List.Item.Meta;

interface AccountBindItem {
  key: string; // Unique identifier (preferably a platform identifier)
  title: string;
  description: string; // Suggested dynamic generation: based on status + boundTime + isPrimary
  extra: string; // Button label (Bind/Unbind/Manage)
  avatar: string; // Icon in Iconify format
  color: string; // Brand primary color (for icon/border)
  status: 'bound' | 'pending' | 'unbound'; // Core status
  boundTime?: string; // ISO 8601 format, e.g. '2024-01-15T08:30:00Z'
  isPrimary?: boolean; // Whether this is the primary account (only valid when status='bound')
  disabled?: boolean; // Whether the button is disabled (e.g. a primary account cannot be unbound)
  platform?: string; // English platform identifier (for back-end recognition)
  required?: boolean; // Whether it is a required item (e.g. Phone Number/email)
}

const accountBindList: AccountBindItem[] = [
  // ========== Core bind items (required) ==========
  {
    key: 'email',
    title: 'Email Account',
    description: 'Bound · used for notifications and password recovery',
    extra: 'Change',
    avatar: 'ri:mail-fill',
    color: '#5470c6',
    status: 'bound',
    boundTime: '2023-09-01T10:00:00Z',
    isPrimary: true,
    required: true,
    platform: 'email',
  },
  {
    key: 'phone',
    title: 'Phone Number',
    description: 'Bound · 138****5678 (for security verification)',
    extra: 'Change',
    avatar: 'ri:smartphone-fill',
    color: '#722ed1',
    status: 'bound',
    boundTime: '2023-09-01T10:05:00Z',
    isPrimary: true,
    required: true,
    platform: 'phone',
  },

  // ========== Third-party account binding ==========
  {
    key: 'github',
    title: 'GitHub Account',
    description: 'Bound (primary) · bound on: 2023-10-15',
    extra: 'Manage',
    avatar: 'fa-brands:github',
    color: '#333',
    status: 'bound',
    boundTime: '2023-10-15T09:20:00Z',
    isPrimary: true,
    disabled: true,
    platform: 'github',
  },
  {
    key: 'wechat',
    title: 'WeChat Account',
    description: 'Bound · bound on: 2024-01-20',
    extra: 'Unbind',
    avatar: 'ri:wechat-fill',
    color: '#2dc26b',
    status: 'bound',
    boundTime: '2024-01-20T14:35:00Z',
    isPrimary: false,
    platform: 'wechat',
  },
  {
    key: 'weibo',
    title: 'Weibo',
    description: 'Not bound · bind for quick login',
    extra: 'Bind Now',
    avatar: 'ri:weibo-fill',
    color: '#e6162d',
    status: 'unbound',
    platform: 'weibo',
  },
  {
    key: 'dingtalk',
    title: 'DingTalk',
    description: 'Not bound · easier enterprise collaboration',
    extra: 'Bind',
    avatar: 'ri:dingding-fill',
    color: '#2eabff',
    status: 'unbound',
    platform: 'dingtalk',
  },

  // ========== Other platforms ==========
  {
    key: 'qq',
    title: 'QQ Account',
    description: 'Not bound · supports QQ quick login',
    extra: 'Bind',
    avatar: 'ri:qq-fill',
    color: '#12b7f5',
    status: 'unbound',
    platform: 'qq',
  },
  {
    key: 'alipay',
    title: 'Alipay',
    description: 'Not bound · more secure payment verification',
    extra: 'Bind',
    avatar: 'ri:alipay-fill',
    color: '#1677ff',
    status: 'unbound',
    platform: 'alipay',
  },
  {
    key: 'google',
    title: 'Google Account',
    description: 'Not bound · international service support',
    extra: 'Bind',
    avatar: 'ri:google-fill',
    color: '#4285f4',
    status: 'unbound',
    platform: 'google',
  },
  {
    key: 'apple',
    title: 'Apple ID',
    description: 'Not bound · iOS/macOS device sync',
    extra: 'Bind',
    avatar: 'ri:apple-fill',
    color: '#000',
    status: 'unbound',
    platform: 'apple',
  },

  // ========== Special status examples ==========
  {
    key: 'twitter',
    title: 'Twitter',
    description: 'Binding request under review...',
    extra: 'Under Review',
    avatar: 'ri:twitter-fill',
    color: '#1da1f2',
    status: 'pending',
    disabled: true,
    platform: 'twitter',
  },
];
</script>

<template>
  <Page :title="$t('page.user.profile.tab.accountBind')">
    <List>
      <template v-for="item in accountBindList" :key="item.key">
        <ListItem>
          <ListItemMeta>
            <template #avatar>
              <IconifyIcon
                v-if="item.avatar"
                class="avatar"
                :icon="item.avatar"
                :color="item.color"
              />
            </template>
            <template #title>
              {{ item.title }}
              <a-button
                type="link"
                size="small"
                v-if="item.extra"
                class="extra"
              >
                {{ item.extra }}
              </a-button>
            </template>
            <template #description>
              <div>{{ item.description }}</div>
            </template>
          </ListItemMeta>
        </ListItem>
      </template>
    </List>
  </Page>
</template>

<style lang="less" scoped>
.avatar {
  font-size: 40px !important;
}

.extra {
  float: right;
  margin-top: 10px;
  margin-right: 30px;
  cursor: pointer;
}
</style>

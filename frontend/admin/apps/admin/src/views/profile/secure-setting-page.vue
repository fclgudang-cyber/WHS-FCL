<script lang="ts" setup>
import { Page } from '@vben/common-ui';

import { List } from 'ant-design-vue';

const ListItem = List.Item;
const ListItemMeta = List.Item.Meta;

const secureSettingList = [
  {
    key: '1',
    title: 'Account Password',
    description: 'Current password strength: Strong',
    extra: 'Change',
  },
  {
    key: '2',
    title: 'Security Phone',
    description: 'Bound phone: 138****8293',
    extra: 'Change',
  },
  {
    key: '3',
    title: 'Security Question',
    description: 'No security question set; it helps protect your account',
    extra: 'Change',
  },
  {
    key: '4',
    title: 'Backup Email',
    description: 'Bound email: ant***sign.com',
    extra: 'Change',
  },
  {
    key: '5',
    title: 'MFA Device',
    description: 'No MFA device bound; binding enables two-step verification',
    extra: 'Change',
  },
];
</script>

<template>
  <Page :title="$t('page.user.profile.tab.securitySettings')">
    <List>
      <template v-for="item in secureSettingList" :key="item.key">
        <ListItem>
          <ListItemMeta>
            <template #title>
              {{ item.title }}
              <div class="extra" v-if="item.extra">
                {{ item.extra }}
              </div>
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
.extra {
  float: right;
  margin-top: 10px;
  margin-right: 30px;
  font-weight: normal;
  color: #1890ff;
  cursor: pointer;
}
</style>

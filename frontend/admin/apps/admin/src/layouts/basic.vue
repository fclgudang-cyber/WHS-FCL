<script lang="ts" setup>
import type { NotificationItem } from '@vben/layouts';

import { computed, onUnmounted, ref, watch } from 'vue';

import { AuthenticationLoginExpiredModal } from '@vben/common-ui';
import { useWatermark } from '@vben/hooks';
import { LucideInbox, LucideUserRoundPen } from '@vben/icons';
import {
  BasicLayout,
  LockScreen,
  Notification,
  UserDropdown,
} from '@vben/layouts';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';
import { dateUtil } from '@vben/utils';

import { notification } from 'ant-design-vue';

import {
  fetchListUserInbox,
  PaginationQuery,
  useMarkNotificationAsRead,
} from '#/api';
import { type internal_messageservicev1_InternalMessageRecipient as InternalMessageRecipient } from '#/api';
import { $t } from '#/locales';
import { router } from '#/router';
import { useAuthStore } from '#/stores';
import { globalSSEClient } from '#/transport/sse';
import LoginForm from '#/views/_core/authentication/login.vue';
import PengumumanMarquee from './pengumuman-marquee.vue';

const userStore = useUserStore();
const authStore = useAuthStore();
const accessStore = useAccessStore();
const { mutateAsync: markNotificationAsRead } = useMarkNotificationAsRead();

const notifications = ref<NotificationItem[]>([]);

// Bell badge unread count: an independent server-side COUNT (status=RECEIVED); cannot use the panel's current page count, which is capped at pageSize
const unreadCount = ref(0);

// "Mark all as read" request in progress (button loading + re-entry guard)
const makeAllLoading = ref(false);

// Fallback polling: real-time updates are driven by the SSE notification event; this only refetches when SSE is disconnected
const POLL_INTERVAL = 300_000;
let pollTimer: ReturnType<typeof setInterval> | undefined;

async function reloadUnreadCount() {
  const userId = userStore.userInfo?.id;
  if (!userId) return;
  const resp = await fetchListUserInbox(
    new PaginationQuery({
      paging: { page: 1, pageSize: 1 },
      formValues: {
        recipient_user_id: userId.toString(),
        status: 'RECEIVED',
      },
    }),
  );
  // proto int64 is a string at runtime via protojson (though the TS type says number), so it must be converted explicitly,
  // otherwise NotificationPopup's count prop type-check emits a warning.
  unreadCount.value = Number(resp.total ?? 0);
}

const { destroyWatermark, updateWatermark } = useWatermark();

const menus = computed(() => [
  {
    handler: () => router.push('/profile'),
    icon: LucideUserRoundPen,
    text: $t('menu.profile.settings'),
  },
  {
    handler: () => router.push('/inbox'),
    icon: LucideInbox,
    text: $t('menu.profile.internalMessage'),
  },
]);

const avatar = computed(() => {
  return userStore.userInfo?.avatar ?? preferences.app.defaultAvatar;
});

/**
 * Reload the user's inbox list
 */
async function reloadMessages() {
  // Must return early if userId isn't ready: undefined entries are stripped by PaginationQuery,
  // turning the request into a tenant-wide query with no recipient filter, listing other users' inbox records.
  const userId = userStore.userInfo?.id;
  if (!userId) return;

  const resp = await fetchListUserInbox(
    new PaginationQuery({
      paging: {
        page: 1,
        pageSize: 5,
      },
      formValues: {
        recipient_user_id: userId.toString(),
      },
      orderBy: ['-created_at'],
    }),
  );

  for (const item of resp.items ?? []) {
    notifications.value.push(convertInternalMessageRecipient(item));
  }
}

function htmlToText(html: string): string {
  try {
    const doc = new DOMParser().parseFromString(html, 'text/html');
    return doc.body.textContent || '';
  } catch {
    // DOMParser only throws on extremely malformed input; returning an empty string is fine as a fallback (panel summary is non-critical)
    return '';
  }
}

/**
 * Convert inbox data to UI data.
 * Panel layout matches the React version: single-line title, plain-text summary capped at 46 characters, relative time on the right.
 * @param item
 */
function convertInternalMessageRecipient(item: InternalMessageRecipient) {
  // Missing/invalid time displays "-" (dayjs(undefined) falls back to the current moment, making fromNow say "a few seconds ago")
  const created = item.createdAt ? dateUtil(item.createdAt as string) : null;
  const date = created?.isValid() ? created.fromNow() : '-';
  return {
    id: item.id ?? 0,
    messageId: item.messageId ?? 0,
    date,
    isRead: item.status === 'READ',
    // item.content is untrusted rich-text HTML; the notification panel only needs a plain-text summary.
    // Strip tags with DOMParser to avoid XSS (no script execution) and to avoid showing raw tag text.
    message: htmlToText(item.content || '')
      .replace(/\s+/g, ' ')
      .trim()
      .slice(0, 46),
    title: item.title || '',
  };
}

/**
 * Log out the account
 */
async function handleLogout() {
  await authStore.logout(false);
}

/**
 * Mark all notifications as read (matches React version: empty recipientIds marks all of the user's unread items)
 */
async function handleMakeAll() {
  const userId = userStore.userInfo?.id;
  if (!userId || unreadCount.value <= 0 || makeAllLoading.value) {
    return;
  }

  makeAllLoading.value = true;
  try {
    await markNotificationAsRead({
      userId,
      recipientIds: [],
    });

    notification.success({
      message: $t('ui.widgets.markAllReadSuccess'),
    });
    reloadMessages();
    reloadUnreadCount();
  } catch (error) {
    console.error('markAllRead failed:', error);
    notification.error({
      message: $t('ui.widgets.markAllReadFailed'),
    });
  } finally {
    makeAllLoading.value = false;
  }
}

/**
 * View all messages and navigate to the inbox
 */
function handleViewAllNotifications() {
  router.push('/inbox');
}

/**
 * On receiving a new internal message via SSE / fallback polling: refetch the whole preview and unread count (no incremental insert)
 */
function reloadInboxPreview() {
  reloadMessages().catch((error) =>
    console.error('reload inbox preview failed:', error),
  );
  reloadUnreadCount().catch((error) =>
    console.error('reload unread count failed:', error),
  );
}

function handleSseNotification() {
  reloadInboxPreview();
}

function initSseClient() {
  // The downstream sse module doesn't export the upstream SSE_EVENT registry, so use a string literal with the same value for the event name
  globalSSEClient.on('notification', handleSseNotification);
}

initSseClient();
reloadInboxPreview();
pollTimer = setInterval(reloadInboxPreview, POLL_INTERVAL);

// Must unregister the SSE listener on unmount, otherwise globalSSEClient.handlers keeps accumulating:
// basicLayout is mounted repeatedly when auth state changes (logout then login, login-expired modal flow),
// without off, the same SSE push triggers N callbacks (N = cumulative mount count), duplicating notification items,
// and stale component closures referencing old refs cause memory leaks.
onUnmounted(() => {
  globalSSEClient.off('notification', handleSseNotification);
  if (pollTimer) clearInterval(pollTimer);
});

watch(
  () => preferences.app.watermark,
  async (enable) => {
    if (enable) {
      await updateWatermark({
        content: `${userStore.userInfo?.username}`,
      });
    } else {
      destroyWatermark();
    }
  },
  {
    immediate: true,
  },
);
</script>

<template>
  <PengumumanMarquee />
  <BasicLayout @clear-preferences-and-logout="handleLogout">
    <template #user-dropdown>
      <UserDropdown
        :avatar
        :menus
        :text="userStore.userInfo?.realname"
        :description="userStore.userInfo?.email"
        @logout="handleLogout"
      />
    </template>
    <template #notification>
      <Notification
        :count="unreadCount"
        :make-all-loading="makeAllLoading"
        :notifications="notifications"
        @make-all="handleMakeAll"
        @view-all="handleViewAllNotifications"
      />
    </template>
    <template #extra>
      <AuthenticationLoginExpiredModal
        v-model:open="accessStore.loginExpired"
        :avatar
      >
        <LoginForm />
      </AuthenticationLoginExpiredModal>
    </template>
    <template #lock-screen>
      <LockScreen :avatar @to-login="handleLogout" />
    </template>
  </BasicLayout>
</template>

import type { RouteRecordRaw } from 'vue-router';

import { BasicLayout } from '#/layouts';
import { $t } from '#/locales';

const permission: RouteRecordRaw[] = [
  {
    path: '/permission',
    name: 'PermissionManagement',
    component: BasicLayout,
    redirect: '/permission/menus',
    meta: {
      order: 2002,
      icon: 'lucide:shield-check',
      title: $t('menu.permission.moduleName'),
      keepAlive: true,
      authority: ['sys:platform_admin', 'sys:tenant_manager'],
    },
    children: [
      {
        path: 'menus',
        name: 'MenuManagement',
        meta: {
          order: 3,
          icon: 'lucide:square-menu',
          title: $t('menu.permission.menu'),
          authority: ['sys:menus', 'sys:platform_admin'],
        },
        component: () => import('#/views/app/permission/menu/index.vue'),
      },

      {
        path: 'fingerprint-webhook',
        name: 'FingerprintWebhookManagement',
        meta: {
          order: 5,
          icon: 'lucide:scan-barcode',
          title: 'Webhook Fingerprint X900',
          authority: ['warehouse:fingerprintWebhook', 'sys:platform_admin', 'sys:tenant_manager'],
        },
        component: () => import('#/views/app/api-management/index.vue'),
      },

      {
        path: 'whatsapp-gateway',
        name: 'WhatsappGatewayManagement',
        meta: {
          order: 6,
          icon: 'lucide:message-circle',
          title: 'WhatsApp Gateway (GoWA)',
          authority: ['warehouse:whatsappGateway', 'sys:platform_admin', 'sys:tenant_manager'],
        },
        component: () => import('#/views/app/whatsapp/index.vue'),
      },
    ],
  },
];

export default permission;

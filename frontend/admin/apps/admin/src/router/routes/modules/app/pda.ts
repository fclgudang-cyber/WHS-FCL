import type { RouteRecordRaw } from 'vue-router';

import { PdaLayout } from '#/layouts';

const routes: RouteRecordRaw[] = [
  {
    path: '/pda',
    name: 'FCLPda',
    component: PdaLayout,
    meta: {
      order: 900,
      icon: 'lucide:scan-line',
      title: 'Mode PDA',
      authority: [
        'warehouse:pda',
        'sys:platform_admin',
        'sys:tenant_manager',
        'warehouse:assetWarehouse',
        'warehouse:stock',
        'warehouse:stockOpname',
      ],
      hideInTab: true,
      hideInBreadcrumb: true,
    },
    children: [
      {
        path: '',
        name: 'FCLPdaHome',
        component: () => import('#/views/pda/index.vue'),
        meta: {
          title: 'Mode PDA',
          icon: 'lucide:scan-line',
          authority: [
            'warehouse:pda',
            'sys:platform_admin',
            'sys:tenant_manager',
            'warehouse:assetWarehouse',
            'warehouse:stock',
            'warehouse:stockOpname',
          ],
          hideInTab: true,
          hideInBreadcrumb: true,
        },
      },
    ],
  },
];

export default routes;

<script setup lang="ts">
import type { PropType } from 'vue';

import { ref, watch } from 'vue';

import {
  SquareCheck,
  FoldVertical,
  Square,
  UnfoldVertical,
} from '@vben/icons';
import { $t } from '@vben/locales';

import { Button, Space, Spin, Tree } from 'ant-design-vue';

/**
 * Permission check tree (the "Related Menus / Related APIs" field in the create/update permission drawer).
 * Aligned with the React baseline (PermissionDrawer): full-width title on top, expand/collapse/select all/deselect
 * all link-button toolbar, scrolling in a 300px rounded box, expand all by default, dashed empty placeholder.
 * Tree nodes use the { key, title, children } shape.
 */
interface Props {
  emptyText?: string;
  loading?: boolean;
  title?: string;
  treeData?: any[];
}

const props = withDefaults(defineProps<Props>(), {
  emptyText: '',
  loading: false,
  title: '',
  treeData: () => [],
});

const checked = defineModel({ type: Array as PropType<any[]>, default: () => [] });

const expandedKeys = ref<any[]>([]);

function collectAllKeys(nodes: any[]): any[] {
  const keys: any[] = [];
  const walk = (list: any[]) => {
    for (const node of list) {
      keys.push(node.key);
      if (node.children?.length) walk(node.children);
    }
  };
  walk(nodes);
  return keys;
}

watch(
  () => props.treeData,
  (data) => {
    // Expand all by default (aligned with the React baseline)
    expandedKeys.value = collectAllKeys(data ?? []);
  },
  { immediate: true },
);

function expandAll() {
  expandedKeys.value = collectAllKeys(props.treeData);
}

function collapseAll() {
  expandedKeys.value = [];
}

function checkAll() {
  checked.value = collectAllKeys(props.treeData);
}

function uncheckAll() {
  checked.value = [];
}
</script>

<template>
  <div class="w-full">
    <div class="mb-1">{{ title }}</div>
    <Spin :spinning="!!loading">
      <template v-if="treeData.length > 0">
        <Space :size="4" class="mb-1">
          <Button
            :style="{ padding: '0 4px', fontSize: '12px' }"
            size="small"
            type="link"
            @click="expandAll"
          >
            <template #icon>
              <UnfoldVertical class="size-3.5" />
            </template>
            {{ $t('page.permission.treeExpandAll') }}
          </Button>
          <Button
            :style="{ padding: '0 4px', fontSize: '12px' }"
            size="small"
            type="link"
            @click="collapseAll"
          >
            <template #icon>
              <FoldVertical class="size-3.5" />
            </template>
            {{ $t('page.permission.treeCollapseAll') }}
          </Button>
          <Button
            :style="{ padding: '0 4px', fontSize: '12px' }"
            size="small"
            type="link"
            @click="checkAll"
          >
            <template #icon>
              <SquareCheck class="size-3.5" />
            </template>
            {{ $t('page.permission.selectAll') }}
          </Button>
          <Button
            :style="{ padding: '0 4px', fontSize: '12px' }"
            size="small"
            type="link"
            @click="uncheckAll"
          >
            <template #icon>
              <Square class="size-3.5" />
            </template>
            {{ $t('page.permission.deselectAll') }}
          </Button>
        </Space>
        <Tree
          v-model:checked-keys="checked"
          v-model:expanded-keys="expandedKeys"
          checkable
          :tree-data="treeData"
          class="max-h-[300px] overflow-auto rounded-md border p-2"
        />
      </template>
      <div
        v-else
        class="rounded-md border border-dashed p-4 text-center text-muted-foreground"
      >
        {{ loading ? '' : emptyText }}
      </div>
    </Spin>
  </div>
</template>

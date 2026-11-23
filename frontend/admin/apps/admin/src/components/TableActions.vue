<script lang="ts" setup>
import type { VNode } from 'vue';
import { computed } from 'vue';
import { LucideChevronDown } from '@vben/icons';
import { Modal } from 'ant-design-vue';
import { $t } from '#/locales';

/**
 * Unified table action column component (code implementation of the "list action column" pattern in Design Language §4):
 * Inline link-style de-emphasized buttons "icon + text"; after filtering inactive actions, only the first 3 stay inline and the rest go into the "More" dropdown.
 * Popconfirm doesn't fit in "More", so actions with confirm automatically fall back to Modal.confirm (danger items use a danger confirm button too).
 *
 * Usage: declare actions as a descriptor array in the #action slot; conditionally hide buttons with `hidden`
 * (filtered before counting overflow, so if fewer than 3 remain after permission/role filtering, no "More" menu appears):
 *
 *   <template #action="{ row }">
 *     <TableActions :row="row" :actions="buildActions(row)" />
 *   </template>
 *
 *   function buildActions(row: any): TableAction[] {
 *     return [
 *       { key: 'edit', label: $t('common.edit'), icon: h(LucideFilePenLine), onClick: openEdit },
 *       { key: 'delete', label: $t('common.delete'), icon: h(LucideTrash2), danger: true,
 *         confirm: { title: $t('ui.text.do_you_want_delete') }, onClick: handleDelete },
 *     ];
 *   }
 *
 * Semantic colors: danger uses red ink; success uses the --ghost-success-text text token (fill-level success has
 * insufficient contrast on white, see Design Language §2.1; scoped styles use 0-4-0 specificity to override the framework's 0-3-0 blue).
 * "More" menu items only recognize danger (antdv menus have no success semantic).
 * Button clicks always use @click.stop, so pages with expandable/selectable rows don't need to handle it themselves.
 */
export interface TableActionConfirm {
  title: string;
  description?: string;
  /** Confirm button loading state (for confirms that make a request, e.g. forced logout) */
  okLoading?: boolean;
}

export interface TableAction {
  key: string;
  label: string;
  icon?: VNode;
  onClick: (row: any) => void;
  danger?: boolean;
  success?: boolean;
  confirm?: TableActionConfirm;
  /** Tooltip text for inline buttons (inline only; no tooltip is rendered once overflowed into the "More" menu) */
  tooltip?: string;
  hidden?: boolean;
}

const props = withDefaults(
  defineProps<{
    row: any;
    actions: TableAction[];
    /** Maximum number of inline buttons; extras go into "More"; defaults to 3 (§4 pattern value) */
    maxInline?: number;
  }>(),
  { maxInline: 3 },
);

const visible = computed(() => (props.actions ?? []).filter((item) => !item.hidden));
const inline = computed(() => visible.value.slice(0, props.maxInline));
const overflow = computed(() => visible.value.slice(props.maxInline));

function run(item: TableAction) {
  item.onClick(props.row);
}

/* Popconfirm doesn't fit in the "More" dropdown, so confirm actions fall back to Modal.confirm */
function confirmInMenu(item: TableAction) {
  Modal.confirm({
    title: item.confirm?.title,
    content: item.confirm?.description,
    okText: $t('ui.button.ok'),
    cancelText: $t('ui.button.cancel'),
    okType: item.danger ? 'danger' : 'primary',
    okButtonProps: item.confirm?.okLoading
      ? { loading: item.confirm.okLoading }
      : undefined,
    onOk: () => run(item),
  });
}

function menuItems() {
  return overflow.value.map((item) => ({
    key: item.key,
    icon: item.icon,
    label: item.label,
    danger: item.danger,
    onClick: () => (item.confirm ? confirmInMenu(item) : run(item)),
  }));
}
</script>

<template>
  <template v-for="item in inline" :key="item.key">
    <a-popconfirm
      v-if="item.confirm"
      :title="item.confirm.title"
      :description="item.confirm.description"
      :ok-text="$t('ui.button.ok')"
      :cancel-text="$t('ui.button.cancel')"
      :ok-button-props="
        item.confirm.okLoading ? { loading: item.confirm.okLoading } : undefined
      "
      @confirm="run(item)"
    >
      <a-tooltip v-if="item.tooltip" :title="item.tooltip">
        <a-button
          type="link"
          size="small"
          :danger="item.danger"
          :class="{ 'success-link': item.success }"
          :icon="item.icon"
          @click.stop
        >
          {{ item.label }}
        </a-button>
      </a-tooltip>
      <a-button
        v-else
        type="link"
        size="small"
        :danger="item.danger"
        :class="{ 'success-link': item.success }"
        :icon="item.icon"
        @click.stop
      >
        {{ item.label }}
      </a-button>
    </a-popconfirm>
    <template v-else>
      <a-tooltip v-if="item.tooltip" :title="item.tooltip">
        <a-button
          type="link"
          size="small"
          :danger="item.danger"
          :class="{ 'success-link': item.success }"
          :icon="item.icon"
          @click.stop="run(item)"
        >
          {{ item.label }}
        </a-button>
      </a-tooltip>
      <a-button
        v-else
        type="link"
        size="small"
        :danger="item.danger"
        :class="{ 'success-link': item.success }"
        :icon="item.icon"
        @click.stop="run(item)"
      >
        {{ item.label }}
      </a-button>
    </template>
  </template>
  <a-dropdown v-if="overflow.length > 0">
    <a-button type="link" size="small" @click.prevent>
      {{ $t('ui.button.more') }}
      <LucideChevronDown class="ml-1 size-4" />
    </a-button>
    <template #overlay>
      <a-menu :items="menuItems()" />
    </template>
  </a-dropdown>
</template>

<style scoped>
/* Link button ink uses the §2.1 text token: hsl(var(--success)) is fill-level #57D188 with only 1.92:1 contrast on white,
   which is effectively invisible when used as link text. Hover moves 10% toward white from the text token: 4.74 in light mode, even brighter in dark, so both states stay above 4.5. */
/* 0-4-0 specificity overrides the framework global .ant-btn.ant-btn-link:not(.ant-btn-dangerous) (0-3-0 !important)
   primary blue — otherwise the success text token here is overwritten and success buttons stay blue. */
:deep(.ant-btn.success-link.success-link) {
  color: var(--ghost-success-text) !important;
}

:deep(.ant-btn.success-link.success-link:hover) {
  color: color-mix(in srgb, var(--ghost-success-text) 90%, white) !important;
}
</style>

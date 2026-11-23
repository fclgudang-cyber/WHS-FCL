<script lang="ts" setup>
import type { VbenFormProps } from '@vben-core/form-ui';
import type {
  VxeGridDefines,
  VxeGridInstance,
  VxeGridListeners,
  VxeGridPropTypes,
  VxeGridProps as VxeTableGridProps,
} from 'vxe-table';

import type { ExtendedVxeGridApi, VxeGridProps } from './types';

import {
  computed,
  h,
  nextTick,
  onMounted,
  onUnmounted,
  toRaw,
  useSlots,
  useTemplateRef,
  watch,
} from 'vue';

import { usePriorityValues } from '@vben/hooks';
import {
  EmptyIcon,
  LucideDownload,
  LucideRefreshCw,
  LucideRotateCcw,
  Maximize,
  Search,
  SlidersHorizontal,
} from '@vben/icons';
import { $t } from '@vben/locales';
import { usePreferences } from '@vben/preferences';
import { cloneDeep, cn, mergeWithArrayOverride } from '@vben/utils';
import {
  VbenHelpTooltip,
  VbenIconButton,
  VbenLoading,
  VbenTooltip,
} from '@vben-core/shadcn-ui';

import { VxeGrid, VxeUI } from 'vxe-table';

import { extendProxyOptions } from './extends';
import { useTableForm } from './init';

import 'vxe-table/styles/cssvar.scss';
import 'vxe-pc-ui/styles/cssvar.scss';
import './style.css';

interface Props extends VxeGridProps {
  api: ExtendedVxeGridApi;
}

const props = withDefaults(defineProps<Props>(), {});

const FORM_SLOT_PREFIX = 'form-';

const TOOLBAR_ACTIONS = 'toolbar-actions';
const TOOLBAR_TOOLS = 'toolbar-tools';

const gridRef = useTemplateRef<VxeGridInstance>('gridRef');

const state = props.api?.useStore?.();

const {
  gridOptions,
  class: className,
  gridClass,
  gridEvents,
  formOptions,
  tableTitle,
  tableTitleHelp,
  showSearchForm,
} = usePriorityValues(props, state);

const { isMobile } = usePreferences();

/**
 * Default list toolbar tools (download/refresh/fullscreen/column settings): vben-style buttons + VbenTooltip styled tooltips,
 * replacing the native title of vxe built-in buttons; download/fullscreen/column settings behave the same as the built-ins via commitProxy,
 * refresh goes through api.query() (preserving search form values).
 * Follows the vxe built-in toolbarConfig switch semantics: explicitly setting the corresponding key (export/refresh/zoom/custom) to
 * false hides that button; when omitted, all buttons are shown and existing pages are unaffected.
 */
const defaultToolbarTools = computed(() => {
  const flags = gridOptions.value?.toolbarConfig as
    | Record<string, boolean | undefined>
    | undefined;
  return [
    {
      code: 'export',
      icon: LucideDownload,
      label: $t('common.download'),
      onClick: () => gridRef.value?.commitProxy('export'),
    },
    {
      code: 'refresh',
      icon: LucideRotateCcw,
      label: $t('common.refresh'),
      onClick: () => props.api?.query(),
    },
    {
      code: 'zoom',
      icon: Maximize,
      label: $t('common.fullscreen'),
      onClick: () => gridRef.value?.commitProxy('zoom'),
    },
    {
      code: 'custom',
      icon: SlidersHorizontal,
      label: $t('common.columnSetting'),
      onClick: () => gridRef.value?.commitProxy('custom'),
    },
  ].filter((tool) => flags?.[tool.code] !== false);
});

const slots = useSlots();

const [Form, formApi] = useTableForm({
  handleSubmit: async () => {
    const formValues = formApi.form.values;
    formApi.setLatestSubmissionValues(toRaw(formValues));
    props.api.reload(formValues);
  },
  handleReset: async () => {
    await formApi.resetForm();
    const formValues = formApi.form.values;
    formApi.setLatestSubmissionValues(formValues);
    props.api.reload(formValues);
  },
  commonConfig: {
    componentProps: {
      class: 'w-full',
    },
  },
  showCollapseButton: true,
  // Unify the search bar buttons (aligned with ele on all three platforms): search (solid blue + magnifier) first, reset (text style + circular arrow) second;
  // icon sizes must be pinned (lucide-vue-next defaults to width=24); spacing and vertical alignment are handled by the global .ant-btn flex base
  // (framework/styles/antd/index.css), so no manual svg alignment classes are needed here
  actionButtonsReverse: true,
  submitButtonOptions: {
    class: 'whitespace-nowrap [&>svg]:size-3.5',
    content: $t('common.search'),
    icon: h(Search),
  },
  resetButtonOptions: {
    class: 'whitespace-nowrap [&>svg]:size-3.5',
    icon: h(LucideRefreshCw),
    type: 'text',
  },
  wrapperClass: 'grid-cols-1 md:grid-cols-2 lg:grid-cols-3',
});

const showTableTitle = computed(() => {
  return !!slots.tableTitle?.() || tableTitle.value;
});

const showToolbar = computed(() => {
  return (
    !!slots[TOOLBAR_ACTIONS]?.() ||
    !!slots[TOOLBAR_TOOLS]?.() ||
    showTableTitle.value
  );
});

const toolbarOptions = computed(() => {
  const slotActions = slots[TOOLBAR_ACTIONS]?.();
  const slotTools = slots[TOOLBAR_TOOLS]?.();

  const toolbarConfig: VxeGridPropTypes.ToolbarConfig = {
    // Built-in tool buttons (download/refresh/fullscreen/column settings) are all disabled: this component's template renders vben-style buttons
    // (VbenIconButton + VbenTooltip styled tooltips) at the front of the toolbar-tools slot,
    // with behavior matching the original built-in buttons via commitProxy
    refresh: false,
    export: false,
    zoom: false,
    custom: false,
  };

  if (!showToolbar.value) {
    return { toolbarConfig };
  }

  // if (gridOptions.value?.toolbarConfig?.search) {
  // }
  // Use a fixed toolbar configuration; user customization is not allowed
  // Reduce configuration complexity and future maintenance costs
  toolbarConfig.slots = {
    ...(slotActions || showTableTitle.value
      ? { buttons: TOOLBAR_ACTIONS }
      : {}),
    ...(slotTools ? { tools: TOOLBAR_TOOLS } : {}),
  };

  return { toolbarConfig };
});

const options = computed(() => {
  const globalGridConfig = VxeUI?.getConfig()?.grid ?? {};

  const mergedOptions: VxeTableGridProps = cloneDeep(
    mergeWithArrayOverride(
      {},
      toolbarOptions.value,
      toRaw(gridOptions.value),
      globalGridConfig,
    ),
  );

  if (mergedOptions.proxyConfig) {
    const { ajax } = mergedOptions.proxyConfig;
    mergedOptions.proxyConfig.enabled = !!ajax;
    // Do not auto-load data; it is controlled by the component
    mergedOptions.proxyConfig.autoLoad = false;
  }

  if (mergedOptions.pagerConfig) {
    const mobileLayouts = [
      'PrevJump',
      'PrevPage',
      'Number',
      'NextPage',
      'NextJump',
    ] as any;
    const layouts = [
      'Total',
      'Sizes',
      'Home',
      ...mobileLayouts,
      'End',
    ] as readonly string[];
    mergedOptions.pagerConfig = mergeWithArrayOverride(
      {},
      mergedOptions.pagerConfig,
      {
        pageSize: 20,
        background: true,
        pageSizes: [10, 20, 30, 50, 100, 200],
        className: 'mt-2 w-full',
        layouts: isMobile.value ? mobileLayouts : layouts,
        size: 'mini' as const,
      },
    );
  }
  if (mergedOptions.formConfig) {
    mergedOptions.formConfig.enabled = false;
  }
  return mergedOptions;
});

function onToolbarToolClick(event: VxeGridDefines.ToolbarToolClickEventParams) {
  if (event.code === 'search') {
    props.api?.toggleSearchForm?.();
  }
  (
    gridEvents.value?.toolbarToolClick as VxeGridListeners['toolbarToolClick']
  )?.(event);
}

const events = computed(() => {
  return {
    ...gridEvents.value,
    toolbarToolClick: onToolbarToolClick,
  };
});

const delegatedSlots = computed(() => {
  const resultSlots: string[] = [];

  for (const key of Object.keys(slots)) {
    if (!['empty', 'form', 'loading', TOOLBAR_ACTIONS].includes(key)) {
      resultSlots.push(key);
    }
  }
  return resultSlots;
});

const delegatedFormSlots = computed(() => {
  const resultSlots: string[] = [];

  for (const key of Object.keys(slots)) {
    if (key.startsWith(FORM_SLOT_PREFIX)) {
      resultSlots.push(key);
    }
  }
  return resultSlots.map((key) => key.replace(FORM_SLOT_PREFIX, ''));
});

async function init() {
  await nextTick();
  const globalGridConfig = VxeUI?.getConfig()?.grid ?? {};
  const defaultGridOptions: VxeTableGridProps = mergeWithArrayOverride(
    {},
    toRaw(gridOptions.value),
    toRaw(globalGridConfig),
  );
  // Actively load data internally to prevent form default values from taking effect
  const autoLoad = defaultGridOptions.proxyConfig?.autoLoad;
  const enableProxyConfig = options.value.proxyConfig?.enabled;
  if (enableProxyConfig && autoLoad) {
    props.api.reload(formApi.form?.values ?? {});
  }

  // form is replaced by vben-form, so formConfig is not supported; a warning is issued here
  const formConfig = gridOptions.value?.formConfig;
  // Handle the warning issued when a page loads multiple tables and the second and subsequent tables are initialized
  // because after the first initialization, defaultGridOptions and gridOptions are merged and cached into State
  if (formConfig && formConfig.enabled) {
    console.warn(
      '[Vben Vxe Table]: The formConfig in the grid is not supported, please use the `formOptions` props',
    );
  }
  props.api?.setState?.({ gridOptions: defaultGridOptions });
  // form is replaced by vben-form, so query-related events must be able to get their parameters
  extendProxyOptions(props.api, defaultGridOptions, () =>
    formApi.getLatestSubmissionValues(),
  );
}

// formOptions supports reactivity
watch(
  formOptions,
  () => {
    formApi.setState((prev) => {
      const finalFormOptions: VbenFormProps = mergeWithArrayOverride(
        {},
        formOptions.value,
        prev,
      );
      return {
        ...finalFormOptions,
        collapseTriggerResize: !!finalFormOptions.showCollapseButton,
      };
    });
  },
  {
    immediate: true,
  },
);

onMounted(() => {
  props.api?.mount?.(gridRef.value, formApi);
  init();
});

onUnmounted(() => {
  formApi?.unmount?.();
  props.api?.unmount?.();
});
</script>

<template>
  <div :class="cn('bg-card h-full rounded-md', className)">
    <VxeGrid
      ref="gridRef"
      :class="
        cn(
          'p-2 pt-0',
          {
            'pt-0': showToolbar && !formOptions,
          },
          gridClass,
        )
      "
      v-bind="options"
      v-on="events"
    >
      <!-- Left action area or title -->
      <template v-if="showToolbar" #toolbar-actions="slotProps">
        <slot v-if="showTableTitle" name="table-title">
          <div class="mr-1 pl-1 text-[1rem]">
            {{ tableTitle }}
            <VbenHelpTooltip v-if="tableTitleHelp" trigger-class="pb-1">
              {{ tableTitleHelp }}
            </VbenHelpTooltip>
          </div>
        </slot>
        <slot name="toolbar-actions" v-bind="slotProps"> </slot>
      </template>

      <!-- Inherit the default slot -->
      <template
        v-for="slotName in delegatedSlots"
        :key="slotName"
        #[slotName]="slotProps"
      >
        <slot :name="slotName" v-bind="slotProps"></slot>
        <!-- Default tools (download/refresh/fullscreen/column settings): vben-style buttons + VbenTooltip styled tooltips,
             replacing the native title of vxe built-in buttons; clicks behave the same as the built-ins via commitProxy -->
        <div
          v-if="slotName === TOOLBAR_TOOLS"
          class="mr-1 flex items-center gap-x-1"
        >
          <VbenTooltip
            v-for="tool in defaultToolbarTools"
            :key="tool.code"
            side="bottom"
          >
            <template #trigger>
              <VbenIconButton @click="tool.onClick()">
                <component :is="tool.icon" class="size-4" />
              </VbenIconButton>
            </template>
            {{ tool.label }}
          </VbenTooltip>
        </div>
      </template>

      <!-- Form -->
      <template #form>
        <!-- px-1.5 (6px): align the search form and table content to the same vertical line. The grid card has only one level of padding, p-2 (8px),
             while vxe's header/cell text additionally consumes --vxe-ui-table-cell-padding-small (6px)
             (size:'small', src/adapter/vxe-table.ts:33); measurements show form fields at 8px and cell text at 14px
             — same box origin, content offset by 6px. The pb-4 (16px) below is kept: it matches §2.6 "16px between sibling blocks". -->
        <div
          v-if="formOptions"
          v-show="showSearchForm !== false"
          class="relative rounded py-3 px-1.5 pb-4"
        >
          <slot name="form">
            <Form>
              <template
                v-for="slotName in delegatedFormSlots"
                :key="slotName"
                #[slotName]="slotProps"
              >
                <slot
                  :name="`${FORM_SLOT_PREFIX}${slotName}`"
                  v-bind="slotProps"
                ></slot>
              </template>
              <template #reset-before="slotProps">
                <slot name="reset-before" v-bind="slotProps"></slot>
              </template>
              <template #submit-before="slotProps">
                <slot name="submit-before" v-bind="slotProps"></slot>
              </template>
              <template #expand-before="slotProps">
                <slot name="expand-before" v-bind="slotProps"></slot>
              </template>
              <template #expand-after="slotProps">
                <slot name="expand-after" v-bind="slotProps"></slot>
              </template>
            </Form>
          </slot>
          <!-- overflow-hidden must be removed: the ::before/::after of .ghost-grid-form-gap
               rounded corner patches are drawn outside the color band frame (6px beyond each of the top/bottom edges), and would be clipped if kept;
               the empty color band itself has nothing to clip either. See the same-named class in style.css for how the patches are drawn. -->
          <div
            class="ghost-grid-form-gap bg-background-deep z-100 absolute -left-2 bottom-1 h-2 w-[calc(100%+1rem)] md:bottom-2 md:h-3"
          ></div>
        </div>
      </template>
      <!-- loading -->
      <template #loading>
        <slot name="loading">
          <VbenLoading :spinning="true" />
        </slot>
      </template>
      <!-- Unified state control -->
      <template #empty>
        <slot name="empty">
          <EmptyIcon class="mx-auto" />
          <div class="mt-2">{{ $t('common.noData') }}</div>
        </slot>
      </template>
    </VxeGrid>
  </div>
</template>

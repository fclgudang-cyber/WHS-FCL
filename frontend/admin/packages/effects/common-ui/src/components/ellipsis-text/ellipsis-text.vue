<script setup lang="ts">
import { computed, type CSSProperties, ref, watchEffect } from 'vue';

import { VbenTooltip } from '@vben-core/shadcn-ui';

interface Props {
  /**
   * Whether to enable expanding the full text on click
   * @default false
   */
  expand?: boolean;
  /**
   * Maximum number of text lines
   * @default 1
   */
  line?: number;
  /**
   * Maximum text width
   * @default '100%'
   */
  maxWidth?: number | string;
  /**
   * Tooltip position
   * @default 'top'
   */
  placement?: 'bottom' | 'left' | 'right' | 'top';
  /**
   * Whether to enable the text tooltip
   * @default true
   */
  tooltip?: boolean;
  /**
   * Tooltip background color, takes precedence over overlayStyle
   */
  tooltipBackgroundColor?: string;
  /**
   * Tooltip text color, takes precedence over overlayStyle
   */
  tooltipColor?: string;
  /**
   * Tooltip text font size, in px, takes precedence over overlayStyle
   */
  tooltipFontSize?: number;
  /**
   * Maximum width of the tooltip content, in px; when not set, the tooltip text width automatically matches the displayed text width
   */
  tooltipMaxWidth?: number;
  /**
   * Style of the tooltip content area
   * @default { textAlign: 'justify' }
   */
  tooltipOverlayStyle?: CSSProperties;
}

const props = withDefaults(defineProps<Props>(), {
  expand: false,
  line: 1,
  maxWidth: '100%',
  placement: 'top',
  tooltip: true,
  tooltipBackgroundColor: '',
  tooltipColor: '',
  tooltipFontSize: 14,
  tooltipMaxWidth: undefined,
  tooltipOverlayStyle: () => ({ textAlign: 'justify' }),
});
const emit = defineEmits<{ expandChange: [boolean] }>();

const textMaxWidth = computed(() => {
  if (typeof props.maxWidth === 'number') {
    return `${props.maxWidth}px`;
  }
  return props.maxWidth;
});
const ellipsis = ref();
const isExpand = ref(false);
const defaultTooltipMaxWidth = ref();

watchEffect(
  () => {
    if (props.tooltip && ellipsis.value) {
      defaultTooltipMaxWidth.value =
        props.tooltipMaxWidth ?? ellipsis.value.offsetWidth + 24;
    }
  },
  { flush: 'post' },
);
function onExpand() {
  isExpand.value = !isExpand.value;
  emit('expandChange', isExpand.value);
}

function handleExpand() {
  props.expand && onExpand();
}
</script>
<template>
  <div>
    <VbenTooltip
      :content-style="{
        ...tooltipOverlayStyle,
        maxWidth: `${defaultTooltipMaxWidth}px`,
        fontSize: `${tooltipFontSize}px`,
        color: tooltipColor,
        backgroundColor: tooltipBackgroundColor,
      }"
      :disabled="!props.tooltip || isExpand"
      :side="placement"
    >
      <slot name="tooltip">
        <slot></slot>
      </slot>

      <template #trigger>
        <div
          ref="ellipsis"
          :class="{
            '!cursor-pointer': expand,
            ['block truncate']: line === 1,
            [$style.ellipsisMultiLine]: line > 1,
          }"
          :style="{
            '-webkit-line-clamp': isExpand ? '' : line,
            'max-width': textMaxWidth,
          }"
          class="cursor-text overflow-hidden"
          @click="handleExpand"
          v-bind="$attrs"
        >
          <slot></slot>
        </div>
      </template>
    </VbenTooltip>
  </div>
</template>

<style module>
.ellipsisMultiLine {
  display: -webkit-box;
  -webkit-box-orient: vertical;
}
</style>

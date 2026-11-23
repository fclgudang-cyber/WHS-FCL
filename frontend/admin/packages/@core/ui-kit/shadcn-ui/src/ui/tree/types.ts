import type { Arrayable } from '@vueuse/core';
import type { FlattenedItem } from 'radix-vue';

import type { Recordable } from '@vben-core/typings';

export interface TreeProps {
  /** Allow clearing the existing selection in single-select mode */
  allowClear?: boolean;
  /** Automatically select parent nodes when using non-associated selection */
  autoCheckParent?: boolean;
  /** Show a border */
  bordered?: boolean;
  /** Disable parent-child associated selection */
  checkStrictly?: boolean;
  /** Child field name */
  childrenField?: string;
  /** Keys expanded by default */
  defaultExpandedKeys?: Array<number | string>;
  /** Level expanded by default (takes precedence over defaultExpandedKeys) */
  defaultExpandedLevel?: number;
  /** Default value */
  defaultValue?: Arrayable<number | string>;
  /** Disabled */
  disabled?: boolean;
  /** Disabled field name */
  disabledField?: string;
  /** Custom node class name */
  getNodeClass?: (item: FlattenedItem<Recordable<any>>) => string;
  iconField?: string;
  /** Label field */
  labelField?: string;
  /** Whether to allow multiple selection */
  multiple?: boolean;
  /** Show the icon specified by iconField */
  showIcon?: boolean;
  /** Enable expand/collapse animation */
  transition?: boolean;
  /** Tree data */
  treeData: Recordable<any>[];
  /** Value field */
  valueField?: string;
}

export function treePropsDefaults() {
  return {
    allowClear: false,
    autoCheckParent: true,
    bordered: false,
    checkStrictly: false,
    defaultExpandedKeys: () => [],
    defaultExpandedLevel: 0,
    disabled: false,
    disabledField: 'disabled',
    iconField: 'icon',
    labelField: 'label',
    multiple: false,
    showIcon: true,
    transition: true,
    valueField: 'value',
    childrenField: 'children',
  };
}

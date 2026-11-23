import type { AnyPromiseFunction } from '@vben/types';

export type OptionsItem = {
  [name: string]: any;
  children?: OptionsItem[];
  disabled?: boolean;
  label?: string;
  value?: string;
};

export interface Props {
  title?: string;
  toolbar?: boolean;
  checkable?: boolean;

  search?: boolean;
  searchText?: string;

  /** Whether to convert value from number to string */
  numberToString?: boolean;
  /** Function to fetch options data */
  api?: (arg?: any) => Promise<OptionsItem[] | Record<string, any>>;
  /** Parameters passed to the api */
  params?: Record<string, any>;
  /** Field name used to extract the options array from the api response */
  resultField?: string;
  /** Name of the label field */
  labelField?: string;
  /** Name of the children field, for components that need hierarchical data */
  childrenField?: string;
  /** Name of the value field */
  valueField?: string;
  /** Prop name through which the component receives options data */
  optionsPropName?: string;
  /** Whether to call the api immediately */
  immediate?: boolean;
  /** Whether to refetch data on every `visibleEvent` */
  alwaysLoad?: boolean;
  /** Callback before the api request */
  beforeFetch?: AnyPromiseFunction<any, any>;
  /** Callback after the api request */
  afterFetch?: AnyPromiseFunction<any, any>;
  /** Options passed directly, also used as fallback when the api returns no data */
  options?: OptionsItem[];
  /** Name of the component slot used to show a "loading" icon */
  loadingSlot?: string;
  /** Name of the event that triggers the api request */
  visibleEvent?: string;
  /** v-model prop name of the component; defaults to modelValue. Some components may use value */
  modelPropName?: string;
  /** Whether the tree component expands all nodes by default */
  treeDefaultExpandAll?: boolean;
}

export type TreeEmits = {
  optionsChange: [OptionsItem[]];
  search: [string];
};

export enum ToolbarEnum {
  SELECT_ALL,
  UN_SELECT_ALL,
  EXPAND_ALL,
  UN_EXPAND_ALL,
  CHECK_STRICTLY,
  CHECK_UN_STRICTLY,
}

export interface MenuInfo {
  key: ToolbarEnum;
}

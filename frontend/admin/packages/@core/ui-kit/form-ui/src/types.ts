import type { VbenButtonProps } from '@vben-core/shadcn-ui';
import type { ClassType } from '@vben-core/typings';
import type { FieldOptions, FormContext, GenericObject } from 'vee-validate';
import type { ZodTypeAny } from 'zod';

import type { FormApi } from './form-api';

import type { Component, HtmlHTMLAttributes, Ref } from 'vue';

export type FormLayout = 'horizontal' | 'vertical';

export type BaseFormComponentType =
  | 'DefaultButton'
  | 'PrimaryButton'
  | 'VbenCheckbox'
  | 'VbenInput'
  | 'VbenInputPassword'
  | 'VbenPinInput'
  | 'VbenSelect'
  | (Record<never, never> & string);

type Breakpoints = '' | '2xl:' | '3xl:' | 'lg:' | 'md:' | 'sm:' | 'xl:';

type GridCols = 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 | 13;

export type WrapperClassType =
  | `${Breakpoints}grid-cols-${GridCols}`
  | (Record<never, never> & string);

export type FormItemClassType =
  | `${Breakpoints}cols-end-${'auto' | GridCols}`
  | `${Breakpoints}cols-span-${'auto' | 'full' | GridCols}`
  | `${Breakpoints}cols-start-${'auto' | GridCols}`
  | (Record<never, never> & string)
  | WrapperClassType;

export type FormFieldOptions = Partial<
  {
    validateOnBlur?: boolean;
    validateOnChange?: boolean;
    validateOnInput?: boolean;
    validateOnModelUpdate?: boolean;
  } & FieldOptions
>;

export interface FormShape {
  /** Default value */
  default?: any;
  /** Field name */
  fieldName: string;
  /** Whether it is required */
  required?: boolean;
  rules?: ZodTypeAny;
}

export type MaybeComponentPropKey =
  | 'options'
  | 'placeholder'
  | 'title'
  | keyof HtmlHTMLAttributes
  | (Record<never, never> & string);

export type MaybeComponentProps = { [K in MaybeComponentPropKey]?: any };

export type FormActions = FormContext<GenericObject>;

export type CustomRenderType = (() => Component | string) | string;

export type FormSchemaRuleType =
  | 'required'
  | 'selectRequired'
  | null
  | (Record<never, never> & string)
  | ZodTypeAny;

type FormItemDependenciesCondition<T = boolean | PromiseLike<boolean>> = (
  value: Partial<Record<string, any>>,
  actions: FormActions,
) => T;

type FormItemDependenciesConditionWithRules = (
  value: Partial<Record<string, any>>,
  actions: FormActions,
) => FormSchemaRuleType | PromiseLike<FormSchemaRuleType>;

type FormItemDependenciesConditionWithProps = (
  value: Partial<Record<string, any>>,
  actions: FormActions,
) => MaybeComponentProps | PromiseLike<MaybeComponentProps>;

export interface FormItemDependencies {
  /**
   * Component props
   * @returns Component props
   */
  componentProps?: FormItemDependenciesConditionWithProps;
  /**
   * Whether it is disabled
   * @returns Whether it is disabled
   */
  disabled?: boolean | FormItemDependenciesCondition;
  /**
   * Whether to render (delete DOM)
   * @returns Whether to render
   */
  if?: boolean | FormItemDependenciesCondition;
  /**
   * Whether it is required
   * @returns Whether it is required
   */
  required?: FormItemDependenciesCondition;
  /**
   * Field rules
   */
  rules?: FormItemDependenciesConditionWithRules;
  /**
   * Whether it is hidden (CSS)
   * @returns Whether it is hidden
   */
  show?: boolean | FormItemDependenciesCondition;
  /**
   * Executes on any trigger
   */
  trigger?: FormItemDependenciesCondition<void>;
  /**
   * Trigger field
   */
  triggerFields: string[];
}

type ComponentProps =
  | ((
      value: Partial<Record<string, any>>,
      actions: FormActions,
    ) => MaybeComponentProps)
  | MaybeComponentProps;

export interface FormCommonConfig {
  /**
   * Props of all form items
   */
  componentProps?: ComponentProps;
  /**
   * Control styles of all form items
   */
  controlClass?: string;
  /**
   * Disabled states of all form items
   * @default false
   */
  disabled?: boolean;
  /**
   * Whether to disable change event listeners for all form items
   * @default false
   */
  disabledOnChangeListener?: boolean;
  /**
   * Empty state values of all form items, default is undefined; naive-ui uses null
   */
  emptyStateValue?: null | undefined;
  /**
   * Control styles of all form items
   * @default {}
   */
  formFieldProps?: FormFieldOptions;
  /**
   * Grid layout of all form items
   * @default ""
   */
  formItemClass?: string;
  /**
   * Hide labels of all form items
   * @default false
   */
  hideLabel?: boolean;
  /**
   * Whether to hide the required marker
   * @default false
   */
  hideRequiredMark?: boolean;
  /**
   * Label styles of all form items
   * @default ""
   */
  labelClass?: string;
  /**
   * Label widths of all form items
   */
  labelWidth?: number;
  /**
   * Wrapper styles of all form items
   */
  wrapperClass?: string;
}

type RenderComponentContentType = (
  value: Partial<Record<string, any>>,
  api: FormActions,
) => Record<string, any>;

export type HandleSubmitFn = (
  values: Record<string, any>,
) => Promise<void> | void;

export type HandleResetFn = (
  values: Record<string, any>,
) => Promise<void> | void;

export type FieldMappingTime = [
  string,
  [string, string],
  ([string, string] | string)?,
][];

export interface FormSchema<
  T extends BaseFormComponentType = BaseFormComponentType,
> extends FormCommonConfig {
  /** Component */
  component: Component | T;
  /** Component props */
  componentProps?: ComponentProps;
  /** Default value */
  defaultValue?: any;
  /** Dependencies */
  dependencies?: FormItemDependencies;
  /** Description */
  description?: string;
  /** Field name */
  fieldName: string;
  /** Help text */
  help?: string;
  /** Form item */
  label?: string;
  // Internal rendering of custom components
  renderComponentContent?: RenderComponentContentType;
  /** Field rules */
  rules?: FormSchemaRuleType;
  /** Suffix */
  suffix?: CustomRenderType;
}

export interface FormFieldProps extends FormSchema {
  required?: boolean;
}

export interface FormRenderProps<
  T extends BaseFormComponentType = BaseFormComponentType,
> {
  /**
   * Whether it is expanded, effective when showCollapseButton=true
   */
  collapsed?: boolean;
  /**
   * Number of rows to keep when collapsed
   * @default 1
   */
  collapsedRows?: number;
  /**
   * Whether to trigger the resize event
   * @default false
   */
  collapseTriggerResize?: boolean;
  /**
   * Common fallback config for form items; used when child items are not configured, child config takes precedence
   */
  commonConfig?: FormCommonConfig;
  /**
   * Component v-model event binding
   */
  componentBindEventMap?: Partial<Record<BaseFormComponentType, string>>;
  /**
   * Component collection
   */
  componentMap: Record<BaseFormComponentType, Component>;
  /**
   * Form instance
   */
  form?: FormContext<GenericObject>;
  /**
   * Form item layout
   */
  layout?: FormLayout;
  /**
   * Form definition
   */
  schema?: FormSchema<T>[];
  /**
   * Whether to show expand/collapse
   */
  showCollapseButton?: boolean;
  /**
   * Form grid layout
   * @default "grid-cols-1"
   */
  wrapperClass?: WrapperClassType;
}

export interface ActionButtonOptions extends VbenButtonProps {
  [key: string]: any;
  content?: string;
  show?: boolean;
}

export interface VbenFormProps<
  T extends BaseFormComponentType = BaseFormComponentType,
> extends Omit<
    FormRenderProps<T>,
    'componentBindEventMap' | 'componentMap' | 'form'
  > {
  /**
   * Whether to reverse the action buttons (submit button first)
   */
  actionButtonsReverse?: boolean;
  /**
   * CSS class of the form action area
   */
  actionWrapperClass?: ClassType;
  /**
   * Map form fields to time format
   */
  fieldMappingTime?: FieldMappingTime;
  /**
   * Form reset callback
   */
  handleReset?: HandleResetFn;
  /**
   * Form submit callback
   */
  handleSubmit?: HandleSubmitFn;
  /**
   * Form value change callback
   */
  handleValuesChange?: (values: Record<string, any>) => void;
  /**
   * Reset button props
   */
  resetButtonOptions?: ActionButtonOptions;
  /**
   * Whether to show the default action buttons
   * @default true
   */
  showDefaultActions?: boolean;

  /**
   * Submit button props
   */
  submitButtonOptions?: ActionButtonOptions;

  /**
   * Whether to submit the form when a field value changes
   * @default false
   */
  submitOnChange?: boolean;

  /**
   * Whether to submit the form on Enter
   * @default false
   */
  submitOnEnter?: boolean;
}

export type ExtendedFormApi = {
  useStore: <T = NoInfer<VbenFormProps>>(
    selector?: (state: NoInfer<VbenFormProps>) => T,
  ) => Readonly<Ref<T>>;
} & FormApi;

export interface VbenFormAdapterOptions<
  T extends BaseFormComponentType = BaseFormComponentType,
> {
  config?: {
    baseModelPropName?: string;
    disabledOnChangeListener?: boolean;
    emptyStateValue?: null | undefined;
    modelPropNameMap?: Partial<Record<T, string>>;
  };
  defineRules?: {
    required?: (
      value: any,
      params: any,
      ctx: Record<string, any>,
    ) => boolean | string;
    selectRequired?: (
      value: any,
      params: any,
      ctx: Record<string, any>,
    ) => boolean | string;
  };
}

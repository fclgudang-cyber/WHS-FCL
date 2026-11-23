import type { ClassType } from '@vben-core/typings';

import type { DrawerApi } from './drawer-api';

import type { Component, Ref } from 'vue';

export type DrawerPlacement = 'bottom' | 'left' | 'right' | 'top';

export interface DrawerProps {
  /**
   * Whether to mount to the content area
   * @default false
   */
  appendToMain?: boolean;
  /**
   * Cancel button text
   */
  cancelText?: string;
  class?: ClassType;
  /**
   * Whether to show the close button in the top right corner
   * @default true
   */
  closable?: boolean;
  /**
   * Whether clicking the popup mask closes the popup
   * @default true
   */
  closeOnClickModal?: boolean;
  /**
   * Whether pressing the ESC key closes the popup
   * @default true
   */
  closeOnPressEscape?: boolean;
  /**
   * Confirm button loading state
   * @default false
   */
  confirmLoading?: boolean;
  /**
   * Confirm button text
   */
  confirmText?: string;
  contentClass?: string;
  /**
   * Popup description
   */
  description?: string;
  /**
   * Whether to show the footer
   * @default true
   */
  footer?: boolean;
  /**
   * Popup footer style
   */
  footerClass?: ClassType;
  /**
   * Whether to show the header
   * @default true
   */
  header?: boolean;
  /**
   * Popup header style
   */
  headerClass?: ClassType;
  /**
   * Whether the popup is visible
   * @default false
   */
  loading?: boolean;

  /**
   * Whether to show the mask
   * @default true
   */
  modal?: boolean;
  /**
   * Whether to auto-focus
   */
  openAutoFocus?: boolean;
  /**
   * Drawer placement
   * @default right
   */
  placement?: DrawerPlacement;

  /**
   * Whether to show the cancel button
   * @default true
   */
  showCancelButton?: boolean;
  /**
   * Whether to show the confirm button
   * @default true
   */
  showConfirmButton?: boolean;
  /**
   * Popup title
   */
  title?: string;
  /**
   * Popup title tooltip
   */
  titleTooltip?: string;
  /**
   * Drawer z-index
   */
  zIndex?: number;
}

export interface DrawerState extends DrawerProps {
  /** Whether the popup is open */
  isOpen?: boolean;
  /**
   * Shared data
   */
  sharedData?: Record<string, any>;
}

export type ExtendedDrawerApi = {
  useStore: <T = NoInfer<DrawerState>>(
    selector?: (state: NoInfer<DrawerState>) => T,
  ) => Readonly<Ref<T>>;
} & DrawerApi;

export interface DrawerApiOptions extends DrawerState {
  /**
   * Independent popup component
   */
  connectedComponent?: Component;
  /**
   * Callback before closing; returning false prevents closing.
   * When a Promise is returned, its resolved value determines whether to close (e.g. dirty-data confirmation for form drawers,
   * see docs/form_drawer_close_guard.md)
   */
  onBeforeClose?: () => boolean | Promise<boolean> | void;
  /**
   * Callback when the cancel button is clicked
   */
  onCancel?: () => void;
  /**
   * Callback when the confirm button is clicked
   */
  onConfirm?: () => void;
  /**
   * Callback when the popup state changes
   * @param isOpen
   * @returns
   */
  onOpenChange?: (isOpen: boolean) => void;
}

import type { ModalApi } from './modal-api';

import type { Component, Ref } from 'vue';

export interface ModalProps {
  /**
   * Whether to mount to the content area
   * @default false
   */
  appendToMain?: boolean;
  /**
   * Whether to show a border
   * @default false
   */
  bordered?: boolean;
  /**
   * Cancel button text
   */
  cancelText?: string;
  /**
   * Whether to center
   * @default false
   */
  centered?: boolean;

  class?: string;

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
   * Disable the confirm button
   */
  confirmDisabled?: boolean;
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
   * Whether it is draggable
   * @default false
   */
  draggable?: boolean;
  /**
   * Whether to show the footer
   * @default true
   */
  footer?: boolean;
  footerClass?: string;
  /**
   * Whether to be fullscreen
   * @default false
   */
  fullscreen?: boolean;
  /**
   * Whether to show the fullscreen button
   * @default true
   */
  fullscreenButton?: boolean;
  /**
   * Whether to show the header
   * @default true
   */
  header?: boolean;
  headerClass?: string;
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
   * Popup z-index
   */
  zIndex?: number;
}

export interface ModalState extends ModalProps {
  /** Whether the popup is open */
  isOpen?: boolean;
  /**
   * Shared data
   */
  sharedData?: Record<string, any>;
}

export type ExtendedModalApi = {
  useStore: <T = NoInfer<ModalState>>(
    selector?: (state: NoInfer<ModalState>) => T,
  ) => Readonly<Ref<T>>;
} & ModalApi;

export interface ModalApiOptions extends ModalState {
  /**
   * Independent popup component
   */
  connectedComponent?: Component;
  /**
   * Callback before closing; returning false prevents closing
   * @returns
   */
  onBeforeClose?: () => void;
  /**
   * Callback when the cancel button is clicked
   */
  onCancel?: () => void;
  /**
   * Callback when the popup close animation ends
   * @returns
   */
  onClosed?: () => void;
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
  /**
   * Callback when the popup open animation ends
   * @returns
   */
  onOpened?: () => void;
}

import type { Component } from 'vue';

interface IContextMenuItem {
  /**
   * @zh_CN Whether to disable
   */
  disabled?: boolean;
  /**
   * @zh_CN Click event handler
   * @param data
   */
  handler?: (data: any) => void;
  /**
   * @zh_CN Icon
   */
  icon?: Component;
  /**
   * @zh_CN Whether to show the icon
   */
  inset?: boolean;
  /**
   * @zh_CN Unique identifier
   */
  key: string;
  /**
   * @zh_CN Whether it is a separator
   */
  separator?: boolean;
  /**
   * @zh_CN Shortcut key
   */
  shortcut?: string;
  /**
   * @zh_CN Title
   */
  text: string;
}
export type { IContextMenuItem };

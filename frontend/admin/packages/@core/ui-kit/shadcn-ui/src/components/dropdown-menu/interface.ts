import type { Component } from 'vue';

interface VbenDropdownMenuItem {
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
   * @zh_CN Title
   */
  label: string;
  /**
   * @zh_CN Whether it is a separator
   */
  separator?: boolean;
  /**
   * @zh_CN Unique identifier
   */
  value: string;
}

interface DropdownMenuProps {
  menus: VbenDropdownMenuItem[];
}

export type { DropdownMenuProps, VbenDropdownMenuItem };

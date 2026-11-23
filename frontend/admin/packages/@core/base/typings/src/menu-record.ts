import type { RouteRecordRaw } from 'vue-router';

import type { Component } from 'vue';

/**
 * Extended route raw object
 */
type ExRouteRecordRaw = {
  parent?: string;
  parents?: string[];
  path?: any;
} & RouteRecordRaw;

interface MenuRecordBadgeRaw {
  /**
   * Badge
   */
  badge?: string;
  /**
   * Badge type
   */
  badgeType?: 'dot' | 'normal';
  /**
   * Badge color
   */
  badgeVariants?: 'destructive' | 'primary' | string;
}

/**
 * Menu raw object
 */
interface MenuRecordRaw extends MenuRecordBadgeRaw {
  /**
   * Icon name when active
   */
  activeIcon?: string;
  /**
   * Submenu
   */
  children?: MenuRecordRaw[];
  /**
   * Whether the menu is disabled
   * @default false
   */
  disabled?: boolean;
  /**
   * Icon name
   */
  icon?: Component | string;
  /**
   * Menu name
   */
  name: string;
  /**
   * Sort number
   */
  order?: number;
  /**
   * Parent path
   */
  parent?: string;
  /**
   * All parent paths
   */
  parents?: string[];
  /**
   * Menu path, unique, can be used as a key
   */
  path: string;
  /**
   * Whether to show the menu
   * @default true
   */
  show?: boolean;
}

export type { ExRouteRecordRaw, MenuRecordBadgeRaw, MenuRecordRaw };

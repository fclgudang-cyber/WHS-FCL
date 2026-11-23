import type { MenuRecordRaw } from '@vben-core/typings';

interface NormalMenuProps {
  /**
   * Menu data
   */
  activePath?: string;
  /**
   * Whether it is collapsed
   */
  collapse?: boolean;
  /**
   * Menu item
   */
  menus?: MenuRecordRaw[];
  /**
   * @zh_CN Whether it is a rounded style
   * @default true
   */
  rounded?: boolean;
  /**
   * Theme
   */
  theme?: 'dark' | 'light';
}

export type { NormalMenuProps };

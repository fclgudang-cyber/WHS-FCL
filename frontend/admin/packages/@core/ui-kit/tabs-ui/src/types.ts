import type { IContextMenuItem } from '@vben-core/shadcn-ui';
import type { TabDefinition, TabsStyleType } from '@vben-core/typings';

export type TabsEmits = {
  close: [string];
  sortTabs: [number, number];
  unpin: [TabDefinition];
};

export interface TabsProps {
  active?: string;
  /**
   * @zh_CN content class
   * @default tabs-chrome
   */
  contentClass?: string;
  /**
   * @zh_CN Context menu
   */
  contextMenus?: (data: any) => IContextMenuItem[];
  /**
   * @zh_CN Whether it is draggable
   */
  draggable?: boolean;
  /**
   * @zh_CN Gap
   * @default 7
   * Only for tabs-chrome
   */
  gap?: number;
  /**
   * @zh_CN Maximum tab width
   * Only for tabs-chrome
   */
  maxWidth?: number;

  /**
   * @zh_CN Minimum tab width
   * Only for tabs-chrome
   */
  minWidth?: number;

  /**
   * @zh_CN Whether to show the icon
   */
  showIcon?: boolean;
  /**
   * @zh_CN Tab style
   */
  styleType?: TabsStyleType;

  /**
   * @zh_CN Tab data
   */
  tabs?: TabDefinition[];
}

export interface TabConfig extends TabDefinition {
  affixTab: boolean;
  closable: boolean;
  icon: string;
  key: string;
  title: string;
}

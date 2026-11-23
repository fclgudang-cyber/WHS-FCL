import type {
  ContentCompactType,
  LayoutHeaderModeType,
  LayoutType,
  ThemeModeType,
} from '@vben-core/typings';

interface VbenLayoutProps {
  /**
   * Fixed width of the content area
   * @default 'wide'
   */
  contentCompact?: ContentCompactType;
  /**
   * Fixed layout width
   * @default 1200
   */
  contentCompactWidth?: number;
  /**
   * padding
   * @default 16
   */
  contentPadding?: number;
  /**
   * paddingBottom
   * @default 16
   */
  contentPaddingBottom?: number;
  /**
   * paddingLeft
   * @default 16
   */
  contentPaddingLeft?: number;
  /**
   * paddingRight
   * @default 16
   */
  contentPaddingRight?: number;
  /**
   * paddingTop
   * @default 16
   */
  contentPaddingTop?: number;
  /**
   * Whether the footer is visible
   * @default false
   */
  footerEnable?: boolean;
  /**
   * Whether the footer is fixed
   * @default true
   */
  footerFixed?: boolean;
  /**
   * Footer height
   * @default 32
   */
  footerHeight?: number;

  /**
   * Header height
   * @default 48
   */
  headerHeight?: number;
  /**
   * Whether the header is hidden
   * @default false
   */
  headerHidden?: boolean;
  /**
   * Header display mode
   * @default 'fixed'
   */
  headerMode?: LayoutHeaderModeType;
  /**
   * Header theme
   */
  headerTheme?: ThemeModeType;
  /**
   * Whether to show the header sidebar toggle button
   * @default
   */
  headerToggleSidebarButton?: boolean;
  /**
   * Whether the header is shown
   * @default true
   */
  headerVisible?: boolean;
  /**
   * Whether to show on mobile
   * @default false
   */
  isMobile?: boolean;
  /**
   * Layout mode
   * sidebar-nav - Sidebar menu layout
   * header-nav - Header menu layout
   * mixed-nav - Sidebar & header menu layout
   * sidebar-mixed-nav - Sidebar mixed menu layout
   * full-content - Fullscreen content layout
   * @default sidebar-nav
   */
  layout?: LayoutType;
  /**
   * Sidebar menu collapsed state
   * @default false
   */
  sidebarCollapse?: boolean;
  /**
   * Whether to show the title when the sidebar menu is collapsed
   * @default true
   */
  sidebarCollapseShowTitle?: boolean;
  /**
   * Whether the sidebar is visible
   * @default true
   */
  sidebarEnable?: boolean;
  /**
   * Extra width when the sidebar menu is collapsed
   * @default 48
   */
  sidebarExtraCollapsedWidth?: number;
  /**
   * Whether the sidebar is hidden
   * @default false
   */
  sidebarHidden?: boolean;
  /**
   * Mixed sidebar width
   * @default 80
   */
  sidebarMixedWidth?: number;
  /**
   * Sidebar
   * @default dark
   */
  sidebarTheme?: ThemeModeType;
  /**
   * Sidebar width
   * @default 210
   */
  sidebarWidth?: number;
  /**
   *  Sidebar menu collapsed width
   * @default 48
   */
  sideCollapseWidth?: number;
  /**
   * Whether the tab is visible
   * @default true
   */
  tabbarEnable?: boolean;
  /**
   * Tab height
   * @default 30
   */
  tabbarHeight?: number;
  /**
   * zIndex
   * @default 100
   */
  zIndex?: number;
}
export type { VbenLayoutProps };

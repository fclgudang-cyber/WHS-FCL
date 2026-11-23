type LayoutType =
  | 'full-content'
  | 'header-nav'
  | 'mixed-nav'
  | 'sidebar-mixed-nav'
  | 'sidebar-nav';

type ThemeModeType = 'auto' | 'dark' | 'light';

/**
 * Preferences button position
 * fixed - Fixed on the right side
 * header - In the header
 * auto - Automatic
 */
type PreferencesButtonPositionType = 'auto' | 'fixed' | 'header';

type BuiltinThemeType =
  | 'custom'
  | 'deep-blue'
  | 'deep-green'
  | 'default'
  | 'gray'
  | 'green'
  | 'neutral'
  | 'orange'
  | 'pink'
  | 'red'
  | 'rose'
  | 'sky-blue'
  | 'slate'
  | 'stone'
  | 'violet'
  | 'yellow'
  | 'zinc'
  | (Record<never, never> & string);

type ContentCompactType = 'compact' | 'wide';

type LayoutHeaderModeType = 'auto' | 'auto-scroll' | 'fixed' | 'static';

/**
 * Login expiration mode
 * modal - Modal mode
 * page - Page mode
 */
type LoginExpiredModeType = 'modal' | 'page';

/**
 * Breadcrumb style
 * background - Background
 * normal - Default
 */
type BreadcrumbStyleType = 'background' | 'normal';

/**
 * Permission mode
 * backend - Backend permission mode
 * frontend - Frontend permission mode
 */
type AccessModeType = 'backend' | 'frontend';

/**
 * Navigation style
 * plain - Plain
 * rounded - Rounded
 */
type NavigationStyleType = 'plain' | 'rounded';

/**
 * Tab bar style
 * brisk - Brisk
 * card - Card
 * chrome - Chrome
 * plain - Plain
 */
type TabsStyleType = 'brisk' | 'card' | 'chrome' | 'plain';

/**
 * Page transition animation
 */
type PageTransitionType = 'fade' | 'fade-down' | 'fade-slide' | 'fade-up';

/**
 * Page transition animation
 * panel-center - Centered layout
 * panel-left - Left-aligned layout
 * panel-right - Right-aligned layout
 */
type AuthPageLayoutType = 'panel-center' | 'panel-left' | 'panel-right';

export type {
  AccessModeType,
  AuthPageLayoutType,
  BreadcrumbStyleType,
  BuiltinThemeType,
  ContentCompactType,
  LayoutHeaderModeType,
  LayoutType,
  LoginExpiredModeType,
  NavigationStyleType,
  PageTransitionType,
  PreferencesButtonPositionType,
  TabsStyleType,
  ThemeModeType,
};

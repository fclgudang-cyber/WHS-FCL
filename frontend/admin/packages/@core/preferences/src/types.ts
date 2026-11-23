import type {
  AccessModeType,
  AuthPageLayoutType,
  BreadcrumbStyleType,
  BuiltinThemeType,
  ContentCompactType,
  DeepPartial,
  LayoutHeaderModeType,
  LayoutType,
  LoginExpiredModeType,
  NavigationStyleType,
  PageTransitionType,
  PreferencesButtonPositionType,
  TabsStyleType,
  ThemeModeType,
} from '@vben-core/typings';

type SupportedLanguagesType = 'en-US' | 'id-ID';

interface AppPreferences {
  /** Permission mode */
  accessMode: AccessModeType;
  /** Login/registration page layout */
  authPageLayout: AuthPageLayoutType;
  /** Update check polling interval */
  checkUpdatesInterval: number;
  /** Whether to enable grayscale mode */
  colorGrayMode: boolean;
  /** Whether to enable color-blind mode */
  colorWeakMode: boolean;
  /** Whether to enable compact mode */
  compact: boolean;
  /** Whether to enable compact content mode */
  contentCompact: ContentCompactType;
  // /** Default application avatar */
  defaultAvatar: string;
  // /** Enable dynamic title */
  dynamicTitle: boolean;
  /** Whether to enable update checks */
  enableCheckUpdates: boolean;
  /** Whether to show preferences */
  enablePreferences: boolean;
  /**
   * @zh_CN Whether to enable refreshToken
   */
  enableRefreshToken: boolean;
  /** Whether it is mobile */
  isMobile: boolean;
  /** Layout mode */
  layout: LayoutType;
  /** Supported languages */
  locale: SupportedLanguagesType;
  /** Login expiration mode */
  loginExpiredMode: LoginExpiredModeType;
  /** Application name */
  name: string;
  /** Preferences button position */
  preferencesButtonPosition: PreferencesButtonPositionType;
  /**
   * @zh_CN Whether to enable watermark
   */
  watermark: boolean;
}

interface BreadcrumbPreferences {
  /** Whether breadcrumbs are enabled */
  enable: boolean;
  /** Whether to hide breadcrumbs when there is only one */
  hideOnlyOne: boolean;
  /** Whether the breadcrumb home icon is visible */
  showHome: boolean;
  /** Whether breadcrumb icons are visible */
  showIcon: boolean;
  /** Breadcrumb style */
  styleType: BreadcrumbStyleType;
}

interface CopyrightPreferences {
  /** Copyright company name */
  companyName: string;
  /** Copyright company name link */
  companySiteLink: string;
  /** Copyright date */
  date: string;
  /** Whether the copyright is visible */
  enable: boolean;
  /** ICP filing number */
  icp: string;
  /** ICP filing number link */
  icpLink: string;
  /** Whether the settings panel is shown */
  settingShow?: boolean;
}

interface FooterPreferences {
  /** Whether the footer is visible */
  enable: boolean;
  /** Whether the footer is fixed */
  fixed: boolean;
}

interface HeaderPreferences {
  /** Whether the header is enabled */
  enable: boolean;
  /** Whether the header is hidden (CSS-hidden) */
  hidden: boolean;
  /** Header display mode */
  mode: LayoutHeaderModeType;
}

interface LogoPreferences {
  /** Whether the logo is visible */
  enable: boolean;
  /** Logo URL */
  source: string;
}

interface NavigationPreferences {
  /** Navigation menu accordion mode */
  accordion: boolean;
  /** Whether the navigation menu is split, only effective when layout=mixed-nav */
  split: boolean;
  /** Navigation menu style */
  styleType: NavigationStyleType;
}

interface SidebarPreferences {
  /** Whether the sidebar is collapsed */
  collapsed: boolean;
  /** Whether to show the title when the sidebar is collapsed */
  collapsedShowTitle: boolean;
  /** Whether the sidebar is visible */
  enable: boolean;
  /** Menu auto-expand state */
  expandOnHover: boolean;
  /** Whether the sidebar extra area is collapsed */
  extraCollapse: boolean;
  /** Whether the sidebar is hidden - CSS */
  hidden: boolean;
  /** Sidebar width */
  width: number;
}

interface ShortcutKeyPreferences {
  /** Whether to enable global shortcuts */
  enable: boolean;
  /** Whether to enable the global lock-screen shortcut */
  globalLockScreen: boolean;
  /** Whether to enable the global logout shortcut */
  globalLogout: boolean;
  /** Whether to enable the global preferences shortcut */
  globalPreferences: boolean;
  /** Whether to enable the global search shortcut */
  globalSearch: boolean;
}

interface TabbarPreferences {
  /** Whether to enable tab dragging */
  draggable: boolean;
  /** Whether to enable multiple tabs */
  enable: boolean;
  /** Tab height */
  height: number;
  /** Enable tab caching */
  keepAlive: boolean;
  /** Whether to persist tabs */
  persist: boolean;
  /** Whether to enable tab icons */
  showIcon: boolean;
  /** Show the maximize button */
  showMaximize: boolean;
  /** Show the more button */
  showMore: boolean;
  /** Tab style */
  styleType: TabsStyleType;
}

interface ThemePreferences {
  /** Built-in theme name */
  builtinType: BuiltinThemeType;
  /** Error color */
  colorDestructive: string;
  /** Primary color */
  colorPrimary: string;
  /** Success color */
  colorSuccess: string;
  /** Warning color */
  colorWarning: string;
  /** Current theme */
  mode: ThemeModeType;
  /** Border radius */
  radius: string;
  /** Whether to enable a semi-dark header (only effective when theme='light') */
  semiDarkHeader: boolean;
  /** Whether to enable a semi-dark menu (only effective when theme='light') */
  semiDarkSidebar: boolean;
}

interface TransitionPreferences {
  /** Whether page transition animations are enabled */
  enable: boolean;
  // /** Whether to enable the page loading indicator */
  loading: boolean;
  /** Page transition animation */
  name: PageTransitionType | string;
  /** Whether to enable the page loading progress animation */
  progress: boolean;
}

interface WidgetPreferences {
  /** Whether to enable the fullscreen widget */
  fullscreen: boolean;
  /** Whether to enable the global search widget */
  globalSearch: boolean;
  /** Whether to enable the language switcher widget */
  languageToggle: boolean;
  /** Whether to enable the lock-screen feature */
  lockScreen: boolean;
  /** Whether to show the notification widget */
  notification: boolean;
  /** Show the refresh button */
  refresh: boolean;
  /** Whether to show the sidebar show/hide widget */
  sidebarToggle: boolean;
  /** Whether to show the theme switcher widget */
  themeToggle: boolean;
}

interface Preferences {
  /** Global config */
  app: AppPreferences;
  /** Header config */
  breadcrumb: BreadcrumbPreferences;
  /** Copyright config */
  copyright: CopyrightPreferences;
  /** Footer config */
  footer: FooterPreferences;
  /** Breadcrumb config */
  header: HeaderPreferences;
  /** Logo config */
  logo: LogoPreferences;
  /** Navigation config */
  navigation: NavigationPreferences;
  /** Shortcut config */
  shortcutKeys: ShortcutKeyPreferences;
  /** Sidebar config */
  sidebar: SidebarPreferences;
  /** Tab config */
  tabbar: TabbarPreferences;
  /** Theme config */
  theme: ThemePreferences;
  /** Animation config */
  transition: TransitionPreferences;
  /** Feature config */
  widget: WidgetPreferences;
}

type PreferencesKeys = keyof Preferences;

interface InitialOptions {
  namespace: string;
  overrides?: DeepPartial<Preferences>;
}
export type {
  AppPreferences,
  BreadcrumbPreferences,
  FooterPreferences,
  HeaderPreferences,
  InitialOptions,
  LogoPreferences,
  NavigationPreferences,
  Preferences,
  PreferencesKeys,
  ShortcutKeyPreferences,
  SidebarPreferences,
  SupportedLanguagesType,
  TabbarPreferences,
  ThemePreferences,
  TransitionPreferences,
  WidgetPreferences,
};

import type { DeepPartial } from '@vben-core/typings';

import type { InitialOptions, Preferences } from './types';

import { markRaw, reactive, readonly, watch } from 'vue';

import { StorageManager } from '@vben-core/shared/cache';
import { isMacOs, merge } from '@vben-core/shared/utils';

import {
  breakpointsTailwind,
  useBreakpoints,
  useDebounceFn,
} from '@vueuse/core';

import { defaultPreferences } from './config';
import { updateCSSVariables } from './update-css-variables';

const STORAGE_KEY = 'preferences';
const STORAGE_KEY_LOCALE = `${STORAGE_KEY}-locale`;
const STORAGE_KEY_THEME = `${STORAGE_KEY}-theme`;

class PreferenceManager {
  private cache: null | StorageManager = null;
  // private flattenedState: Flatten<Preferences>;
  private initialPreferences: Preferences = defaultPreferences;
  private isInitialized: boolean = false;
  private readonly savePreferences: (preference: Preferences) => void;
  private state: Preferences = reactive<Preferences>({
    ...this.loadPreferences(),
  });
  constructor() {
    this.cache = new StorageManager();

    // Cache to avoid frequent operations
    this.savePreferences = useDebounceFn(
      (preference: Preferences) => this._savePreferences(preference),
      150,
    );
  }

  /**
   * Save preferences
   * @param {Preferences} preference - The preferences to save
   */
  private _savePreferences(preference: Preferences) {
    this.cache?.setItem(STORAGE_KEY, preference);
    this.cache?.setItem(STORAGE_KEY_LOCALE, preference.app.locale);
    this.cache?.setItem(STORAGE_KEY_THEME, preference.theme.mode);
  }

  /**
   * Handle the updated key-value pairs
   * Perform the corresponding actions based on the updated keys.
   * @param {DeepPartial<Preferences>} updates - Partial preferences to update
   */
  private handleUpdates(updates: DeepPartial<Preferences>) {
    const themeUpdates = updates.theme || {};
    const appUpdates = updates.app || {};
    if (themeUpdates && Object.keys(themeUpdates).length > 0) {
      updateCSSVariables(this.state);
    }

    if (
      Reflect.has(appUpdates, 'colorGrayMode') ||
      Reflect.has(appUpdates, 'colorWeakMode')
    ) {
      this.updateColorMode(this.state);
    }
  }

  private initPlatform() {
    const dom = document.documentElement;
    dom.dataset.platform = isMacOs() ? 'macOs' : 'window';
  }

  /**
   *  Load preferences from the cache. If no corresponding preferences are found, return the default preferences.
   */
  private loadCachedPreferences() {
    return this.cache?.getItem<Preferences>(STORAGE_KEY);
  }

  /**
   * Load preferences
   * @returns {Preferences} The loaded preferences
   */
  private loadPreferences(): Preferences {
    return this.loadCachedPreferences() || { ...defaultPreferences };
  }

  /**
   * Watch for changes in state and system preferences.
   */
  private setupWatcher() {
    if (this.isInitialized) {
      return;
    }

    // Watch breakpoints to determine whether it is mobile
    const breakpoints = useBreakpoints(breakpointsTailwind);
    const isMobile = breakpoints.smaller('md');
    watch(
      () => isMobile.value,
      (val) => {
        this.updatePreferences({
          app: { isMobile: val },
        });
      },
      { immediate: true },
    );

    // Watch for changes in system theme preferences
    window
      .matchMedia('(prefers-color-scheme: dark)')
      .addEventListener('change', ({ matches: isDark }) => {
        this.updatePreferences({
          theme: { mode: isDark ? 'dark' : 'light' },
        });
      });
  }

  /**
   * Update the page color mode (grayscale, color blindness)
   * @param preference
   */
  private updateColorMode(preference: Preferences) {
    if (preference.app) {
      const { colorGrayMode, colorWeakMode } = preference.app;
      const dom = document.documentElement;
      const COLOR_WEAK = 'invert-mode';
      const COLOR_GRAY = 'grayscale-mode';
      colorWeakMode
        ? dom.classList.add(COLOR_WEAK)
        : dom.classList.remove(COLOR_WEAK);
      colorGrayMode
        ? dom.classList.add(COLOR_GRAY)
        : dom.classList.remove(COLOR_GRAY);
    }
  }

  clearCache() {
    [STORAGE_KEY, STORAGE_KEY_LOCALE, STORAGE_KEY_THEME].forEach((key) => {
      this.cache?.removeItem(key);
    });
  }

  public getInitialPreferences() {
    return this.initialPreferences;
  }

  public getPreferences() {
    return readonly(this.state);
  }

  /**
   * Override preferences
   * overrides  The preferences to override
   * namespace  Namespace
   */
  public async initPreferences({ namespace, overrides }: InitialOptions) {
    // Whether it has been initialized
    if (this.isInitialized) {
      return;
    }
    // Initialize the storage manager
    this.cache = new StorageManager({ prefix: namespace });
    // Merge the initial preferences
    this.initialPreferences = merge({}, overrides, defaultPreferences);

    // Load and merge the currently stored preferences
    const mergedPreference = merge(
      {},
      // overrides,
      this.loadCachedPreferences() || {},
      this.initialPreferences,
    );

    // Bahasa China dihapus — normalisasi preferensi locale lama ke English.
    if ((mergedPreference.app as any)?.locale === 'zh-CN') {
      (mergedPreference.app as any).locale = 'en-US';
    }

    // Update preferences
    this.updatePreferences(mergedPreference);

    this.setupWatcher();

    this.initPlatform();
    // Mark as initialized
    this.isInitialized = true;
  }

  /**
   * Reset preferences
   * Preferences will be reset to their initial values and removed from localStorage.
   *
   * @example
   * Assume initialPreferences is { theme: 'light', language: 'en' }
   * The current state is { theme: 'dark', language: 'fr' }
   * this.resetPreferences();
   * After calling, state will be reset to { theme: 'light', language: 'en' }
   * And the corresponding items in localStorage will be removed
   */
  resetPreferences() {
    // Reset the state to the initial preferences
    Object.assign(this.state, this.initialPreferences);
    // Save the reset preferences
    this.savePreferences(this.state);
    // Remove the preferences item from storage
    [STORAGE_KEY, STORAGE_KEY_THEME, STORAGE_KEY_LOCALE].forEach((key) => {
      this.cache?.removeItem(key);
    });
    this.updatePreferences(this.state);
  }

  /**
   * Update preferences
   * @param updates - The preferences to update
   */
  public updatePreferences(updates: DeepPartial<Preferences>) {
    const mergedState = merge({}, updates, markRaw(this.state));

    Object.assign(this.state, mergedState);

    // Perform the corresponding actions based on the updated keys
    this.handleUpdates(updates);
    this.savePreferences(this.state);
  }
}

const preferencesManager = new PreferenceManager();
export { PreferenceManager, preferencesManager };

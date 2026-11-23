<script setup lang="ts">
import {
  computed,
  getCurrentInstance,
  nextTick,
  onMounted,
  onUnmounted,
  ref,
  watch,
} from 'vue';

import { preferences } from '@vben/preferences';

import { $t } from '#/locales';

import VueJsonEditor from 'json-editor-vue';

// The vanilla-jsoneditor dark theme is included via an inline <style> block (an indirect dependency cannot be imported directly)

// Type definitions
interface Props {
  modelValue: string;
  height?: number | string;
  disabled?: boolean;
  placeholder?: string;
  options?: {
    mode?: any;
    modes?: any[];
    search?: boolean;
  };
}

const props = withDefaults(defineProps<Props>(), {
  disabled: false,
  height: 500,
  placeholder: '{}',
  options: () => ({
    mode: 'text',
    modes: ['tree', 'code', 'form', 'text', 'view'],
    search: true,
  }),
});

const emit = defineEmits<{
  (e: 'change', value: string): void;
  (e: 'error', error: Error): void;
  (e: 'ready'): void;
  (e: 'update:modelValue', value: string): void;
}>();

// Reactive data
const localValue = ref(props.modelValue);
const jsonData = ref<any[] | null | Record<string, any>>(null);
const parseError = ref<string>('');
const isValidJson = ref(true);
const instance = getCurrentInstance();
let observer: MutationObserver | null = null;
let themeObserver: MutationObserver | null = null;

const isDark = ref(false);

const updateIsDark = () => {
  const prefersDark = preferences.theme.mode === 'dark';
  if (typeof document === 'undefined') {
    isDark.value = prefersDark;
    return;
  }
  const root = document.documentElement;
  isDark.value =
    prefersDark ||
    root.classList.contains('dark') ||
    root.classList.contains('theme-dark') ||
    root.classList.contains('json-editor-dark');
};

// computed
// Validate and format JSON
const validateAndFormat = (value: string) => {
  try {
    if (!value?.trim()) {
      parseError.value = '';
      isValidJson.value = true;
      return { parsed: null, formatted: '' };
    }
    const parsed = JSON.parse(String(value));
    const formatted = JSON.stringify(parsed, null, 2);
    parseError.value = '';
    isValidJson.value = true;
    return { parsed, formatted };
  } catch (error) {
    const err = error as Error;
    parseError.value = `${$t('common.editor.json_parse_error')}: ${err.message || $t('common.editor.unknown_error')}`;
    isValidJson.value = false;
    emit('error', err);
    return { parsed: null, formatted: value };
  }
};

// Initialize data
const initData = () => {
  const { parsed, formatted } = validateAndFormat(props.modelValue);
  localValue.value = formatted || props.placeholder;

  // 🛡️ Ensure jsonData is an object type
  if (parsed !== null && typeof parsed === 'object') {
    jsonData.value = parsed;
  } else if (parsed === null) {
    jsonData.value = {};
  } else {
    // Fallback: wrap non-object values
    jsonData.value = { value: parsed };
  }
};

// Watch for external value changes
watch(
  () => props.modelValue,
  (newVal) => {
    if (newVal !== localValue.value) {
      const { parsed, formatted } = validateAndFormat(newVal);
      localValue.value = formatted || newVal || props.placeholder;
      console.log('props.modelValue');
      try {
        jsonData.value = parsed || JSON.parse(props.placeholder);
      } catch {
        jsonData.value = {};
      }
    }
  },
  { immediate: true, deep: false },
);

// Watch for internal editor data changes
watch(
  () => jsonData.value,
  (newVal) => {
    if (newVal === null) return;

    if (typeof newVal === 'string') {
      if (newVal !== localValue.value) {
        localValue.value = newVal;
        emit('update:modelValue', newVal);
        emit('change', newVal);
      }
      return;
    }

    // Normal object/array: serialize to a string
    try {
      const newValue = JSON.stringify(newVal, null, 2);
      if (newValue !== localValue.value) {
        localValue.value = newValue;
        emit('update:modelValue', newValue);
        emit('change', newValue);
      }
      parseError.value = '';
      isValidJson.value = true;
    } catch (error) {
      const err = error as Error;
      parseError.value = `${$t('common.editor.json_serialize_error')}: ${err.message || $t('common.editor.unknown_error')}`;
      isValidJson.value = false;
      emit('error', err);
    }
  },
  { deep: true },
);

// Height calculation (improved type safety)
const editorHeight = computed(() => {
  let baseHeight = 500;

  if (typeof props.height === 'number') {
    baseHeight = props.height;
  } else if (typeof props.height === 'string') {
    const numericHeight = Number(props.height);
    if (!Number.isNaN(numericHeight)) {
      baseHeight = numericHeight;
    } else if (props.height.endsWith('px')) {
      const pxValue = Number(props.height.replace('px', ''));
      if (!Number.isNaN(pxValue)) {
        baseHeight = pxValue;
      }
    } else {
      // Non-numeric heights such as percentages are returned as-is
      return props.height;
    }
  }

  const finalHeight = Math.max(baseHeight - 40, 200);
  return `${finalHeight}px`;
});

// Refresh editor styles
const refreshEditor = () => {
  nextTick(() => {
    const container = instance?.proxy?.$el as HTMLElement | undefined;
    if (!container) return;
    container.dataset.theme = isDark.value ? 'dark' : 'light';
  });
};

// Watch for theme changes
watch(
  () => preferences.theme.mode,
  () => {
    updateIsDark();
    refreshEditor();
  },
  { immediate: true },
);

// Watch for editor mode changes
watch(
  () => props.options?.mode,
  () => {
    refreshEditor();
  },
);

// Handle the editor's change event
const handleEditorChange = (value: any) => {
  if (typeof value === 'string') {
    const rawValue = value;
    localValue.value = rawValue;
    emit('update:modelValue', rawValue);
    emit('change', rawValue);

    const { parsed } = validateAndFormat(rawValue);
    if (parsed !== null && typeof parsed === 'object') {
      jsonData.value = parsed;
    }
    return;
  }

  if (Array.isArray(value) || (value !== null && typeof value === 'object')) {
    return;
  }

  jsonData.value = { value };
  refreshEditor();
};

// Initialization and teardown logic
onMounted(() => {
  updateIsDark();
  initData();
  nextTick(() => {
    emit('ready');
    refreshEditor();

    if (typeof document !== 'undefined') {
      const root = document.documentElement;
      themeObserver = new MutationObserver(() => {
        updateIsDark();
        refreshEditor();
      });
      themeObserver.observe(root, {
        attributes: true,
        attributeFilter: ['class'],
      });
    }

    const container = instance?.proxy?.$el as HTMLElement | undefined;
    if (!container) return;

    const editorEl = container.querySelector('.json-editor-core');

    if (editorEl) {
      observer = new MutationObserver((mutations) => {
        const hasStyleChange = mutations.some(
          (m) =>
            m.type === 'attributes' &&
            ['class', 'style'].includes(m.attributeName || ''),
        );
        if (isDark.value && hasStyleChange) {
          refreshEditor();
        }
      });

      observer.observe(editorEl, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ['class', 'style'],
      });
    }
  });
});

onUnmounted(() => {
  if (themeObserver) {
    themeObserver.disconnect();
    themeObserver = null;
  }
  if (observer) {
    observer.disconnect();
    observer = null;
  }
});
</script>

<template>
  <div class="json-editor-container" :class="{ 'jse-theme-dark': isDark }">
    <!-- Error message -->
    <div v-if="parseError" class="error-message">
      {{ parseError }}
    </div>

    <VueJsonEditor
      v-model="jsonData"
      :mode="options?.mode"
      :disabled="disabled"
      :search="options?.search"
      :placeholder="placeholder"
      :style="{ height: editorHeight, width: '100%' }"
      class="json-editor-core"
      @change="handleEditorChange"
    />
  </div>
</template>

<style scoped>
/* ============ Container ============ */
.json-editor-container {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  overflow: hidden;
  border: 1px solid hsl(var(--border));
  border-radius: 8px;
  background-color: hsl(var(--background));
  transition:
    border-color 0.2s cubic-bezier(0.08, 0.82, 0.17, 1),
    box-shadow 0.2s cubic-bezier(0.08, 0.82, 0.17, 1);
  /* vanilla-jsoneditor's built-in --jse-* variable system */
  --jse-theme-color: hsl(var(--accent-lighter));
  --jse-theme-color-highlight: hsl(var(--accent));

  /* Selected state of the mode-switch buttons */
  --jse-button-primary-background: hsl(var(--primary) / 10%);
  --jse-button-primary-background-highlight: hsl(var(--primary) / 15%);
  --jse-button-primary-color: hsl(var(--primary));
}

/* Focus state */
.json-editor-container:focus-within {
  border-color: hsl(var(--primary));
  box-shadow: 0 0 0 3px hsl(var(--primary) / 10%);
}

/* ============ Error message ============ */
.error-message {
  padding: 8px 12px;
  margin: 0;
  font-size: 12px;
  line-height: 1.4;
  color: hsl(var(--destructive));
  background-color: hsl(var(--destructive) / 5%);
  border-bottom: 1px solid hsl(var(--destructive) / 20%);
}

/* ============ Editor core ============ */
.json-editor-container :deep(.json-editor-core) {
  flex: 1;
  width: 100%;
  overflow: hidden;
}
</style>

<!-- vanilla-jsoneditor dark theme (colors mapped to Vben framework CSS variables) -->
<style>
.jse-theme-dark {
  --jse-theme: dark !important;
  --jse-theme-color: hsl(var(--accent-lighter)) !important;
  --jse-theme-color-highlight: hsl(var(--accent-dark)) !important;

  /* ===== Background colors ===== */
  --jse-background-color: hsl(var(--background));
  --jse-panel-background: hsl(var(--accent));
  --jse-panel-background-border: 1px solid hsl(var(--accent-dark));
  --jse-modal-background: hsl(var(--accent));
  --jse-modal-code-background: hsl(var(--accent));
  --jse-modal-overlay-background: hsl(0deg 0% 0% / 60%);

  /* ===== Text colors ===== */
  --jse-text-color: hsl(var(--foreground));
  --jse-text-color-inverse: hsl(var(--muted-foreground));
  --jse-menu-color: hsl(var(--foreground));

  /* ===== Border colors ===== */
  --jse-main-border: 1px solid hsl(var(--accent-dark));
  --jse-panel-border: 1px solid hsl(var(--accent-dark));
  --jse-panel-color: hsl(var(--foreground));
  --jse-panel-color-readonly: hsl(var(--muted-foreground));

  /* ===== Toolbar/menu buttons ===== */
  --jse-panel-button-color: hsl(var(--foreground));
  --jse-panel-button-color-highlight: hsl(var(--foreground));
  --jse-panel-button-background: transparent;
  --jse-panel-button-background-highlight: hsl(0deg 0% 100% / 8%);

  /* Selected state of the mode-switch buttons */
  --jse-button-primary-background: hsl(var(--primary) / 20%);
  --jse-button-primary-background-highlight: hsl(var(--primary) / 30%);
  --jse-button-primary-color: hsl(var(--primary));

  /* ===== Navigation bar ===== */
  --jse-navigation-bar-background: hsl(var(--accent-dark));
  --jse-navigation-bar-background-highlight: hsl(var(--accent-darker));
  --jse-navigation-bar-dropdown-color: hsl(var(--foreground));

  /* ===== Context menu ===== */
  --jse-context-menu-background: hsl(var(--accent));
  --jse-context-menu-background-highlight: hsl(var(--accent-dark));
  --jse-context-menu-separator-color: hsl(var(--accent-dark));
  --jse-context-menu-color: hsl(var(--foreground));
  --jse-context-menu-pointer-background: hsl(var(--accent-darker));
  --jse-context-menu-pointer-background-highlight: hsl(var(--muted-foreground));
  --jse-context-menu-pointer-color: hsl(var(--foreground));

  /* ===== Syntax highlighting ===== */
  --jse-key-color: hsl(var(--primary));
  --jse-value-color: hsl(var(--foreground));
  --jse-value-color-number: hsl(var(--success));
  --jse-value-color-boolean: hsl(291deg 61% 64%);
  --jse-value-color-null: hsl(291deg 61% 64%);
  --jse-value-color-string: hsl(var(--success));
  --jse-value-color-url: hsl(var(--primary));
  --jse-delimiter-color: hsl(var(--muted-foreground));

  /* ===== Interaction states ===== */
  --jse-edit-outline: 2px solid hsl(var(--primary));
  --jse-selection-background-color: hsl(var(--accent-dark));
  --jse-selection-background-inactive-color: hsl(var(--accent));
  --jse-hover-background-color: hsl(0deg 0% 100% / 6%);
  --jse-active-line-background-color: hsl(0deg 0% 100% / 4%);
  --jse-search-match-background-color: hsl(var(--accent-dark));

  /* ===== Folding/search ===== */
  --jse-collapsed-items-background-color: hsl(var(--accent));
  --jse-collapsed-items-selected-background-color: hsl(var(--accent-dark));
  --jse-collapsed-items-link-color: hsl(var(--muted-foreground));
  --jse-collapsed-items-link-color-highlight: hsl(var(--primary));
  --jse-search-match-color: hsl(var(--accent-darker));
  --jse-search-match-outline: 1px solid hsl(var(--muted-foreground));
  --jse-search-match-active-color: hsl(var(--accent-darker));
  --jse-search-match-active-outline: 1px solid hsl(var(--muted-foreground));

  /* ===== Tags/tables ===== */
  --jse-tag-background: hsl(var(--accent-dark));
  --jse-tag-color: hsl(var(--muted-foreground));
  --jse-table-header-background: hsl(var(--accent));
  --jse-table-header-background-highlight: hsl(var(--accent-dark));
  --jse-table-row-odd-background: hsl(0deg 0% 100% / 3%);

  /* ===== Inputs/buttons ===== */
  --jse-input-background: hsl(var(--accent));
  --jse-input-border: 1px solid hsl(var(--accent-dark));
  --jse-button-background: hsl(var(--accent-darker));
  --jse-button-background-highlight: hsl(var(--muted-foreground));
  --jse-button-color: hsl(var(--foreground));
  --jse-button-secondary-background: hsl(var(--accent-dark));
  --jse-button-secondary-background-highlight: hsl(var(--accent-darker));
  --jse-button-secondary-background-disabled: hsl(var(--accent));
  --jse-button-secondary-color: hsl(var(--foreground));
  --jse-a-color: hsl(var(--primary));
  --jse-a-color-highlight: hsl(var(--primary));

  /* ===== Tooltips ===== */
  --jse-tooltip-color: hsl(var(--foreground));
  --jse-tooltip-background: hsl(var(--accent));
  --jse-tooltip-border: 1px solid hsl(var(--accent-dark));
  --jse-tooltip-action-button-color: hsl(var(--foreground));
  --jse-tooltip-action-button-background: hsl(var(--accent-darker));

  /* ===== Svelte Select ===== */
  --jse-svelte-select-background: hsl(var(--accent));
  --jse-svelte-select-border: 1px solid hsl(var(--accent-dark));
  --list-background: hsl(var(--accent));
  --item-hover-bg: hsl(var(--accent-dark));
  --multi-item-bg: hsl(var(--accent-dark));
  --input-color: hsl(var(--foreground));
  --multi-clear-bg: hsl(var(--accent-darker));
  --multi-item-clear-icon-color: hsl(var(--foreground));
  --multi-item-outline: 1px solid hsl(var(--accent-darker));
  --list-shadow: 0 2px 8px 0 hsl(0deg 0% 0% / 40%);

  /* ===== Other ===== */
  --jse-color-picker-background: hsl(var(--accent-dark));
  --jse-color-picker-border-box-shadow: hsl(var(--accent-darker)) 0 0 0 1px;

  /* Focus-state border */
  border-color: hsl(var(--accent-dark)) !important;
}

/* ===== Light mode: toolbar mode-switch buttons ===== */
.json-editor-container:not(.jse-theme-dark) .jse-menu {
  background-color: hsl(var(--accent-lighter)) !important;
}

.json-editor-container:not(.jse-theme-dark) .jse-menu button {
  color: hsl(var(--muted-foreground)) !important;
  background-color: transparent !important;
}

.json-editor-container:not(.jse-theme-dark) .jse-menu button:hover {
  color: hsl(var(--foreground)) !important;
  background-color: hsl(0deg 0% 0% / 4%) !important;
}

.json-editor-container:not(.jse-theme-dark) .jse-menu button[class*='selected'],
.json-editor-container:not(.jse-theme-dark) .jse-menu button[class*='active'],
.json-editor-container:not(.jse-theme-dark) .jse-menu button.selected,
.json-editor-container:not(.jse-theme-dark) .jse-menu button.active {
  color: hsl(var(--primary)) !important;
  background-color: hsl(var(--primary) / 10%) !important;
}

.json-editor-container:not(.jse-theme-dark)
  .jse-menu
  button[style*='theme-color'] {
  color: hsl(var(--primary)) !important;
  background-color: hsl(var(--primary) / 10%) !important;
  background-image: none !important;
}

html.dark .json-editor-container:focus-within {
  border-color: hsl(var(--primary));
  box-shadow: 0 0 0 3px hsl(var(--primary) / 18%);
}

/* ===== Dark mode: toolbar mode-switch buttons ===== */
html.dark .jse-theme-dark .jse-menu button {
  color: hsl(var(--muted-foreground)) !important;
  background-color: transparent !important;
}

html.dark .jse-theme-dark .jse-menu button:hover {
  color: hsl(var(--foreground)) !important;
  background-color: hsl(0deg 0% 100% / 6%) !important;
}

html.dark .jse-theme-dark .jse-menu button[class*='selected'],
html.dark .jse-theme-dark .jse-menu button[class*='active'],
html.dark .jse-theme-dark .jse-menu button.selected,
html.dark .jse-theme-dark .jse-menu button.active {
  color: hsl(var(--primary)) !important;
  background-color: hsl(var(--primary) / 18%) !important;
}

html.dark .jse-theme-dark .jse-menu button[style*='theme-color'] {
  color: hsl(var(--primary)) !important;
  background-color: hsl(var(--primary) / 18%) !important;
  background-image: none !important;
}
</style>

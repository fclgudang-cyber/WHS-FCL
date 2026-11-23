<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from 'vue';

import { preferences } from '@vben/preferences';

import hljs from 'highlight.js';
import * as monaco from 'monaco-editor';

import { $t } from '#/locales';

import { initMonacoWorkers } from './monaco-loader';
import { isDarkMode } from './utils';

// Extend the monaco theme type for stronger type safety
type MonacoTheme = 'dark' | 'hc-black' | 'light' | 'vs' | 'vs-dark';
type EditorLanguage =
  | 'c'
  | 'cpp'
  | 'csharp'
  | 'css'
  | 'go'
  | 'html'
  | 'java'
  | 'javascript'
  | 'json'
  | 'plaintext'
  | 'python'
  | 'typescript'
  | string;

interface Props {
  modelValue: string;
  height?: number | string;
  disabled?: boolean;
  placeholder?: string;
  autoDetectLanguage?: boolean;
  options?: {
    fontSize?: number;
    language?: EditorLanguage;
    lineNumbers?: boolean;
    // Support more native monaco configuration options
    minimap?: boolean;
    tabSize?: number;
    theme?: MonacoTheme;
    wordWrap?: 'bounded' | 'off' | 'on' | 'wordWrapColumn';
  };
}

// Props definition and defaults (must come before all non-import code)
const props = withDefaults(defineProps<Props>(), {
  autoDetectLanguage: true, // enable auto-detection by default
  disabled: false,
  height: '100%',
  placeholder: $t('common.editor.please_input_content'),
  options: () => ({
    language: 'javascript',
    theme: 'light',
    lineNumbers: true,
    tabSize: 2,
    minimap: false,
    fontSize: 14,
    wordWrap: 'on',
  }),
});

const emit = defineEmits<{
  (e: 'change', value: string): void;
  (e: 'error', error: Error): void;
  (e: 'ready'): void;
  (e: 'update:modelValue', value: string): void;
}>();

const languageMap: Record<string, EditorLanguage> = {
  javascript: 'javascript',
  js: 'javascript',
  typescript: 'typescript',
  ts: 'typescript',
  json: 'json',
  html: 'html',
  css: 'css',
  python: 'python',
  java: 'java',
  sql: 'sql',
  markdown: 'markdown',
  shell: 'shell',
  php: 'php',
  go: 'go',
  golang: 'go',
  ruby: 'ruby',
  c: 'c',
  'c++': 'cpp',
  cplusplus: 'cpp',
  cpp: 'cpp',
  'c#': 'csharp',
  csharp: 'csharp',
};

/**
 * Automatically detect the programming language from the code content
 */
const detectLanguage = (content: string): EditorLanguage => {
  try {
    if (!content || content.trim() === '') {
      return props.options?.language || 'plaintext';
    }

    // 1. Detect JSON first (special handling: higher detection accuracy)
    if (content.trim().startsWith('{') || content.trim().startsWith('[')) {
      try {
        JSON.parse(content);
        return 'json';
      } catch {
        // JSON parsing failed, continue with other detection
      }
    }

    const detectedLanguage = hljs.highlightAuto(content);

    // 2. Recognize using language-detect
    const detected = detectedLanguage.language;
    const detectedKey =
      typeof detected === 'string' ? detected.toLowerCase() : '';
    // 3. Map to a monaco-supported language ID; return plaintext if unmatched
    return languageMap[detectedKey] || 'plaintext';
  } catch (error) {
    emit(
      'error',
      new Error(`Language detection failed: ${(error as Error).message}`),
    );
    return props.options?.language || 'plaintext';
  }
};

// Initialize monaco workers (ensure this runs only once)
if (typeof window !== 'undefined') {
  initMonacoWorkers();
}

// Reactive data
const editorContainer = ref<HTMLDivElement | null>(null);
let editor: monaco.editor.IStandaloneCodeEditor | null = null;
let editorModel: monaco.editor.ITextModel | null = null; // Manage the model separately to avoid memory leaks
const isUpdatingFromProp = ref(false); // Use a ref to avoid closure issues

// Compute the editor height (with safeguards and a minimum height)
const editorHeight = computed(() => {
  if (typeof props.height === 'number') {
    return `${Math.max(props.height, 200)}px`; // minimum height 200px
  }
  // Handle percentage/px strings, default 100%
  return props.height?.toString() || '100%';
});

// Compute the theme name (compatible with native monaco themes, supports auto dark mode switching)
const themeName = computed<MonacoTheme>(() => {
  const propsTheme = props.options?.theme;
  // If a theme is explicitly specified, use it
  if (propsTheme && propsTheme !== 'light' && propsTheme !== 'dark') {
    return propsTheme;
  }
  // Otherwise determine automatically from isDarkMode
  return isDarkMode() ? 'vs-dark' : 'vs';
});

// Watch for external value changes (with debounce and empty-value handling)
watch(
  () => props.modelValue,
  async (newVal) => {
    if (!editor || isUpdatingFromProp.value) return;

    // Avoid frequent updates; wait for the DOM to be ready
    await nextTick();

    // Skip the update if the editor's value already matches the new value
    const currentValue = editor.getValue();
    if (currentValue === newVal) {
      return;
    }

    isUpdatingFromProp.value = true;

    // Save the current cursor position
    const currentPosition = editor.getPosition();

    // Empty value handling: show a placeholder (monaco has no native placeholder, so simulate it)
    const valueToSet = newVal || '';
    editor.setValue(valueToSet);

    // Auto-detect the language and update it
    if (props.autoDetectLanguage && editorModel && valueToSet.trim()) {
      const detectedLanguage = detectLanguage(valueToSet);
      monaco.editor.setModelLanguage(editorModel, detectedLanguage);
    }

    // Restore the cursor position so it does not jump to the start
    if (currentPosition && valueToSet.length >= currentPosition.column) {
      editor.setPosition(currentPosition);
    }

    isUpdatingFromProp.value = false;
  },
  { immediate: true, flush: 'post' }, // ensure it runs after the DOM updates
);

// Watch for theme changes
watch(
  () => themeName.value,
  (newTheme) => {
    if (editor) {
      // Set the global theme first, then force a redraw
      monaco.editor.setTheme(newTheme);
      editor.layout();
    }
  },
  { immediate: true },
);

// Watch for system dark mode changes (preferences)
watch(
  () => preferences.theme.mode,
  () => {
    // The themeName computed will recalculate automatically, triggering the watch above
    if (editor) {
      const newTheme = isDarkMode() ? 'vs-dark' : 'vs';
      monaco.editor.setTheme(newTheme);
      editor.layout();
    }
  },
);

watch(
  () => props.disabled,
  (disabled) => {
    if (editor) {
      editor.updateOptions({ readOnly: disabled });
    }
  },
);

// Initialize the editor (with improved error handling and configuration)
onMounted(async () => {
  try {
    if (!editorContainer.value) {
      const error = new Error('Editor container element not found');
      emit('error', error);
      console.error('Monaco editor initialization failed:', error);
      return;
    }

    await nextTick(); // ensure the container is mounted

    // Create a standalone model for easier management
    const initialLanguage = props.autoDetectLanguage
      ? detectLanguage(props.modelValue || '')
      : props.options?.language || 'javascript';

    editorModel = monaco.editor.createModel(
      props.modelValue || '',
      initialLanguage,
    );

    // Create the editor instance (with complete configuration)
    editor = monaco.editor.create(editorContainer.value, {
      model: editorModel,
      theme: themeName.value,
      automaticLayout: true, // automatically adapt to container size
      minimap: {
        enabled: props.options?.minimap !== false,
      },
      lineNumbers: props.options?.lineNumbers === false ? 'off' : 'on',
      tabSize: props.options?.tabSize || 2,
      insertSpaces: true,
      readOnly: props.disabled,
      scrollBeyondLastLine: false,
      wordWrap: props.options?.wordWrap || 'on',
      fontSize: props.options?.fontSize || 14,
      fontFamily: "'Monaco', 'Menlo', 'Ubuntu Mono', 'Consolas', monospace",
      lineHeight: 1.6,
      // UX-enhancing options
      quickSuggestions: !props.disabled, // disable suggestions when disabled
      codeLens: !props.disabled,
      folding: true, // enable code folding
      colorDecorators: true,
      // Performance optimizations
      renderLineHighlight: 'gutter',
      scrollbar: {
        vertical: 'visible',
        horizontal: 'auto',
      },
    });

    // Watch editor content changes (debounced)
    let changeTimeout: null | number = null;
    editor.onDidChangeModelContent(() => {
      if (isUpdatingFromProp.value || !editor) return;

      // Debounce: avoid triggering events too frequently
      if (changeTimeout) clearTimeout(changeTimeout);
      changeTimeout = window.setTimeout(() => {
        const newValue = editor!.getValue() || '';
        emit('update:modelValue', newValue);
        emit('change', newValue);
      }, 100);
    });

    // Simulate a placeholder (monaco has no native support)
    const updatePlaceholder = () => {
      if (!editor || !props.placeholder) return;
      const value = editor.getValue().trim();
      const domNode = editor.getDomNode();
      if (domNode) {
        const placeholderEl = domNode.querySelector('.monaco-placeholder');
        if (!value && !placeholderEl) {
          const placeholder = document.createElement('div');
          placeholder.className = 'monaco-placeholder';
          placeholder.style.position = 'absolute';
          placeholder.style.top = '10px';
          placeholder.style.left = '10px';
          placeholder.style.color = 'hsl(var(--input-placeholder))';
          placeholder.style.pointerEvents = 'none';
          placeholder.style.fontSize = `${props.options?.fontSize || 14}px`;
          placeholder.textContent = props.placeholder;
          domNode.append(placeholder);
        } else if (value && placeholderEl) {
          placeholderEl.remove();
        }
      }
    };

    // Initialize the placeholder and watch for changes
    updatePlaceholder();
    editor.onDidChangeModelContent(updatePlaceholder);

    // Emit the ready event
    emit('ready');
  } catch (error) {
    emit('error', error as Error);
    console.error('Monaco editor initialization failed:', error);
  }
});

// Clean up editor instances (fully avoid memory leaks)
onBeforeUnmount(() => {
  if (editor) {
    editor.dispose();
    editor = null;
  }
  if (editorModel) {
    editorModel.dispose();
    editorModel = null;
  }
  // Clear the monaco cache (optional, depending on the situation)
  monaco.editor.getModels().forEach((model) => model.dispose());
});

// Expose editor methods (with stronger type safety)
defineExpose({
  focus: () => {
    editor?.focus();
    editor?.revealLine(1);
  },
  setLanguage: (language: EditorLanguage) => {
    if (editor && editorModel) {
      monaco.editor.setModelLanguage(editorModel, language);
    }
  },
  getValue: (): string => {
    return editor?.getValue() || '';
  },
  setValue: (value: string) => {
    if (editor) {
      isUpdatingFromProp.value = true;
      editor.setValue(value);
      isUpdatingFromProp.value = false;
    }
  },
  getEditorInstance: (): monaco.editor.IStandaloneCodeEditor | null => {
    return editor;
  },
  formatCode: () => {
    if (editor && editorModel && !props.disabled) {
      // Note: formatting requires integrating an external formatter (e.g., prettier).
      // Only the interface is kept here; the implementation must be done externally.
      console.info('Format code - requires external formatter integration');
    }
  },
});
</script>

<template>
  <div class="code-editor-wrapper">
    <div
      ref="editorContainer"
      class="code-editor-container"
      :style="{ height: editorHeight }"
      :class="{ 'code-editor-disabled': disabled }"
    ></div>
  </div>
</template>

<style scoped>
.code-editor-wrapper {
  position: relative;
  box-sizing: border-box;
  width: 100%;
  height: 100%;
}

.code-editor-container {
  box-sizing: border-box;
  width: 100%;
  min-height: 200px; /* minimum height */
  overflow: hidden;
  border: 1px solid hsl(var(--border));
  border-radius: 6px; /* refined corner radius */
  transition: border-color 0.2s ease;
}

/* Disabled state styles */
.code-editor-disabled {
  cursor: not-allowed;
  opacity: 0.85;
}

/* Monaco editor style override (refine default styles) */
.code-editor-container :deep(.monaco-editor) {
  font-size: 14px !important;
}

.code-editor-container :deep(.monaco-editor .monaco-scrollable-element) {
  scrollbar-width: thin;
}

/* Scrollbar styles */
.code-editor-container,
:deep(.monaco-editor .monaco-scrollable-element::-webkit-scrollbar-thumb) {
  background-color: hsl(var(--accent-darker)) !important;
}

.code-editor-container,
:deep(.monaco-editor .monaco-scrollable-element::-webkit-scrollbar-track) {
  background-color: hsl(var(--accent)) !important;
}
</style>

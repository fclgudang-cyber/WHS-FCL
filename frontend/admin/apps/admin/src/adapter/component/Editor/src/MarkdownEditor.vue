<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue';

import { preferences } from '@vben/preferences';

import { type EditorProps, MdEditor } from 'md-editor-v3';

import { $t } from '#/locales';

import { isDarkMode } from './utils';

import 'md-editor-v3/lib/style.css';

interface UseEditorConfigProps {
  modelValue: string;
  height?: number | string;
  disabled?: boolean;
  placeholder?: string;
  options?: Partial<EditorProps>;
  enableExport?: boolean;
  uploadImage?: (file: File) => Promise<string>;
}

const props = withDefaults(defineProps<UseEditorConfigProps>(), {
  disabled: false,
  height: '100%', // fill the parent container by default
  placeholder: $t('common.editor.please_input_content'),
  options: () => ({}),
  uploadImage: undefined,
});

const emit = defineEmits<{
  (e: 'change', value: string): void;
  (e: 'imageUpload', file: File): void;
  (e: 'ready'): void;
  (e: 'update:modelValue', value: string): void;
}>();

const localValue = ref(props.modelValue);
const isDark = ref(isDarkMode());
const wrapperRef = ref<HTMLDivElement>(); // corrected type definition
let resizeObserver: null | ResizeObserver = null; // watch for container size changes

const toolbars = computed(() => {
  const base = [
    // === Text formatting ===
    'bold',
    'underline',
    'italic',
    'strikeThrough',
    '-',

    // === Text styles ===
    'title',
    'sub',
    'sup',
    'alignLeft',
    'alignCenter',
    'alignRight',
    'alignJustify',
    '-',

    // === Lists and quotes ===
    'quote',
    'unorderedList',
    'orderedList',
    'task',
    'indent',
    'outdent',
    '-',

    // === Code and insert ===
    'codeRow',
    'code',
    'link',
    'image',
    'table',
    'horizontalRule',
    'emoji',
    'footnote',
    '-',

    // === Diagrams and formulas ===
    'mermaid',
    'katex',
    '-',

    // === Editing actions ===
    'revoke',
    'next',
    'clear',
    'save',
    '=',

    // === View and export ===
    'pageFullscreen',
    'fullscreen',
    'preview',
    'htmlPreview',
    'catalog',
    'help',
  ];

  // Export features (optional)
  if (props.enableExport) {
    base.splice(base.indexOf('save') + 1, 0, 'exportPdf', 'exportHtml', '-');
  }

  return base;
});

// Editor configuration
const editorProps = computed(
  () =>
    ({
      preview: true,
      showCodeRowNumber: true,
      noMermaid: false,
      noKatex: false,
      toolbars: toolbars.value,
      // Merge user-supplied configuration
      ...props.options,
    }) as EditorProps,
);

// Reactive height (passed to the editor)
const editorHeight = ref<number>(600); // initial fallback height

// Compute the editor theme
const theme = computed(() => (isDark.value ? 'dark' : 'light'));

// Core: compute the editor's height (fill the visible area)
const updateEditorHeight = () => {
  if (!wrapperRef.value) return;

  // Get the actual available height of the parent container (fill it)
  const containerRect = wrapperRef.value.getBoundingClientRect();
  const containerHeight = containerRect.height;

  // If height is 100%, use the container height; otherwise use the supplied value
  if (props.height === '100%' || props.height === '100vh') {
    // Special case: use the viewport height for 100vh
    const finalHeight =
      props.height === '100vh' ? window.innerHeight : containerHeight;
    // Avoid a zero-height edge case
    editorHeight.value = finalHeight > 0 ? finalHeight : 600; // fallback height 600px
  } else if (typeof props.height === 'number') {
    editorHeight.value = props.height;
  } else if (typeof props.height === 'string') {
    // Handle strings with px (e.g., "800px")
    const pxMatch = props.height.match(/^(\d+)px$/);
    if (pxMatch) {
      editorHeight.value = Number(pxMatch[1]);
    } else {
      editorHeight.value = 600; // fallback
    }
  }
};

const handleChange = (value: string) => {
  localValue.value = value;
  emit('update:modelValue', value);
  emit('change', value);
};

async function doUploadImage(file: File): Promise<string> {
  console.log('Uploading image:', file);

  if (!file || !props.uploadImage) {
    emit('imageUpload', file!);
    return '';
  }

  try {
    return await props.uploadImage(file);
  } catch (error) {
    console.error('Image upload failed:', error);
    return '';
  }
}

const handleUploadImages = async (
  files: File[],
  callback: (urls: string[]) => void,
) => {
  const uploadPromises = files.map((file) => doUploadImage(file));
  const urls = await Promise.all(uploadPromises);
  callback(urls);
};

const handleSave = (val: string) => {
  // Create a Blob (Markdown format)
  const blob = new Blob([val], { type: 'text/markdown;charset=utf-8' });

  // Generate a file name (with a timestamp)
  const timestamp = new Date().toISOString().slice(0, 19).replaceAll(':', '-');
  const filename = `document-${timestamp}.md`;

  // Create a download link
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;

  // Trigger the download
  document.body.append(link);
  link.click();

  // Clean up
  link.remove();
  URL.revokeObjectURL(url);
};

// Watch for external value changes
watch(
  () => props.modelValue,
  (newVal) => {
    if (newVal !== localValue.value) {
      localValue.value = newVal;
    }
  },
);

// Watch for theme changes
watch(
  () => preferences.theme.mode,
  (mode) => {
    isDark.value = mode === 'dark';
    nextTick(() => updateEditorHeight()); // recalculate the height after a theme switch
  },
);

// Watch for props.height changes
watch(
  () => props.height,
  () => {
    nextTick(updateEditorHeight);
  },
);

onMounted(() => {
  emit('ready');
  nextTick(() => {
    updateEditorHeight(); // initialize the height

    // Watch for container size changes (auto-adjust on window resize / parent changes)
    if (wrapperRef.value) {
      resizeObserver = new ResizeObserver(() => {
        updateEditorHeight();
      });
      resizeObserver.observe(wrapperRef.value);

      // Watch for window resize (fallback)
      window.addEventListener('resize', updateEditorHeight);
    }
  });
});

// Clean up listeners on unmount
onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect();
    resizeObserver = null;
  }
  window.removeEventListener('resize', updateEditorHeight);
});
</script>

<template>
  <div ref="wrapperRef" class="markdown-editor-wrapper">
    <MdEditor
      v-model="localValue"
      :theme="theme"
      :height="editorHeight"
      :placeholder="placeholder"
      :disabled="disabled"
      :preview="editorProps.preview"
      :toolbars="editorProps.toolbars"
      :show-code-row-number="editorProps.showCodeRowNumber"
      :no-mermaid="editorProps.noMermaid"
      :no-katex="editorProps.noKatex"
      @on-upload-img="handleUploadImages"
      @on-save="handleSave"
      @update:model-value="handleChange"
    />
  </div>
</template>

<style scoped>
.markdown-editor-wrapper {
  box-sizing: border-box;
  width: 100%;
  min-height: 1px;
  overflow: hidden;
  border: 1px solid hsl(var(--border));
  border-radius: 8px;
  transition:
    border-color 0.2s cubic-bezier(0.08, 0.82, 0.17, 1),
    box-shadow 0.2s cubic-bezier(0.08, 0.82, 0.17, 1);
}

.markdown-editor-wrapper :deep(.md-editor) {
  width: 100% !important;
  border: none !important;
  border-radius: 8px !important;
}

/* Focus state */
.markdown-editor-wrapper:focus-within {
  border-color: hsl(var(--primary));
  box-shadow: 0 0 0 3px hsl(var(--primary) / 10%);
}
</style>

<!--
  Dark-mode style overrides must use a non-scoped block,
  as scoped :deep() overrides of CSS custom properties are unreliable in Vite builds.
  Scope the rules with the html.dark prefix + .markdown-editor-wrapper.
  Colors are mapped to Vben framework CSS variables throughout.
-->
<style>
/* CSS variable overrides */
html.dark .markdown-editor-wrapper {
  border-color: hsl(var(--accent-dark));
}

html.dark .markdown-editor-wrapper:focus-within {
  border-color: hsl(var(--primary));
  box-shadow: 0 0 0 3px hsl(var(--primary) / 18%);
}

html.dark .markdown-editor-wrapper .md-editor.md-editor-dark {
  --md-color: hsl(var(--foreground));
  --md-hover-color: hsl(var(--foreground));
  --md-bk-color: hsl(var(--background));
  --md-bk-color-outstand: hsl(var(--accent-dark));
  --md-bk-hover-color: hsl(var(--accent-lighter));
  --md-border-color: hsl(var(--accent-dark));
  --md-border-hover-color: hsl(var(--accent-darker));
  --md-border-active-color: hsl(var(--primary));
}

/* Toolbar background */
html.dark
  .markdown-editor-wrapper
  .md-editor.md-editor-dark
  .md-editor-toolbar-wrapper {
  background-color: hsl(var(--accent-lighter)) !important;
  border-bottom-color: hsl(0deg 0% 100% / 8%) !important;
}

/* Toolbar button colors */
html.dark
  .markdown-editor-wrapper
  .md-editor.md-editor-dark
  .md-editor-toolbar
  .md-editor-toolbar-item {
  color: hsl(var(--muted-foreground)) !important;
}

/* Toolbar button hover */
html.dark
  .markdown-editor-wrapper
  .md-editor.md-editor-dark
  .md-editor-toolbar
  .md-editor-toolbar-item:not([disabled]):hover {
  color: hsl(var(--foreground)) !important;
  background-color: hsl(0deg 0% 100% / 8%) !important;
}

/* CodeMirror editing area */
html.dark .markdown-editor-wrapper .md-editor.md-editor-dark .cm-content {
  color: hsl(var(--foreground)) !important;
  caret-color: hsl(var(--foreground)) !important;
}

html.dark .markdown-editor-wrapper .md-editor.md-editor-dark .cm-editor {
  background-color: hsl(var(--background)) !important;
}

/* Editor outer background */
html.dark .markdown-editor-wrapper .md-editor.md-editor-dark {
  background-color: hsl(var(--background)) !important;
}

/* Input area background */
html.dark
  .markdown-editor-wrapper
  .md-editor.md-editor-dark
  .md-editor-input-wrapper {
  background-color: hsl(var(--background)) !important;
}

/* Placeholder color */
html.dark
  .markdown-editor-wrapper
  .md-editor.md-editor-dark
  .md-editor-input-wrapper
  textarea::placeholder {
  color: hsl(var(--muted-foreground)) !important;
}
</style>

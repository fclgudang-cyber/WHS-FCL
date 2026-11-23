<script setup lang="ts">
import type { EditorEmits, EditorProps } from '../types';

import { computed, defineAsyncComponent } from 'vue';

import { $t } from '#/locales';

import { EditorType } from '../types';

const props = withDefaults(defineProps<EditorProps>(), {
  editorType: EditorType.MARKDOWN,
  height: '100%',
  disabled: false,
  placeholder: $t('common.editor.please_input_content'),
});

const emit = defineEmits<EditorEmits>();

// Lazy-load editor components
const TiptapEditor = defineAsyncComponent(
  () => import('./TiptapEditor/index.vue'),
);
const MarkdownEditor = defineAsyncComponent(
  () => import('./MarkdownEditor.vue'),
);
const JsonEditor = defineAsyncComponent(() => import('./JsonEditor.vue'));
const PlainTextEditor = defineAsyncComponent(
  () => import('./PlainTextEditor.vue'),
);
const CodeEditor = defineAsyncComponent(() => import('./CodeEditor.vue'));

// Choose the editor component based on the editor type
const currentEditorComponent = computed(() => {
  const type = props.editorType;

  switch (type) {
    case EditorType.CODE:
    case EditorType.VISUAL_BUILDER: {
      return CodeEditor;
    }

    case EditorType.JSON: {
      return JsonEditor;
    }

    case EditorType.MARKDOWN: {
      return MarkdownEditor;
    }

    case EditorType.PLAIN_TEXT: {
      return PlainTextEditor;
    }

    case EditorType.RICH_TEXT: {
      return TiptapEditor;
    }

    default: {
      // For other unknown types, default to the Markdown editor
      return MarkdownEditor;
    }
  }
});

const handleUpdate = (value: string) => {
  emit('update:modelValue', value);
};

const handleChange = (value: string) => {
  emit('change', value);
};

const handleReady = () => {
  emit('ready');
};

// Compute the options for the current editor
const currentOptions = computed(() => {
  const type = props.editorType;
  switch (type) {
    case EditorType.CODE: {
      return props.codeOptions;
    }
    case EditorType.JSON: {
      return props.jsonOptions;
    }
    case EditorType.MARKDOWN: {
      return props.markdownOptions;
    }
    default: {
      return undefined;
    }
  }
});
</script>

<template>
  <div class="editor-container">
    <component
      :is="currentEditorComponent"
      :model-value="modelValue"
      :height="height"
      :disabled="disabled"
      :placeholder="placeholder"
      :upload-image="uploadImage"
      :options="currentOptions"
      @update:model-value="handleUpdate"
      @change="handleChange"
      @ready="handleReady"
    />
  </div>
</template>

<style scoped>
.editor-container {
  width: 100%;
  height: 100%;
  min-height: 300px;
}
</style>

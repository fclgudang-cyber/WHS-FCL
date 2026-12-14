<script lang="ts" setup>
import type { PermissionGroup } from '#/constants/permissions';

import { computed } from 'vue';

import { PERMISSION_GROUPS } from '#/constants/permissions';

/**
 * Grouped picker for "Hak Akses" (position permissions).
 *
 * Bound by VbenForm as `value` / `update:value`, so it can be used directly as
 * `component: 'PermissionCheckboxGroup'` in a form schema.
 *
 * `modelValue` is also accepted as a fallback so the picker keeps working when
 * the form is set up before the component adapter is registered.
 *
 * `change` is declared (and emitted with the picked codes) because otherwise
 * VbenForm's fallthrough `onChange` listener would attach to the root element
 * and receive the bubbling DOM event of the inner checkbox, storing the string
 * "on" instead of the selected codes.
 */
const props = withDefaults(
  defineProps<{
    disabled?: boolean;
    modelValue?: string[];
    value?: string[];
  }>(),
  {
    disabled: false,
    modelValue: undefined,
    value: undefined,
  },
);

const emit = defineEmits<{
  change: [string[]];
  'update:modelValue': [string[]];
  'update:value': [string[]];
}>();

const selected = computed<string[]>(
  () => props.value ?? props.modelValue ?? [],
);
const selectedSet = computed(() => new Set(selected.value));

const allCodes = computed<string[]>(() =>
  PERMISSION_GROUPS.flatMap((group) => group.items.map((item) => item.code)),
);

const allChecked = computed(
  () =>
    allCodes.value.length > 0 &&
    allCodes.value.every((code) => selectedSet.value.has(code)),
);

const someChecked = computed(() =>
  allCodes.value.some((code) => selectedSet.value.has(code)),
);

function emitCodes(codes: Iterable<string>) {
  const next = [...new Set(codes)];
  emit('update:value', next);
  emit('update:modelValue', next);
  emit('change', next);
}

function toggle(code: string, checked: boolean) {
  const next = new Set(selected.value);
  if (checked) {
    next.add(code);
  } else {
    next.delete(code);
  }
  emitCodes(next);
}

function groupCodes(group: PermissionGroup) {
  return group.items.map((item) => item.code);
}

function groupChecked(group: PermissionGroup) {
  const codes = groupCodes(group);
  return codes.length > 0 && codes.every((code) => selectedSet.value.has(code));
}

function groupIndeterminate(group: PermissionGroup) {
  const count = groupCodes(group).filter((code) =>
    selectedSet.value.has(code),
  ).length;
  return count > 0 && count < group.items.length;
}

function groupSelectedCount(group: PermissionGroup) {
  return groupCodes(group).filter((code) => selectedSet.value.has(code)).length;
}

function toggleGroup(group: PermissionGroup, checked: boolean) {
  const next = new Set(selected.value);
  for (const code of groupCodes(group)) {
    if (checked) {
      next.add(code);
    } else {
      next.delete(code);
    }
  }
  emitCodes(next);
}

function toggleAll(checked: boolean) {
  emitCodes(checked ? allCodes.value : []);
}
</script>

<template>
  <div class="border-border bg-card w-full rounded-lg border p-3">
    <div
      class="border-border mb-3 flex flex-wrap items-center justify-between gap-2 border-b pb-2"
    >
      <a-checkbox
        :checked="allChecked"
        :disabled="disabled"
        :indeterminate="!allChecked && someChecked"
        @change="(e: any) => toggleAll(!!e?.target?.checked)"
      >
        <span class="text-sm font-semibold">Pilih semua fitur</span>
      </a-checkbox>
      <span class="text-muted-foreground text-xs">
        {{ selected.length }} / {{ allCodes.length }} hak akses dipilih
      </span>
    </div>

    <div class="max-h-[46vh] space-y-3 overflow-y-auto pr-1">
      <div
        v-for="group in PERMISSION_GROUPS"
        :key="group.key"
        class="border-border rounded-md border border-dashed p-2.5"
      >
        <div class="mb-2 flex flex-wrap items-center gap-2">
          <a-checkbox
            :checked="groupChecked(group)"
            :disabled="disabled"
            :indeterminate="groupIndeterminate(group)"
            @change="(e: any) => toggleGroup(group, !!e?.target?.checked)"
          >
            <span class="text-sm font-medium">{{ group.label }}</span>
          </a-checkbox>
          <span class="text-muted-foreground text-xs">
            {{ groupSelectedCount(group) }}/{{ group.items.length }}
          </span>
          <span v-if="group.description" class="text-muted-foreground text-xs">
            — {{ group.description }}
          </span>
        </div>

        <div
          class="grid grid-cols-1 gap-x-4 gap-y-1.5 sm:grid-cols-2 lg:grid-cols-3"
        >
          <a-checkbox
            v-for="item in group.items"
            :key="item.code"
            :checked="selectedSet.has(item.code)"
            :disabled="disabled"
            @change="(e: any) => toggle(item.code, !!e?.target?.checked)"
          >
            <span class="text-xs">{{ item.label }}</span>
          </a-checkbox>
        </div>
      </div>
    </div>
  </div>
</template>

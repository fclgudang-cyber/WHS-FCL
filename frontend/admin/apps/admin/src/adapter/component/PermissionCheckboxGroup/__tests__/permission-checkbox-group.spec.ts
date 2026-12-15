import { defineComponent, h, nextTick } from 'vue';

import { type DOMWrapper, mount } from '@vue/test-utils';
import { Checkbox } from 'ant-design-vue';
import { describe, expect, it } from 'vitest';

// Register form components first (normally done in bootstrap()).
const { initComponentAdapter } = await import('#/adapter/component');
await initComponentAdapter();

const { useVbenForm } = await import('#/adapter/form');
const { default: PermissionCheckboxGroup } = await import(
  '#/adapter/component/PermissionCheckboxGroup/PermissionCheckboxGroup.vue'
);
const { ALL_PERMISSION_CODES, PERMISSION_GROUPS } = await import(
  '#/constants/permissions'
);

let formApi: any;

const Host = defineComponent({
  setup() {
    const [Form, api] = useVbenForm({
      showDefaultActions: false,
      commonConfig: { componentProps: { class: 'w-full' } },
      schema: [
        {
          component: 'PermissionCheckboxGroup',
          fieldName: 'permissions',
          label: 'Hak Akses',
        },
      ],
    });
    formApi = api;
    return () => h(Form);
  },
});

function checkboxAt(
  inputs: DOMWrapper<Element>[],
  index: number,
): DOMWrapper<HTMLInputElement> {
  const input = inputs[index];
  if (!input) {
    throw new Error(`Checkbox at index ${index} is missing`);
  }
  return input as DOMWrapper<HTMLInputElement>;
}

/**
 * Checkbox for one feature/group label. A group header and its first feature
 * can share the same text ("Dashboard"), so `last` picks the feature checkbox
 * inside the group grid.
 */
function checkboxByLabel(
  wrapper: ReturnType<typeof mount>,
  label: string,
  last = true,
): DOMWrapper<HTMLInputElement> {
  const labels = wrapper
    .findAll('label')
    .filter((item) => item.text() === label);
  const target = last ? labels.at(-1) : labels[0];
  if (!target) {
    throw new Error(`Checkbox "${label}" is missing`);
  }
  return target.find('input[type="checkbox"]') as DOMWrapper<HTMLInputElement>;
}

describe('position Hak Akses via VbenForm', () => {
  it('renders checkboxes and toggles when clicked', async () => {
    const wrapper = mount(Host, { global: { plugins: [Checkbox] } });
    await nextTick();

    const inputs = wrapper.findAll('input[type="checkbox"]');
    // select-all + one per group + one per feature code
    expect(inputs.length).toBeGreaterThan(ALL_PERMISSION_CODES.length);

    const feature = checkboxByLabel(wrapper, 'Dashboard');
    expect(feature.element.checked).toBe(false);

    await feature.setValue(true);
    await nextTick();
    expect(feature.element.checked).toBe(true);

    const values = await formApi.getValues();
    // Regression: the native "on" value used to leak here through the
    // bubbling DOM change event.
    expect(values.permissions).toStrictEqual(['warehouse:dashboard']);

    // Clicking again unchecks it and clears the form value.
    await feature.setValue(false);
    await nextTick();
    const cleared = await formApi.getValues();
    expect(cleared.permissions).toHaveLength(0);
    expect(feature.element.checked).toBe(false);

    // "Pilih semua fitur" selects every registered code.
    const selectAll = checkboxAt(inputs, 0);
    await selectAll.setValue(true);
    await nextTick();
    const all = await formApi.getValues();
    expect(all.permissions).toHaveLength(ALL_PERMISSION_CODES.length);

    // A group checkbox only toggles the codes of its own group.
    await selectAll.setValue(false);
    await nextTick();
    const groupToggle = checkboxByLabel(wrapper, 'Dashboard', false);
    await groupToggle.setValue(true);
    await nextTick();
    const groupValues = await formApi.getValues();
    const dashboardCodes = PERMISSION_GROUPS.find(
      (group) => group.label === 'Dashboard',
    )?.items.map((item) => item.code);
    expect(groupValues.permissions).toHaveLength(dashboardCodes?.length ?? 0);
    expect(groupValues.permissions.length).toBeLessThan(
      ALL_PERMISSION_CODES.length,
    );
  });

  it('prefills from setValues when editing a position', async () => {
    const wrapper = mount(Host, { global: { plugins: [Checkbox] } });
    await nextTick();

    await formApi.setValues({ permissions: ['warehouse:sop', 'sys:users'] });
    await nextTick();

    const checked = wrapper
      .findAll('label')
      .filter(
        (label) => label.text() === 'SOP' || label.text() === 'Kelola Pengguna',
      )
      .map((label) => label.find('input').element.checked);
    expect(checked).toStrictEqual([true, true]);

    const values = await formApi.getValues();
    expect(values.permissions).toStrictEqual(['warehouse:sop', 'sys:users']);
  });

  it('honours the value / update:value contract', async () => {
    const updates: string[][] = [];
    const wrapper = mount(PermissionCheckboxGroup as any, {
      props: {
        value: ['warehouse:dashboard'],
        'onUpdate:value': (next: string[]) => updates.push(next),
      },
      global: { plugins: [Checkbox] },
    });

    const dashboard = checkboxByLabel(wrapper, 'Dashboard');
    expect(dashboard.element.checked).toBe(true);

    await dashboard.setValue(false);
    await nextTick();
    expect(updates.at(-1)).toStrictEqual([]);

    // Controlled component: the checkbox follows the `value` prop.
    await wrapper.setProps({ value: [] });
    await nextTick();
    expect(dashboard.element.checked).toBe(false);
  });
});

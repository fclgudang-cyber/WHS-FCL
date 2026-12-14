import { defineComponent, h, nextTick } from 'vue';

import { type DOMWrapper, mount } from '@vue/test-utils';
import { Checkbox } from 'ant-design-vue';
import { describe, expect, it } from 'vitest';

/**
 * `@vben/icons` parses the bundled SVG files at import time with
 * `DOMParser.parseFromString(svg, 'image/svg+xml')`. happy-dom returns a
 * document without a root element, which surfaces as an unhandled rejection
 * and fails the whole test run. Return an empty root instead.
 */
const OriginalDOMParser = globalThis.DOMParser;
class SvgTolerantDOMParser extends OriginalDOMParser {
  override parseFromString(data: string, type: string) {
    const doc = super.parseFromString(data, type as DOMParserSupportedType);
    if (doc.documentElement) {
      return doc;
    }
    return {
      documentElement: { childNodes: [], getAttribute: () => '' },
    } as unknown as Document;
  }
}
globalThis.DOMParser = SvgTolerantDOMParser as unknown as typeof DOMParser;

// Register form components first (normally done in bootstrap()).
const { initComponentAdapter } = await import('#/adapter/component');
await initComponentAdapter();

const { useVbenForm } = await import('#/adapter/form');
const { default: PermissionCheckboxGroup } = await import(
  '#/adapter/component/PermissionCheckboxGroup/PermissionCheckboxGroup.vue'
);
const { ALL_PERMISSION_CODES } = await import('#/constants/permissions');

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

describe('position Hak Akses via VbenForm', () => {
  it('renders checkboxes and toggles when clicked', async () => {
    const wrapper = mount(Host, { global: { plugins: [Checkbox] } });
    await nextTick();

    const inputs = wrapper.findAll('input[type="checkbox"]');
    // select-all + one per group + one per feature code
    expect(inputs.length).toBeGreaterThan(ALL_PERMISSION_CODES.length);

    // inputs[0] is the select-all checkbox, inputs[1] the first feature.
    const feature = checkboxAt(inputs, 1);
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
    const groupToggle = checkboxAt(
      wrapper.findAll('input[type="checkbox"]'),
      1,
    );
    await groupToggle.setValue(true);
    await nextTick();
    const groupValues = await formApi.getValues();
    expect(groupValues.permissions.length).toBeGreaterThan(0);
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

    const dashboard = checkboxAt(wrapper.findAll('input[type="checkbox"]'), 1);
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

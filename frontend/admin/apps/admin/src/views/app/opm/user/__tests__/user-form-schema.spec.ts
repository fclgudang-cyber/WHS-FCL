import { ref } from 'vue';

import { describe, expect, it } from 'vitest';

const { createUserFormSchema } = await import('../user-form-schema');

function buildSchema(create: boolean | undefined) {
  return createUserFormSchema({
    data: ref({ create, row: {} }),
    getFormApi: () => undefined,
    karyawanOptions: ref([]),
    positionList: ref([]),
  });
}

function findField(schema: ReturnType<typeof buildSchema>, fieldName: string) {
  const field = schema.find((item) => item.fieldName === fieldName);
  if (!field) {
    throw new Error(`field ${fieldName} is missing`);
  }
  return field as Record<string, any>;
}

describe('user form schema', () => {
  it('exposes the Position field used to grant Hak Akses', () => {
    const field = findField(buildSchema(true), 'positionIds');
    expect(field.component).toBe('ApiTreeSelect');
    expect(field.componentProps.multiple).toBe(true);
  });

  it('does not require a password when editing (disabled fields still validate)', async () => {
    const field = findField(buildSchema(false), 'password');
    // No static rule: vee-validate would validate the disabled field anyway
    // and block every edit, including assigning a Position to an account.
    expect(field.rules).toBeUndefined();
    expect(field.dependencies.rules()).toBeNull();
  });

  it('requires a password when creating', async () => {
    const field = findField(buildSchema(true), 'password');
    const rule = await field.dependencies.rules();
    expect(rule.safeParse('').success).toBe(false);
    expect(rule.safeParse('secret123').success).toBe(true);
  });
});

import type { VbenFormSchema } from '#/adapter/form';
import type { identityservicev1_Position as Position } from '#/api';

import type { Ref } from 'vue';

import { $t } from '@vben/locales';

import { z } from '#/adapter/form';
import {
  fetchListPositions,
  genderList,
  PaginationQuery,
  userStatusList,
} from '#/api';

export interface UserFormSchemaOptions {
  /** Drawer payload: `{ create, row }`. */
  data: Ref<Record<string, any> | undefined>;
  /** Lazy accessor for the form api (it only exists after `useVbenForm`). */
  getFormApi: () =>
    | { setValues: (values: Record<string, any>) => any }
    | undefined;
  karyawanOptions: Ref<Array<{ label: string; value: string }>>;
  positionList: Ref<Position[]>;
}

/**
 * Schema for the create/edit user drawer.
 *
 * Extracted from the component so the rules can be unit tested: a *disabled*
 * field is still validated by vee-validate, which is why the password rule is
 * dynamic instead of static.
 */
export function createUserFormSchema(
  options: UserFormSchemaOptions,
): VbenFormSchema[] {
  const { data, getFormApi, karyawanOptions, positionList } = options;

  return [
    {
      component: 'Input',
      fieldName: 'username',
      label: $t('page.user.table.username'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: z.string().min(1, { message: $t('ui.formRules.required') }),
      dependencies: {
        disabled: () => !data.value?.create,
        triggerFields: ['username'],
      },
    },
    {
      component: 'VbenInputPassword',
      fieldName: 'password',
      label: $t('page.user.table.password'),
      componentProps: {
        passwordStrength: true,
        placeholder: $t('ui.placeholder.input'),
      },
      dependencies: {
        disabled: () => !data.value?.create,
        // Required only when creating: a disabled field is still validated by
        // vee-validate, so a static rule would block every user edit (and with
        // it assigning Positions to an existing account).
        rules: () =>
          data.value?.create
            ? z.string().min(1, { message: $t('ui.formRules.required') })
            : null,
        triggerFields: ['username'],
      },
    },
    {
      component: 'ApiTreeSelect',
      fieldName: 'positionIds',
      label: $t('page.user.form.position'),
      componentProps: {
        placeholder: $t('ui.placeholder.select'),
        showSearch: true,
        allowClear: true,
        multiple: true,
        api: async () => {
          const result = await fetchListPositions(
            new PaginationQuery({
              formValues: { status: 'ON' },
            }),
          );
          positionList.value = result.items ?? [];
          return result.items;
        },
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        afterFetch: (data: { name: string; path: string }[]) => {
          return data.map((item: Position) => ({
            label: item.name,
            value: item.id,
          }));
        },
      },
    },

    {
      component: 'Select',
      fieldName: 'gender',
      label: $t('page.user.table.gender'),
      defaultValue: 'SECRET',
      componentProps: {
        filterOption: (input: string, option: any) =>
          option.label.toLowerCase().includes(input.toLowerCase()),
        allowClear: true,
        showSearch: true,
        options: genderList,
        placeholder: $t('ui.placeholder.select'),
      },
    },

    {
      component: 'Input',
      fieldName: 'nickname',
      label: $t('page.user.table.nickname'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
      rules: 'required',
    },
    {
      component: 'Select',
      fieldName: 'realname',
      label: $t('page.user.table.realname'),
      componentProps: {
        options: karyawanOptions,
        placeholder: $t('ui.placeholder.select'),
        allowClear: true,
        showSearch: true,
        filterOption: (input: string, option: any) =>
          String(option?.label ?? '')
            .toLowerCase()
            .includes(input.toLowerCase()),
        // Saat buat akun baru, nickname mengikuti nama karyawan yang dipilih.
        onChange: (value: string) => {
          if (data.value?.create && value) {
            getFormApi()?.setValues({ nickname: value });
          }
        },
      },
    },
    {
      component: 'Input',
      fieldName: 'mobile',
      label: $t('page.user.table.mobile'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },

    {
      component: 'RadioGroup',
      fieldName: 'status',
      label: $t('ui.table.status'),
      defaultValue: 'NORMAL',
      rules: 'selectRequired',
      componentProps: {
        optionType: 'button',
        buttonStyle: 'solid',
        class: 'flex flex-wrap', // If there are too many options, add a class to wrap automatically
        options: userStatusList,
      },
    },

    {
      component: 'Textarea',
      fieldName: 'remark',
      label: $t('ui.table.remark'),
      componentProps: {
        placeholder: $t('ui.placeholder.input'),
        allowClear: true,
      },
    },
  ];
}

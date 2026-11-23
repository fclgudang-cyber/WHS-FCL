import type { ExtendedFormApi } from '@vben/common-ui';

import { Modal } from 'ant-design-vue';
import { $t } from '@vben/locales';

/**
 * Form drawer close guard (see docs/form_drawer_close_guard.md for the specification)
 *
 * All four close paths — mask / ESC / title-bar X / bottom cancel — funnel into close() in DrawerApi,
 * so hooking onBeforeClose into the useVbenDrawer options covers every path.
 * Dirty detection: after opening and populating, syncBaseline() records a JSON snapshot of getValues(); on a close attempt
 * the current value is compared (programmatic backfill doesn't count as dirty; vben form's handleValuesChange fires even for setValues,
 * so we don't use events to flag dirty). On successful submit, call markClean() before close().
 *
 * @example
 * ```ts
 * const closeGuard = useFormCloseGuard(baseFormApi);
 * const [Drawer, drawerApi] = useVbenDrawer({
 *   onBeforeClose: () => closeGuard.onBeforeClose(),
 *   async onConfirm() {
 *     // ...after successful submission:
 *     closeGuard.markClean();
 *     drawerApi.close();
 *   },
 *   async onOpenChange(isOpen) {
 *     if (isOpen) {
 *       await baseFormApi.setValues(row);
 *       await closeGuard.syncBaseline();
 *     }
 *   },
 * });
 * ```
 */
export function useFormCloseGuard(formApi: ExtendedFormApi, getExtra?: () => unknown) {
  let baseline: string | null = null;

  /** Call after opening and populating: record the baseline snapshot (backfill doesn't count as dirty) */
  async function syncBaseline() {
    baseline = JSON.stringify([await formApi.getValues(), getExtra?.()]);
  }

  /** Manually clear the dirty state after a successful save (later closes won't prompt) */
  function markClean() {
    baseline = null;
  }

  /** Hook into useVbenDrawer's onBeforeClose: prompt for confirmation if dirty, close only after confirming discard */
  async function onBeforeClose(): Promise<boolean> {
    if (baseline === null) return true;
    const current = JSON.stringify([await formApi.getValues(), getExtra?.()]);
    if (current === baseline) return true;
    return new Promise<boolean>((resolve) => {
      Modal.confirm({
        title: $t('ui.drawer.unsavedMessage'),
        okText: $t('ui.drawer.discardButton'),
        cancelText: $t('common.cancel'),
        onOk: () => {
          baseline = null;
          resolve(true);
        },
        onCancel: () => resolve(false),
      });
    });
  }

  return { markClean, onBeforeClose, syncBaseline };
}

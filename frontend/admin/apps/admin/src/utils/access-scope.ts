import { ref } from 'vue';

/**
 * True when the account's access codes come from an assigned Position
 * (instead of the legacy role fallback).
 *
 * Set by `loadMyPermissions()` in the authentication store before routes are
 * generated, so pages can decide how strict a feature check should be.
 */
export const positionAccessActive = ref(false);

export function setPositionAccessActive(active: boolean) {
  positionAccessActive.value = active;
}

/**
 * Check one feature code.
 *
 * Accounts without a Position keep the old behaviour (UI open, role based);
 * as soon as a Position with Hak Akses is assigned, only granted codes pass.
 * This mirrors how route `meta.authority` is filtered.
 */
export function hasFeatureAccess(accessCodes: string[], code: string): boolean {
  if (!positionAccessActive.value) {
    return true;
  }
  return accessCodes.includes(code);
}

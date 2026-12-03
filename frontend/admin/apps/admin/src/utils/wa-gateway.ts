/**
 * WhatsApp Gateway (GoWA) — daftar koneksi disimpan di database FCL (tabel
 * wa_gateway) agar berlaku untuk semua user/browser. Request dikirim lewat
 * proxy same-origin /api/wa/* supaya tidak bergantung CORS dengan GoWA.
 */
import { useAccessStore } from '@vben/stores';

import {
  fclDelete,
  fclInsert,
  fclPatch,
  fclQuery,
} from '#/api/warehouse';

export interface WaGatewayConfig {
  id: string;
  nama: string;
  enabled: boolean;
  endpoint: string;
  token: string;
  phone: string;
  targetType: 'personal' | 'group';
  authType: 'basic' | 'bearer';
  deviceId: string;
  tokenHeader: string;
  tokenPrefix: string;
  phoneField: string;
  messageField: string;
  // Tujuan group per fitur (JID @g.us / nomor); kosong = pakai `phone`.
  pettyCashGroup?: string;
  stockOpnameGroup?: string;
  assetWarehouseGroup?: string;
}

const STORAGE_KEY = 'warehouse_wa_gateways';
const LEGACY_KEY = 'warehouse_wa_gateway';

export function newWaGateway(index = 1): WaGatewayConfig {
  return {
    id: `${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
    nama: `WhatsApp Gateway ${index}`,
    enabled: true,
    endpoint: 'https://wa.fcl-whs.web.id/send/message',
    token: '',
    phone: '',
    targetType: 'personal',
    // GOWA memakai HTTP Basic Auth (APP_BASIC_AUTH) + header X-Device-Id.
    authType: 'basic',
    deviceId: '',
    tokenHeader: 'Authorization',
    tokenPrefix: '',
    phoneField: 'phone',
    messageField: 'message',
    pettyCashGroup: '',
    stockOpnameGroup: '',
    assetWarehouseGroup: '',
  };
}

function rowToConfig(row: any): WaGatewayConfig {
  return {
    id: String(row.id),
    nama: String(row.nama ?? 'WhatsApp Gateway'),
    enabled: String(row.enabled ?? 'true').toLowerCase() === 'true' || row.enabled === 'ON',
    endpoint: String(row.endpoint ?? ''),
    token: String(row.token ?? ''),
    phone: String(row.phone ?? ''),
    targetType: row.targetType === 'group' ? 'group' : 'personal',
    authType: row.authType === 'bearer' ? 'bearer' : 'basic',
    deviceId: String(row.deviceId ?? ''),
    tokenHeader: String(row.tokenHeader ?? 'Authorization'),
    tokenPrefix: String(row.tokenPrefix ?? ''),
    phoneField: String(row.phoneField ?? 'phone'),
    messageField: String(row.messageField ?? 'message'),
    pettyCashGroup: String(row.pettyCashGroup ?? ''),
    stockOpnameGroup: String(row.stockOpnameGroup ?? ''),
    assetWarehouseGroup: String(row.assetWarehouseGroup ?? ''),
  };
}

function configToRow(config: WaGatewayConfig, includeId = false): Record<string, any> {
  const row: Record<string, any> = {
    nama: config.nama,
    enabled: config.enabled ? 'true' : 'false',
    endpoint: config.endpoint,
    token: config.token,
    phone: config.phone,
    targetType: config.targetType,
    authType: config.authType,
    deviceId: config.deviceId,
    tokenHeader: config.tokenHeader,
    tokenPrefix: config.tokenPrefix,
    phoneField: config.phoneField,
    messageField: config.messageField,
    pettyCashGroup: config.pettyCashGroup ?? '',
    stockOpnameGroup: config.stockOpnameGroup ?? '',
    assetWarehouseGroup: config.assetWarehouseGroup ?? '',
  };
  if (includeId) row.id = config.id;
  return row;
}

export async function loadWaGateways(): Promise<WaGatewayConfig[]> {
  try {
    const rows = await fclQuery<any>('wa_gateway', { limit: 1000 });
    if (rows.length) return rows.map(rowToConfig);
  } catch {
    // Fallback ke localStorage bila tabel/API belum tersedia.
  }
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed)) return parsed as WaGatewayConfig[];
    }
    const legacyRaw = localStorage.getItem(LEGACY_KEY);
    if (legacyRaw) {
      const legacy = JSON.parse(legacyRaw);
      return [{ ...newWaGateway(), ...legacy, id: 'legacy', nama: legacy.nama || 'WhatsApp Gateway' }];
    }
  } catch {
    /* abaikan */
  }
  return [];
}

export async function saveWaGateways(list: WaGatewayConfig[]): Promise<void> {
  // Cache lokal tetap dipakai sebagai fallback.
  localStorage.setItem(STORAGE_KEY, JSON.stringify(list));
  try {
    const existing = await fclQuery<any>('wa_gateway', { limit: 1000 });
    const keep = new Set(list.map((item) => String(item.id)));
    for (const row of existing) {
      if (!keep.has(String(row.id))) await fclDelete('wa_gateway', row.id);
    }
    for (let i = 0; i < list.length; i++) {
      const item = list[i];
      const found = existing.find((r) => String(r.id) === String(item.id));
      if (found) {
        await fclPatch('wa_gateway', item.id, configToRow(item));
      } else {
        const inserted = (await fclInsert('wa_gateway', [configToRow(item)])) as any[];
        if (inserted?.[0]?.id != null) item.id = String(inserted[0].id);
      }
    }
  } catch {
    // Sudah tersimpan di localStorage; pengguna bisa mencoba lagi nanti.
  }
}

async function waProxy(path: string, payload: Record<string, any>): Promise<any> {
  const token = useAccessStore().accessToken;
  const res = await fetch(path, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify(payload),
  });
  const text = await res.text();
  let out: any = null;
  try {
    out = text ? JSON.parse(text) : null;
  } catch {
    out = { message: text };
  }
  if (!res.ok || out?.success === false || out?.error || Number(out?.status) >= 400) {
    throw new Error(out?.message || out?.error || `HTTP ${res.status}`);
  }
  return out;
}

/** Ambil daftar group WhatsApp lewat proxy backend (/api/wa/groups). */
export async function fetchWaGroups(
  config: WaGatewayConfig,
): Promise<Array<{ id: string; name: string }>> {
  const out = await waProxy('/api/wa/groups', { ...config, action: 'groups' });
  const rows = out?.results?.data ?? out?.results ?? [];
  if (!Array.isArray(rows)) return [];
  return rows
    .map((g: any) => ({ id: String(g.JID ?? g.jid ?? ''), name: String(g.Name ?? g.name ?? '') }))
    .filter((g: { id: string }) => g.id.endsWith('@g.us'));
}

async function sendToGateway(config: WaGatewayConfig, message: string, phoneOverride?: string): Promise<void> {
  const phone = (phoneOverride ?? config.phone ?? '').trim();
  if (!config.enabled || !config.endpoint.trim() || !config.token.trim() || !phone) {
    return;
  }
  await waProxy('/api/wa/send', { ...config, phone, message, action: 'send' });
}

/** Tes kirim ke satu gateway tertentu (abaikan status enabled). */
export async function sendWaGatewayTest(config: WaGatewayConfig, message: string): Promise<void> {
  await sendToGateway({ ...config, enabled: true }, message);
}

/**
 * Kirim pesan ke semua gateway yang aktif. Gateway tidak aktif/belum lengkap
 * dilewati supaya transaksi tetap tersimpan walaupun notifikasi belum diset.
 */
export async function sendWaMessages(message: string, groupField?: 'pettyCashGroup' | 'stockOpnameGroup' | 'assetWarehouseGroup'): Promise<{ success: number; failed: string[] }> {
  const failed: string[] = [];
  let success = 0;
  for (const config of await loadWaGateways()) {
    if (!config.enabled) continue;
    try {
      const override = groupField ? String((config as any)[groupField] ?? '') : '';
      await sendToGateway(config, message, override || undefined);
      success++;
    } catch (err: any) {
      failed.push(`${config.nama || config.phone}: ${err?.message || 'gagal'}`);
    }
  }
  return { success, failed };
}

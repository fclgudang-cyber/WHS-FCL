/**
 * WhatsApp Gateway (GoWA) — daftar koneksi disimpan di browser.
 * Request dikirim lewat proxy same-origin /api/wa/* di admin-service supaya
 * tidak bergantung CORS antara domain aplikasi dan domain GoWA.
 */
import { useAccessStore } from '@vben/stores';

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
  };
}

export function loadWaGateways(): WaGatewayConfig[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed)) return parsed as WaGatewayConfig[];
    }
    // Migrasi dari konfigurasi lama (single gateway).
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

export function saveWaGateways(list: WaGatewayConfig[]): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(list));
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

async function sendToGateway(config: WaGatewayConfig, message: string): Promise<void> {
  if (!config.enabled || !config.endpoint.trim() || !config.token.trim() || !config.phone.trim()) {
    return;
  }
  await waProxy('/api/wa/send', { ...config, message, action: 'send' });
}

/** Tes kirim ke satu gateway tertentu (abaikan status enabled). */
export async function sendWaGatewayTest(config: WaGatewayConfig, message: string): Promise<void> {
  await sendToGateway({ ...config, enabled: true }, message);
}

/**
 * Kirim pesan ke semua gateway yang aktif. Gateway tidak aktif/belum lengkap
 * dilewati supaya transaksi tetap tersimpan walaupun notifikasi belum diset.
 */
export async function sendWaMessages(message: string): Promise<{ success: number; failed: string[] }> {
  const failed: string[] = [];
  let success = 0;
  for (const config of loadWaGateways()) {
    if (!config.enabled) continue;
    try {
      await sendToGateway(config, message);
      success++;
    } catch (err: any) {
      failed.push(`${config.nama || config.phone}: ${err?.message || 'gagal'}`);
    }
  }
  return { success, failed };
}

/**
 * WhatsApp Gateway (OpenWA / hosted REST API) — daftar koneksi disimpan di browser
 * dan dipakai untuk mengirim notifikasi transaksi Petty Cash.
 */
export interface WaGatewayConfig {
  id: string;
  nama: string;
  enabled: boolean;
  endpoint: string;
  token: string;
  phone: string;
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
    endpoint: '',
    token: '',
    phone: '',
    tokenHeader: 'Authorization',
    tokenPrefix: 'Bearer ',
    phoneField: 'to',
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

async function sendToGateway(config: WaGatewayConfig, message: string): Promise<void> {
  if (!config.enabled || !config.endpoint.trim() || !config.token.trim() || !config.phone.trim()) {
    return;
  }
  const body: Record<string, string> = {
    [config.phoneField.trim() || 'to']: config.phone.trim(),
    [config.messageField.trim() || 'message']: message,
  };
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    [config.tokenHeader.trim() || 'Authorization']:
      `${config.tokenPrefix}${config.token.trim()}`,
  };

  const res = await fetch(config.endpoint.trim(), {
    method: 'POST',
    headers,
    body: JSON.stringify(body),
  });
  const text = await res.text();
  let out: any = null;
  try {
    out = text ? JSON.parse(text) : null;
  } catch {
    out = { message: text };
  }
  if (!res.ok || out?.success === false || out?.error) {
    throw new Error(out?.message || out?.error || `HTTP ${res.status}`);
  }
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

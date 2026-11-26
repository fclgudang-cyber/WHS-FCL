/**
 * WhatsApp gateway (OpenWA / hosted REST API) — konfigurasi disimpan di browser
 * dan dipakai untuk mengirim notifikasi transaksi Petty Cash.
 */
export interface WaGatewayConfig {
  enabled: boolean;
  endpoint: string;
  token: string;
  phone: string;
  tokenHeader: string;
  tokenPrefix: string;
  phoneField: string;
  messageField: string;
}

const STORAGE_KEY = 'warehouse_wa_gateway';

export const defaultWaGatewayConfig: WaGatewayConfig = {
  enabled: false,
  endpoint: '',
  token: '',
  phone: '',
  tokenHeader: 'Authorization',
  tokenPrefix: 'Bearer ',
  phoneField: 'to',
  messageField: 'message',
};

export function loadWaGatewayConfig(): WaGatewayConfig {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return { ...defaultWaGatewayConfig };
    return { ...defaultWaGatewayConfig, ...JSON.parse(raw) };
  } catch {
    return { ...defaultWaGatewayConfig };
  }
}

export function saveWaGatewayConfig(config: WaGatewayConfig): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(config));
}

function configReady(config: WaGatewayConfig): boolean {
  return Boolean(
    config.enabled &&
      config.endpoint.trim() &&
      config.token.trim() &&
      config.phone.trim(),
  );
}

/**
 * Kirim pesan. Tidak melempar error kalau gateway tidak aktif/belum dikonfigurasi,
 * supaya transaksi tetap tersimpan walaupun notifikasi belum diset.
 */
export async function sendWaMessage(message: string): Promise<void> {
  const config = loadWaGatewayConfig();
  if (!configReady(config)) return;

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

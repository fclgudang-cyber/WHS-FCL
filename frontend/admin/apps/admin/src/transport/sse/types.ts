/**
 * SSE event types (distinguishing default events and custom events)
 */
export type SSEEventName = 'error' | 'message' | 'open' | string; // 'message' is the default event, others are custom events

/**
 * SSE event callback function type (T is the data type)
 */
export type SSEEventHandler<T = unknown> = (
  data: T,
  event: MessageEvent,
) => void;

/**
 * SSE connection implementation
 */
export type SSETransport = 'event-source' | 'fetch-event-source';

/**
 * SSE client configuration
 */
export interface SSEClientConfig {
  url: string; // SSE server endpoint URL
  withCredentials?: boolean; // Whether to carry cross-origin credentials (cookies, etc.)
  reconnectDelay?: number; // Reconnect delay after disconnection (milliseconds, default 3000)
  autoParseJson?: boolean; // Whether to automatically parse JSON-formatted data (default true)
  headers?: Record<string, string>; // Optional HTTP request headers
  transport?: SSETransport; // Connection implementation (default fetch-event-source)
}

/**
 * SSE connection status
 */
export type SSEConnectionStatus =
  | 'connected'
  | 'connecting'
  | 'disconnected'
  | 'error';

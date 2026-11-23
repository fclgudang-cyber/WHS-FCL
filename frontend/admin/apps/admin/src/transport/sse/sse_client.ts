import type { EventSourceMessage } from '@microsoft/fetch-event-source/lib/cjs/parse';

import type {
  SSEClientConfig,
  SSEConnectionStatus,
  SSEEventHandler,
  SSEEventName,
  SSETransport,
} from './types';

import { fetchEventSource } from '@microsoft/fetch-event-source';

/**
 * SSE client
 */
export class SSEClient {
  private abortController: AbortController | null = null;
  private config: Required<SSEClientConfig>;
  private eventSource: EventSource | null = null;
  // Store event listeners (key: event name, value: array of callbacks)
  private handlers = new Map<SSEEventName, SSEEventHandler[]>();
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private status: SSEConnectionStatus = 'disconnected';
  private readonly transport: SSETransport;

  constructor(config: SSEClientConfig) {
    // Merge the default configuration
    this.config = {
      withCredentials: false,
      reconnectDelay: 3000,
      autoParseJson: true,
      headers: {},
      transport: 'fetch-event-source',
      ...config,
    };
    this.transport = this.config.transport;
  }

  /**
   * Parse data (automatically handle JSON format)
   * @param rawData
   * @private
   */
  private parseData(rawData: string): unknown {
    if (!this.config.autoParseJson) {
      return rawData;
    }
    try {
      return JSON.parse(rawData);
    } catch {
      // For non-JSON data, return the original string directly
      return rawData;
    }
  }

  /**
   * Trigger event listeners
   * @param eventName
   * @param data
   * @param event
   * @private
   */
  private triggerHandler<T = unknown>(
    eventName: SSEEventName,
    data: T,
    event: Event | EventSourceMessage,
  ): void {
    const handlers = this.handlers.get(eventName);
    if (handlers) {
      handlers.forEach((handler) => {
        try {
          handler(data, event as MessageEvent);
        } catch (error) {
          console.error(`SSE event ${eventName} handling failed:`, error);
        }
      });
    }
  }

  /**
   * Establish an SSE connection via EventSource
   * @param url Connection URL
   * @private
   */
  _connectByEventSource(url: string): void {
    this.eventSource = new EventSource(url, {
      withCredentials: this.config.withCredentials,
    });

    // Listen for the connection success event
    this.eventSource.addEventListener('open', (event) => {
      this.status = 'connected';
      this.triggerHandler('open', undefined, event);
    });

    // Listen for the default message event (triggered when the server does not specify an event field)
    this.eventSource.addEventListener('message', (event: MessageEvent) => {
      const data = this.parseData(event.data);
      this.triggerHandler('message', data, event);
    });

    // Listen for error events (connection dropped, network errors, etc.)
    this.eventSource.addEventListener('error', (event: Event) => {
      this.status = 'error';
      this.triggerHandler('error', undefined, event as MessageEvent);

      // Try to reconnect when the connection is closed (excluding manual closes)
      if (this.eventSource?.readyState === EventSource.CLOSED) {
        this.status = 'disconnected';
        // Track the reconnect timer so it can be cancelled by close(), avoiding wake-up by reconnection after an explicit close
        if (this.reconnectTimer) {
          clearTimeout(this.reconnectTimer);
        }
        this.reconnectTimer = setTimeout(() => {
          this.reconnectTimer = null;
          this.connect();
        }, this.config.reconnectDelay);
      }
    });
  }

  /**
   * Establish an SSE connection via fetchEventSource (supports more flexible configuration and control)
   * @param url Connection URL
   * @private
   */
  async _connectByFetchEventSource(url: string): Promise<void> {
    // Used for manual closing
    this.abortController = new AbortController();

    await fetchEventSource(url, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
        Accept: 'text/event-stream',
        ...this.config.headers,
      },
      credentials: this.config.withCredentials ? 'include' : 'same-origin',
      signal: this.abortController.signal,
      openWhenHidden: true, // Keep the connection alive in background tabs (optional)

      // Connection succeeded
      onopen: async (response) => {
        if (response.ok) {
          this.status = 'connected';
          this.triggerHandler('open', undefined, new Event('open'));
        } else {
          throw new Error(`SSE connection failed ${response.status}`);
        }
      },

      // Receive messages
      onmessage: (event: EventSourceMessage) => {
        const data = this.parseData(event.data);

        // Custom event name (event: xxx)
        if (event.event && event.event !== 'message') {
          this.triggerHandler(event.event as SSEEventName, data, event);
        }

        // Default message event
        this.triggerHandler('message', data, event);
      },

      // Error & reconnect
      onerror: (err) => {
        this.status = 'error';
        this.triggerHandler('error', err, new Event('error'));

        // Do not reconnect on manual close
        if (this.abortController?.signal.aborted) {
          throw err;
        }

        console.log(`[SSE] ${this.config.reconnectDelay}ms, retrying...`);
      },

      // Close
      onclose: () => {
        this.status = 'disconnected';
        throw new Error('SSE connection closed, preparing to reconnect');
      },
    });
  }

  /**
   * Close the SSE connection
   */
  close(): void {
    if (this.eventSource) {
      this.eventSource.close();
      this.eventSource = null;
    }
    if (this.abortController) {
      this.abortController.abort();
      this.abortController = null;
    }
    // Cancel any pending reconnect timers to avoid being woken up by automatic reconnection after an explicit close
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    this.status = 'disconnected';
  }

  /**
   * Establish an SSE connection
   * @param url Optional connection URL, defaults to the URL in the configuration
   */
  connect(url?: string): Error | null {
    if (this.status === 'connected' || this.status === 'connecting') {
      console.warn('SSE connection already exists or is being established');
      return new Error('SSE connection already exists or is being established');
    }

    // When connecting explicitly, cancel any pending automatic reconnect timers to avoid being woken up repeatedly by old timers
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }

    const targetUrl = url === undefined || url === '' ? this.config.url : url;

    this.status = 'connecting';
    if (this.transport === 'event-source') {
      this._connectByEventSource(targetUrl);
    } else {
      this._connectByFetchEventSource(targetUrl);
    }

    return null;
  }

  /**
   * Get the current connection status
   */
  getStatus(): SSEConnectionStatus {
    return this.status;
  }

  /**
   * Remove event listeners
   * @param eventName
   * @param handler
   */
  off(eventName: SSEEventName, handler?: SSEEventHandler): void {
    const handlers = this.handlers.get(eventName);
    if (!handlers) return;

    if (handler) {
      // Remove the specified callback
      this.handlers.set(
        eventName,
        handlers.filter((h) => h !== handler),
      );
    } else {
      // Remove all callbacks
      this.handlers.delete(eventName);
    }
  }

  /**
   * Register event listeners (supports generics to specify the data type)
   * @param eventName
   * @param handler
   */
  on<T = unknown>(eventName: SSEEventName, handler: SSEEventHandler<T>): void {
    if (!this.handlers.has(eventName)) {
      this.handlers.set(eventName, []);
    }
    // Store the callback (type assertion ensures type safety)
    this.handlers.get(eventName)?.push(handler as SSEEventHandler);

    // For custom events (not open/error/message), they need to be additionally registered with EventSource
    if (!['error', 'message', 'open'].includes(eventName) && this.eventSource) {
      this.eventSource.addEventListener(eventName, (event) => {
        const data = this.parseData((event as MessageEvent).data);
        this.triggerHandler(eventName, data, event as MessageEvent);
      });
    }
  }

  /**
   * Close the current connection and reconnect using the new URL / headers
   * Applies to scenarios where new credentials need to be carried after a token refresh
   * @param url Optional new connection URL, defaults to the URL in the configuration
   */
  reconnect(url?: string): void {
    this.close();
    this.connect(url);
  }

  /**
   * Dynamically set/update request headers (does not affect in-progress connections, takes effect on the next connect)
   * Note: EventSource mode does not support custom request headers; this method only works in fetch-event-source mode
   * @param headers Key-value pairs, shallow-merged into the current headers configuration
   */
  setHeaders(headers: Record<string, string>): void {
    this.config.headers = { ...this.config.headers, ...headers };
  }
}

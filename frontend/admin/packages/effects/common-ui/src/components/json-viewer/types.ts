export interface JsonViewerProps {
  /** Structured data to display */
  value: any;
  /** Expansion depth */
  expandDepth?: number;
  /** Whether it is copyable */
  copyable?: boolean;
  /** Whether to sort */
  sort?: boolean;
  /** Show a border */
  boxed?: boolean;
  /** Theme */
  theme?: string;
  /** Whether it is expanded */
  expanded?: boolean;
  /** Time formatting function */
  timeformat?: (time: Date | number | string) => string;
  /** Preview mode */
  previewMode?: boolean;
  /** Show array indices */
  showArrayIndex?: boolean;
  /** Show double quotes */
  showDoubleQuotes?: boolean;
}

export interface JsonViewerAction {
  action: string;
  text: string;
  trigger: HTMLElement;
}

export interface JsonViewerValue {
  value: any;
  path: string;
  depth: number;
  el: HTMLElement;
}

export interface JsonViewerToggle {
  /** Mouse event */
  event: MouseEvent;
  /** Current expanded state */
  open: boolean;
}

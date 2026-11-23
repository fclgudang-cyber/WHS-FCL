/**
 * Table export utility (dependency of TableExportButton).
 *
 * Same API as the upstream utils/csv.ts (downloadTableFile + CsvColumn + TableExportFormat),
 * with implementation differences: XLSX is generated with the repository's existing SheetJS (xlsx) dependency instead of the upstream exceljs --
 * exceljs is not in the downstream manifest, so no separate dependency is added for this file. CSV is assembled manually with BOM, consistent with upstream.
 */

import * as XLSX from 'xlsx';

export interface CsvColumn {
  title: string;
  key: string;
}

export type TableExportFormat = 'csv' | 'xlsx';

function escapeCsvCell(value: unknown): string {
  if (value === null || value === undefined) return '';
  const str = String(value);
  if (/[",\n\r]/.test(str)) {
    return `"${str.replace(/"/g, '""')}"`;
  }
  return str;
}

function triggerDownload(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
}

export function downloadCsv(
  filename: string,
  columns: CsvColumn[],
  rows: any[],
): void {
  const header = columns.map((c) => escapeCsvCell(c.title)).join(',');
  const lines = rows.map((row) =>
    columns.map((c) => escapeCsvCell((row as any)?.[c.key])).join(','),
  );
  // BOM: ensures Chinese characters are not garbled when opened in Excel
  const content = `\uFEFF${header}\n${lines.join('\n')}`;
  const blob = new Blob([content], { type: 'text/csv;charset=utf-8' });
  triggerDownload(blob, filename);
}

async function downloadXlsx(
  filename: string,
  columns: CsvColumn[],
  rows: any[],
): Promise<void> {
  const ws = XLSX.utils.aoa_to_sheet([
    columns.map((c) => c.title),
    ...rows.map((row) => columns.map((c) => (row as any)?.[c.key] ?? '')),
  ]);
  const wb = XLSX.utils.book_new();
  XLSX.utils.book_append_sheet(wb, ws, 'Sheet1');
  XLSX.writeFile(wb, `${filename}.xlsx`);
}

/**
 * Dispatch the export download by format. The filename passed in has no extension; this function appends it according to the format.
 */
export async function downloadTableFile(
  format: TableExportFormat,
  filename: string,
  columns: CsvColumn[],
  rows: any[],
): Promise<void> {
  if (format === 'xlsx') {
    await downloadXlsx(filename, columns, rows);
    return;
  }
  downloadCsv(`${filename}.csv`, columns, rows);
}

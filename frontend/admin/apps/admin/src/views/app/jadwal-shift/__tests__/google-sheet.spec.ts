import { describe, expect, it, vi } from 'vitest';

import { buildAppsScriptSource } from '../google-sheet';

type ScriptApi = {
  doPost: (e: any) => { text: string };
  repairTemplate: () => void;
};

/** Jalankan teks Apps Script di sandbox dengan SpreadsheetApp/ContentService tiruan. */
function loadScript(mockSheet: any): ScriptApi {
  const contentService = {
    MimeType: { JSON: 'application/json' },
    createTextOutput: (text: string) => ({
      text,
      setMimeType() {
        return this;
      },
    }),
  };
  const spreadsheet = {
    getSheetByName: (name: string) => (name === mockSheet.name ? mockSheet : null),
  };
  const spreadsheetApp = {
    getActiveSpreadsheet: () => spreadsheet,
    openById: () => spreadsheet,
    flush: () => {},
  };
  const globals = globalThis as any;
  globals.ContentService = contentService;
  globals.SpreadsheetApp = spreadsheetApp;
  // eslint-disable-next-line no-new-func
  const factory = new Function(
    `${buildAppsScriptSource()}\nreturn { doPost: doPost, repairTemplate: repairTemplate };`,
  );
  return factory() as ScriptApi;
}

function post(api: ScriptApi, body: Record<string, unknown>) {
  const out = api.doPost({ postData: { contents: JSON.stringify(body) } });
  return JSON.parse(out.text);
}

describe('apps script jadwal shift', () => {
  it('menolak tombol Run di editor tanpa menyentuh sheet', () => {
    const getActiveSpreadsheet = vi.fn(() => {
      throw new Error('tidak boleh menyentuh spreadsheet');
    });
    const globals = globalThis as any;
    globals.ContentService = {
      MimeType: { JSON: 'application/json' },
      createTextOutput: (text: string) => ({ text, setMimeType: () => ({ text }) }),
    };
    globals.SpreadsheetApp = { getActiveSpreadsheet };
    const src = buildAppsScriptSource();
    expect(src).not.toContain('clearContent');
    // eslint-disable-next-line no-new-func
    const api = new Function(
      `${src}\nreturn { doPost: doPost };`,
    )() as ScriptApi;

    const out = api.doPost(undefined);
    expect(JSON.parse(out.text).ok).toBe(false);
    expect(getActiveSpreadsheet).not.toHaveBeenCalled();
  });

  it('pull mengembalikan AL12 ke nilai asli sehingga tab Template tidak berubah', () => {
    const writes: string[] = [];
    let al12: any = new Date(2026, 10, 15); // Nov 2026
    const templateRow1 = [
      'ARDIAZ',
      'Ardiaz Julian',
      '',
      ...Array.from({ length: 31 }, (_, i) => (i === 0 ? 'PAGI' : 'OFF')),
    ];
    const sheet = {
      name: 'Template Export Sistem',
      getName: () => 'Template Export Sistem',
      getRange(ref: any, col?: number, numRows?: number, numCols?: number) {
        if (typeof ref === 'string') {
          expect(ref).toBe('AL12');
          return {
            getValue: () => al12,
            getNumberFormat: () => 'dd MMM yyyy',
            setValue: (v: any) => {
              al12 = v;
              writes.push(`AL12=${v instanceof Date ? v.toISOString() : v}`);
            },
            setNumberFormat: (f: string) => writes.push(`AL12.format=${f}`),
            getValues: () => [['ARDIAZ', 'Ardiaz Julian']],
          };
        }
        expect([ref, col, numRows, numCols]).toEqual([2, 1, 2, 34]);
        return { getValues: () => [templateRow1, Array.from({ length: 34 }, () => '')] };
      },
      getLastRow: () => 3,
    };
    const api = loadScript(sheet);
    const res = post(api, { action: 'pull', month: '2026-12' });

    expect(res.ok, JSON.stringify(res)).toBe(true);
    expect(res.version).toBe(4);
    expect(res.readonly).toBe(true);
    expect(res.count).toBe(1);
    expect(res.rows[0]?.[0]).toBe('ARDIAZ');
    expect(res.rows[0]?.[3]).toBe('PAGI');
    // Set tanggal 1 Des 2026 sebentar, lalu kembali ke 15 Nov 2026 + formatnya.
    expect(writes).toEqual([
      `AL12=${new Date(2026, 11, 1).toISOString()}`,
      `AL12=${new Date(2026, 10, 15).toISOString()}`,
      'AL12.format=dd MMM yyyy',
    ]);

    // Bila AL12 sudah bulan yang sama, sel tidak disentuh sama sekali.
    al12 = new Date(2026, 11, 1);
    writes.length = 0;
    post(api, { action: 'pull', month: '2026-12' });
    expect(writes).toEqual([]);
  });

  it('sync menulis ke tab bulanan, bukan area rumus Template', () => {
    const templateWrites: string[] = [];
    const monthlyWrites: any[] = [];
    const monthly = {
      name: 'Jadwal Des 2026',
      getName: () => 'Jadwal Des 2026',
      getLastRow: () => 8,
      getRange(ref: any, col?: number, numRows?: number, numCols?: number) {
        if (typeof ref === 'string') throw new Error(`unexpected ref ${ref}`);
        if (ref === 6 && col === 1) {
          return {
            getValues: () => [
              ['UMUM', ''],
              ['1', 'ARDIAZ'],
              ['2', 'MIKDAD'],
            ],
          };
        }
        if (ref === 7 && col === 3) {
          const existing = Array.from({ length: 31 }, () => '');
          existing[0] = 'P1';
          existing[1] = 'OFF';
          return {
            getValues: () => [existing],
            setValues: (vals: string[][]) => monthlyWrites.push(vals[0]),
          };
        }
        throw new Error(`unexpected range ${ref},${col},${numRows},${numCols}`);
      },
    };
    const template = {
      name: 'Template Export Sistem',
      getName: () => 'Template Export Sistem',
      getRange(ref: any) {
        if (ref === 'AN2:AO300') {
          return { getValues: () => [['ARDIAZ', 'Ardiaz Julian']] };
        }
        if (ref === 'AL12') {
          return {
            setValue: (v: any) => {
              templateWrites.push(
                `AL12=${v instanceof Date ? v.toISOString() : v}`,
              );
            },
          };
        }
        throw new Error(`unexpected template ref ${ref}`);
      },
    };
    const spreadsheet = {
      getSheetByName: (name: string) => {
        if (name === 'Jadwal Des 2026') return monthly;
        if (name === 'Template Export Sistem') return template;
        return null;
      },
    };
    const globals = globalThis as any;
    globals.ContentService = {
      MimeType: { JSON: 'application/json' },
      createTextOutput: (text: string) => ({ text, setMimeType: () => ({ text }) }),
    };
    globals.SpreadsheetApp = {
      getActiveSpreadsheet: () => spreadsheet,
      flush: () => {},
    };
    // eslint-disable-next-line no-new-func
    const api = new Function(
      `${buildAppsScriptSource()}\nreturn { doPost: doPost };`,
    )() as ScriptApi;

    const days = Array.from({ length: 31 }, () => '');
    days[0] = 'PAGI'; // kode lama P1 dipertahankan
    days[1] = 'PAGI'; // OFF -> P
    days[2] = 'MALAM'; // kosong -> S
    const res = post(api, {
      action: 'sync',
      month: '2026-12',
      sourceSheet: 'Jadwal Des 2026',
      rows: [
        ['Ardiaz Julian', 'Marketplace', ...days],
        ['Nama Tidak Ada', 'Marketplace', ...days],
      ],
    });

    expect(res.ok, JSON.stringify(res)).toBe(true);
    expect(res.sheet).toBe('Jadwal Des 2026');
    expect(res.count).toBe(1);
    expect(res.skipped).toBe(1);
    expect(monthlyWrites).toHaveLength(1);
    expect(monthlyWrites[0]?.[0]).toBe('P1');
    expect(monthlyWrites[0]?.[1]).toBe('P');
    expect(monthlyWrites[0]?.[2]).toBe('S');
    expect(templateWrites).toEqual([`AL12=${new Date(2026, 11, 1).toISOString()}`]);
  });
});

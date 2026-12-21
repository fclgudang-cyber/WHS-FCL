/**
 * Teks Google Apps Script untuk menerima data roster dari aplikasi FCL dan
 * menuliskannya ke tab tujuan ("Template Export Sistem" / nama tab lain)
 * pada spreadsheet "Jadwal Warehouse FCL 2027".
 *
 * Alur: aplikasi → backend FCL (/api/jadwal-shift/sheet-sync) → Web App URL
 * Apps Script → tab tujuan di Google Sheet.
 *
 * Arah sebaliknya: aplikasi meminta action "pull" ke Web App yang sama dan
 * menerima isi tab tujuan (aplikasi ← Google Sheet).
 *
 * Tata letak tab tujuan:
 *  - A..AH: A=Nama jadwal (pendek), B=Nama lengkap, C=Divisi, D..AH=tanggal 1..31
 *  - AK:AL: tabel konversi kode jadwal → kode sistem (tidak disentuh)
 *  - AN:AO: peta Nama jadwal ↔ Nama lengkap (tidak disentuh)
 *  - AL12: tanggal 1 bulan export; AL13: formula "Jadwal <Bln> <Thn>" dari AL12
 */
export const DEFAULT_GOOGLE_SHEET_TAB = 'Template Export Sistem';

export function buildAppsScriptSource(): string {
  return [
    "const SPREADSHEET_ID = '1LNgEPRVA51tQQ8dENzoCmHzIATUy52FiXfUwrBshy0A';",
    "const SECRET = ''; // opsional: isi bila kolom Secret di aplikasi juga diisi",
    "const DEFAULT_TAB = 'Template Export Sistem';",
    'const VERSION = 2; // versi skrip; aplikasi menolak tarik data bila versi lama',
    'const DATA_COLS = 34; // A..AH: Nama Jadwal, Nama, Divisi, tanggal 1..31',
    '',
    'function doPost(e) {',
    '  try {',
    "    var body = JSON.parse((e && e.postData && e.postData.contents) || '{}');",
    "    if (SECRET && String(body.secret || '') !== SECRET) {",
    "      return json({ ok: false, message: 'Secret tidak cocok' });",
    '    }',
    '    var ss = SpreadsheetApp.getActiveSpreadsheet();',
    '    if (!ss) ss = SpreadsheetApp.openById(SPREADSHEET_ID);',
    "    var tabName = String(body.sheetName || DEFAULT_TAB);",
    '    var sheet = ss.getSheetByName(tabName) || ss.getSheetByName(DEFAULT_TAB);',
    "    if (!sheet) return json({ ok: false, message: 'Tab tidak ditemukan: ' + tabName });",
    '',
    "    if (body.action === 'ping') {",
    '      return json({ ok: true, pong: true, version: VERSION, sheet: sheet.getName(), title: ss.getName() });',
    '    }',
    '',
    "    // Ambil data dari tab (aplikasi FCL → Google Sheet).",
    "    if (body.action === 'pull') {",
    '      var lastRow = sheet.getLastRow();',
    '      var data = lastRow >= 2 ? sheet.getRange(2, 1, lastRow - 1, DATA_COLS).getValues() : [];',
    '      var pulled = [];',
    '      for (var p = 0; p < data.length; p++) {',
    '        var pr = data[p] || [];',
    "        var pShort = String(pr[0] == null ? '' : pr[0]).trim();",
    "        var pFull = String(pr[1] == null ? '' : pr[1]).trim();",
    '        if (!pShort && !pFull) continue;',
    "        var pRow = [pShort, pFull, String(pr[2] == null ? '' : pr[2]).trim()];",
    '        for (var pd = 3; pd < DATA_COLS; pd++) {',
    "          pRow.push(String(pr[pd] == null ? '' : pr[pd]).trim());",
    '        }',
    '        pulled.push(pRow);',
    '      }',
    '      return json({ ok: true, version: VERSION, sheet: sheet.getName(), count: pulled.length, rows: pulled });',
    '    }',
    '',
    '    var rows = Array.isArray(body.rows) ? body.rows : [];',
    '',
    '    // Peta nama lengkap -> nama jadwal (blok AN:AO), bila ada.',
    '    var shortByFull = {};',
    '    try {',
    "      var map = sheet.getRange('AN2:AO300').getValues();",
    '      for (var i = 0; i < map.length; i++) {',
    '        var shortName = normalizeName(map[i][0]);',
    '        var fullName = normalizeName(map[i][1]);',
    '        if (shortName && fullName) shortByFull[fullName] = String(map[i][0] || \'\').trim();',
    '      }',
    '    } catch (errMap) {}',
    '',
    '    var values = [];',
    '    for (var r = 0; r < rows.length; r++) {',
    '      var item = rows[r] || [];',
    "      var full = String(item[0] == null ? '' : item[0]).trim();",
    '      var short = shortByFull[normalizeName(full)] || full;',
    "      var row = [short, full, String(item[1] == null ? '' : item[1]).trim()];",
    '      for (var d = 0; d < 31; d++) {',
    "        row.push(String(item[2 + d] == null ? '' : item[2 + d]));",
    '      }',
    '      values.push(row);',
    '    }',
    '',
    '    // Tulis ulang area A2:AH; blok kanan (AK:AP) tidak disentuh.',
    '    var lastRow = Math.max(sheet.getLastRow(), 2);',
    '    var clearRows = Math.max(lastRow - 1, values.length, 1);',
    '    sheet.getRange(2, 1, clearRows, DATA_COLS).clearContent();',
    '    if (values.length) sheet.getRange(2, 1, values.length, DATA_COLS).setValues(values);',
    '',
    '    // AL12 = tanggal 1 bulan export (tanggal asli); AL13 formula mengikuti AL12.',
    '    try {',
    "      var parts = String(body.month || '').split('-');",
    '      var year = Number(parts[0]);',
    '      var mon = Number(parts[1]);',
    '      if (year > 2000 && mon >= 1 && mon <= 12) {',
    "        sheet.getRange('AL12').setValue(new Date(year, mon - 1, 1));",
    '      }',
    '    } catch (errDate) {}',
    '',
    '    SpreadsheetApp.flush();',
    "    return json({ ok: true, sheet: sheet.getName(), count: values.length, month: body.month || '' });",
    '  } catch (err) {',
    '    return json({ ok: false, message: String(err && err.message ? err.message : err) });',
    '  }',
    '}',
    '',
    'function normalizeName(v) {',
    "  return String(v == null ? '' : v).replace(/\\u00a0/g, ' ').replace(/\\s+/g, ' ').trim().toLowerCase();",
    '}',
    '',
    'function json(obj) {',
    '  return ContentService.createTextOutput(JSON.stringify(obj)).setMimeType(ContentService.MimeType.JSON);',
    '}',
  ].join('\n');
}

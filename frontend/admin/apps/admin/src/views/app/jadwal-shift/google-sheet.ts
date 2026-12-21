/**
 * Teks Google Apps Script untuk sinkronisasi Jadwal Shift dengan Google Sheet
 * "Jadwal Warehouse FCL 2027" lewat Web App URL.
 *
 * Alur:
 *  - Ambil (pull): aplikasi → backend FCL (/api/jadwal-shift/sheet-pull) →
 *    Web App action "pull": AL12 diisi SEMENTARA dengan tanggal 1 bulan
 *    terpilih (supaya rumus Template & Database menghitung bulan itu), nilai
 *    A2:AH dibaca, lalu AL12 DIKEMBALIKAN ke nilai aslinya. Google Sheet tidak
 *    berubah (rumus tidak diubah/dihapus, AL12 kembali seperti semula).
 *  - Sinkron (sync): aplikasi → backend FCL (/api/jadwal-shift/sheet-sync) →
 *    Web App action "sync": tulis data ke tab bulanan "Jadwal <Bln> <Thn>"
 *    (mis. "Jadwal Des 2026"), lalu set AL12 di tab "Template Export Sistem".
 *    Area rumus A2:AH pada "Template Export Sistem" TIDAK pernah ditulis/dihapus.
 *
 * Pengaman:
 *  - Menekan tombol Run di editor Apps Script (tanpa e.postData) tidak mengubah
 *    apa pun.
 *  - Hanya action "ping" | "pull" | "sync" yang diproses; action lain ditolak.
 *  - VERSION dinaikkan bila perilaku skrip berubah; backend menolak versi lama.
 *
 * Tata letak:
 *  - "Template Export Sistem": A=Nama jadwal (pendek, rumus), B=Nama lengkap
 *    (rumus), C=Divisi, D..AH=tanggal 1..31 (rumus). AK:AL=tabel konversi kode
 *    jadwal → kode sistem. AN:AO=peta Nama jadwal ↔ Nama lengkap.
 *    AL12=tanggal 1 bulan export (sel input, bukan rumus); AL13=rumus nama tab.
 *  - Tab bulanan "Jadwal <Bln> <Thn>": baris 6+ A=NO, B=Nama pendek,
 *    C..AG=tanggal 1..31 (kode P/P1/P-KT/P1-KT/S/S2/OFF), AH=jumlah OFF.
 *  - "Database": menarik data dari tab bulanan sesuai nama di AL13.
 */
export const DEFAULT_GOOGLE_SHEET_TAB = 'Template Export Sistem';

export function buildAppsScriptSource(): string {
  return String.raw`const SPREADSHEET_ID = '1LNgEPRVA51tQQ8dENzoCmHzIATUy52FiXfUwrBshy0A';
const SECRET = ''; // opsional: isi bila kolom Secret di aplikasi juga diisi
const DEFAULT_TAB = 'Template Export Sistem';
const VERSION = 4; // versi skrip; aplikasi menolak tarik/sinkron bila versi lama
const DATA_COLS = 34; // A..AH: Nama Jadwal, Nama, Divisi, tanggal 1..31
const MONTH_DAYS = 31; // tab bulanan C..AG = tanggal 1..31
const MONTH_FIRST_ROW = 6; // baris data pertama tab bulanan
const TEMPLATE_LAST_ROW = 151; // baris terakhir area rumus Template (2..151)
const BULAN_ID = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];

function doPost(e) {
  try {
    // Tombol Run di editor Apps Script tidak mengirim e.postData → jangan
    // menyentuh sheet apa pun.
    if (!e || !e.postData || !e.postData.contents) {
      return json({
        ok: false,
        version: VERSION,
        message: 'Jalankan lewat Web App (bukan tombol Run di editor); tidak ada data yang diubah.',
      });
    }
    var body = JSON.parse(String(e.postData.contents || '{}'));
    if (SECRET && String(body.secret || '') !== SECRET) {
      return json({ ok: false, version: VERSION, message: 'Secret tidak cocok' });
    }
    var action = String(body.action || '');
    if (action !== 'ping' && action !== 'pull' && action !== 'sync') {
      return json({ ok: false, version: VERSION, message: 'Action tidak dikenal: ' + action });
    }
    var ss = SpreadsheetApp.getActiveSpreadsheet();
    if (!ss) ss = SpreadsheetApp.openById(SPREADSHEET_ID);
    var tplName = String(body.sheetName || DEFAULT_TAB).trim() || DEFAULT_TAB;
    var tpl = ss.getSheetByName(tplName) || ss.getSheetByName(DEFAULT_TAB);
    if (!tpl) return json({ ok: false, version: VERSION, message: 'Tab template tidak ditemukan: ' + tplName });

    if (action === 'ping') {
      return json({ ok: true, pong: true, version: VERSION, sheet: tpl.getName(), title: ss.getName() });
    }
    if (action === 'pull') {
      return json(pullFromTemplate_(ss, tpl, body));
    }
    return json(syncToMonthly_(ss, tpl, body));
  } catch (err) {
    return json({ ok: false, version: VERSION, message: String(err && err.message ? err.message : err) });
  }
}

// Baca nilai terhitung tab Template Export Sistem untuk bulan terpilih.
// AL12 hanya diubah SEMENTARA lalu selalu dikembalikan: pull tidak boleh
// meninggalkan perubahan apa pun di Google Sheet.
function pullFromTemplate_(ss, tpl, body) {
  var m = parseMonth_(body.month);
  if (!m) {
    return { ok: false, version: VERSION, message: 'Format bulan harus YYYY-MM (contoh: 2026-12)' };
  }
  return withTemplateMonth_(tpl, m, function () {
    var lastRow = Math.min(Math.max(tpl.getLastRow(), 2), 1000);
    var data = tpl.getRange(2, 1, lastRow - 1, DATA_COLS).getValues();
    var pulled = [];
    for (var p = 0; p < data.length; p++) {
      var pr = data[p] || [];
      var pShort = String(pr[0] == null ? '' : pr[0]).trim();
      var pFull = String(pr[1] == null ? '' : pr[1]).trim();
      if (!pShort && !pFull) continue;
      var pRow = [pShort, pFull, String(pr[2] == null ? '' : pr[2]).trim()];
      for (var pd = 3; pd < DATA_COLS; pd++) {
        pRow.push(String(pr[pd] == null ? '' : pr[pd]).trim());
      }
      pulled.push(pRow);
    }
    return {
      ok: true,
      version: VERSION,
      sheet: tpl.getName(),
      month: body.month || '',
      readonly: true,
      count: pulled.length,
      rows: pulled,
    };
  });
}

// Jalankan fn() dengan AL12 = tanggal 1 bulan m, lalu SELALU kembalikan
// nilai + format AL12 yang asli (termasuk bila fn() error). Bila AL12 sudah
// menunjukkan bulan yang sama, sel tidak disentuh sama sekali.
function withTemplateMonth_(tpl, m, fn) {
  var cell = tpl.getRange('AL12');
  var originalValue = cell.getValue();
  var originalFormat = cell.getNumberFormat();
  var originalFormula = typeof cell.getFormula === 'function' ? cell.getFormula() : '';
  var isSameMonth = originalValue instanceof Date &&
    originalValue.getFullYear() === m.year && originalValue.getMonth() === m.mon - 1;
  var changed = false;
  if (!isSameMonth) {
    cell.setValue(new Date(m.year, m.mon - 1, 1));
    changed = true;
    SpreadsheetApp.flush();
  }
  try {
    return fn();
  } finally {
    if (changed) {
      // Kembalikan persis seperti semula (rumus, nilai, dan format).
      if (originalFormula) {
        cell.setFormula(originalFormula);
      } else {
        cell.setValue(originalValue);
        cell.setNumberFormat(originalFormat);
      }
      SpreadsheetApp.flush();
    }
  }
}

// Tulis roster ke tab bulanan "Jadwal <Bln> <Thn>". Tab Template Export
// Sistem hanya di-set AL12 (tidak pernah menulis/menghapus area rumus A2:AH).
function syncToMonthly_(ss, tpl, body) {
  var m = parseMonth_(body.month);
  if (!m) {
    return { ok: false, version: VERSION, message: 'Format bulan harus YYYY-MM (contoh 2026-12)' };
  }
  var rows = Array.isArray(body.rows) ? body.rows : [];
  if (!rows.length) {
    return { ok: false, version: VERSION, message: 'Tidak ada baris jadwal untuk disinkronkan' };
  }
  var monthLabel = BULAN_ID[m.mon - 1] + ' ' + m.year;
  var monthlyName = String(body.sourceSheet || '').trim() || ('Jadwal ' + monthLabel);
  var monthly = ss.getSheetByName(monthlyName);
  if (!monthly) {
    return { ok: false, version: VERSION, message: 'Tab bulanan tidak ditemukan: ' + monthlyName };
  }

  // Peta nama lengkap -> nama jadwal pendek (AN:AO), hanya dibaca.
  var shortByFull = Object.create(null);
  try {
    var map = tpl.getRange('AN2:AO300').getValues();
    for (var i = 0; i < map.length; i++) {
      var mapShort = normalizeName(map[i][0]);
      var mapFull = normalizeName(map[i][1]);
      if (mapShort && mapFull) shortByFull[mapFull] = String(map[i][0] || '').trim();
    }
  } catch (errMap) {}

  // Peta nama pendek (kolom B) -> baris di tab bulanan. Baris seksi (UMUM,
  // ADMIN, ...) dan footer punya B kosong sehingga otomatis dilewati.
  var lastMonthlyRow = Math.max(monthly.getLastRow(), MONTH_FIRST_ROW);
  var monthlyRows = monthly.getRange(MONTH_FIRST_ROW, 1, lastMonthlyRow - MONTH_FIRST_ROW + 1, 2).getValues();
  var rowByName = Object.create(null);
  for (var r = 0; r < monthlyRows.length; r++) {
    var codeB = normalizeName(monthlyRows[r][1]);
    if (codeB && !rowByName[codeB]) rowByName[codeB] = MONTH_FIRST_ROW + r;
  }

  var written = 0;
  var skipped = 0;
  for (var n = 0; n < rows.length; n++) {
    var item = rows[n] || [];
    var full = String(item[0] == null ? '' : item[0]).trim();
    if (!full) {
      skipped++;
      continue;
    }
    var short = shortByFull[normalizeName(full)] || full;
    var targetRow = rowByName[normalizeName(short)] || rowByName[normalizeName(full)];
    if (!targetRow) {
      skipped++;
      continue;
    }
    var existing = monthly.getRange(targetRow, 3, 1, MONTH_DAYS).getValues()[0];
    var out = [];
    for (var d = 0; d < MONTH_DAYS; d++) {
      var cur = String(existing[d] == null ? '' : existing[d]).trim();
      var inc = String(item[2 + d] == null ? '' : item[2 + d]).trim();
      // Bila kategorinya sama (mis. P1 vs PAGI), pertahankan kode detail lama.
      out.push(mapToApp_(cur) === mapToApp_(inc) ? cur : mapFromApp_(inc));
    }
    monthly.getRange(targetRow, 3, 1, MONTH_DAYS).setValues([out]);
    written++;
  }

  // AL12 = tanggal 1 bulan export; AL13 & rumus Template menghitung ulang.
  tpl.getRange('AL12').setValue(new Date(m.year, m.mon - 1, 1));
  SpreadsheetApp.flush();
  return {
    ok: true,
    version: VERSION,
    sheet: monthly.getName(),
    template: tpl.getName(),
    count: written,
    skipped: skipped,
    month: body.month || '',
    bulanExport: body.bulanExport || '',
  };
}

// Jalankan manual dari editor Apps Script HANYA bila rumus Template Export
// Sistem (A2:AH) sudah terlanjur terhapus. Memulihkan rumus referensi ke
// Database untuk baris 2..151; kolom C (Divisi) tidak diubah.
function repairTemplate() {
  var ss = SpreadsheetApp.getActiveSpreadsheet() || SpreadsheetApp.openById(SPREADSHEET_ID);
  var tpl = ss.getSheetByName(DEFAULT_TAB);
  if (!tpl) throw new Error('Tab tidak ditemukan: ' + DEFAULT_TAB);

  tpl.getRange('A2').setFormula('=IF(Database!$A2="","",Database!$A2)');
  tpl.getRange('B2').setFormula('=IF($A2="","",IFERROR(IF(VLOOKUP($A2,$AN$2:$AO$300,2,FALSE)="",$A2,VLOOKUP($A2,$AN$2:$AO$300,2,FALSE)),$A2))');

  var formulas = [];
  for (var day = 1; day <= 31; day++) {
    var dbCol = colLetter_(day + 1); // hari 1 -> Database!B, hari 31 -> Database!AF
    formulas.push(
      '=IFERROR(IFERROR(VLOOKUP(INDEX(Database!' + dbCol + '$2:' + dbCol + '$500,MATCH($A2,Database!$A$2:$A$500,0)),$AK$2:$AL$8,2,FALSE),INDEX(Database!' + dbCol + '$2:' + dbCol + '$500,MATCH($A2,Database!$A$2:$A$500,0))),"")'
    );
  }
  tpl.getRange(2, 4, 1, MONTH_DAYS).setFormulas([formulas]);

  if (TEMPLATE_LAST_ROW > 2) {
    tpl.getRange(2, 1, 1, 2).copyTo(tpl.getRange(3, 1, TEMPLATE_LAST_ROW - 2, 2));
    tpl.getRange(2, 4, 1, MONTH_DAYS).copyTo(tpl.getRange(3, 4, TEMPLATE_LAST_ROW - 2, MONTH_DAYS));
  }
  SpreadsheetApp.flush();
  Logger.log('Rumus Template Export Sistem A2:AH dipulihkan sampai baris ' + TEMPLATE_LAST_ROW);
}

function parseMonth_(raw) {
  var m = /^(\d{4})-(\d{2})$/.exec(String(raw || '').trim());
  if (!m) return null;
  var year = Number(m[1]);
  var mon = Number(m[2]);
  if (year < 2000 || mon < 1 || mon > 12) return null;
  return { year: year, mon: mon };
}

function mapToApp_(raw) {
  var v = String(raw == null ? '' : raw).trim().toUpperCase();
  if (!v) return '';
  if (v === 'P' || v === 'P1' || v === 'P-KT' || v === 'P1-KT') return 'PAGI';
  if (v === 'S' || v === 'S2') return 'MALAM';
  return v;
}

function mapFromApp_(raw) {
  var v = String(raw == null ? '' : raw).trim().toUpperCase();
  if (!v) return '';
  if (v === 'PAGI') return 'P';
  if (v === 'MALAM') return 'S';
  if (v === 'OFF') return 'OFF';
  return v;
}

function colLetter_(num) {
  var s = '';
  var n = num;
  while (n > 0) {
    var rem = (n - 1) % 26;
    s = String.fromCharCode(65 + rem) + s;
    n = Math.floor((n - 1) / 26);
  }
  return s;
}

function normalizeName(v) {
  return String(v == null ? '' : v).replace(/\u00a0/g, ' ').replace(/\s+/g, ' ').trim().toLowerCase();
}

function json(obj) {
  return ContentService.createTextOutput(JSON.stringify(obj)).setMimeType(ContentService.MimeType.JSON);
}
`;
}

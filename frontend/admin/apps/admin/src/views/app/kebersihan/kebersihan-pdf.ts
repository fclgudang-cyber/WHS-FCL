import { jsPDF } from 'jspdf';

/** Helper pembuat PDF A4 untuk Report Warehouse & Maintenance Warehouse. */

const PAGE_W = 210;
const PAGE_H = 297;
const MARGIN = 14;
const CONTENT_W = PAGE_W - MARGIN * 2;

function parseArr<T = any>(raw: unknown): T[] {
  if (Array.isArray(raw)) return raw as T[];
  try {
    const v = JSON.parse(String(raw || '[]'));
    return Array.isArray(v) ? v : [];
  } catch {
    return [];
  }
}

export function pdfDate(value: unknown): string {
  const s = String(value ?? '').slice(0, 10);
  if (!s) return '-';
  const [y, m, d] = s.split('-');
  if (!y || !m || !d) return s;
  return `${d}/${m}/${y}`;
}

function sanitizeFilename(s: string): string {
  return String(s || '')
    .replace(/[\\/:*?"<>|]+/g, '')
    .replace(/\s+/g, '_')
    .trim();
}

export function reportPdfFilename(report: any): string {
  const jenis = String(report?.jenis || 'Kebersihan');
  const wh = String(report?.warehouseNama || 'Warehouse');
  const tgl = String(report?.tanggal || new Date().toISOString().slice(0, 10));
  return `Ceklist_${sanitizeFilename(jenis)}_${sanitizeFilename(wh)}_${sanitizeFilename(tgl)}.pdf`;
}

function drawBrandHeader(doc: jsPDF, title: string, nomor: string, status: string) {
  // Logo emblem
  doc.setFillColor(29, 78, 216);
  doc.roundedRect(MARGIN, 10, 15, 15, 2.5, 2.5, 'F');
  doc.setTextColor(255, 255, 255);
  doc.setFont('helvetica', 'bold');
  doc.setFontSize(9);
  doc.text('FCL', MARGIN + 7.5, 19.2, { align: 'center' });

  doc.setTextColor(15, 23, 42);
  doc.setFontSize(13);
  doc.text('FCL WAREHOUSE', MARGIN + 19, 15.5);
  doc.setFont('helvetica', 'normal');
  doc.setFontSize(9);
  doc.setTextColor(71, 85, 105);
  doc.text('Report Warehouse & Maintenance', MARGIN + 19, 20.5);
  doc.setFontSize(11);
  doc.setFont('helvetica', 'bold');
  doc.setTextColor(15, 23, 42);
  doc.text(title, MARGIN, 31);

  doc.setFontSize(8.5);
  doc.setFont('helvetica', 'normal');
  doc.setTextColor(71, 85, 105);
  doc.text('No. Dokumen', PAGE_W - MARGIN, 13, { align: 'right' });
  doc.setFont('helvetica', 'bold');
  doc.setTextColor(15, 23, 42);
  doc.setFontSize(10);
  doc.text(String(nomor || '-'), PAGE_W - MARGIN, 17.5, { align: 'right' });
  doc.setFont('helvetica', 'normal');
  doc.setFontSize(8.5);
  doc.setTextColor(71, 85, 105);
  doc.text(String(status || '-'), PAGE_W - MARGIN, 22, { align: 'right' });

  doc.setDrawColor(203, 213, 225);
  doc.setLineWidth(0.4);
  doc.line(MARGIN, 34, PAGE_W - MARGIN, 34);
}

function drawInfoGrid(doc: jsPDF, rows: [string, string][], startY: number): number {
  const colW = CONTENT_W / 2;
  let y = startY;
  for (let i = 0; i < rows.length; i += 2) {
    const pair = rows.slice(i, i + 2);
    let maxLines = 1;
    pair.forEach(([label, value], idx) => {
      const x = MARGIN + idx * colW;
      doc.setFontSize(8);
      doc.setTextColor(100, 116, 139);
      doc.setFont('helvetica', 'normal');
      doc.text(label, x, y);
      doc.setFontSize(9);
      doc.setTextColor(15, 23, 42);
      doc.setFont('helvetica', 'bold');
      const lines = doc.splitTextToSize(String(value || '-'), colW - 4);
      doc.text(lines, x, y + 4.2);
      maxLines = Math.max(maxLines, lines.length);
    });
    y += 6 + (maxLines - 1) * 4;
  }
  return y + 2;
}

function sectionTitle(doc: jsPDF, text: string, y: number): number {
  doc.setFont('helvetica', 'bold');
  doc.setFontSize(10);
  doc.setTextColor(15, 23, 42);
  doc.text(text, MARGIN, y);
  return y + 3;
}

function addFooterAll(doc: jsPDF, printedAt: string) {
  const total = doc.getNumberOfPages();
  for (let i = 1; i <= total; i++) {
    doc.setPage(i);
    doc.setDrawColor(203, 213, 225);
    doc.setLineWidth(0.3);
    doc.line(MARGIN, PAGE_H - 13, PAGE_W - MARGIN, PAGE_H - 13);
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(7.5);
    doc.setTextColor(100, 116, 139);
    doc.text(`Dicetak: ${printedAt}`, MARGIN, PAGE_H - 9);
    doc.text(`Halaman ${i} / ${total}`, PAGE_W - MARGIN, PAGE_H - 9, { align: 'right' });
  }
}

function statusColor(status: string): [number, number, number] {
  if (status === 'OK') return [22, 163, 74];
  if (status === 'Tidak OK') return [220, 38, 38];
  return [107, 114, 128];
}

async function imageToDataUrl(url: string): Promise<string | null> {
  try {
    if (url.startsWith('data:')) return url;
    const res = await fetch(url);
    if (!res.ok) return null;
    const blob = await res.blob();
    return await new Promise<string | null>((resolve) => {
      const fr = new FileReader();
      fr.onload = () => resolve(String(fr.result));
      fr.onerror = () => resolve(null);
      fr.readAsDataURL(blob);
    });
  } catch {
    return null;
  }
}

function imageDimensions(dataUrl: string): Promise<{ w: number; h: number }> {
  return new Promise((resolve) => {
    const img = new Image();
    img.onload = () => resolve({ w: img.naturalWidth || 1, h: img.naturalHeight || 1 });
    img.onerror = () => resolve({ w: 0, h: 0 });
    img.src = dataUrl;
  });
}

async function drawPhotos(doc: jsPDF, photos: { url: string; caption?: string }[], startY: number): Promise<number> {
  if (!photos.length) return startY;
  let y = startY;
  if (y > PAGE_H - 45) {
    doc.addPage();
    y = 18;
  }
  y = sectionTitle(doc, 'Dokumentasi Foto', y);
  const gap = 6;
  const cellW = (CONTENT_W - gap) / 2;
  const maxH = 60;

  const loaded: { data: string; caption: string; w: number; h: number }[] = [];
  for (const p of photos) {
    const data = await imageToDataUrl(p.url);
    if (!data) continue;
    const dim = await imageDimensions(data);
    if (dim.w <= 0 || dim.h <= 0) continue;
    loaded.push({ data, caption: p.caption || 'Foto', ...dim });
  }

  for (let i = 0; i < loaded.length; i += 2) {
    const pair = loaded.slice(i, i + 2).map((p) => {
      let w = cellW;
      let h = (p.h / p.w) * w;
      if (h > maxH) {
        h = maxH;
        w = (p.w / p.h) * h;
      }
      return { ...p, drawW: w, drawH: h };
    });
    const rowH = Math.max(...pair.map((p) => p.drawH)) + 8;
    if (y + rowH > PAGE_H - 20) {
      doc.addPage();
      y = 18;
    }
    pair.forEach((p, idx) => {
      const x = MARGIN + idx * (cellW + gap);
      try {
        const fmt = p.data.startsWith('data:image/png') ? 'PNG' : 'JPEG';
        doc.addImage(p.data, fmt, x, y, p.drawW, p.drawH);
      } catch {
        /* abaikan foto yang gagal dirender */
      }
      doc.setDrawColor(226, 232, 240);
      doc.rect(x, y, p.drawW, p.drawH);
      doc.setFont('helvetica', 'normal');
      doc.setFontSize(7.5);
      doc.setTextColor(71, 85, 105);
      const capLines = doc.splitTextToSize(p.caption, cellW).slice(0, 2);
      doc.text(capLines, x, y + p.drawH + 3.5);
    });
    y += rowH;
  }
  return y + 2;
}

function drawSignatures(doc: jsPDF, petugas: string, supervisor: string, dateLabel: string, startY: number): number {
  let y = startY;
  if (y + 42 > PAGE_H - 18) {
    doc.addPage();
    y = 20;
  }
  const half = CONTENT_W / 2;
  const positions = [
    { label: 'Petugas', name: petugas, x: MARGIN },
    { label: 'Supervisor', name: supervisor, x: MARGIN + half },
  ];
  positions.forEach((p) => {
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(9);
    doc.setTextColor(15, 23, 42);
    doc.text(p.label, p.x + 4, y + 4);
    doc.text(dateLabel, p.x + 4, y + 9);
    doc.setDrawColor(71, 85, 105);
    doc.line(p.x + 4, y + 30, p.x + 62, y + 30);
    doc.setFont('helvetica', 'bold');
    doc.text(String(p.name || '(………………………)'), p.x + 4, y + 35);
  });
  return y + 42;
}

function writeParagraph(doc: jsPDF, text: string, x: number, y: number, maxW: number, lineH = 4.4): number {
  doc.setFont('helvetica', 'normal');
  doc.setFontSize(9);
  doc.setTextColor(30, 41, 59);
  const lines = doc.splitTextToSize(String(text || '-'), maxW);
  let cy = y;
  for (const line of lines) {
    if (cy > PAGE_H - 20) {
      doc.addPage();
      cy = 18;
    }
    doc.text(line, x, cy);
    cy += lineH;
  }
  return cy;
}

export async function generateReportPdfBlob(report: any): Promise<Blob> {
  const doc = new jsPDF({ unit: 'mm', format: 'a4' });
  const jenis = String(report?.jenis || 'Kebersihan');
  const title = jenis === 'Maintenance' ? 'CEKLIST MAINTENANCE' : 'CEKLIST KEBERSIHAN HARIAN';
  drawBrandHeader(doc, title, String(report?.nomor || '-'), `Status: ${report?.status || '-'}`);

  let y = drawInfoGrid(
    doc,
    [
      ['Tanggal / Jam', `${pdfDate(report?.tanggal)}  ${report?.jam || ''}`],
      ['Warehouse', report?.warehouseNama || '-'],
      ['Area', report?.areaNama || '-'],
      ['Petugas', report?.petugas || '-'],
      ['Supervisor', report?.supervisor || '-'],
      ['Diverifikasi', report?.verifiedAt ? String(report.verifiedAt) : '-'],
    ],
    40,
  );

  const items = parseArr<any>(report?.ceklistJson);
  if (items.length) {
    y = sectionTitle(doc, 'Tabel Ceklist', y + 2);
    const cols = [
      { key: 'no', label: 'No', w: 9 },
      { key: 'nama', label: 'Item Pemeriksaan', w: 68 },
      { key: 'status', label: 'Status', w: 24 },
      { key: 'catatan', label: 'Catatan', w: CONTENT_W - 9 - 68 - 24 },
    ];
    const drawHead = () => {
      doc.setFillColor(241, 245, 249);
      doc.rect(MARGIN, y, CONTENT_W, 7, 'F');
      doc.setDrawColor(203, 213, 225);
      doc.rect(MARGIN, y, CONTENT_W, 7);
      doc.setFont('helvetica', 'bold');
      doc.setFontSize(8.5);
      doc.setTextColor(30, 41, 59);
      let cx = MARGIN;
      cols.forEach((c) => {
        doc.text(c.label, cx + 1.5, y + 4.7);
        cx += c.w;
      });
      y += 7;
    };
    drawHead();
    items.forEach((it, idx) => {
      const namaLines = doc.splitTextToSize(String(it.nama || '-'), cols[1]!.w - 3);
      const catLines = doc.splitTextToSize(String(it.catatan || '-'), cols[3]!.w - 3);
      const status = String(it.status || 'OK');
      const rowH = Math.max(7, Math.max(namaLines.length, catLines.length) * 4.2 + 3.6);
      if (y + rowH > PAGE_H - 20) {
        doc.addPage();
        y = 18;
        drawHead();
      }
      const [r, g, b] = statusColor(status);
      doc.setDrawColor(203, 213, 225);
      doc.rect(MARGIN, y, CONTENT_W, rowH);
      let cx = MARGIN;
      doc.setTextColor(30, 41, 59);
      doc.setFont('helvetica', 'normal');
      doc.setFontSize(8.5);
      doc.text(String(idx + 1), cx + 1.5, y + 4.8);
      cx += cols[0]!.w;
      doc.text(namaLines, cx + 1.5, y + 4.8);
      cx += cols[1]!.w;
      doc.setFont('helvetica', 'bold');
      doc.setTextColor(r, g, b);
      doc.text(status, cx + 1.5, y + 4.8);
      cx += cols[2]!.w;
      doc.setFont('helvetica', 'normal');
      doc.setTextColor(30, 41, 59);
      doc.text(catLines, cx + 1.5, y + 4.8);
      cx += cols[3]!.w;
      // vertical lines
      let lx = MARGIN;
      cols.slice(0, -1).forEach((c) => {
        lx += c.w;
        doc.line(lx, y, lx, y + rowH);
      });
      y += rowH;
    });
    y += 4;
  }

  if (report?.catatan) {
    if (y > PAGE_H - 40) {
      doc.addPage();
      y = 18;
    }
    y = sectionTitle(doc, 'Catatan Umum', y + 1);
    y = writeParagraph(doc, String(report.catatan), MARGIN, y + 3, CONTENT_W) + 2;
  }
  if (report?.catatanSupervisor) {
    if (y > PAGE_H - 35) {
      doc.addPage();
      y = 18;
    }
    y = sectionTitle(doc, 'Catatan Supervisor', y + 1);
    y = writeParagraph(doc, String(report.catatanSupervisor), MARGIN, y + 3, CONTENT_W) + 2;
  }

  // Ringkasan
  const ok = items.filter((i) => i.status === 'OK').length;
  const notOk = items.filter((i) => i.status === 'Tidak OK').length;
  const na = items.filter((i) => i.status === 'Tidak Berlaku').length;
  const skor = report?.skor ?? (items.length ? Math.round((ok / Math.max(1, ok + notOk)) * 100) : 0);
  if (y > PAGE_H - 40) {
    doc.addPage();
    y = 18;
  }
  y = sectionTitle(doc, 'Ringkasan', y + 1);
  const summaryBoxes = [
    ['OK', String(ok), [22, 163, 74]],
    ['Tidak OK', String(notOk), [220, 38, 38]],
    ['Tidak Berlaku', String(na), [107, 114, 128]],
    ['Skor', `${skor}%`, [29, 78, 216]],
  ] as [string, string, [number, number, number]][];
  const boxW = (CONTENT_W - 9) / 4;
  summaryBoxes.forEach(([label, val, color], idx) => {
    const x = MARGIN + idx * (boxW + 3);
    doc.setFillColor(248, 250, 252);
    doc.setDrawColor(203, 213, 225);
    doc.roundedRect(x, y + 1, boxW, 13, 1.5, 1.5, 'FD');
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(7.5);
    doc.setTextColor(100, 116, 139);
    doc.text(label, x + boxW / 2, y + 5.6, { align: 'center' });
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(11);
    doc.setTextColor(color[0], color[1], color[2]);
    doc.text(val, x + boxW / 2, y + 11.4, { align: 'center' });
  });
  y += 19;

  // Foto: umum + foto item
  const photos: { url: string; caption?: string }[] = [];
  parseArr<string>(report?.fotoJson).forEach((u) => photos.push({ url: u, caption: 'Dokumentasi Area' }));
  items.forEach((it) => {
    parseArr<string>(it.foto).forEach((u, idx) => {
      if (u) photos.push({ url: u, caption: `${it.nama || 'Item'} — Tidak OK ${idx + 1}` });
    });
  });
  y = await drawPhotos(doc, photos, y);

  drawSignatures(doc, report?.petugas || '', report?.supervisor || '', pdfDate(report?.tanggal), y + 2);

  addFooterAll(doc, new Date().toLocaleString('id-ID'));
  return doc.output('blob');
}

export interface RecapMonthlyRow {
  label: string;
  reports: number;
  avgScore: number;
  tickets: number;
  done: number;
  cost: number;
}

export async function generateRecapPdfBlob(
  title: string,
  periodLabel: string,
  reports: any[],
  tickets: any[] = [],
  monthly: RecapMonthlyRow[] = [],
): Promise<Blob> {
  const doc = new jsPDF({ unit: 'mm', format: 'a4' });
  drawBrandHeader(doc, title.toUpperCase(), 'REKAP', periodLabel);
  let y = 42;
  doc.setFont('helvetica', 'normal');
  doc.setFontSize(9);
  doc.setTextColor(71, 85, 105);
  doc.text(`Periode: ${periodLabel}`, MARGIN, y);
  doc.text(`Jumlah laporan: ${reports.length}`, MARGIN, y + 5);
  doc.text(`Jumlah tiket maintenance: ${tickets.length}`, MARGIN, y + 10);
  y += 17;

  if (monthly.length) {
    y = sectionTitle(doc, 'Rekap Bulanan', y);
    const mcols = [
      { label: 'Bulan', w: 31 },
      { label: 'Laporan', w: 22 },
      { label: 'Rata-rata Skor', w: 32 },
      { label: 'Tiket', w: 21 },
      { label: 'Tiket Selesai', w: 30 },
      { label: 'Total Biaya', w: CONTENT_W - 31 - 22 - 32 - 21 - 30 },
    ];
    const drawMHead = () => {
      doc.setFillColor(241, 245, 249);
      doc.rect(MARGIN, y, CONTENT_W, 7, 'F');
      doc.setDrawColor(203, 213, 225);
      doc.rect(MARGIN, y, CONTENT_W, 7);
      doc.setFont('helvetica', 'bold');
      doc.setFontSize(8);
      doc.setTextColor(30, 41, 59);
      let cx = MARGIN;
      mcols.forEach((c) => {
        doc.text(c.label, cx + 1.5, y + 4.6);
        cx += c.w;
      });
      y += 7;
    };
    drawMHead();
    monthly.forEach((m) => {
      const rowH = 7;
      if (y + rowH > PAGE_H - 20) {
        doc.addPage();
        y = 18;
        drawMHead();
      }
      doc.setDrawColor(226, 232, 240);
      doc.rect(MARGIN, y, CONTENT_W, rowH);
      const values = [
        m.label,
        String(m.reports),
        `${m.avgScore}%`,
        String(m.tickets),
        String(m.done),
        `Rp ${Number(m.cost || 0).toLocaleString('id-ID')}`,
      ];
      let cx = MARGIN;
      doc.setFont('helvetica', 'normal');
      doc.setFontSize(7.5);
      doc.setTextColor(30, 41, 59);
      values.forEach((val, i) => {
        const c = mcols[i]!;
        doc.text(doc.splitTextToSize(val, c.w - 2).slice(0, 1), cx + 1, y + 4.6);
        cx += c.w;
      });
      let lx = MARGIN;
      mcols.slice(0, -1).forEach((c) => {
        lx += c.w;
        doc.line(lx, y, lx, y + rowH);
      });
      y += rowH;
    });
    y += 8;
  }

  if (y > PAGE_H - 45) {
    doc.addPage();
    y = 18;
  }

  const cols = [
    { label: 'No', w: 9 },
    { label: 'Nomor', w: 36 },
    { label: 'Tanggal', w: 20 },
    { label: 'Jenis', w: 21 },
    { label: 'Area', w: 27 },
    { label: 'Petugas', w: 27 },
    { label: 'Status', w: 25 },
    { label: 'Skor', w: CONTENT_W - 9 - 36 - 20 - 21 - 27 - 27 - 25 },
  ];
  const drawHead = () => {
    doc.setFillColor(241, 245, 249);
    doc.rect(MARGIN, y, CONTENT_W, 7, 'F');
    doc.setDrawColor(203, 213, 225);
    doc.rect(MARGIN, y, CONTENT_W, 7);
    doc.setFont('helvetica', 'bold');
    doc.setFontSize(8);
    doc.setTextColor(30, 41, 59);
    let cx = MARGIN;
    cols.forEach((c) => {
      doc.text(c.label, cx + 1.5, y + 4.6);
      cx += c.w;
    });
    y += 7;
  };
  y = sectionTitle(doc, 'Rekap Laporan Ceklist', y);
  drawHead();
  if (!reports.length) {
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(8.5);
    doc.setTextColor(100, 116, 139);
    doc.text('Belum ada data pada periode ini.', MARGIN + 2, y + 5);
    y += 10;
  }
  reports.forEach((r, idx) => {
    const rowH = 7;
    if (y + rowH > PAGE_H - 20) {
      doc.addPage();
      y = 18;
      drawHead();
    }
    doc.setDrawColor(226, 232, 240);
    doc.rect(MARGIN, y, CONTENT_W, rowH);
    const values = [
      String(idx + 1),
      String(r.nomor || '-'),
      pdfDate(r.tanggal),
      String(r.jenis || '-'),
      String(r.areaNama || '-'),
      String(r.petugas || '-'),
      String(r.status || '-'),
      `${r.skor ?? 0}%`,
    ];
    let cx = MARGIN;
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(7.5);
    doc.setTextColor(30, 41, 59);
    values.forEach((val, i) => {
      const c = cols[i]!;
      const lines = doc.splitTextToSize(val, c.w - 2);
      doc.text(lines.slice(0, 1), cx + 1, y + 4.6);
      cx += c.w;
    });
    let lx = MARGIN;
    cols.slice(0, -1).forEach((c) => {
      lx += c.w;
      doc.line(lx, y, lx, y + rowH);
    });
    y += rowH;
  });
  y += 8;

  if (tickets.length) {
    if (y > PAGE_H - 40) {
      doc.addPage();
      y = 18;
    }
    y = sectionTitle(doc, 'Rekap Tiket Maintenance', y);
    const tcols = [
      { label: 'No', w: 9 },
      { label: 'Nomor', w: 36 },
      { label: 'Judul', w: 48 },
      { label: 'Prioritas', w: 21 },
      { label: 'Status', w: 30 },
      { label: 'Teknisi', w: 26 },
      { label: 'Biaya', w: CONTENT_W - 9 - 36 - 48 - 21 - 30 - 26 },
    ];
    const drawTHead = () => {
      doc.setFillColor(241, 245, 249);
      doc.rect(MARGIN, y, CONTENT_W, 7, 'F');
      doc.setDrawColor(203, 213, 225);
      doc.rect(MARGIN, y, CONTENT_W, 7);
      doc.setFont('helvetica', 'bold');
      doc.setFontSize(8);
      doc.setTextColor(30, 41, 59);
      let cx = MARGIN;
      tcols.forEach((c) => {
        doc.text(c.label, cx + 1.5, y + 4.6);
        cx += c.w;
      });
      y += 7;
    };
    drawTHead();
    tickets.forEach((t, idx) => {
      const rowH = 7;
      if (y + rowH > PAGE_H - 20) {
        doc.addPage();
        y = 18;
        drawTHead();
      }
      doc.setDrawColor(226, 232, 240);
      doc.rect(MARGIN, y, CONTENT_W, rowH);
      const biaya = Number(t.biaya || 0).toLocaleString('id-ID');
      const values = [
        String(idx + 1),
        String(t.nomor || '-'),
        String(t.judul || '-'),
        String(t.prioritas || '-'),
        String(t.status || '-'),
        String(t.teknisi || '-'),
        `Rp ${biaya}`,
      ];
      let cx = MARGIN;
      doc.setFont('helvetica', 'normal');
      doc.setFontSize(7.5);
      doc.setTextColor(30, 41, 59);
      values.forEach((val, i) => {
        const c = tcols[i]!;
        doc.text(doc.splitTextToSize(val, c.w - 2).slice(0, 1), cx + 1, y + 4.6);
        cx += c.w;
      });
      let lx = MARGIN;
      tcols.slice(0, -1).forEach((c) => {
        lx += c.w;
        doc.line(lx, y, lx, y + rowH);
      });
      y += rowH;
    });
  }

  addFooterAll(doc, new Date().toLocaleString('id-ID'));
  return doc.output('blob');
}

export async function generateBlankChecklistPdfBlob(jenis: string, items: string[]): Promise<Blob> {
  const doc = new jsPDF({ unit: 'mm', format: 'a4' });
  const isMaint = jenis === 'Maintenance';
  const blankTitle = isMaint
    ? 'CEKLIST MAINTENANCE (KOSONG)'
    : jenis === 'Security'
      ? 'CEKLIST SECURITY (KOSONG)'
      : 'CEKLIST KEBERSIHAN (KOSONG)';
  drawBrandHeader(doc, blankTitle, '……………………', 'Diisi Manual');
  let y = 42;
  const fields: [string, string][] = [
    ['Tanggal', '…………………………'],
    ['Jam', '…………………………'],
    ['Warehouse', '…………………………'],
    ['Area', '…………………………'],
    ['Petugas', '…………………………'],
    ['Supervisor', '…………………………'],
  ];
  y = drawInfoGrid(doc, fields, y);
  y += 2;
  y = sectionTitle(doc, 'Tabel Ceklist', y);
  const cols = [
    { label: 'No', w: 9 },
    { label: 'Item Pemeriksaan', w: 67 },
    { label: 'OK', w: 13 },
    { label: 'Tidak OK', w: 19 },
    { label: 'Tidak Berlaku', w: 24 },
    { label: 'Catatan', w: CONTENT_W - 9 - 67 - 13 - 19 - 24 },
  ];
  doc.setFillColor(241, 245, 249);
  doc.rect(MARGIN, y, CONTENT_W, 8, 'F');
  doc.setDrawColor(203, 213, 225);
  doc.rect(MARGIN, y, CONTENT_W, 8);
  doc.setFont('helvetica', 'bold');
  doc.setFontSize(8);
  doc.setTextColor(30, 41, 59);
  let cx = MARGIN;
  cols.forEach((c) => {
    doc.text(c.label, cx + 1.2, y + 5.1);
    cx += c.w;
  });
  y += 8;
  const list = items.length ? items : ['…………………………'];
  list.forEach((name, idx) => {
    const rowH = 11;
    if (y + rowH > PAGE_H - 55) {
      doc.addPage();
      y = 18;
    }
    doc.setDrawColor(203, 213, 225);
    doc.rect(MARGIN, y, CONTENT_W, rowH);
    let lx = MARGIN;
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(8.5);
    doc.setTextColor(30, 41, 59);
    doc.text(String(idx + 1), MARGIN + 1.2, y + 6.8);
    lx += cols[0]!.w;
    doc.line(lx, y, lx, y + rowH);
    doc.text(doc.splitTextToSize(name, cols[1]!.w - 3).slice(0, 2), lx + 1.2, y + 6.5);
    lx += cols[1]!.w;
    doc.line(lx, y, lx, y + rowH);
    // checkboxes
    [cols[2]!, cols[3]!, cols[4]!].forEach((c, i) => {
      const boxX = lx + c.w / 2 - 2.5;
      doc.rect(boxX, y + rowH / 2 - 2.5, 5, 5);
      if (i < 2) {
        lx += c.w;
        doc.line(lx, y, lx, y + rowH);
      }
    });
    lx += cols[4]!.w;
    doc.line(lx, y, lx, y + rowH);
    y += rowH;
  });
  y += 6;
  if (y > PAGE_H - 55) {
    doc.addPage();
    y = 18;
  }
  y = sectionTitle(doc, 'Catatan Umum', y);
  for (let i = 0; i < 4; i++) {
    doc.setDrawColor(226, 232, 240);
    doc.line(MARGIN, y + 3 + i * 7, PAGE_W - MARGIN, y + 3 + i * 7);
  }
  y += 34;

  if (y > PAGE_H - 65) {
    doc.addPage();
    y = 18;
  }
  y = sectionTitle(doc, 'Dokumentasi Foto (tempel / lampirkan)', y);
  const boxW = (CONTENT_W - 6) / 2;
  for (let i = 0; i < 2; i++) {
    const x = MARGIN + i * (boxW + 6);
    doc.setDrawColor(203, 213, 225);
    doc.rect(x, y + 1, boxW, 42);
    doc.setFont('helvetica', 'normal');
    doc.setFontSize(8);
    doc.setTextColor(148, 163, 184);
    doc.text('Foto', x + boxW / 2, y + 23, { align: 'center' });
  }
  y += 49;

  drawSignatures(doc, '', '', '…………………………', y);
  addFooterAll(doc, new Date().toLocaleString('id-ID'));
  return doc.output('blob');
}

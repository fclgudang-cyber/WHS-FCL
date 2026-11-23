/**
 * Generic document printing: write a complete HTML document into a hidden iframe and then invoke browser printing.
 *
 * An iframe is used instead of window.print() so the print content is detached from the admin layout
 * (sidebar/top bar/@media rules), and the Chrome print dialog can "Save as PDF" directly.
 * The iframe is removed after the afterprint event; in environments where print() has no effect (headless/automation)
 * it is reclaimed by a 60s fallback timer.
 */

const DOC_CSS = `
@page { size: A4; margin: 14mm 12mm; }
* { box-sizing: border-box; }
body {
  font-family: 'Songti SC', 'SimSun', 'Noto Serif CJK SC', serif;
  color: #000;
  font-size: 12px;
  margin: 0;
}
.doc { padding: 8px 6px; }
.doc-title {
  text-align: center;
  font-size: 22px;
  font-weight: 600;
  letter-spacing: 8px;
  margin: 0 0 4px;
}
.doc-sub {
  text-align: right;
  color: #444;
  font-size: 11px;
  margin: 0 0 10px;
}
.doc-info {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 10px;
  font-size: 12px;
}
.doc-info td {
  padding: 3px 4px;
  vertical-align: top;
  word-break: break-all;
}
.doc-items {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.doc-items th,
.doc-items td {
  border: 1px solid #333;
  padding: 5px 6px;
}
.doc-items th {
  background: #f0f0f0;
  font-weight: 600;
  white-space: nowrap;
}
.doc-items .num { text-align: right; white-space: nowrap; }
.doc-total {
  margin-top: 8px;
  font-size: 12px;
  display: flex;
  justify-content: space-between;
  gap: 12px;
}
.doc-total .amount { font-size: 14px; font-weight: 600; white-space: nowrap; }
.doc-remark { margin-top: 8px; font-size: 12px; word-break: break-all; }
.doc-sign {
  margin-top: 30px;
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.doc-sign td { padding: 6px 4px; white-space: nowrap; }
`;

function escapeHtml(text: string): string {
  return text
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

/**
 * Print a complete HTML document.
 * @param title Document title (also used as the browser print job name)
 * @param bodyHtml Document fragment inside body (using the .doc-* style classes)
 */
export function printHtml(title: string, bodyHtml: string): void {
  const iframe = document.createElement('iframe');
  iframe.setAttribute('aria-hidden', 'true');
  iframe.style.position = 'fixed';
  iframe.style.inset = 'auto 0 0 auto';
  iframe.style.width = '0';
  iframe.style.height = '0';
  iframe.style.border = '0';
  document.body.append(iframe);

  const cleanup = () => iframe.remove();
  const doc = iframe.contentDocument;
  if (!doc) {
    cleanup();
    return;
  }

  doc.open();
  doc.write(
    `<!DOCTYPE html><html><head><meta charset="utf-8"><title>${escapeHtml(title)}</title>` +
      `<style>${DOC_CSS}</style></head><body class="doc-print">${bodyHtml}</body></html>`,
  );
  doc.close();

  iframe.contentWindow?.addEventListener('afterprint', cleanup);
  // In headless/automation environments print() may be a no-op and afterprint won't fire, so a timer is used as a fallback for cleanup.
  window.setTimeout(cleanup, 60_000);
  window.setTimeout(() => {
    iframe.contentWindow?.focus();
    iframe.contentWindow?.print();
  }, 100);
}

export { escapeHtml };

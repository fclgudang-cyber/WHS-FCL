/**
 * happy-dom's `DOMParser.parseFromString(svg, 'image/svg+xml')` returns a
 * document without a root element, which makes `@vben/icons` throw an unhandled
 * rejection while parsing the bundled SVG icons at import time. Return an empty
 * root instead so tests that import app code stay green.
 */
const OriginalDOMParser = globalThis.DOMParser;

class SvgTolerantDOMParser extends OriginalDOMParser {
  override parseFromString(data: string, type: string) {
    const doc = super.parseFromString(data, type as DOMParserSupportedType);
    if (doc.documentElement) {
      return doc;
    }
    return {
      documentElement: { childNodes: [], getAttribute: () => '' },
    } as unknown as Document;
  }
}

globalThis.DOMParser = SvgTolerantDOMParser as unknown as typeof DOMParser;

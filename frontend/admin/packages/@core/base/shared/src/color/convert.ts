import { TinyColor } from '@ctrl/tinycolor';

/**
 * Convert a color to HSL format.
 *
 * HSL is a color model with three components: Hue, Saturation, and Lightness.
 *
 * @param {string} color Input color.
 * @returns {string} Color string in HSL format.
 */
function convertToHsl(color: string): string {
  const { a, h, l, s } = new TinyColor(color).toHsl();
  const hsl = `hsl(${Math.round(h)} ${Math.round(s * 100)}% ${Math.round(l * 100)}%)`;
  return a < 1 ? `${hsl} ${a}` : hsl;
}

/**
 * Convert a color to an HSL CSS variable.
 *
 * This function is similar to convertToHsl, but returns a slightly different string format
 * so it can be used as a CSS variable.
 *
 * @param {string} color Input color.
 * @returns {string} Color string in HSL format that can be used as a CSS variable.
 */
function convertToHslCssVar(color: string): string {
  const { a, h, l, s } = new TinyColor(color).toHsl();
  const hsl = `${Math.round(h)} ${Math.round(s * 100)}% ${Math.round(l * 100)}%`;
  return a < 1 ? `${hsl} / ${a}` : hsl;
}

/**
 * Convert a color to an RGB color string.
 * TinyColor cannot handle hsl strings containing 'deg', 'grad', 'rad', or 'turn'
 * (e.g. hsl(231deg 98% 65%) is parsed as rgb(0, 0, 0)),
 * so these units are stripped before conversion.
 * @param str String representing an HSL color value
 * @returns The corresponding RGB color string if valid; otherwise rgb(0, 0, 0)
 */
function convertToRgb(str: string): string {
  return new TinyColor(str.replaceAll(/deg|grad|rad|turn/g, '')).toRgbString();
}

/**
 * Check whether a color is valid.
 * @param {string} color - The color to check
 * Returns true if the color is valid, otherwise false.
 */
function isValidColor(color?: string) {
  if (!color) {
    return false;
  }
  return new TinyColor(color).isValid;
}

export {
  convertToHsl,
  convertToHslCssVar,
  convertToRgb,
  isValidColor,
  TinyColor,
};

/**
 * Function to update CSS variables
 * @param variables A mapping of CSS variables to their new values
 */
function updateCSSVariables(
  variables: { [key: string]: string },
  id = '__vben-styles__',
): void {
  // Get or create the inline stylesheet element
  const styleElement =
    document.querySelector(`#${id}`) || document.createElement('style');

  styleElement.id = id;

  // Build the style text for the CSS variables to update
  let cssText = ':root {';
  for (const key in variables) {
    if (Object.prototype.hasOwnProperty.call(variables, key)) {
      cssText += `${key}: ${variables[key]};`;
    }
  }
  cssText += '}';

  // Assign the style text to the inline stylesheet
  styleElement.textContent = cssText;

  // Append the inline stylesheet to the document head
  if (!document.querySelector(`#${id}`)) {
    setTimeout(() => {
      document.head.append(styleElement);
    });
  }
}

export { updateCSSVariables };

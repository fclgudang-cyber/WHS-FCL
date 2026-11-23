/**
 * Remove and destroy the loading element
 * It is placed here rather than in the app tag of index.html because this is less abrupt; rendering too quickly may cause flickering
 * The experience is improved by first adding a CSS animation to hide it, then removing the loading node after the animation ends
 * The downside is that it adds some code
 * For custom loading, see: https://doc.vben.pro/guide/in-depth/loading.html
 */
export function unmountGlobalLoading() {
  // Find the global loading element
  const loadingElement = document.querySelector('#__app-loading__');

  if (loadingElement) {
    // Add the hidden class to trigger the transition animation
    loadingElement.classList.add('hidden');

    // Find all injected loading elements that need to be removed
    const injectLoadingElements = document.querySelectorAll(
      '[data-app-loading^="inject"]',
    );

    // When the transition animation ends, remove the loading element and all injected loading elements
    loadingElement.addEventListener(
      'transitionend',
      () => {
        loadingElement.remove(); // Remove the loading element
        injectLoadingElements.forEach((el) => el.remove()); // Remove all injected loading elements
      },
      { once: true },
    ); // Ensure the event only fires once
  }
}

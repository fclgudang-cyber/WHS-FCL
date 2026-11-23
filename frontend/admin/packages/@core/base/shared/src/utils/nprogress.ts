import type NProgress from 'nprogress';

// Variable holding the NProgress instance, initially null
let nProgressInstance: null | typeof NProgress = null;

/**
 * Dynamically load the NProgress library and configure it.
 * This function first checks whether the NProgress library has been loaded; if so, it returns the NProgress instance directly.
 * Otherwise, it dynamically imports the NProgress library, configures it, and returns the NProgress instance.
 *
 * @returns  A Promise of the NProgress instance.
 */
async function loadNprogress() {
  if (nProgressInstance) {
    return nProgressInstance;
  }
  nProgressInstance = await import('nprogress');
  nProgressInstance.configure({
    showSpinner: true,
    speed: 300,
  });
  return nProgressInstance;
}

/**
 * Start showing the progress bar.
 * This function first loads the NProgress library, then calls NProgress.start() to begin showing the progress bar.
 */
async function startProgress() {
  const nprogress = await loadNprogress();
  nprogress?.start();
}

/**
 * Stop showing the progress bar and hide it.
 * This function first loads the NProgress library, then calls NProgress.done() to stop and hide the progress bar.
 */
async function stopProgress() {
  const nprogress = await loadNprogress();
  nprogress?.done();
}

export { startProgress, stopProgress };

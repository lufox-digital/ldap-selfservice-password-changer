/**
 * Theme initialization - runs before page renders to prevent flash
 * Extracted from inline script for CSP compliance
 */

function initTheme(): void {
  // Initialize theme before page renders to prevent flash
  // A browser that blocks site data throws on localStorage; fall back to auto.
  let storedTheme: string | null;
  try {
    storedTheme = localStorage.getItem("theme");
  } catch {
    storedTheme = null;
  }
  const prefersDark = window.matchMedia("(prefers-color-scheme: dark)").matches;

  if (storedTheme === "dark") {
    document.documentElement.classList.add("dark");
  } else if (storedTheme === "light") {
    document.documentElement.classList.remove("dark");
  } else if (!storedTheme || storedTheme === "auto") {
    // Auto mode: follow OS preference
    if (prefersDark) {
      document.documentElement.classList.add("dark");
    }
  }
}

/**
 * Keeps the browser chrome in step with the page theme. A theme-color meta
 * tag that carries data-light and data-dark (the Lufox preset) gets the value
 * for the dark class on html whenever that class changes, whether this script,
 * the theme toggle or a system preference change set it. Without those
 * attributes the tag has one color for both themes and is left alone.
 */
function syncThemeColor(): void {
  const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"][data-dark]');
  if (!meta) {
    return;
  }
  const update = (): void => {
    const color = document.documentElement.classList.contains("dark") ? meta.dataset["dark"] : meta.dataset["light"];
    if (color) {
      meta.content = color;
    }
  };
  update();
  new MutationObserver(update).observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
}

// Run immediately (before DOMContentLoaded to prevent flash)
initTheme();
syncThemeColor();

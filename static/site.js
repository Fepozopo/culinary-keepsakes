/** Restores the reader's theme and enables the dark-mode toggle. */
function initTheme() {
  const root = document.documentElement;
  const toggle = document.getElementById('theme-toggle');
  let dark = false;
  try {
    dark = localStorage.getItem('theme') === 'dark';
  } catch {
    // A blocked storage API should not prevent changing the theme for this page.
  }

  /** Updates the palette and announces whether dark mode is active. */
  function applyTheme() {
    root.dataset.theme = dark ? 'dark' : 'light';
    toggle.setAttribute('aria-pressed', String(dark));
  }

  /** Changes the theme and remembers the choice when browser storage is available. */
  function toggleTheme() {
    dark = !dark;
    applyTheme();
    try {
      localStorage.setItem('theme', root.dataset.theme);
    } catch {
      // The palette has already changed even if the choice cannot be saved.
    }
  }

  applyTheme();
  toggle.addEventListener('click', toggleTheme);
  toggle.hidden = false;
}

initTheme();

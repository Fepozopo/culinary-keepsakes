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

/** Splits searchable text into case- and accent-insensitive terms, folding apostrophes in names. */
function recipeSearchTerms(text) {
  return text.normalize('NFD').toLowerCase().replace(/[\p{M}'’]/gu, '').match(/[\p{L}\p{N}]+/gu) ?? [];
}

/** Enables live filtering of the build-generated cards on the All Recipes page. */
function initRecipeSearch() {
  const search = document.getElementById('recipe-search');
  if (!search) return;

  const input = document.getElementById('recipe-query');
  const status = document.getElementById('recipe-search-status');
  const cards = Array.from(document.querySelectorAll('#recipe-results .recipe-card'), (card) => ({
    card,
    text: recipeSearchTerms(`${card.querySelector('.card-copy').textContent} ${card.dataset.categories}`).join(' '),
  }));

  /** Shows cards matching every query term without changing their alphabetical order. */
  function filterRecipes() {
    const terms = recipeSearchTerms(input.value);
    let count = 0;
    for (const { card, text } of cards) {
      const matches = terms.every((term) => text.includes(term));
      card.hidden = !matches;
      if (matches) count++;
    }
    status.textContent = count === 0
      ? 'No recipes found. Try a different title, author, or category.'
      : `${count} ${count === 1 ? 'recipe' : 'recipes'}`;
  }

  input.addEventListener('input', filterRecipes);
  filterRecipes();
  search.hidden = false;
}

initTheme();
initRecipeSearch();

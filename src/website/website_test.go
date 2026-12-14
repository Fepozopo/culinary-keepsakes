package website

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExtractTitleWithH1Header verifies that ExtractTitle returns the first level-one heading.
func TestExtractTitleWithH1Header(t *testing.T) {
	markdown := `
    # This is the title
    `

	result, err := ExtractTitle(markdown)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "This is the title"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestExtractTitleWithNoH1Header verifies that ExtractTitle rejects Markdown without a level-one heading.
func TestExtractTitleWithNoH1Header(t *testing.T) {
	markdown := `
    This is the title
    `

	_, err := ExtractTitle(markdown)
	if err == nil {
		t.Fatal("expected an error but got none")
	}

	expectedError := "no h1 header found"
	if err.Error() != expectedError {
		t.Errorf("expected error %q, got %q", expectedError, err.Error())
	}
}

// TestExtractTitleWithWhitespace verifies that ExtractTitle tolerates surrounding Markdown whitespace.
func TestExtractTitleWithWhitespace(t *testing.T) {
	markdown := `
        # This is a heading

        This is a paragraph of text. It has some **bold** and *italic* words inside of it.

        * This is the first list item in a list block
        * This is a list item
        * This is another list item
    `

	result, err := ExtractTitle(markdown)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "This is a heading"
	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

// TestGeneratePagesRecursiveRendersRecipeSheet verifies Markdown sections populate the recipe layout
// without losing bylines, step photos, or a secondary recipe, and that ordinary pages keep their layout.
func TestGeneratePagesRecursiveRendersRecipeSheet(t *testing.T) {
	root := t.TempDir()
	content := filepath.Join(root, "content")
	dest := filepath.Join(root, "docs")
	template := filepath.Join(root, "template.html")
	writeWebsiteTestFile(t, template, `<title>{{ Title }}</title><main>{{ Content }}</main>`)
	writeWebsiteTestFile(t, filepath.Join(content, "recipes", "apple", "alice", "index.md"), `---
title: Apple Tart
author: Alice Example
image: apple/alice/hero.webp
total_time: 20 minutes
---

# Apple Tart

#### [Alice Example](/authors/alice-example/)

![A sliced tart](/images/apple/alice/hero.webp)

### Description

Thinly sliced **apples** on pastry.

### Yield

Makes 1 tart.

### Ingredients

#### Filling

- 2 apples

### Instructions

1. Slice the apples.

![Slicing the apples](/images/apple/alice/step-01.webp)

2. Bake the tart.

## Optional glaze

### Ingredients

- 1 tablespoon jam

### Directions

1. Brush the warm tart.
`)
	writeWebsiteTestFile(t, filepath.Join(content, "recipes", "spice", "alice", "index.md"), `---
image: spice/alice/hero.webp
---

# Spice Blend

![A jar of spices](/images/spice/alice/hero.webp)

### Ingredients

- Cinnamon
`)
	writeWebsiteTestFile(t, filepath.Join(content, "contact", "index.md"), "# Contact\n\n<div class=\"intro\">Say hello.</div>\n")

	if err := GeneratePagesRecursive(content, template, dest, "/cookbook/"); err != nil {
		t.Fatal(err)
	}

	page := readWebsiteTestFile(t, filepath.Join(dest, "recipes", "apple", "alice", "index.html"))
	for _, expected := range []string{
		`<article class="recipe-sheet">`,
		`href="/cookbook/authors/alice-example/">Alice Example</a>`,
		`Thinly sliced <b>apples</b> on pastry.`,
		`Makes 1 tart.`,
		`20 minutes`,
		`<figure class="recipe-hero"><img alt="A sliced tart" src="/cookbook/images/apple/alice/hero.webp"`,
		`<section class="recipe-ingredients"><h2>Ingredients</h2><h3>Filling</h3><ul><li>2 apples</li></ul></section>`,
		`<section class="recipe-directions"><h2>Directions</h2><ol><li>Slice the apples.<p><img alt="Slicing the apples" src="/cookbook/images/apple/alice/step-01.webp" /></p></li><li>Bake the tart.</li></ol></section>`,
		`<h2>Optional glaze</h2><h3>Ingredients</h3><ul><li>1 tablespoon jam</li></ul><h3>Directions</h3><ol><li>Brush the warm tart.</li></ol>`,
	} {
		if !strings.Contains(page, expected) {
			t.Errorf("recipe page missing %q in:\n%s", expected, page)
		}
	}
	if strings.Count(page, "hero.webp") != 1 || strings.Contains(page, "total_time:") {
		t.Errorf("recipe must render its hero once and hide raw metadata:\n%s", page)
	}

	spice := readWebsiteTestFile(t, filepath.Join(dest, "recipes", "spice", "alice", "index.html"))
	if !strings.Contains(spice, "<li>Cinnamon</li>") || strings.Contains(spice, "recipe-directions") || strings.Contains(spice, "recipe-facts") {
		t.Errorf("ingredients-only recipes must not show empty directions or facts:\n%s", spice)
	}

	contact := readWebsiteTestFile(t, filepath.Join(dest, "contact", "index.html"))
	if strings.Contains(contact, "recipe-sheet") || strings.Contains(contact, "<p><div") || !strings.Contains(contact, "Say hello.") {
		t.Errorf("ordinary page must render HTML blocks without the recipe layout or paragraph wrapping:\n%s", contact)
	}
}

// TestGenerateContentIndexesBuildsMetadataDrivenListings verifies generated pages use recipe metadata,
// including search categories, per-author recipe counts, and singular/plural labels.
func TestGenerateContentIndexesBuildsMetadataDrivenListings(t *testing.T) {
	rootDir := t.TempDir()
	contentDir := filepath.Join(rootDir, "content")

	writeWebsiteTestFile(t, filepath.Join(contentDir, "_templates", homeTemplateFile), "# Home\n\n{{ Recent Recipes }}\n")
	writeWebsiteTestFile(t, filepath.Join(contentDir, "_templates", allRecipesTemplateFile), "# All Recipes\n\n{{ All Recipes }}\n")
	writeWebsiteTestFile(t, filepath.Join(contentDir, "_templates", authorsTemplateFile), "# Authors\n\n{{ Authors }}\n")
	writeWebsiteTestFile(t, filepath.Join(contentDir, "_templates", authorTemplateFile), "# {{ Author }}'s Recipes\n\n{{ Author Recipes }}\n")
	writeWebsiteTestFile(t, filepath.Join(contentDir, "_templates", categoriesTemplateFile), "# Categories\n\n{{ Categories }}\n")
	writeWebsiteTestFile(t, filepath.Join(contentDir, "_templates", categoryTemplateFile), "# {{ Category }} Recipes\n\n{{ Category Recipes }}\n")
	for _, recipeDir := range []string{"apple/alice", "zucchini/zed", "banana/zed"} {
		imageDir := filepath.Join(rootDir, "static", "images", recipeDir)
		writeWebsiteTestFile(t, filepath.Join(imageDir, "hero.webp"), "image")
		writeWebsiteTestFile(t, filepath.Join(imageDir, "card.webp"), "thumbnail")
	}
	writeWebsiteTestFile(t, filepath.Join(contentDir, "recipes", "apple", "alice", "index.md"), `---
title: Apple Pie
author: Alice Example
date_added: 2025-01-10
image: apple/alice/hero.webp
categories: [Breakfast, Vegetarian, Baker's Picks & More]
---

# Apple Pie

![Apple Pie](/images/apple/alice/hero.webp)
`)
	writeWebsiteTestFile(t, filepath.Join(contentDir, "recipes", "zucchini", "zed", "index.md"), `---
title: Zucchini Bread
author: Zed Example
date_added: 2025-02-10
image: zucchini/zed/hero.webp
categories: [Dessert, Vegetarian]
---

# Zucchini Bread

![Zucchini Bread](/images/zucchini/zed/hero.webp)
`)
	writeWebsiteTestFile(t, filepath.Join(contentDir, "recipes", "banana", "zed", "index.md"), `---
title: Banana Bread
author: Zed Example
date_added: 2025-01-01
image: banana/zed/hero.webp
---

# Banana Bread

![Banana Bread](/images/banana/zed/hero.webp)
`)

	if err := GenerateContentIndexes(contentDir); err != nil {
		t.Fatalf("GenerateContentIndexes returned an error: %v", err)
	}

	homepage := readWebsiteTestFile(t, filepath.Join(contentDir, "index.md"))
	if strings.Index(homepage, "Zucchini Bread") > strings.Index(homepage, "Apple Pie") {
		t.Error("homepage recipes are not ordered newest first")
	}
	if !strings.Contains(homepage, `src="/images/zucchini/zed/card.webp"`) || !strings.Contains(homepage, `loading="lazy"`) || !strings.Contains(homepage, `decoding="async"`) {
		t.Errorf("expected the homepage to use the nested, lazy-loaded zucchini card; got:\n%s", homepage)
	}

	allRecipes := readWebsiteTestFile(t, filepath.Join(contentDir, "all-recipes", "index.md"))
	if strings.Index(allRecipes, "Apple Pie") > strings.Index(allRecipes, "Zucchini Bread") {
		t.Error("all recipes are not ordered alphabetically")
	}
	for _, expected := range []string{
		`href="/recipes/apple/alice/" data-categories="Breakfast Vegetarian Baker&#39;s Picks &amp; More"`,
		`href="/recipes/zucchini/zed/" data-categories="Dessert Vegetarian"`,
		`href="/recipes/banana/zed/" data-categories=""`,
	} {
		if !strings.Contains(allRecipes, expected) {
			t.Errorf("generated recipe list is missing searchable card %q", expected)
		}
	}

	authors := readWebsiteTestFile(t, filepath.Join(contentDir, "authors", "index.md"))
	if strings.Index(authors, "Alice Example") > strings.Index(authors, "Zed Example") {
		t.Error("authors are not ordered alphabetically")
	}
	for _, expected := range []string{
		"Alice Example</span>\n    <span class=\"card-detail\">1 recipe</span>",
		"Zed Example</span>\n    <span class=\"card-detail\">2 recipes</span>",
	} {
		if !strings.Contains(authors, expected) {
			t.Errorf("expected authors page to contain %q, got:\n%s", expected, authors)
		}
	}

	zedAuthorPage := readWebsiteTestFile(t, filepath.Join(contentDir, "authors", "zed-example", "index.md"))
	if !strings.Contains(zedAuthorPage, "Zucchini Bread") {
		t.Error("a new author page did not include that author's recipe")
	}

	categories := readWebsiteTestFile(t, filepath.Join(contentDir, "categories", "index.md"))
	if strings.Index(categories, "Breakfast") > strings.Index(categories, "Dessert") || strings.Index(categories, "Dessert") > strings.Index(categories, "Vegetarian") {
		t.Error("categories are not ordered alphabetically")
	}
	if !strings.Contains(categories, "Vegetarian</span>\n    <span class=\"card-detail\">2 recipes</span>") {
		t.Error("categories page does not show the recipe count")
	}

	vegetarianPage := readWebsiteTestFile(t, filepath.Join(contentDir, "categories", "vegetarian", "index.md"))
	if strings.Index(vegetarianPage, "Apple Pie") > strings.Index(vegetarianPage, "Zucchini Bread") {
		t.Error("category recipes are not ordered alphabetically")
	}
}

// TestGenerateContentIndexesRejectsInvalidRecipeImages verifies that listings require the recipe's own hero and sibling card.
func TestGenerateContentIndexesRejectsInvalidRecipeImages(t *testing.T) {
	cases := []struct {
		name  string
		image string
		want  string
	}{
		{"outside image root", "../hero.webp", `image must be "banana/example/hero.webp"`},
		{"another author", "banana/another-author/hero.webp", `image must be "banana/example/hero.webp"`},
		{"missing card", "banana/example/hero.webp", `card thumbnail "banana/example/card.webp" is unavailable`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rootDir := t.TempDir()
			contentDir := filepath.Join(rootDir, "content")
			writeWebsiteTestFile(t, filepath.Join(rootDir, "static", "images", "banana", "example", "hero.webp"), "image")
			writeWebsiteTestFile(t, filepath.Join(contentDir, "recipes", "banana", "example", "index.md"), `---
title: Banana Bread
author: Example Author
date_added: 2025-01-10
image: `+tc.image+`
---

# Banana Bread

![Banana Bread](/images/`+tc.image+`)
`)

			err := GenerateContentIndexes(contentDir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("GenerateContentIndexes with image %q returned %v, want error containing %q", tc.image, err, tc.want)
			}
		})
	}
}

// TestCategoryMetadataRejectsDuplicateValues verifies one recipe cannot list the same category more than once.
func TestCategoryMetadataRejectsDuplicateValues(t *testing.T) {
	_, err := categoryMetadata(map[string]string{"categories": "[Dessert, Dessert]"})
	if err == nil || !strings.Contains(err.Error(), "duplicate category") {
		t.Fatalf("expected a duplicate category error, got %v", err)
	}
}

// TestSortRecipesByTitleUsesAuthorAsTieBreaker verifies identical titles sort by their authors before URLs.
func TestSortRecipesByTitleUsesAuthorAsTieBreaker(t *testing.T) {
	recipes := []Recipe{
		{Title: "Chocolate Chip Cookies", Author: "Zed Baker", URL: "/recipes/cookies/zed/"},
		{Title: "Chocolate Chip Cookies", Author: "Alice Baker", URL: "/recipes/cookies/alice/"},
		{Title: "Apple Pie", Author: "Zed Baker", URL: "/recipes/apple-pie/zed/"},
	}

	sortRecipesByTitle(recipes)

	if recipes[0].Title != "Apple Pie" || recipes[1].Author != "Alice Baker" || recipes[2].Author != "Zed Baker" {
		t.Fatalf("recipes were not ordered by title and then author: %#v", recipes)
	}
}

// writeWebsiteTestFile creates a test fixture file and its parent directories.
func writeWebsiteTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("failed to create fixture directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write fixture file: %v", err)
	}
}

// readWebsiteTestFile returns a required test fixture file.
func readWebsiteTestFile(t *testing.T, path string) string {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read fixture file: %v", err)
	}
	return string(contents)
}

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

// TestGenerateContentIndexesBuildsMetadataDrivenListings verifies generated pages use recipe metadata, including per-author recipe counts and singular/plural labels.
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
categories: [Breakfast, Vegetarian]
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

	authors := readWebsiteTestFile(t, filepath.Join(contentDir, "authors", "index.md"))
	if strings.Index(authors, "Alice Example") > strings.Index(authors, "Zed Example") {
		t.Error("authors are not ordered alphabetically")
	}
	for _, expected := range []string{"Alice Example (1 recipe)</div>", "Zed Example (2 recipes)</div>"} {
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
	if !strings.Contains(categories, "Vegetarian (2 recipes)") {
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

# Culinary Keepsakes

Culinary Keepsakes is a project designed to store recipes I've come across over the years that I thought were worth saving.

## Features

- Store and manage recipes using markdown files.
- View recipes in a user-friendly interface.
- Customizable build process using `build.sh`.

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/Fepozopo/culinary-keepsakes.git
   ```
2. Navigate to the project directory:
   ```bash
   cd culinary-keepsakes
   ```

## Usage

1. Add a recipe Markdown file at `content/recipes/<recipe-slug>/<author-slug>/index.md`. Begin the file with the required metadata:
   ```md
   ---
   title: Recipe Title
   author: Author Name
   date_added: YYYY-MM-DD
   image: <recipe-slug>/<author-slug>/hero.webp
   categories: [Dessert, Holiday]
   ---
   ```
   The optional `categories` field is a free-form YAML flow list. A recipe is listed on every generated category page named in that list. The `date_added` value is the date the recipe was added to this site and should not change when the recipe is edited. Start the body with the matching `#` title and include the declared hero as a standalone Markdown image above the recipe sections.

   Write `### Ingredients` and `### Instructions` (or `### Directions`) as usual; the site places them side by side on wide screens. An optional `### Description` appears under the title, and an optional `### Yield` (for example, “Makes 1 loaf”) appears alongside it. Add `total_time: 45 minutes` to the front matter if you want to show a total time. No new fields are required for existing recipes.
2. Place the main photo in `new_images/<recipe-slug>/<author-slug>/` as `hero.jpg`, and name optional instruction photos `step-01.jpg`, `step-02.jpg`, and so on. PNG, JPEG, WebP, and HEIC are supported. The build writes the optimized WebPs to the matching directory under `static/images/`, creates a 600×600 `card.webp` from the hero only, and moves the originals to the matching directory under `backup/original_images/`. In the recipe body, use `/images/<recipe-slug>/<author-slug>/hero.webp` and `/images/<recipe-slug>/<author-slug>/step-01.webp`, with descriptive alt text. Card pages use `card.webp` automatically.
3. Build the project:
   ```bash
   ./build.sh
   ```
   The build regenerates `content/index.md`, `content/all-recipes/index.md`, `content/authors/`, `content/categories/`, and their individual listing pages before producing the committed HTML files under `docs/`. It automatically creates author and category pages from recipe metadata.
4. Optionally choose to run the local server, then open `http://localhost:8080/`.

## Contributing

Contributions are welcome! Please follow these steps:

1. Fork the repository.
2. Create a new branch:
   ```bash
   git checkout -b feature-name
   ```
3. Commit your changes:
   ```bash
   git commit -m "Add feature-name"
   ```
4. Push to your branch:
   ```bash
   git push origin feature-name
   ```
5. Open a pull request.

## Contact

For questions or feedback, please reach out to [Fepozopo](https://github.com/Fepozopo).

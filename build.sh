#!/bin/bash
# Converts recipe hero and step photos with ImageMagick, backs up their originals,
# prunes empty intake subfolders, and builds the static site. Run from the repository root.
set -o pipefail

SOURCE_DIR="new_images"
DEST_DIR="static/images"
BACKUP_DIR="backup/original_images"

# Image dimensions and quality balance recipe-page clarity against faster card loading.
FULL_MAX_DIMENSION="1600"
FULL_QUALITY="80"
CARD_DIMENSION="600"
CARD_QUALITY="75"

# process_image accepts one source path and returns nonzero if conversion or backup fails.
# Only the hero produces a listing thumbnail; step images are used at recipe-page size.
process_image() {
  local file="$1"
  local relative="${file#"$SOURCE_DIR"/}"
  local stem="${relative%.*}"
  if [[ ! "$stem" =~ ^[^/]+/[^/]+/(hero|step-[0-9]{2,})$ ]]; then
    echo "Invalid recipe image path: $file (expected $SOURCE_DIR/<recipe-slug>/<author-slug>/hero or step-NN, with an image extension)" >&2
    return 1
  fi

  local recipe_dir="${stem%/*}"
  local backup_dir="$BACKUP_DIR/$recipe_dir"
  local full_output="$DEST_DIR/$stem.webp"
  mkdir -p "$DEST_DIR/$recipe_dir" "$backup_dir" || return 1

  echo "Processing: $file -> $full_output"
  # ImageMagick strips source metadata and caps recipe-page dimensions without upscaling.
  magick "$file" -strip -resize "${FULL_MAX_DIMENSION}x${FULL_MAX_DIMENSION}>" -quality "$FULL_QUALITY" "$full_output" || return 1
  if [[ "${stem##*/}" == "hero" ]]; then
    # ImageMagick scales and center-crops the original to fill the square listing card.
    magick "$file" -strip -resize "${CARD_DIMENSION}x${CARD_DIMENSION}^" -gravity center -extent "${CARD_DIMENSION}x${CARD_DIMENSION}" -quality "$CARD_QUALITY" "$DEST_DIR/$recipe_dir/card.webp" || return 1
  fi
  # Keep the original in the intake directory unless all its required outputs were written.
  mv "$file" "$backup_dir/"
}

# A fresh checkout need not have an intake directory. Case-insensitive matching accepts camera exports.
if [[ -d "$SOURCE_DIR" ]]; then
  if ! find "$SOURCE_DIR" -type f \( -iname "*.png" -o -iname "*.jpeg" -o -iname "*.jpg" -o -iname "*.webp" -o -iname "*.heic" \) -print0 |
    while IFS= read -r -d '' file; do
      process_image "$file" || exit 1
    done; then
    echo "Image processing failed; unprocessed originals remain in $SOURCE_DIR." >&2
    exit 1
  fi

  # Visit children first so their parents can be removed once empty, but keep the intake root.
  find "$SOURCE_DIR" -depth -mindepth 1 -type d -empty -delete || exit 1
fi

echo "Image processing complete."

# Compile the Go application.
go build -o bin/app src/main.go

# Generate the committed content and docs artifacts without requiring the optional local server.
if ! ./bin/app --build; then
  echo "Site generation failed."
  exit 1
fi

echo "Build successful."

# Ask the user if they want to run the application.
while true; do
    read -p "Do you want to run the application? (y/n): " RUN_APP
    if [[ "$RUN_APP" == "y" || "$RUN_APP" == "Y" ]]; then
      ./bin/app
      break
    elif [[ "$RUN_APP" == "n" || "$RUN_APP" == "N" ]]; then
      echo "Application not run."
      break
    else
      echo "Invalid input. Please enter 'y' or 'n'."
    fi
  done
# End of script

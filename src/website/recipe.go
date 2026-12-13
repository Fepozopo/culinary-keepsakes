package website

import (
	"html"
	"strings"

	"github.com/Fepozopo/culinary-keepsakes/src/nodes"
)

// layoutRecipe arranges the parsed Markdown blocks into a cookbook sheet using the declared
// hero and optional total time. The existing Markdown nodes retain links, lists, and step photos.
func layoutRecipe(document *nodes.ParentNode, metadata map[string]string) *nodes.ParentNode {
	var lead, description, yield, ingredients, directions, notes []nodes.HTMLNode
	var hero *nodes.LeafNode
	remaining := document.Children

	// The title, byline, and declared photo precede the first recipe section.
	for len(remaining) > 0 && !isRecipeSection(remaining[0]) {
		block, rest := remaining[0], remaining[1:]
		remaining = rest
		if parent, ok := block.(*nodes.ParentNode); ok && len(parent.Children) == 1 {
			if leaf, ok := parent.Children[0].(*nodes.LeafNode); ok {
				switch {
				case hero == nil && parent.Tag == "p" && leaf.Tag == "img" && leaf.Props["src"] == "/images/"+metadata["image"]:
					hero = leaf
					continue
				case parent.Tag == "h4" && leaf.Tag == "a" && strings.HasPrefix(leaf.Props["href"], "/authors/"):
					block = recipeElement("p", "recipe-byline", parent.Children...)
				}
			}
		}
		lead = append(lead, block)
	}

	mainRecipe := true
	for len(remaining) > 0 {
		end := 1
		for end < len(remaining) && !isRecipeSection(remaining[end]) {
			end++
		}
		section := remaining[:end]
		remaining = remaining[end:]
		heading := section[0].(*nodes.ParentNode)
		if !mainRecipe {
			notes = append(notes, section...)
			continue
		}
		switch name := recipeSectionName(heading); {
		case name == "description" && description == nil && len(section) > 1:
			description = section[1:]
		case name == "yield" && yield == nil && len(section) > 1:
			yield = section[1:]
		case name == "ingredients" && ingredients == nil:
			promoteRecipeSection(section)
			ingredients = section
		case (name == "instructions" || name == "directions") && directions == nil:
			promoteRecipeSection(section)
			heading.Children = []nodes.HTMLNode{&nodes.LeafNode{Value: "Directions"}}
			directions = section
		default:
			// A separate level-two heading starts supporting material. Don't pull any
			// Ingredients or Directions headings within it into the main recipe.
			mainRecipe = heading.Tag != "h2"
			promoteRecipeSection(section)
			notes = append(notes, section...)
		}
	}

	if len(description) > 0 {
		lead = append(lead, recipeElement("div", "recipe-description", description...))
	}
	var header, facts []nodes.HTMLNode
	if len(lead) > 0 {
		header = append(header, recipeElement("div", "recipe-lead", lead...))
	}
	if len(yield) > 0 {
		facts = append(facts, recipeFact("Yield", yield...))
	}
	if totalTime := metadata["total_time"]; totalTime != "" {
		facts = append(facts, recipeFact("Total time", &nodes.LeafNode{Value: html.EscapeString(totalTime)}))
	}
	if len(facts) > 0 {
		header = append(header, recipeElement("dl", "recipe-facts", facts...))
	}

	var sheet []nodes.HTMLNode
	if len(header) > 0 {
		sheet = append(sheet, recipeElement("header", "recipe-heading", header...))
	}
	if hero != nil {
		sheet = append(sheet, recipeElement("figure", "recipe-hero", hero))
	}
	var columns []nodes.HTMLNode
	if len(ingredients) > 0 {
		columns = append(columns, recipeElement("section", "recipe-ingredients", ingredients...))
	}
	if len(directions) > 0 {
		columns = append(columns, recipeElement("section", "recipe-directions", directions...))
	}
	if len(columns) > 0 {
		sheet = append(sheet, recipeElement("div", "recipe-columns", columns...))
	}
	if len(notes) > 0 {
		sheet = append(sheet, recipeElement("div", "recipe-notes", notes...))
	}
	return recipeElement("article", "recipe-sheet", sheet...)
}

// isRecipeSection reports whether node starts a section rather than a subsection or body block.
func isRecipeSection(node nodes.HTMLNode) bool {
	heading, ok := node.(*nodes.ParentNode)
	return ok && (heading.Tag == "h2" || heading.Tag == "h3")
}

// recipeSectionName returns the normalized text of a plain section heading for layout selection.
func recipeSectionName(heading *nodes.ParentNode) string {
	if len(heading.Children) == 1 {
		if text, ok := heading.Children[0].(*nodes.LeafNode); ok && text.Tag == "" {
			return strings.ToLower(text.Value)
		}
	}
	return ""
}

// promoteRecipeSection places a section and its Markdown subheadings directly below the recipe title.
func promoteRecipeSection(section []nodes.HTMLNode) {
	heading := section[0].(*nodes.ParentNode)
	if heading.Tag == "h3" {
		heading.Tag = "h2"
		for _, node := range section[1:] {
			if subheading, ok := node.(*nodes.ParentNode); ok && subheading.Tag == "h4" {
				subheading.Tag = "h3"
			}
		}
	}
}

// recipeFact pairs a recipe fact's title and content in a description-list group.
func recipeFact(label string, value ...nodes.HTMLNode) *nodes.ParentNode {
	return recipeElement("div", "", &nodes.LeafNode{Tag: "dt", Value: label}, recipeElement("dd", "", value...))
}

// recipeElement builds a recipe wrapper with the given tag, optional CSS class, and children.
func recipeElement(tag, class string, children ...nodes.HTMLNode) *nodes.ParentNode {
	element := &nodes.ParentNode{Tag: tag, Children: children}
	if class != "" {
		element.Props = map[string]string{"class": class}
	}
	return element
}

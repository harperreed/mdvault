// ABOUTME: Markdown content parser that extracts wiki-links ([[target]]) and hash-tags (#tag)
// ABOUTME: from markdown file content using regex-based scanning.
package index

import (
	"regexp"
	"strings"
)

var (
	// wikiLinkRe matches [[target]] style links, capturing the target text.
	wikiLinkRe = regexp.MustCompile(`\[\[([^\]]+)\]\]`)

	// tagRe matches #tag style tags. Tags must start after whitespace or
	// beginning of line, contain word characters, and not be inside a heading.
	tagRe = regexp.MustCompile(`(?:^|\s)#([a-zA-Z][a-zA-Z0-9_-]*)`)
)

// ParseLinks extracts all wiki-link targets from markdown content.
// Returns a slice of link targets (the text between [[ and ]]).
func ParseLinks(content string) []string {
	matches := wikiLinkRe.FindAllStringSubmatch(content, -1)
	seen := make(map[string]bool)
	var links []string

	for _, match := range matches {
		if len(match) > 1 {
			target := strings.TrimSpace(match[1])
			if target != "" && !seen[target] {
				seen[target] = true
				links = append(links, target)
			}
		}
	}

	return links
}

// ParseTags extracts all hash-tags from markdown content.
// Ignores markdown headings (lines starting with #).
// Returns a deduplicated slice of tag names (without the # prefix).
func ParseTags(content string) []string {
	seen := make(map[string]bool)
	var tags []string

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Skip markdown headings
		if strings.HasPrefix(trimmed, "#") && (len(trimmed) < 2 || trimmed[1] == ' ' || trimmed[1] == '#') {
			continue
		}

		matches := tagRe.FindAllStringSubmatch(line, -1)
		for _, match := range matches {
			if len(match) > 1 {
				tag := strings.ToLower(match[1])
				if !seen[tag] {
					seen[tag] = true
					tags = append(tags, tag)
				}
			}
		}
	}

	return tags
}

// ParseTitle extracts the title from markdown content.
// Uses the first H1 heading, or returns empty string if none found.
func ParseTitle(content string) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
		}
	}
	return ""
}

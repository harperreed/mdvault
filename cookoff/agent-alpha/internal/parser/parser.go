// ABOUTME: Markdown parser that extracts wiki-links, tags, and titles from note content.
// ABOUTME: Provides the Parse function used by the index and sync packages.
package parser

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/harper/mdfriend/internal/domain"
)

var (
	// wikiLinkRe matches [[target]] or [[target|display]]
	wikiLinkRe = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]+))?\]\]`)

	// tagRe matches #tag (word characters, not preceded by &)
	// Must be at start of line or preceded by whitespace
	tagRe = regexp.MustCompile(`(?:^|\s)#([a-zA-Z][a-zA-Z0-9_-]*)`)

	// titleRe matches the first H1 heading (# Title)
	titleRe = regexp.MustCompile(`(?m)^#\s+(.+)$`)
)

// Result holds the parsed content of a markdown file.
type Result struct {
	Title    string
	Tags     []string
	Links    []domain.WikiLink
}

// Parse extracts wiki-links, tags, and the title from markdown content.
func Parse(content string) Result {
	result := Result{}
	result.Title = extractTitle(content)
	result.Tags = extractTags(content)
	result.Links = extractLinks(content)
	return result
}

// NoteFromFile creates a domain.Note by parsing the given content and associating it with a path.
func NoteFromFile(path string, content string) *domain.Note {
	parsed := Parse(content)

	title := parsed.Title
	if title == "" {
		// Derive title from filename
		base := filepath.Base(path)
		title = strings.TrimSuffix(base, filepath.Ext(base))
	}

	return &domain.Note{
		Path:          path,
		Title:         title,
		Content:       content,
		Tags:          parsed.Tags,
		OutgoingLinks: parsed.Links,
	}
}

// extractTitle finds the first H1 heading in the content.
func extractTitle(content string) string {
	match := titleRe.FindStringSubmatch(content)
	if len(match) >= 2 {
		return strings.TrimSpace(match[1])
	}
	return ""
}

// extractTags finds all #tag occurrences in the content.
func extractTags(content string) []string {
	matches := tagRe.FindAllStringSubmatch(content, -1)
	seen := make(map[string]bool)
	var tags []string
	for _, match := range matches {
		if len(match) >= 2 {
			tag := match[1]
			if !seen[tag] {
				seen[tag] = true
				tags = append(tags, tag)
			}
		}
	}
	return tags
}

// extractLinks finds all [[wiki-link]] occurrences in the content.
func extractLinks(content string) []domain.WikiLink {
	var links []domain.WikiLink
	lines := strings.Split(content, "\n")

	for lineNum, line := range lines {
		matches := wikiLinkRe.FindAllStringSubmatchIndex(line, -1)
		for _, match := range matches {
			if len(match) >= 4 {
				target := line[match[2]:match[3]]
				var display string
				if match[4] >= 0 && match[5] >= 0 {
					display = line[match[4]:match[5]]
				}

				// Normalize target: add .md extension if not present
				if !strings.HasSuffix(target, ".md") {
					target = target + ".md"
				}

				links = append(links, domain.WikiLink{
					Target:  target,
					Display: display,
					Line:    lineNum + 1,
					Column:  match[0],
				})
			}
		}
	}

	return links
}

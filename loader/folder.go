package loader

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

type FolderSource struct {
	Root string
}

func NewFolderSource(root string) *FolderSource {
	return &FolderSource{Root: root}
}

func (f *FolderSource) Load(_ context.Context) ([]Skill, error) {
	var skills []Skill

	err := filepath.WalkDir(f.Root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		body := string(data)
		skill := Skill{
			ID:   path,
			Body: body,
		}
		parseMetadata(&skill)
		skills = append(skills, skill)
		return nil
	})

	return skills, err
}

// parseMetadata extracts name and description from frontmatter or markdown headings.
func parseMetadata(s *Skill) {
	body := s.Body
	name, description, remaining := extractFrontmatter(body)
	if name != "" {
		s.Name = name
	}
	if description != "" {
		s.Description = description
	}
	if s.Name == "" {
		s.Name, _ = extractFirstHeading(remaining)
	}
	if s.Description == "" {
		s.Description = extractFirstParagraph(remaining)
	}
	if s.Name == "" {
		s.Name = filepath.Base(s.ID)
	}
}

// extractFrontmatter parses YAML-style --- frontmatter and returns name,
// description, and the rest of the body. Both delimiters must appear on their
// own line. Single-line values, quoted values, and block scalars (| and >) are
// supported so multi-line descriptions are not silently truncated.
func extractFrontmatter(body string) (name, description, rest string) {
	if !strings.HasPrefix(body, "---\n") && !strings.HasPrefix(body, "---\r\n") {
		return "", "", body
	}
	openEnd := strings.IndexByte(body, '\n')
	front := body[openEnd+1:]

	idx := indexLineDelimiter(front)
	if idx == -1 {
		// No closing delimiter: not valid frontmatter, treat whole body as content.
		return "", "", body
	}
	// Preserve the byte immediately after the "---" token in rest, matching the
	// original behaviour (rest keeps the newline that follows the delimiter).
	rest = front[idx+3:]
	name, description = parseFrontmatterFields(front[:idx])
	return name, description, rest
}

// indexLineDelimiter returns the byte offset of a "---" delimiter that occupies
// its own line within s, or -1 if none exists.
func indexLineDelimiter(s string) int {
	for i := 0; i+3 <= len(s); i++ {
		if s[i] != '-' || s[i+1] != '-' || s[i+2] != '-' {
			continue
		}
		atLineStart := i == 0 || s[i-1] == '\n'
		after := i + 3
		atLineEnd := after == len(s) || s[after] == '\n' || s[after] == '\r'
		if atLineStart && atLineEnd {
			return i
		}
	}
	return -1
}

// parseFrontmatterFields extracts the name and description from the YAML block
// between the frontmatter delimiters.
func parseFrontmatterFields(front string) (name, description string) {
	lines := strings.Split(front, "\n")
	for i := 0; i < len(lines); i++ {
		key, val, ok := splitKeyValue(strings.TrimSpace(lines[i]))
		if !ok {
			continue
		}
		switch key {
		case "name":
			name = unquoteValue(val)
		case "description":
			if val == "|" || val == ">" || strings.HasPrefix(val, "| ") || strings.HasPrefix(val, "> ") {
				block, consumed := readBlockScalar(lines, i+1)
				description = block
				i += consumed
			} else {
				description = unquoteValue(val)
			}
		}
	}
	return name, description
}

// splitKeyValue splits a single "key: value" line. It only treats the line as a
// field when the key is a bare token, so body-like continuation lines are ignored.
func splitKeyValue(line string) (key, val string, ok bool) {
	c := strings.IndexByte(line, ':')
	if c <= 0 {
		return "", "", false
	}
	key = line[:c]
	if strings.ContainsAny(key, " \t") {
		return "", "", false
	}
	return key, strings.TrimSpace(line[c+1:]), true
}

// readBlockScalar collects the indented continuation lines of a YAML block
// scalar starting at lines[start], joining them with spaces. It returns the
// joined text and the number of lines consumed.
func readBlockScalar(lines []string, start int) (text string, consumed int) {
	var parts []string
	for j := start; j < len(lines); j++ {
		line := lines[j]
		if strings.TrimSpace(line) == "" {
			consumed++
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			break // dedent ends the block (next key or closing delimiter)
		}
		parts = append(parts, strings.TrimSpace(line))
		consumed++
	}
	return strings.Join(parts, " "), consumed
}

// unquoteValue strips a single pair of surrounding single or double quotes.
func unquoteValue(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func extractFirstHeading(body string) (heading, rest string) {
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimLeft(line, "#")
		if len(trimmed) < len(line) { // had at least one #
			return strings.TrimSpace(trimmed), ""
		}
	}
	return "", body
}

func extractFirstParagraph(body string) string {
	var lines []string
	inParagraph := false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "```") || strings.HasPrefix(line, "---") {
			if inParagraph {
				break
			}
			continue
		}
		if line == "" {
			if inParagraph {
				break
			}
			continue
		}
		inParagraph = true
		lines = append(lines, line)
	}
	return strings.Join(lines, " ")
}

package reporter

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/oranmoshai/skills-similarity/scorer"
)

type Format string

const (
	FormatText     Format = "text"
	FormatJSON     Format = "json"
	FormatMarkdown Format = "markdown"
)

type Reporter struct {
	format Format
	out    io.Writer
}

func New(format Format, out io.Writer) *Reporter {
	return &Reporter{format: format, out: out}
}

func (r *Reporter) Report(pairs []scorer.Pair) error {
	switch r.format {
	case FormatJSON:
		return r.reportJSON(pairs)
	case FormatMarkdown:
		return r.reportMarkdown(pairs)
	default:
		return r.reportText(pairs)
	}
}

func (r *Reporter) reportText(pairs []scorer.Pair) error {
	if len(pairs) == 0 {
		fmt.Fprintln(r.out, "No similar skills found above threshold.")
		return nil
	}

	fmt.Fprintf(r.out, "Found %d similar skill pair(s):\n\n", len(pairs))
	for i, p := range pairs {
		fmt.Fprintf(r.out, "%d. [%.2f%%] %s  ↔  %s\n",
			i+1, p.Score*100, p.A.Name, p.B.Name)
		fmt.Fprintf(r.out, "   A: %s\n", truncate(p.A.Description, 120))
		fmt.Fprintf(r.out, "   B: %s\n", truncate(p.B.Description, 120))
		fmt.Fprintf(r.out, "   IDs: %s  |  %s\n\n", p.A.ID, p.B.ID)
	}
	return nil
}

func (r *Reporter) reportJSON(pairs []scorer.Pair) error {
	type jsonPair struct {
		ScorePercent float64 `json:"score_percent"`
		A            struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"a"`
		B struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"b"`
	}

	// Use make so nil input encodes as [] not null
	out := make([]jsonPair, len(pairs))
	for i, p := range pairs {
		out[i].ScorePercent = p.Score * 100
		out[i].A.ID = p.A.ID
		out[i].A.Name = p.A.Name
		out[i].A.Description = p.A.Description
		out[i].B.ID = p.B.ID
		out[i].B.Name = p.B.Name
		out[i].B.Description = p.B.Description
	}

	enc := json.NewEncoder(r.out)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func (r *Reporter) reportMarkdown(pairs []scorer.Pair) error {
	if len(pairs) == 0 {
		fmt.Fprintln(r.out, "_No similar skills found above threshold._")
		return nil
	}

	fmt.Fprintln(r.out, "# Similar Skills Report")
	fmt.Fprintln(r.out)
	fmt.Fprintln(r.out, "| Score | Skill A | Skill B |")
	fmt.Fprintln(r.out, "|-------|---------|---------|")
	for _, p := range pairs {
		fmt.Fprintf(r.out, "| %.1f%% | **%s**<br>%s | **%s**<br>%s |\n",
			p.Score*100,
			p.A.Name, truncate(p.A.Description, 80),
			p.B.Name, truncate(p.B.Description, 80),
		)
	}

	fmt.Fprintln(r.out)
	for i, p := range pairs {
		fmt.Fprintf(r.out, "## Pair %d — %.1f%%\n\n", i+1, p.Score*100)
		fmt.Fprintf(r.out, "**%s** (`%s`)\n> %s\n\n", p.A.Name, p.A.ID, p.A.Description)
		fmt.Fprintf(r.out, "**%s** (`%s`)\n> %s\n\n", p.B.Name, p.B.ID, p.B.Description)
	}
	return nil
}

// truncate shortens s to at most n runes, appending an ellipsis. It operates on
// runes (not bytes) so multi-byte UTF-8 descriptions are never cut mid-character.
func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 3 {
		return string(r[:n])
	}
	return string(r[:n-3]) + "..."
}

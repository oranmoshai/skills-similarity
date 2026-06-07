package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/oranmoshai/skills-similarity/loader"
	"github.com/oranmoshai/skills-similarity/reporter"
	"github.com/oranmoshai/skills-similarity/scorer"
	"github.com/oranmoshai/skills-similarity/similarity"
)

func main() {
	var (
		folder    = flag.String("folder", "", "Root folder to scan recursively for .md skill files")
		urls      = flag.String("urls", "", "Comma-separated list of URLs to fetch skill markdown from")
		threshold = flag.Float64("threshold", 0.7, "Similarity threshold [0.0–1.0] (default 0.7)")
		format    = flag.String("format", "text", "Output format: text | json | markdown")
		top       = flag.Int("top", 0, "Show only top N pairs (0 = all above threshold)")
	)
	flag.Parse()

	if err := run(*folder, *urls, *threshold, *format, *top); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(folder, urls string, threshold float64, format string, top int) error {
	if folder == "" && urls == "" {
		flag.Usage()
		return fmt.Errorf("provide --folder or --urls")
	}
	if threshold < 0 || threshold > 1 {
		return fmt.Errorf("--threshold must be in [0.0, 1.0], got %v", threshold)
	}
	if !validFormat(format) {
		return fmt.Errorf("--format must be one of text|json|markdown, got %q", format)
	}

	source, err := buildSource(folder, urls)
	if err != nil {
		return err
	}

	skills, loadErr := source.Load(context.Background())
	// A partial failure (e.g. one unreachable URL) is non-fatal as long as enough
	// skills loaded to compare; surface it as a warning instead.
	if loadErr != nil {
		if len(skills) < 2 {
			return fmt.Errorf("loading skills: %w", loadErr)
		}
		fmt.Fprintf(os.Stderr, "warning: some sources failed to load: %v\n", loadErr)
	}

	if len(skills) < 2 {
		return fmt.Errorf("need at least 2 skills to compare, found %d", len(skills))
	}

	fmt.Fprintf(os.Stderr, "Loaded %d skills. Building TF-IDF corpus...\n", len(skills))

	// Build TF-IDF over the full corpus so IDF values are meaningful. The comparer
	// owns normalisation, so raw descriptions are passed through.
	corpus := make([]string, len(skills))
	for i, s := range skills {
		corpus[i] = s.Description
	}
	comparer := similarity.NewTFIDF(corpus)

	pairs := scorer.New(comparer, threshold).Score(skills)
	if top > 0 && len(pairs) > top {
		pairs = pairs[:top]
	}

	return reporter.New(reporter.Format(format), os.Stdout).Report(pairs)
}

func buildSource(folder, urls string) (loader.SkillSource, error) {
	switch {
	case folder != "":
		return loader.NewFolderSource(folder), nil
	case urls != "":
		list := strings.Split(urls, ",")
		for i, u := range list {
			list[i] = strings.TrimSpace(u)
		}
		return loader.NewURLSource(list), nil
	default:
		return nil, fmt.Errorf("no source configured")
	}
}

func validFormat(f string) bool {
	switch reporter.Format(f) {
	case reporter.FormatText, reporter.FormatJSON, reporter.FormatMarkdown:
		return true
	default:
		return false
	}
}

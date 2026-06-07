package main

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/oranmoshai/skills-similarity/loader"
	"github.com/oranmoshai/skills-similarity/reporter"
	"github.com/oranmoshai/skills-similarity/scorer"
	"github.com/oranmoshai/skills-similarity/similarity"
)

// Integration tests exercise the full pipeline against real files in testdata/skills/.

const testdataDir = "testdata/skills"

func TestIntegration_FolderSource(t *testing.T) {
	ctx := context.Background()

	src := loader.NewFolderSource(testdataDir)
	skills, err := src.Load(ctx)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(skills) < 2 {
		t.Fatalf("expected ≥2 skills, got %d", len(skills))
	}

	t.Logf("Loaded %d skills:", len(skills))
	for _, s := range skills {
		t.Logf("  %-25s desc: %s", s.Name, truncateStr(s.Description, 60))
	}

	corpus := make([]string, len(skills))
	for i, s := range skills {
		corpus[i] = s.Description
	}
	comparer := similarity.NewTFIDF(corpus)

	t.Logf("\nAll-pairs similarity scores (>0.05):")
	for i := 0; i < len(skills); i++ {
		for j := i + 1; j < len(skills); j++ {
			a, b := skills[i], skills[j]
			if score := comparer.Compare(a.Description, b.Description); score > 0.05 {
				t.Logf("  [%.3f] %s ↔ %s", score, a.Name, b.Name)
			}
		}
	}

	// 0.4 is appropriate for a small corpus of short descriptions
	sc := scorer.New(comparer, 0.4)
	pairs := sc.Score(skills)

	t.Logf("\nSimilar pairs (threshold 0.40): %d found", len(pairs))
	rep := reporter.New(reporter.FormatText, testWriter{t})
	if err := rep.Report(pairs); err != nil {
		t.Fatalf("Report: %v", err)
	}

	if len(pairs) == 0 {
		t.Error("expected at least one similar pair above threshold 0.40")
	}

	// code-review and simplify share heavy description overlap by design
	found := false
	for _, p := range pairs {
		if (p.A.Name == "code-review" && p.B.Name == "simplify") ||
			(p.A.Name == "simplify" && p.B.Name == "code-review") {
			found = true
			t.Logf("code-review ↔ simplify score: %.3f", p.Score)
		}
	}
	if !found {
		t.Error("expected code-review ↔ simplify to be detected as similar (threshold 0.40)")
	}
}

func TestIntegration_SkillMetadataParsed(t *testing.T) {
	ctx := context.Background()
	src := loader.NewFolderSource(testdataDir)
	skills, err := src.Load(ctx)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, s := range skills {
		if s.Name == "" {
			t.Errorf("skill %s: empty name", s.ID)
		}
		if s.Description == "" {
			t.Errorf("skill %s: empty description", s.ID)
		}
	}
}

func TestIntegration_OutputFormats(t *testing.T) {
	ctx := context.Background()
	src := loader.NewFolderSource(testdataDir)
	skills, _ := src.Load(ctx)

	corpus := make([]string, len(skills))
	for i, s := range skills {
		corpus[i] = s.Description
	}
	comparer := similarity.NewTFIDF(corpus)
	pairs := scorer.New(comparer, 0.4).Score(skills)

	for _, f := range []reporter.Format{reporter.FormatText, reporter.FormatJSON, reporter.FormatMarkdown} {
		rep := reporter.New(f, os.Stdout)
		if err := rep.Report(pairs); err != nil {
			t.Errorf("format %s: %v", f, err)
		}
	}
}

type testWriter struct{ t *testing.T }

func (tw testWriter) Write(p []byte) (int, error) {
	tw.t.Log(string(p))
	return len(p), nil
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return fmt.Sprintf("%s...", s[:n])
}

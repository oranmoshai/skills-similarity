package reporter_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/oranmoshai/skills-similarity/loader"
	"github.com/oranmoshai/skills-similarity/reporter"
	"github.com/oranmoshai/skills-similarity/scorer"
)

func makePair(nameA, descA, nameB, descB string, score float64) scorer.Pair {
	return scorer.Pair{
		A:     loader.Skill{ID: nameA + ".md", Name: nameA, Description: descA},
		B:     loader.Skill{ID: nameB + ".md", Name: nameB, Description: descB},
		Score: score,
	}
}

var samplePairs = []scorer.Pair{
	makePair("code-review", "Review code for bugs.", "simplify", "Review code for cleanup.", 0.85),
	makePair("schedule", "Run agents on a cron.", "loop", "Run tasks on an interval.", 0.72),
}

// ---- Text format ----

func TestReporterText_ContainsNames(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatText, &buf)
	if err := rep.Report(samplePairs); err != nil {
		t.Fatalf("Report: %v", err)
	}
	out := buf.String()

	for _, name := range []string{"code-review", "simplify", "schedule", "loop"} {
		if !strings.Contains(out, name) {
			t.Errorf("text output missing skill name %q", name)
		}
	}
}

func TestReporterText_ContainsScorePercent(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatText, &buf)
	_ = rep.Report(samplePairs)
	out := buf.String()

	// Score 0.85 should appear as 85.00% or 85%
	if !strings.Contains(out, "85.") {
		t.Errorf("text output missing score percentage; output:\n%s", out)
	}
}

func TestReporterText_EmptyPairs(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatText, &buf)
	_ = rep.Report(nil)
	out := buf.String()

	if !strings.Contains(out, "No similar skills") {
		t.Errorf("expected no-results message, got: %s", out)
	}
}

func TestReporterText_ShowsCount(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatText, &buf)
	_ = rep.Report(samplePairs)
	out := buf.String()

	if !strings.Contains(out, "2") {
		t.Errorf("expected pair count in output, got:\n%s", out)
	}
}

// ---- JSON format ----

func TestReporterJSON_ValidJSON(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatJSON, &buf)
	if err := rep.Report(samplePairs); err != nil {
		t.Fatalf("Report: %v", err)
	}

	var out []any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON output: %v\noutput: %s", err, buf.String())
	}
}

func TestReporterJSON_CorrectLength(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatJSON, &buf)
	_ = rep.Report(samplePairs)

	var out []any
	_ = json.Unmarshal(buf.Bytes(), &out)
	if len(out) != len(samplePairs) {
		t.Errorf("JSON length: got %d, want %d", len(out), len(samplePairs))
	}
}

func TestReporterJSON_ContainsFields(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatJSON, &buf)
	_ = rep.Report(samplePairs)

	out := buf.String()
	for _, field := range []string{"score_percent", "name", "description", "id"} {
		if !strings.Contains(out, field) {
			t.Errorf("JSON output missing field %q", field)
		}
	}
}

func TestReporterJSON_EmptyPairs(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatJSON, &buf)
	_ = rep.Report(nil)

	var out []any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON for empty pairs: %v", err)
	}
	if len(out) != 0 {
		t.Errorf("expected empty JSON array, got length %d", len(out))
	}
}

// ---- Markdown format ----

func TestReporterMarkdown_ContainsTable(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatMarkdown, &buf)
	_ = rep.Report(samplePairs)
	out := buf.String()

	if !strings.Contains(out, "|") {
		t.Error("markdown output missing table (no pipe characters)")
	}
	if !strings.Contains(out, "##") {
		t.Error("markdown output missing section headings")
	}
}

func TestReporterMarkdown_ContainsNames(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatMarkdown, &buf)
	_ = rep.Report(samplePairs)
	out := buf.String()

	for _, name := range []string{"code-review", "simplify", "schedule", "loop"} {
		if !strings.Contains(out, name) {
			t.Errorf("markdown output missing skill name %q", name)
		}
	}
}

func TestReporterMarkdown_EmptyPairs(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.FormatMarkdown, &buf)
	_ = rep.Report(nil)
	out := buf.String()

	if !strings.Contains(out, "No similar") {
		t.Errorf("expected no-results message in markdown, got: %s", out)
	}
}

// ---- Unknown format falls back to text ----

func TestReporter_UnknownFormatFallsBackToText(t *testing.T) {
	var buf bytes.Buffer
	rep := reporter.New(reporter.Format("unknown"), &buf)
	_ = rep.Report(samplePairs)
	out := buf.String()

	if !strings.Contains(out, "code-review") {
		t.Errorf("unknown format should fall back to text, got: %s", out)
	}
}

package loader

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---- extractFrontmatter ----

func TestExtractFrontmatter_WithNameAndDescription(t *testing.T) {
	body := "---\nname: my-skill\ndescription: Does something useful.\n---\nBody text here."
	name, desc, rest := extractFrontmatter(body)

	if name != "my-skill" {
		t.Errorf("name: got %q, want %q", name, "my-skill")
	}
	if desc != "Does something useful." {
		t.Errorf("description: got %q, want %q", desc, "Does something useful.")
	}
	if rest != "\nBody text here." {
		t.Errorf("rest: got %q", rest)
	}
}

func TestExtractFrontmatter_NoFrontmatter(t *testing.T) {
	body := "# Heading\nSome paragraph."
	name, desc, rest := extractFrontmatter(body)

	if name != "" || desc != "" {
		t.Errorf("expected empty name/desc, got %q / %q", name, desc)
	}
	if rest != body {
		t.Errorf("rest should equal full body when no frontmatter")
	}
}

func TestExtractFrontmatter_UnclosedFrontmatter(t *testing.T) {
	body := "---\nname: broken\nno closing delimiter"
	name, _, rest := extractFrontmatter(body)

	if name != "" {
		t.Errorf("expected empty name for unclosed frontmatter, got %q", name)
	}
	if rest != body {
		t.Errorf("rest should equal full body for unclosed frontmatter")
	}
}

func TestExtractFrontmatter_ExtraFields(t *testing.T) {
	body := "---\nname: skill\nauthor: alice\ndescription: Brief.\ntrigger: when X\n---\n"
	name, desc, _ := extractFrontmatter(body)

	if name != "skill" {
		t.Errorf("name: got %q", name)
	}
	if desc != "Brief." {
		t.Errorf("description: got %q", desc)
	}
}

func TestExtractFrontmatter_StripsQuotes(t *testing.T) {
	body := "---\nname: \"my-skill\"\ndescription: 'A quoted description.'\n---\nBody."
	name, desc, _ := extractFrontmatter(body)

	if name != "my-skill" {
		t.Errorf("name: got %q, want %q", name, "my-skill")
	}
	if desc != "A quoted description." {
		t.Errorf("description: got %q, want %q", desc, "A quoted description.")
	}
}

func TestExtractFrontmatter_BlockScalarDescription(t *testing.T) {
	// Folded block scalar spanning multiple lines — the common shape for long
	// Claude skill descriptions. The previous parser captured only the first line.
	body := "---\nname: deep-research\ndescription: >\n  Fan-out web searches and verify claims.\n  Use when the user wants a cited report.\nmodel: opus\n---\nBody text."
	name, desc, rest := extractFrontmatter(body)

	if name != "deep-research" {
		t.Errorf("name: got %q", name)
	}
	want := "Fan-out web searches and verify claims. Use when the user wants a cited report."
	if desc != want {
		t.Errorf("description:\n  got  %q\n  want %q", desc, want)
	}
	if !strings.Contains(rest, "Body text.") {
		t.Errorf("rest should contain body, got %q", rest)
	}
}

func TestExtractFrontmatter_IgnoresInlineDashes(t *testing.T) {
	// A "---" that is not on its own line must not be treated as the closing
	// delimiter, and a horizontal rule in the body must not start frontmatter.
	body := "intro\n\n---\n\na horizontal rule, not frontmatter"
	name, desc, rest := extractFrontmatter(body)

	if name != "" || desc != "" {
		t.Errorf("expected no frontmatter, got name=%q desc=%q", name, desc)
	}
	if rest != body {
		t.Errorf("rest should equal full body when there is no leading frontmatter")
	}
}

// ---- extractFirstHeading ----

func TestExtractFirstHeading_H1(t *testing.T) {
	heading, _ := extractFirstHeading("# My Skill\nSome body.")
	if heading != "My Skill" {
		t.Errorf("got %q, want %q", heading, "My Skill")
	}
}

func TestExtractFirstHeading_H3(t *testing.T) {
	heading, _ := extractFirstHeading("### Deep Heading\nSome body.")
	if heading != "Deep Heading" {
		t.Errorf("got %q, want %q", heading, "Deep Heading")
	}
}

func TestExtractFirstHeading_NoHeading(t *testing.T) {
	heading, _ := extractFirstHeading("Just a paragraph, no heading.")
	if heading != "" {
		t.Errorf("expected empty heading, got %q", heading)
	}
}

// ---- extractFirstParagraph ----

func TestExtractFirstParagraph_Basic(t *testing.T) {
	body := "\nFirst paragraph text.\nStill first paragraph.\n\nSecond paragraph."
	got := extractFirstParagraph(body)
	want := "First paragraph text. Still first paragraph."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestExtractFirstParagraph_StopsAtHeading(t *testing.T) {
	body := "Intro sentence.\n# Heading\nBody after heading."
	got := extractFirstParagraph(body)
	if got != "Intro sentence." {
		t.Errorf("got %q, want %q", got, "Intro sentence.")
	}
}

func TestExtractFirstParagraph_SkipsLeadingBlankLines(t *testing.T) {
	body := "\n\nActual paragraph."
	got := extractFirstParagraph(body)
	if got != "Actual paragraph." {
		t.Errorf("got %q, want %q", got, "Actual paragraph.")
	}
}

// ---- FolderSource ----

func writeTempSkill(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
	return path
}

func TestFolderSource_LoadsFrontmatterSkills(t *testing.T) {
	dir := t.TempDir()
	writeTempSkill(t, dir, "search.md", "---\nname: web-search\ndescription: Search the web.\n---\nBody.")
	writeTempSkill(t, dir, "review.md", "---\nname: code-review\ndescription: Review code.\n---\nBody.")

	skills, err := NewFolderSource(dir).Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(skills) != 2 {
		t.Fatalf("expected 2 skills, got %d", len(skills))
	}
	for _, s := range skills {
		if s.Name == "" {
			t.Errorf("skill %s has empty name", s.ID)
		}
		if s.Description == "" {
			t.Errorf("skill %s has empty description", s.ID)
		}
	}
}

func TestFolderSource_FallsBackToHeading(t *testing.T) {
	dir := t.TempDir()
	writeTempSkill(t, dir, "skill.md", "# My Skill\n\nThis is the description paragraph.")

	skills, err := NewFolderSource(dir).Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(skills) != 1 {
		t.Fatalf("expected 1 skill, got %d", len(skills))
	}
	if skills[0].Name != "My Skill" {
		t.Errorf("name: got %q, want %q", skills[0].Name, "My Skill")
	}
	if skills[0].Description != "This is the description paragraph." {
		t.Errorf("description: got %q", skills[0].Description)
	}
}

func TestFolderSource_FallsBackToFilename(t *testing.T) {
	dir := t.TempDir()
	writeTempSkill(t, dir, "my-tool.md", "just some text with no heading or frontmatter")

	skills, err := NewFolderSource(dir).Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if skills[0].Name != "my-tool.md" {
		t.Errorf("expected filename fallback, got %q", skills[0].Name)
	}
}

func TestFolderSource_IgnoresNonMdFiles(t *testing.T) {
	dir := t.TempDir()
	writeTempSkill(t, dir, "skill.md", "# Skill\nDescription.")
	writeTempSkill(t, dir, "notes.txt", "ignore me")
	writeTempSkill(t, dir, "data.json", `{"key":"value"}`)

	skills, err := NewFolderSource(dir).Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(skills) != 1 {
		t.Errorf("expected 1 skill (only .md), got %d", len(skills))
	}
}

func TestFolderSource_RecursiveWalk(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub", "deep")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTempSkill(t, root, "a.md", "# A\nDescription A.")
	writeTempSkill(t, sub, "b.md", "# B\nDescription B.")

	skills, err := NewFolderSource(root).Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(skills) != 2 {
		t.Errorf("expected 2 skills from recursive walk, got %d", len(skills))
	}
}

func TestFolderSource_NonExistentDir(t *testing.T) {
	_, err := NewFolderSource("/tmp/does-not-exist-xyz-123").Load(context.Background())
	if err == nil {
		t.Error("expected error for non-existent directory, got nil")
	}
}

func TestFolderSource_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	skills, err := NewFolderSource(dir).Load(context.Background())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(skills) != 0 {
		t.Errorf("expected 0 skills from empty dir, got %d", len(skills))
	}
}

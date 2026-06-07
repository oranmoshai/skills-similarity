package extractor

import (
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "strips heading markers",
			input: "## My Heading\nsome text",
			want:  "my heading some text",
		},
		{
			name:  "strips code block",
			input: "text before\n```go\nfunc main() {}\n```\ntext after",
			want:  "text before text after",
		},
		{
			name:  "strips inline code",
			input: "run `go test ./...` to test",
			want:  "run to test",
		},
		{
			name:  "preserves link text, drops URL",
			input: "see [the docs](https://example.com) for details",
			want:  "see the docs for details",
		},
		{
			name:  "strips images entirely",
			input: "before ![alt text](img.png) after",
			want:  "before after",
		},
		{
			name:  "strips HTML tags",
			input: "hello <b>world</b> foo",
			want:  "hello world foo",
		},
		{
			name:  "lowercases all text",
			input: "Hello WORLD",
			want:  "hello world",
		},
		{
			name:  "collapses whitespace",
			input: "a   b\t\tc\n\nd",
			want:  "a b c d",
		},
		{
			name:  "strips punctuation",
			input: "bugs, issues, and errors!",
			want:  "bugs issues and errors",
		},
		{
			name:  "empty input",
			input: "",
			want:  "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Normalize(tc.input)
			if got != tc.want {
				t.Errorf("Normalize(%q)\n  got  %q\n  want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestNormalize_Idempotent(t *testing.T) {
	input := "## Heading\nsome `code` and [link](url) text"
	once := Normalize(input)
	twice := Normalize(once)
	if once != twice {
		t.Errorf("Normalize is not idempotent:\n  first:  %q\n  second: %q", once, twice)
	}
}

func TestTokenize(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "filters stop words",
			input: "review the code and find bugs",
			want:  []string{"review", "code", "find", "bugs"},
		},
		{
			name:  "filters single-char tokens",
			input: "a b code",
			want:  []string{"code"},
		},
		{
			name:  "empty input",
			input: "",
			want:  nil,
		},
		{
			name:  "all stop words",
			input: "a an the and or",
			want:  nil,
		},
		{
			name:  "preserves meaningful words",
			input: "schedule recurring tasks agents cron",
			want:  []string{"schedule", "recurring", "tasks", "agents", "cron"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Tokenize(tc.input)
			if len(got) != len(tc.want) {
				t.Fatalf("Tokenize(%q) = %v, want %v", tc.input, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("token[%d]: got %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

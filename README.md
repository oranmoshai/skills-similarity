# skills-similarity

[![CI](https://github.com/oranmoshai/skills-similarity/actions/workflows/ci.yml/badge.svg)](https://github.com/oranmoshai/skills-similarity/actions/workflows/ci.yml)

A CLI tool that detects skill files with descriptions similar that an LLM might pick the wrong one.

When multiple skills share overlapping keywords or purpose, the LLM choosing between them can misbehave. `skills-similarity` scans a folder (or a list of URLs) for markdown skill files, compares every pair using **TF-IDF cosine similarity**, and reports which pairs are too close.

## Install

Requires Go 1.21+.

```bash
go install github.com/oranmoshai/skills-similarity@latest
```

Or build from source:

```bash
git clone https://github.com/oranmoshai/skills-similarity.git
cd skills-similarity
go build -o skills-similarity .
```

## Usage

### Scan a local folder

```bash
skills-similarity --folder ~/.skills/
```

### Scan remote URLs

```bash
skills-similarity --urls https://example.com/skills/search.md,https://example.com/skills/research.md
```

### Full flag reference

| Flag | Default | Description |
|------|---------|-------------|
| `--folder` | — | Root directory to scan recursively for `.md` files |
| `--urls` | — | Comma-separated list of skill URLs to fetch |
| `--threshold` | `0.7` | Similarity cutoff `[0.0–1.0]`. Pairs at or above this score are reported |
| `--format` | `text` | Output format: `text`, `json`, or `markdown` |
| `--top` | `0` | Show only the top N pairs (0 = all above threshold) |

### Example output

```
Loaded 9 skills. Building TF-IDF corpus...

Found 2 similar skill pair(s):

1. [49.25%] code-review  ↔  simplify
   A: Review the current diff for correctness bugs and reuse/simplification/efficiency cleanups.
   B: Review the changed code for reuse, simplification, efficiency, and altitude cleanups, then apply the fixes.
   IDs: skills/code-review.md  |  skills/simplify.md

2. [45.52%] schedule-tasks  ↔  schedule
   A: Schedule, run, and manage recurring tasks and agents on a cron schedule or repeating interval.
   B: Create, update, list, or run scheduled remote agents that execute on a cron schedule.
   IDs: skills/schedule-tasks.md  |  skills/schedule.md
```

### JSON output

```bash
skills-similarity --folder ./skills --threshold 0.4 --format json
```

### Markdown output (for reports / PRs / LLM)

```bash
skills-similarity --folder ./skills --threshold 0.4 --format markdown > similarity-report.md
```

## How it works

1. **Load** — each `.md` file is parsed for a `name` and `description`. The tool checks YAML frontmatter first (single-line, quoted, and multi-line block-scalar descriptions are all supported), then falls back to the first heading and first paragraph.

2. **Compare descriptions only** — similarity is computed over the `description` field, *not* the body. This mirrors how an LLM actually chooses a skill: at selection time it sees the name and description, not the full body. The body is still loaded and kept as metadata, but it does not influence the score.

3. **Extract** — markdown formatting (code blocks, links, headings, HTML) is stripped and the text is normalised to lowercase tokens with stop words removed.

4. **TF-IDF** — term frequency–inverse document frequency vectors are built from the full corpus so that words common across all skills (like "when") are down-weighted and rare distinguishing words are up-weighted.

5. **Cosine similarity** — every pair of skills is scored. Pairs at or above `--threshold` are sorted descending and reported.

## Skill file format

Both YAML frontmatter and plain markdown are supported.

**With frontmatter (preferred):**

```markdown
---
name: my-skill
description: One-line description the LLM reads to choose this skill.
---

Full body of the skill...
```

**Without frontmatter:**

```markdown
# My Skill

First paragraph becomes the description.
```

## Extending

`SkillSource` is an interface — you can plug in any source of skill documents:

```go
type SkillSource interface {
    Load(ctx context.Context) ([]loader.Skill, error)
}
```

Built-in implementations:
- `loader.NewFolderSource(root string)` — recursive directory scan
- `loader.NewURLSource(urls []string)` — concurrent HTTP fetch

## Threshold guidance

| Corpus size | Recommended threshold |
|-------------|----------------------|
| < 20 skills (short descriptions) | 0.35 – 0.45 |
| 20–100 skills | 0.50 – 0.65 |
| 100+ skills | 0.65 – 0.80 |

TF-IDF is a lexical measure — it detects shared words, not shared meaning. Two skills that do the same thing in different words will score lower than they "should". For semantic similarity, swap in an embedding-based comparer: implement the `similarity.Comparer` interface (and optionally `similarity.VectorComparer` for cached all-pairs scoring) and pass it to `scorer.New`.

## Development

```bash
# Run all tests
go test ./...

# Run only integration tests
go test -v -run TestIntegration ./...

# Run with race detector
go test -race ./...
```

## License

MIT — see [LICENSE](LICENSE).

package loader

import "context"

type Skill struct {
	ID          string // unique identifier (file path, URL, etc.)
	Name        string
	Description string
	// Body is the full markdown content. Similarity scoring intentionally uses
	// only Description — that mirrors what an LLM sees when choosing a skill —
	// but the body is retained as metadata for callers and future comparers.
	Body string
}

type SkillSource interface {
	Load(ctx context.Context) ([]Skill, error)
}

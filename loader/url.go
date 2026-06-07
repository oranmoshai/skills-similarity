package loader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// userAgent identifies the tool to servers that reject default Go clients.
const userAgent = "skill-analyzer/1.0"

type URLSource struct {
	URLs   []string
	Client *http.Client
}

func NewURLSource(urls []string) *URLSource {
	return &URLSource{
		URLs:   urls,
		Client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Load fetches every URL concurrently. A failure on one URL does not discard the
// others: the successful skills are returned alongside an aggregated error
// describing the failures, so the caller can decide whether enough loaded.
func (u *URLSource) Load(ctx context.Context) ([]Skill, error) {
	type result struct {
		skill Skill
		err   error
	}

	results := make([]result, len(u.URLs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10) // max 10 concurrent fetches

	for i, url := range u.URLs {
		wg.Add(1)
		go func(i int, url string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			skill, err := u.fetch(ctx, url)
			results[i] = result{skill: skill, err: err}
		}(i, url)
	}
	wg.Wait()

	var (
		skills []Skill
		errs   []error
	)
	for _, r := range results {
		if r.err != nil {
			errs = append(errs, r.err)
			continue
		}
		skills = append(skills, r.skill)
	}
	return skills, errors.Join(errs...)
}

func (u *URLSource) fetch(ctx context.Context, url string) (Skill, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Skill{}, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := u.Client.Do(req)
	if err != nil {
		return Skill{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Skill{}, fmt.Errorf("fetching %s: status %d", url, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Skill{}, fmt.Errorf("reading %s: %w", url, err)
	}

	skill := Skill{
		ID:   url,
		Body: string(data),
	}
	parseMetadata(&skill)
	return skill, nil
}

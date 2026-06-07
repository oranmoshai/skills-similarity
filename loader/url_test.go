package loader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestURLSource_PartialFailureKeepsSuccesses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing.md" {
			http.Error(w, "nope", http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte("---\nname: ok\ndescription: A working skill.\n---\nBody."))
	}))
	defer srv.Close()

	src := NewURLSource([]string{
		srv.URL + "/good.md",
		srv.URL + "/missing.md",
		srv.URL + "/also-good.md",
	})

	skills, err := src.Load(context.Background())
	if err == nil {
		t.Fatal("expected an aggregated error for the 404, got nil")
	}
	if len(skills) != 2 {
		t.Fatalf("expected 2 successful skills despite one failure, got %d", len(skills))
	}
	for _, s := range skills {
		if s.Name != "ok" || s.Description != "A working skill." {
			t.Errorf("unexpected skill parsed: %+v", s)
		}
	}
}

func TestURLSource_SendsUserAgent(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte("---\nname: x\ndescription: y.\n---\n"))
	}))
	defer srv.Close()

	if _, err := NewURLSource([]string{srv.URL}).Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if gotUA == "" || gotUA == "Go-http-client/1.1" {
		t.Errorf("expected a custom User-Agent, got %q", gotUA)
	}
}

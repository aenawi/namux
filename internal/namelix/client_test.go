package namelix

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aenawi/namux/internal/domain"
)

func TestClientGenerateSuccess(t *testing.T) {
	var gotBody domain.GenerateRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/generate" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			t.Errorf("method=%s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("content-type=%s", ct)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(domain.GenerateResponse{
			Logos: []domain.Logo{
				{BusinessName: "Testly", HasDomain: true, Domains: "com"},
			},
			NewBans: []any{},
		})
	}))
	t.Cleanup(srv.Close)

	c := New(
		WithBaseURL(srv.URL),
		WithHTTPClient(srv.Client()),
		WithRetries(0, time.Millisecond),
	)
	resp, err := c.Generate(context.Background(), domain.GenerateRequest{
		Keywords: "testing tools",
		Style:    "brandable",
		Random:   "low",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Logos) != 1 || resp.Logos[0].BusinessName != "Testly" {
		t.Fatalf("resp=%+v", resp)
	}
	if gotBody.Keywords != "testing tools" {
		t.Errorf("keywords=%q", gotBody.Keywords)
	}
	if gotBody.Seed == 0 {
		t.Error("expected auto seed")
	}
}

func TestClientRetriesEmptyThenSuccess(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			_ = json.NewEncoder(w).Encode(domain.GenerateResponse{Logos: []domain.Logo{}, NewBans: []any{}})
			return
		}
		_ = json.NewEncoder(w).Encode(domain.GenerateResponse{
			Logos: []domain.Logo{{BusinessName: "OkName", HasDomain: false}},
		})
	}))
	t.Cleanup(srv.Close)

	c := New(
		WithBaseURL(srv.URL),
		WithHTTPClient(srv.Client()),
		WithRetries(5, time.Millisecond),
	)
	resp, err := c.Generate(context.Background(), domain.GenerateRequest{Keywords: "ok"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Logos[0].BusinessName != "OkName" {
		t.Fatal(resp.Logos)
	}
	if calls != 3 {
		t.Fatalf("calls=%d", calls)
	}
}

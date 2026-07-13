package service

import (
	"context"
	"testing"

	"github.com/aenawi/namux/internal/domain"
)

type fakeGen struct {
	resp  *domain.GenerateResponse
	err   error
	calls int
}

func (f *fakeGen) Generate(ctx context.Context, req domain.GenerateRequest) (*domain.GenerateResponse, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.resp, nil
}

func TestGenerateFilters(t *testing.T) {
	fake := &fakeGen{resp: &domain.GenerateResponse{
		Logos: []domain.Logo{
			{BusinessName: "Alpha", HasDomain: true, Domains: "com, io"},
			{BusinessName: "Alpha", HasDomain: true, Domains: "com"}, // dup
			{BusinessName: "Beta", HasDomain: false, Domains: ""},
			{BusinessName: "Gamma", HasDomain: true, Domains: "ai"},
			{BusinessName: "DeltaFit", HasDomain: true, Domains: "com"},
		},
	}}
	g := NewGenerator(fake)

	set, err := g.Generate(context.Background(), GenerateOptions{
		Request: domain.GenerateRequest{Keywords: "test"},
		Filter: domain.FilterOptions{
			AvailableOnly: true,
			TLDs:          []string{"com"},
			Unique:        true,
			Exclude:       []string{"fit"},
			Limit:         10,
		},
		Pages: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if set.Count != 1 {
		t.Fatalf("count=%d results=%+v", set.Count, set.Results)
	}
	if set.Results[0].Name != "Alpha" {
		t.Fatalf("got %q", set.Results[0].Name)
	}
	if len(set.Results[0].AvailableTLDs) != 1 || set.Results[0].AvailableTLDs[0] != "com" {
		t.Fatalf("tlds=%v", set.Results[0].AvailableTLDs)
	}
}

func TestGenerateRequiresKeywords(t *testing.T) {
	g := NewGenerator(&fakeGen{resp: &domain.GenerateResponse{}})
	_, err := g.Generate(context.Background(), GenerateOptions{
		Request: domain.GenerateRequest{},
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

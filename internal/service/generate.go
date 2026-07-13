// Package service contains application use-cases (hexagonal application layer).
package service

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"unicode/utf8"

	"github.com/aenawi/namux/internal/domain"
)

// Generator orchestrates name generation, multi-page fetch, and filtering.
type Generator struct {
	port domain.NameGenerator
}

// NewGenerator wires a NameGenerator port into the use-case service.
func NewGenerator(port domain.NameGenerator) *Generator {
	return &Generator{port: port}
}

// GenerateOptions extends a single-page service call with multi-page and filter controls.
type GenerateOptions struct {
	Request domain.GenerateRequest
	Filter  domain.FilterOptions
	// Pages is how many pages to fetch starting at Request.Page (min 1).
	Pages int
	// IncludeRaw attaches the last raw service response to the result set.
	IncludeRaw bool
}

// Generate runs one or more pages against Namelix and returns filtered results.
func (g *Generator) Generate(ctx context.Context, opts GenerateOptions) (*domain.ResultSet, error) {
	req := opts.Request
	req.Defaults()
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// Assign seed here so the echoed query documents the value used for reproducibility.
	// #nosec G404 -- Namelix API seed is not a cryptographic secret.
	if req.Seed == 0 {
		req.Seed = rand.Int63n(900_000) + 100_000
	}

	pages := opts.Pages
	if pages < 1 {
		pages = 1
	}

	filter := opts.Filter
	normalizeFilter(&filter)

	var (
		allLogos   []domain.Logo
		lastRaw    *domain.GenerateResponse
		prevNames  = append([]string{}, req.PrevNames...)
		banHistory = append([]any{}, req.BanHistory...)
	)

	for i := 0; i < pages; i++ {
		pageReq := req
		pageReq.Page = req.Page + i
		pageReq.PrevNames = prevNames
		pageReq.BanHistory = banHistory

		resp, err := g.port.Generate(ctx, pageReq)
		if err != nil {
			if len(allLogos) == 0 {
				return nil, err
			}
			// Partial success: return what we have.
			break
		}
		lastRaw = resp
		allLogos = append(allLogos, resp.Logos...)

		for _, logo := range resp.Logos {
			if logo.BusinessName != "" {
				prevNames = append(prevNames, logo.BusinessName)
			}
		}
		if len(resp.NewBans) > 0 {
			banHistory = append(banHistory, resp.NewBans)
		}

		// Stop early if we already have enough unique filtered hits.
		// Keep full allLogos for include_raw; applyFilter limit runs below.
		if filter.Limit > 0 {
			filtered := applyFilter(allLogos, filter)
			if len(filtered) >= filter.Limit {
				break
			}
		}
	}

	results := applyFilter(allLogos, filter)

	out := &domain.ResultSet{
		Query:   req,
		Count:   len(results),
		Results: results,
	}
	if opts.IncludeRaw && lastRaw != nil {
		out.Raw = lastRaw
	}
	return out, nil
}

func normalizeFilter(f *domain.FilterOptions) {
	norm := make([]string, 0, len(f.TLDs))
	for _, t := range f.TLDs {
		e := domain.NormalizeExtension(t)
		if e != "" {
			norm = append(norm, e)
		}
	}
	f.TLDs = norm
	f.Contains = strings.TrimSpace(f.Contains)
	ex := make([]string, 0, len(f.Exclude))
	for _, e := range f.Exclude {
		e = strings.TrimSpace(e)
		if e != "" {
			ex = append(ex, e)
		}
	}
	f.Exclude = ex
}

func applyFilter(logos []domain.Logo, f domain.FilterOptions) []domain.NameResult {
	out := make([]domain.NameResult, 0, len(logos))
	seen := map[string]struct{}{}

	for _, logo := range logos {
		name := strings.TrimSpace(logo.BusinessName)
		if name == "" {
			continue
		}

		if f.Unique {
			key := strings.ToLower(name)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
		}

		if f.MinNameLength > 0 && utf8.RuneCountInString(name) < f.MinNameLength {
			continue
		}
		if f.MaxNameLength > 0 && utf8.RuneCountInString(name) > f.MaxNameLength {
			continue
		}
		if f.Contains != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(f.Contains)) {
			continue
		}
		if excluded(name, f.Exclude) {
			continue
		}

		nr := domain.ToNameResult(logo)

		if f.AvailableOnly && !nr.HasDomain {
			continue
		}
		if len(f.TLDs) > 0 {
			matched := intersectTLDs(nr.AvailableTLDs, f.TLDs)
			if len(matched) == 0 {
				// If service didn't mark domains but user filters by TLD, drop.
				continue
			}
			// Narrow reported TLDs / FQDNs to the filter set.
			nr.AvailableTLDs = matched
			nr.DomainsCSV = strings.Join(displayTLDs(matched), ", ")
			nr.HasDomain = true
			base := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(name, " ", ""), "'", ""))
			fqdns := make([]string, 0, len(matched))
			for _, t := range matched {
				fqdns = append(fqdns, base+"."+domain.DisplayExtension(t))
			}
			nr.SuggestedFQDNs = fqdns
		}

		out = append(out, nr)
		if f.Limit > 0 && len(out) >= f.Limit {
			break
		}
	}
	return out
}

func excluded(name string, exclude []string) bool {
	lower := strings.ToLower(name)
	for _, e := range exclude {
		if strings.Contains(lower, strings.ToLower(e)) {
			return true
		}
	}
	return false
}

func intersectTLDs(have, want []string) []string {
	set := map[string]struct{}{}
	for _, h := range have {
		set[domain.NormalizeExtension(h)] = struct{}{}
	}
	var out []string
	for _, w := range want {
		w = domain.NormalizeExtension(w)
		if _, ok := set[w]; ok {
			out = append(out, w)
		}
	}
	return out
}

func displayTLDs(tlds []string) []string {
	out := make([]string, len(tlds))
	for i, t := range tlds {
		out[i] = domain.DisplayExtension(t)
	}
	return out
}

// StylesHelp returns a human/AI description of style options.
func StylesHelp() string {
	var b strings.Builder
	b.WriteString("Supported name styles:\n")
	descs := map[string]string{
		domain.StyleDefault:    "Auto / all styles mixed",
		domain.StyleBrandable:  "Invented brandable names (Google, Rolex style)",
		domain.StyleTwoWords:   "Evocative short phrases (RedBull, Forever21 style)",
		domain.StyleThreeWords: "Short multi-word phrases (Dollar Shave Club style)",
		domain.StyleCompound:   "Compound words (FedEx, Microsoft style)",
		domain.StyleSpelling:   "Alternate spelling (Lyft, Fiverr style)",
		domain.StyleNonEnglish: "Non-English flavored words (Toyota, Audi style)",
		domain.StyleDictionary: "Real dictionary words (Apple, Amazon style)",
	}
	for _, s := range domain.SupportedStyles {
		fmt.Fprintf(&b, "  %-12s  %s\n", s, descs[s])
	}
	return b.String()
}

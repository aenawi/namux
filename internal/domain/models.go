// Package domain holds pure business types for name generation.
// It has no I/O dependencies (hexagonal "inside").
package domain

import (
	"fmt"
	"strings"
)

// Name styles accepted by Namelix.
const (
	StyleDefault    = "default"
	StyleBrandable  = "brandable"
	StyleTwoWords   = "twowords"
	StyleThreeWords = "threewords"
	StyleCompound   = "compound"
	StyleSpelling   = "spelling"
	StyleNonEnglish = "nonenglish"
	StyleDictionary = "dictionary"
)

// Randomness levels accepted by Namelix.
const (
	RandomLow    = "low"
	RandomMedium = "medium"
	RandomHigh   = "high"
)

// SupportedStyles is the full list of Namelix style values.
var SupportedStyles = []string{
	StyleDefault,
	StyleBrandable,
	StyleTwoWords,
	StyleThreeWords,
	StyleCompound,
	StyleSpelling,
	StyleNonEnglish,
	StyleDictionary,
}

// SupportedRandomness is the full list of Namelix randomness values.
var SupportedRandomness = []string{
	RandomLow,
	RandomMedium,
	RandomHigh,
}

// DefaultExtensions are the TLDs Namelix exposes in its UI.
var DefaultExtensions = []string{
	"com", "co", "io", "ai", "app", "org", "net", "ly",
	"ca", "au", "co-uk", "de", "fr", "nl", "it", "ch", "pl", "be", "se", "eu",
}

// GenerateRequest is the full entry contract for Namelix /generate.
// Field names and semantics mirror the web app payload.
type GenerateRequest struct {
	// Keywords related to the business idea (required).
	Keywords string `json:"keywords"`

	// Description is a short one-sentence product/business description.
	Description string `json:"description"`

	// Blacklist is comma-separated words, prefixes, or suffixes to avoid.
	Blacklist string `json:"blacklist"`

	// MaxLength is the preferred maximum name length in letters (Namelix default: 25).
	MaxLength int `json:"max_length"`

	// Style is the name style (default, brandable, twowords, ...).
	Style string `json:"style"`

	// Random is generation randomness: low | medium | high.
	Random string `json:"random"`

	// Extensions are domain TLDs to check (without leading dots), e.g. "com", "io".
	// Use "co-uk" for .co.uk as Namelix does.
	Extensions []string `json:"extensions"`

	// RequireDomains asks Namelix to prefer/check domain availability for extensions.
	RequireDomains bool `json:"require_domains"`

	// PrevNames are previously seen names (pagination / de-duplication).
	PrevNames []string `json:"prev_names"`

	// PrevReferences are previous reference tokens used by the service.
	PrevReferences []any `json:"prev_references"`

	// BanHistory carries banned-name batches from prior pages (new_bans echoes).
	BanHistory []any `json:"ban_history"`

	// Saved are names the user has liked/saved (affects ranking over time).
	Saved []string `json:"saved"`

	// PremiumIndex is an internal offset for premium placement (default 0).
	PremiumIndex int `json:"premium_index"`

	// Page is the zero-based result page.
	Page int `json:"page"`

	// Num is a batch size hint (Namelix UI uses column count, typically 1–5).
	Num int `json:"num"`

	// Seed makes generation more reproducible when reused across pages.
	Seed int64 `json:"seed"`

	// Category narrows results when using style "default" (empty = all).
	Category string `json:"category"`
}

// GenerateResponse is the expected top-level response from Namelix /generate.
type GenerateResponse struct {
	// Logos is the list of generated name/logo candidates.
	Logos []Logo `json:"logos"`

	// NewBans are newly banned items returned by the service (for ban_history).
	NewBans []any `json:"new_bans"`
}

// Logo is one generated name candidate as returned by Namelix.
// Visual/logo fields are kept so machine consumers get the full service payload.
type Logo struct {
	ID           string `json:"id"`
	Page         int    `json:"page"`
	Name         string `json:"name"`
	Template     string `json:"template"`
	Layout       int    `json:"layout"`
	BusinessName string `json:"businessName"`
	Description  string `json:"description"`
	Title        string `json:"title"`

	TitleFamily      string      `json:"titleFamily"`
	TitleVariant     string      `json:"titleVariant"`
	TitleColor       []ColorStop `json:"titleColor"`
	TitleScale       float64     `json:"titleScale"`
	TitleLetterSpace float64     `json:"titleLetterSpace"`
	TitleLineSpace   float64     `json:"titleLineSpace"`
	TitleBoldness    float64     `json:"titleBoldness"`
	TitleX           float64     `json:"titleX"`
	TitleY           float64     `json:"titleY"`
	TitleAlign       string      `json:"titleAlign"`

	Slogan            string      `json:"slogan"`
	SloganFamily      string      `json:"sloganFamily"`
	SloganVariant     string      `json:"sloganVariant"`
	SloganColor       []ColorStop `json:"sloganColor"`
	SloganScale       float64     `json:"sloganScale"`
	SloganLetterSpace float64     `json:"sloganLetterSpace"`
	SloganLineSpace   float64     `json:"sloganLineSpace"`
	SloganBoldness    float64     `json:"sloganBoldness"`
	SloganAlign       string      `json:"sloganAlign"`
	SloganX           float64     `json:"sloganX"`
	SloganY           float64     `json:"sloganY"`

	Icon               any         `json:"icon"`
	ShowIcon           bool        `json:"showIcon"`
	IconScale          float64     `json:"iconScale"`
	IconColor          []ColorStop `json:"iconColor"`
	IconContainer      any         `json:"iconContainer"`
	ShowIconContainer  bool        `json:"showIconContainer"`
	IconContainerScale float64     `json:"iconContainerScale"`
	IconContainerColor []ColorStop `json:"iconContainerColor"`
	IconSpace          float64     `json:"iconSpace"`
	IconX              float64     `json:"iconX"`
	IconY              float64     `json:"iconY"`
	NthChar            int         `json:"nthChar"`
	Container          any         `json:"container"`
	ShowContainer      bool        `json:"showContainer"`
	ContainerScale     float64     `json:"containerScale"`
	ContainerColor     []ColorStop `json:"containerColor"`
	ContainerX         float64     `json:"containerX"`
	ContainerY         float64     `json:"containerY"`
	BackgroundColor    []ColorStop `json:"backgroundColor"`
	Palette            []string    `json:"palette"`
	HasDomain          bool        `json:"hasDomain"`
	// Domains is a comma-separated list of available TLDs, e.g. "io, com".
	Domains   string `json:"domains"`
	AutoScale bool   `json:"autoScale"`
}

// ColorStop is a gradient/solid color stop used in logo styling.
type ColorStop struct {
	Hex      string  `json:"hex"`
	Location float64 `json:"location,omitempty"`
}

// NameResult is a normalized, CLI-friendly view of one generated name.
type NameResult struct {
	Name           string   `json:"name"`
	HasDomain      bool     `json:"has_domain"`
	AvailableTLDs  []string `json:"available_tlds"`
	DomainsCSV     string   `json:"domains"`
	Description    string   `json:"description,omitempty"`
	ID             string   `json:"id,omitempty"`
	Page           int      `json:"page"`
	SuggestedFQDNs []string `json:"suggested_fqdns,omitempty"`
}

// ResultSet is the CLI-level output document.
type ResultSet struct {
	Query   GenerateRequest `json:"query"`
	Count   int             `json:"count"`
	Results []NameResult    `json:"results"`
	// Raw is the unfiltered service logos when include_raw is requested.
	Raw *GenerateResponse `json:"raw,omitempty"`
}

// Defaults fills empty request fields with sensible Namelix defaults.
func (r *GenerateRequest) Defaults() {
	if r.MaxLength <= 0 {
		r.MaxLength = 25
	}
	if r.Style == "" {
		r.Style = StyleBrandable
	}
	if r.Random == "" {
		r.Random = RandomMedium
	}
	if len(r.Extensions) == 0 {
		r.Extensions = []string{"com"}
	}
	if r.Num <= 0 {
		r.Num = 5
	}
	if r.PrevNames == nil {
		r.PrevNames = []string{}
	}
	if r.PrevReferences == nil {
		r.PrevReferences = []any{}
	}
	if r.BanHistory == nil {
		r.BanHistory = []any{}
	}
	if r.Saved == nil {
		r.Saved = []string{}
	}
	r.Keywords = strings.TrimSpace(r.Keywords)
	r.Description = strings.TrimSpace(r.Description)
	r.Blacklist = strings.TrimSpace(r.Blacklist)
	r.Style = strings.ToLower(strings.TrimSpace(r.Style))
	r.Random = strings.ToLower(strings.TrimSpace(r.Random))
	r.Category = strings.TrimSpace(r.Category)

	// Normalize extensions: strip dots, lowercase, map co.uk → co-uk.
	norm := make([]string, 0, len(r.Extensions))
	seen := map[string]struct{}{}
	for _, ext := range r.Extensions {
		e := NormalizeExtension(ext)
		if e == "" {
			continue
		}
		if _, ok := seen[e]; ok {
			continue
		}
		seen[e] = struct{}{}
		norm = append(norm, e)
	}
	r.Extensions = norm
}

// Validate checks required fields and enums.
func (r GenerateRequest) Validate() error {
	if strings.TrimSpace(r.Keywords) == "" {
		return fmt.Errorf("keywords are required")
	}
	if !containsFold(SupportedStyles, r.Style) {
		return fmt.Errorf("unsupported style %q (use: %s)", r.Style, strings.Join(SupportedStyles, ", "))
	}
	if !containsFold(SupportedRandomness, r.Random) {
		return fmt.Errorf("unsupported randomness %q (use: %s)", r.Random, strings.Join(SupportedRandomness, ", "))
	}
	if r.MaxLength < 3 || r.MaxLength > 50 {
		return fmt.Errorf("max_length must be between 3 and 50")
	}
	if r.Page < 0 {
		return fmt.Errorf("page must be >= 0")
	}
	if r.Num < 1 || r.Num > 20 {
		return fmt.Errorf("num must be between 1 and 20")
	}
	if len(r.Extensions) == 0 {
		return fmt.Errorf("at least one domain extension is required")
	}
	return nil
}

// NormalizeExtension converts user TLD input to Namelix form.
func NormalizeExtension(ext string) string {
	e := strings.ToLower(strings.TrimSpace(ext))
	e = strings.TrimPrefix(e, ".")
	e = strings.ReplaceAll(e, "_", "-")
	if e == "co.uk" || e == "co.uk." {
		return "co-uk"
	}
	return e
}

// DisplayExtension turns Namelix TLD tokens into dotted form for humans.
func DisplayExtension(ext string) string {
	e := NormalizeExtension(ext)
	if e == "co-uk" {
		return "co.uk"
	}
	return e
}

// ParseDomains splits Namelix domains CSV ("io, com") into normalized TLD list.
func ParseDomains(domains string) []string {
	if strings.TrimSpace(domains) == "" {
		return nil
	}
	parts := strings.Split(domains, ",")
	out := make([]string, 0, len(parts))
	seen := map[string]struct{}{}
	for _, p := range parts {
		e := NormalizeExtension(p)
		if e == "" {
			continue
		}
		if _, ok := seen[e]; ok {
			continue
		}
		seen[e] = struct{}{}
		out = append(out, e)
	}
	return out
}

// ToNameResult maps a raw Logo into a CLI-friendly NameResult.
func ToNameResult(logo Logo) NameResult {
	tlds := ParseDomains(logo.Domains)
	fqdns := make([]string, 0, len(tlds))
	base := sanitizeDomainLabel(logo.BusinessName)
	for _, tld := range tlds {
		fqdns = append(fqdns, base+"."+DisplayExtension(tld))
	}
	return NameResult{
		Name:           logo.BusinessName,
		HasDomain:      logo.HasDomain,
		AvailableTLDs:  tlds,
		DomainsCSV:     strings.TrimSpace(logo.Domains),
		Description:    logo.Description,
		ID:             logo.ID,
		Page:           logo.Page,
		SuggestedFQDNs: fqdns,
	}
}

func sanitizeDomainLabel(name string) string {
	// Namelix names can contain spaces; domain labels typically drop them.
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "'", "")
	return s
}

func containsFold(list []string, v string) bool {
	for _, item := range list {
		if strings.EqualFold(item, v) {
			return true
		}
	}
	return false
}

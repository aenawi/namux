// Package output renders ResultSet values for humans and machines.
package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/aenawi/namux/internal/domain"
)

// Format is a supported output format.
type Format string

const (
	FormatTable  Format = "table"
	FormatJSON   Format = "json"
	FormatCSV    Format = "csv"
	FormatPlain  Format = "plain"
	FormatNDJSON Format = "ndjson"
)

// ParseFormat normalizes a format flag value.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "table", "tbl", "text":
		return FormatTable, nil
	case "json":
		return FormatJSON, nil
	case "csv":
		return FormatCSV, nil
	case "plain", "names", "list":
		return FormatPlain, nil
	case "ndjson", "jsonl":
		return FormatNDJSON, nil
	default:
		return "", fmt.Errorf("unsupported format %q (table|json|csv|plain|ndjson)", s)
	}
}

// Write renders the result set in the chosen format.
func Write(w io.Writer, set *domain.ResultSet, format Format, pretty bool) error {
	if set == nil {
		return fmt.Errorf("nil result set")
	}
	switch format {
	case FormatJSON:
		return writeJSON(w, set, pretty)
	case FormatCSV:
		return writeCSV(w, set)
	case FormatPlain:
		return writePlain(w, set)
	case FormatNDJSON:
		return writeNDJSON(w, set)
	case FormatTable:
		return writeTable(w, set)
	default:
		return fmt.Errorf("unsupported format %q", format)
	}
}

func writeJSON(w io.Writer, set *domain.ResultSet, pretty bool) error {
	enc := json.NewEncoder(w)
	if pretty {
		enc.SetIndent("", "  ")
	}
	enc.SetEscapeHTML(false)
	return enc.Encode(set)
}

func writeNDJSON(w io.Writer, set *domain.ResultSet) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, r := range set.Results {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	return nil
}

func writePlain(w io.Writer, set *domain.ResultSet) error {
	for _, r := range set.Results {
		if _, err := fmt.Fprintln(w, r.Name); err != nil {
			return err
		}
	}
	return nil
}

func writeCSV(w io.Writer, set *domain.ResultSet) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"name", "has_domain", "available_tlds", "suggested_fqdns", "description", "id", "page"}); err != nil {
		return err
	}
	for _, r := range set.Results {
		row := []string{
			r.Name,
			fmt.Sprintf("%t", r.HasDomain),
			strings.Join(display(r.AvailableTLDs), "|"),
			strings.Join(r.SuggestedFQDNs, "|"),
			r.Description,
			r.ID,
			fmt.Sprintf("%d", r.Page),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func writeTable(w io.Writer, set *domain.ResultSet) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tAVAILABLE\tTLDs\tFQDNs")
	fmt.Fprintln(tw, "----\t---------\t----\t-----")
	for _, r := range set.Results {
		avail := "no"
		if r.HasDomain {
			avail = "yes"
		}
		tlds := strings.Join(display(r.AvailableTLDs), ", ")
		if tlds == "" {
			tlds = "-"
		}
		fqdns := strings.Join(r.SuggestedFQDNs, ", ")
		if fqdns == "" {
			fqdns = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.Name, avail, tlds, fqdns)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(w, "\n%d result(s) for keywords=%q style=%s random=%s\n",
		set.Count, set.Query.Keywords, set.Query.Style, set.Query.Random)
	return nil
}

func display(tlds []string) []string {
	out := make([]string, len(tlds))
	for i, t := range tlds {
		out[i] = domain.DisplayExtension(t)
	}
	return out
}

// WriteErrorJSON emits a machine-readable error object.
func WriteErrorJSON(w io.Writer, err error, code int) error {
	payload := map[string]any{
		"error": err.Error(),
		"code":  code,
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(payload)
}

// SchemaJSON returns a lightweight JSON Schema-ish description for AI consumers.
func SchemaJSON() string {
	// Version is intentionally not embedded here — callers should run `namux version`.
	// Product SemVer lives only in the VERSION file / git tag / ldflags.
	return `{
  "name": "namux",
  "version_source": "VERSION file (git tag vX.Y.Z, injected via ldflags; run: namux version)",
  "description": "Independent CLI for brandable business/domain names. Default backend adapter: Namelix (https://namelix.com). Not affiliated with Namelix.",
  "commands": {
    "generate": {
      "summary": "Generate brandable business and domain names",
      "required": ["keywords (positional args or --keywords)"],
      "input": {
        "keywords": "string — brand keywords related to the idea (required)",
        "description": "string — short business/product description",
        "blacklist": "string — comma-separated forbidden words/prefixes/suffixes",
        "max_length": "int — backend max length preference (3-50, default 25)",
        "style": "enum — default|brandable|twowords|threewords|compound|spelling|nonenglish|dictionary",
        "random": "enum — low|medium|high",
        "extensions": "string[] — TLDs without dots (com,io,ai,co-uk,...)",
        "require_domains": "bool — ask backend to check domain availability",
        "page": "int — zero-based page",
        "pages": "int — number of pages to fetch",
        "num": "int — batch size hint (1-20)",
        "seed": "int64 — reproducibility seed (0 = random)",
        "category": "string — optional category when style=default",
        "available_only": "bool — client filter: keep has_domain=true",
        "filter_tlds": "string[] — client filter: require one of these available TLDs",
        "limit": "int — max results after filtering",
        "unique": "bool — de-duplicate names",
        "format": "enum — table|json|csv|plain|ndjson",
        "pretty": "bool — pretty-print JSON",
        "include_raw": "bool — include last raw backend response"
      },
      "output": {
        "query": "GenerateRequest echo",
        "count": "int",
        "results": [
          {
            "name": "string",
            "has_domain": "bool",
            "available_tlds": ["string"],
            "domains": "string — original CSV from service",
            "suggested_fqdns": ["name.tld"],
            "description": "string",
            "id": "string",
            "page": "int"
          }
        ],
        "raw": "optional full backend GenerateResponse"
      },
      "exit_codes": {
        "0": "success",
        "1": "runtime/API error",
        "2": "usage/validation error",
        "3": "success but zero results after filtering"
      }
    }
  },
  "backend_generate_request": {
    "keywords": "",
    "description": "",
    "blacklist": "",
    "max_length": 25,
    "style": "brandable",
    "random": "medium",
    "extensions": ["com"],
    "require_domains": true,
    "prev_names": [],
    "prev_references": [],
    "ban_history": [],
    "saved": [],
    "premium_index": 0,
    "page": 0,
    "num": 5,
    "seed": 0,
    "category": ""
  },
  "backend_generate_response": {
    "logos": [
      {
        "businessName": "string",
        "hasDomain": true,
        "domains": "io, com",
        "description": "string",
        "id": "logo-…",
        "page": -1
      }
    ],
    "new_bans": []
  }
}
`
}

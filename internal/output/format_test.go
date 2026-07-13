package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/aenawi/namux/internal/domain"
)

func sampleSet() *domain.ResultSet {
	return &domain.ResultSet{
		Query: domain.GenerateRequest{Keywords: "coffee", Style: "brandable", Random: "medium"},
		Count: 1,
		Results: []domain.NameResult{
			{
				Name:           "Brewly",
				HasDomain:      true,
				AvailableTLDs:  []string{"com", "io"},
				DomainsCSV:     "com, io",
				SuggestedFQDNs: []string{"brewly.com", "brewly.io"},
				ID:             "logo-1",
			},
		},
	}
}

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, sampleSet(), FormatJSON, true); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if int(m["count"].(float64)) != 1 {
		t.Fatalf("%v", m)
	}
}

func TestWriteCSVAndPlain(t *testing.T) {
	var csvBuf bytes.Buffer
	if err := Write(&csvBuf, sampleSet(), FormatCSV, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(csvBuf.String(), "Brewly") {
		t.Fatal(csvBuf.String())
	}

	var plain bytes.Buffer
	if err := Write(&plain, sampleSet(), FormatPlain, false); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(plain.String()) != "Brewly" {
		t.Fatal(plain.String())
	}
}

func TestWriteTable(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, sampleSet(), FormatTable, false); err != nil {
		t.Fatal(err)
	}
	s := buf.String()
	if !strings.Contains(s, "Brewly") || !strings.Contains(s, "NAME") {
		t.Fatal(s)
	}
}

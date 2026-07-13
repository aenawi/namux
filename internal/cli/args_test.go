package cli

import (
	"flag"
	"reflect"
	"testing"
)

func TestReorderFlagsFirst(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	fs.String("style", "brandable", "")
	fs.String("ext", "com", "")
	fs.Bool("available", false, "")
	fs.Int("limit", 0, "")
	fs.Bool("pretty", false, "")

	vf := valueTakingFlags(fs)
	in := []string{"coffee", "shop", "--style", "brandable", "--ext", "com,io", "--available", "--limit", "8", "--pretty"}
	got := reorderFlagsFirst(in, vf)
	want := []string{"--style", "brandable", "--ext", "com,io", "--available", "--limit", "8", "--pretty", "coffee", "shop"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

func TestReorderFlagsFirstEqualsAndDoubleDash(t *testing.T) {
	vf := map[string]bool{"--style": true, "-style": true}
	in := []string{"acme", "--style=compound", "--", "--not-a-flag"}
	got := reorderFlagsFirst(in, vf)
	want := []string{"--style=compound", "acme", "--not-a-flag"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v\nwant %#v", got, want)
	}
}

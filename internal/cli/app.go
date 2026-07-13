// Package cli is the driving adapter: flag parsing, help text, and process exit codes.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/aenawi/namux/internal/domain"
	"github.com/aenawi/namux/internal/namelix"
	"github.com/aenawi/namux/internal/output"
	"github.com/aenawi/namux/internal/service"
)

// Exit codes for humans and AI agents.
const (
	ExitOK        = 0
	ExitError     = 1
	ExitUsage     = 2
	ExitNoResults = 3
)

// Build metadata — injected via -ldflags at build time (see Makefile).
var (
	Version   = "dev"
	Commit    = "none"
	BuildDate = "unknown"
	// Codename is a TAGtastic release name (arabian_birds theme), e.g. "houbara-bustard".
	Codename = "dev"
)

// VersionString returns a human/agent-friendly version line.
func VersionString() string {
	if Codename != "" && Codename != "dev" {
		return fmt.Sprintf("%s (%s) commit=%s built=%s", Version, Codename, Commit, BuildDate)
	}
	return fmt.Sprintf("%s commit=%s built=%s", Version, Commit, BuildDate)
}

// App is the CLI entry orchestrator.
type App struct {
	Stdout io.Writer
	Stderr io.Writer
	Args   []string
	// GeneratorFactory allows tests to inject a fake generator.
	GeneratorFactory func(timeout time.Duration, retries int) *service.Generator
}

// NewApp constructs an App bound to OS streams/args by default.
func NewApp() *App {
	return &App{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Args:   os.Args[1:],
	}
}

// Run parses args and executes a command. Returns a process exit code.
func (a *App) Run() int {
	if a.Stdout == nil {
		a.Stdout = os.Stdout
	}
	if a.Stderr == nil {
		a.Stderr = os.Stderr
	}
	args := a.Args
	if len(args) == 0 {
		a.printRootHelp()
		return ExitUsage
	}

	cmd, rest := args[0], args[1:]
	// Allow bare flags like --help / --version without a subcommand.
	if strings.HasPrefix(cmd, "-") {
		switch {
		case cmd == "-h" || cmd == "--help" || cmd == "help":
			a.printRootHelp()
			return ExitOK
		case cmd == "-V" || cmd == "--version" || cmd == "version":
			fmt.Fprintln(a.Stdout, VersionString())
			return ExitOK
		default:
			// Default command: generate
			cmd = "generate"
			rest = args
		}
	}

	switch strings.ToLower(cmd) {
	case "generate", "gen", "g":
		return a.cmdGenerate(rest)
	case "styles":
		fmt.Fprint(a.Stdout, service.StylesHelp())
		return ExitOK
	case "extensions", "tlds":
		return a.cmdExtensions()
	case "schema":
		fmt.Fprint(a.Stdout, output.SchemaJSON())
		return ExitOK
	case "version", "-V", "--version":
		fmt.Fprintln(a.Stdout, VersionString())
		return ExitOK
	case "help", "-h", "--help":
		a.printRootHelp()
		return ExitOK
	default:
		fmt.Fprintf(a.Stderr, "unknown command %q\n\n", cmd)
		a.printRootHelp()
		return ExitUsage
	}
}

func (a *App) printRootHelp() {
	fmt.Fprintf(a.Stdout, `namux — AI business & domain name generator CLI

Independent open-source tool. Default backend: Namelix.com (unofficial adapter).

USAGE:
  namux generate [flags] <keywords...>
  namux styles
  namux extensions
  namux schema
  namux version

EXAMPLES:
  namux generate coffee shop --style brandable --ext com,io --available
  namux gen "fitness app" -d "mobile workout tracker" --format json --pretty
  namux generate saas tools --require-domains --filter-tld com,ai --limit 20 -o out.json
  namux schema   # JSON contract for AI assistants

Designed for humans and AI agents (Codex, Grok, Claude, OpenCode, Pi, …).
Use --format json for machine-readable output. Exit codes: 0 ok, 1 error, 2 usage, 3 no results.

Run 'namux generate -h' for full generate flags.
`)
}

func (a *App) cmdExtensions() int {
	fmt.Fprintln(a.Stdout, "Supported domain extensions (Namelix UI):")
	for _, e := range domain.DefaultExtensions {
		fmt.Fprintf(a.Stdout, "  .%s\n", domain.DisplayExtension(e))
	}
	return ExitOK
}

func (a *App) cmdGenerate(args []string) int {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)

	var (
		keywords       = fs.String("keywords", "", "Brand keywords (alternative to positional args)")
		description    = fs.String("description", envOr("NAMELIX_DESCRIPTION", ""), "Short business/product description")
		descShort      = fs.String("d", "", "Shorthand for --description")
		blacklist      = fs.String("blacklist", "", "Comma-separated words/prefixes/suffixes to avoid")
		maxLength      = fs.Int("max-length", 25, "Namelix max length preference (letters)")
		style          = fs.String("style", "brandable", "Name style: default|brandable|twowords|threewords|compound|spelling|nonenglish|dictionary")
		random         = fs.String("random", "medium", "Randomness: low|medium|high")
		randomness     = fs.String("randomness", "", "Alias for --random")
		extensions     = fs.String("ext", "com", "Comma-separated TLDs to check (com,io,ai,net,...)")
		extLong        = fs.String("extensions", "", "Alias for --ext")
		requireDomains = fs.Bool("require-domains", true, "Ask Namelix to check domain availability")
		noDomains      = fs.Bool("no-domains", false, "Skip domain checks (faster)")
		page           = fs.Int("page", 0, "Zero-based result page")
		pages          = fs.Int("pages", 1, "Number of pages to fetch")
		num            = fs.Int("num", 5, "Batch size hint sent to Namelix (1-20)")
		seed           = fs.Int64("seed", 0, "Reproducibility seed (0 = random)")
		category       = fs.String("category", "", "Optional category (best with --style default)")

		availableOnly = fs.Bool("available", false, "Client filter: only names with available domains")
		availableAlt  = fs.Bool("available-only", false, "Alias for --available")
		filterTLDs    = fs.String("filter-tld", "", "Client filter: keep names available for these TLDs (comma-separated)")
		limit         = fs.Int("limit", 0, "Max results after filtering (0 = unlimited)")
		unique        = fs.Bool("unique", true, "De-duplicate names")
		minLen        = fs.Int("min-name-length", 0, "Client filter: minimum name length in runes")
		maxNameLen    = fs.Int("max-name-length", 0, "Client filter: maximum name length in runes (0 = off)")
		contains      = fs.String("contains", "", "Client filter: name must contain substring")
		exclude       = fs.String("exclude", "", "Client filter: drop names containing any of these (comma-separated)")

		format      = fs.String("format", envOr("NAMELIX_FORMAT", "table"), "Output format: table|json|csv|plain|ndjson")
		pretty      = fs.Bool("pretty", false, "Pretty-print JSON")
		outFile     = fs.String("o", "", "Write output to file instead of stdout")
		outFileLong = fs.String("output", "", "Alias for -o")
		includeRaw  = fs.Bool("include-raw", false, "Include last raw Namelix response (JSON formats)")
		timeout     = fs.Duration("timeout", 90*time.Second, "Overall request timeout")
		retries     = fs.Int("retries", 12, "Retries when Namelix returns empty results")
		quiet       = fs.Bool("quiet", false, "Suppress progress messages on stderr")
		verbose     = fs.Bool("verbose", false, "Verbose progress on stderr")
	)

	fs.Usage = func() {
		fmt.Fprintf(a.Stderr, `Generate business/domain names via Namelix.

USAGE:
  namux generate [flags] <keywords...>
  namux generate <keywords...> [flags]

FLAGS:
`)
		fs.PrintDefaults()
		fmt.Fprintf(a.Stderr, `
EXIT CODES:
  0  success
  1  API/runtime error
  2  usage/validation error
  3  zero results after filtering

ENV:
  NAMELIX_DESCRIPTION  default --description
  NAMELIX_FORMAT       default --format
`)
	}

	// Go's flag package stops at the first non-flag. Reorder so humans/AI can
	// put keywords first: `namux generate coffee shop --style brandable`.
	args = reorderFlagsFirst(args, valueTakingFlags(fs))

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ExitOK
		}
		return ExitUsage
	}

	// Merge aliases
	if *descShort != "" && *description == "" {
		*description = *descShort
	}
	if *randomness != "" {
		*random = *randomness
	}
	if *extLong != "" {
		*extensions = *extLong
	}
	if *outFileLong != "" && *outFile == "" {
		*outFile = *outFileLong
	}
	if *availableAlt {
		*availableOnly = true
	}
	if *noDomains {
		*requireDomains = false
	}

	kw := strings.TrimSpace(*keywords)
	if kw == "" {
		kw = strings.Join(fs.Args(), " ")
	}
	kw = strings.TrimSpace(kw)
	if kw == "" {
		fmt.Fprintln(a.Stderr, "error: keywords are required (positional or --keywords)")
		fs.Usage()
		return ExitUsage
	}

	fmtOut, err := output.ParseFormat(*format)
	if err != nil {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
		return ExitUsage
	}

	req := domain.GenerateRequest{
		Keywords:       kw,
		Description:    *description,
		Blacklist:      *blacklist,
		MaxLength:      *maxLength,
		Style:          *style,
		Random:         *random,
		Extensions:     splitCSV(*extensions),
		RequireDomains: *requireDomains,
		Page:           *page,
		Num:            *num,
		Seed:           *seed,
		Category:       *category,
	}

	filter := domain.FilterOptions{
		AvailableOnly: *availableOnly,
		TLDs:          splitCSV(*filterTLDs),
		Limit:         *limit,
		Unique:        *unique,
		MaxNameLength: *maxNameLen,
		MinNameLength: *minLen,
		Contains:      *contains,
		Exclude:       splitCSV(*exclude),
	}

	// If filtering by TLD availability, ensure domain checks are on.
	if (filter.AvailableOnly || len(filter.TLDs) > 0) && !req.RequireDomains {
		if !*quiet {
			fmt.Fprintln(a.Stderr, "note: enabling --require-domains because availability filters are set")
		}
		req.RequireDomains = true
	}
	// Expand checked extensions to include filter TLDs so the service can report them.
	if len(filter.TLDs) > 0 {
		req.Extensions = mergeUnique(req.Extensions, filter.TLDs)
	}

	gen := a.makeGenerator(*timeout, *retries)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	if *verbose && !*quiet {
		fmt.Fprintf(a.Stderr, "generating names keywords=%q style=%s random=%s ext=%v require_domains=%v pages=%d\n",
			req.Keywords, req.Style, req.Random, req.Extensions, req.RequireDomains, *pages)
	}

	set, err := gen.Generate(ctx, service.GenerateOptions{
		Request:    req,
		Filter:     filter,
		Pages:      *pages,
		IncludeRaw: *includeRaw,
	})
	if err != nil {
		return a.fail(err, fmtOut, ExitError)
	}

	w := a.Stdout
	if *outFile != "" {
		f, err := os.Create(*outFile)
		if err != nil {
			return a.fail(fmt.Errorf("create output file: %w", err), fmtOut, ExitError)
		}
		defer func() { _ = f.Close() }()
		w = f
	}

	if err := output.Write(w, set, fmtOut, *pretty); err != nil {
		return a.fail(err, fmtOut, ExitError)
	}

	if set.Count == 0 {
		if !*quiet {
			fmt.Fprintln(a.Stderr, "no results matched the query/filters")
		}
		return ExitNoResults
	}
	return ExitOK
}

func (a *App) makeGenerator(timeout time.Duration, retries int) *service.Generator {
	if a.GeneratorFactory != nil {
		return a.GeneratorFactory(timeout, retries)
	}
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	c := namelix.New(
		namelix.WithHTTPClient(&http.Client{Timeout: timeout}),
		namelix.WithRetries(retries, 2*time.Second),
	)
	return service.NewGenerator(c)
}

func (a *App) fail(err error, format output.Format, code int) int {
	if format == output.FormatJSON || format == output.FormatNDJSON {
		_ = output.WriteErrorJSON(a.Stderr, err, code)
	} else {
		fmt.Fprintf(a.Stderr, "error: %v\n", err)
	}
	return code
}

func splitCSV(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func mergeUnique(a, b []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, list := range [][]string{a, b} {
		for _, item := range list {
			e := domain.NormalizeExtension(item)
			if e == "" {
				continue
			}
			if _, ok := seen[e]; ok {
				continue
			}
			seen[e] = struct{}{}
			out = append(out, e)
		}
	}
	return out
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// valueTakingFlags returns flag names (with leading dashes) that consume a value.
func valueTakingFlags(fs *flag.FlagSet) map[string]bool {
	type boolFlag interface{ IsBoolFlag() bool }
	out := map[string]bool{}
	fs.VisitAll(func(f *flag.Flag) {
		// Bool flags in the stdlib implement IsBoolFlag and do not consume the next arg.
		if bf, ok := f.Value.(boolFlag); ok && bf.IsBoolFlag() {
			return
		}
		out["-"+f.Name] = true
		out["--"+f.Name] = true
	})
	return out
}

// reorderFlagsFirst moves flags before positional args for stdlib flag.Parse.
func reorderFlagsFirst(args []string, valueFlags map[string]bool) []string {
	var flags, positionals []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			// -flag=value already includes the value
			if strings.Contains(a, "=") {
				continue
			}
			// Boolean form -flag=false handled above via '='.
			// If this flag takes a value, consume the next token.
			name := a
			// normalize -d vs --description already in map keys
			takesValue := valueFlags[name]
			if !takesValue {
				// try without double-dash ambiguity: map has both forms
				if strings.HasPrefix(name, "--") {
					takesValue = valueFlags[name]
				}
			}
			if takesValue && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positionals = append(positionals, a)
	}
	return append(flags, positionals...)
}

// ParseInt is a tiny helper exported for tests.
func ParseInt(s string) (int, error) { return strconv.Atoi(s) }

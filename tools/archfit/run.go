package archfit

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/tools/go/packages"
)

// Exit codes of Run.
const (
	ExitOK    = 0
	ExitFound = 1
	ExitError = 2
)

var errUsage = errors.New("usage: archfit -config=<archfit.yml> -module=<name> [flags] <patterns>")

// Run checks the packages matching the patterns in args and prints the findings and unused exceptions to stdout.
func Run(args []string, cfg *packages.Config, stdout, stderr io.Writer) int {
	configPath, kept, unused, err := analyzeArgs(args, cfg, stderr)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)

		return ExitError
	}

	for _, f := range kept {
		_, _ = fmt.Fprintf(stdout, "%s: %s (%s)\n", f.Pos, f.Message, f.Rule)
	}

	for _, e := range unused {
		_, _ = fmt.Fprintf(stdout, "%s: unused exception %s %s\n", configPath, e.Rule, e.Target)
	}

	if len(kept) > 0 || len(unused) > 0 {
		return ExitFound
	}

	return ExitOK
}

func analyzeArgs(args []string, cfg *packages.Config, stderr io.Writer) (string, []Finding, []Exception, error) {
	s := DefaultSettings()
	fs := flag.NewFlagSet(Name, flag.ContinueOnError)
	fs.SetOutput(stderr)

	config := fs.String("config", "", "path to the exceptions file")
	module := fs.String("module", "", "module name in the exceptions file")

	registerFlags(fs, &s)

	if err := fs.Parse(args); err != nil {
		return "", nil, nil, fmt.Errorf("parse flags: %w", err)
	}

	if *config == "" || *module == "" || fs.NArg() == 0 {
		return "", nil, nil, errUsage
	}

	ex, err := readExceptions(*config, *module)
	if err != nil {
		return "", nil, nil, err
	}

	pkgs, err := packages.Load(cfg, fs.Args()...)
	if err != nil {
		return "", nil, nil, fmt.Errorf("load packages: %w", err)
	}

	findings, err := Check(pkgs, NewAnalyzer(s))
	if err != nil {
		return "", nil, nil, fmt.Errorf("check: %w", err)
	}

	kept, unused := Filter(findings, enabledOnly(ex, s))

	return *config, kept, unused, nil
}

func readExceptions(path, module string) ([]Exception, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	ex, err := LoadExceptions(bytes.NewReader(data), module)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}

	return ex, nil
}

func enabledOnly(ex []Exception, s Settings) []Exception {
	out := make([]Exception, 0, len(ex))

	for _, e := range ex {
		if enabled, _ := s.ruleEnabled(e.Rule); enabled {
			out = append(out, e)
		}
	}

	return out
}

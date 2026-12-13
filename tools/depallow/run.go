package depallow

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strings"
)

// Exit codes of Run.
const (
	ExitOK    = 0
	ExitFound = 1
	ExitError = 2
)

const toolName = "depallow"

var errUsage = errors.New("usage: depallow -config=<deps-allow.json> [-root=<dir>]")

// Run checks the git-tracked files under the root and prints one violation per line to stdout.
func Run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(toolName, flag.ContinueOnError)
	fs.SetOutput(stderr)

	config := fs.String("config", "", "path to the allowlist, relative to root")
	root := fs.String("root", ".", "repository root")

	if err := fs.Parse(args); err != nil {
		_, _ = fmt.Fprintln(stderr, err)

		return ExitError
	}

	if *config == "" {
		_, _ = fmt.Fprintln(stderr, errUsage)

		return ExitError
	}

	violations, err := verifyRepository(context.Background(), *root, *config)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)

		return ExitError
	}

	for _, v := range violations {
		_, _ = fmt.Fprintln(stdout, v)
	}

	if len(violations) > 0 {
		return ExitFound
	}

	return ExitOK
}

func verifyRepository(ctx context.Context, root, config string) ([]Violation, error) {
	files, err := gitFiles(ctx, root)
	if err != nil {
		return nil, err
	}

	return Verify(root, config, files)
}

// Verify scans the listed repository-relative files under root and reports violations.
func Verify(root, config string, files []string) ([]Violation, error) {
	repo, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("open root: %w", err)
	}

	defer func() {
		if err := repo.Close(); err != nil {
			slog.Error("close root", "root", root, "error", err)
		}
	}()

	data, err := repo.ReadFile(config)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	entries, err := ParseConfig(data)
	if err != nil {
		return nil, fmt.Errorf("config %s: %w", config, err)
	}

	deps, pins, err := scanFiles(repo, files)
	if err != nil {
		return nil, err
	}

	return append(Check(deps, entries, config), pins...), nil
}

func scanFiles(repo *os.Root, files []string) ([]Dependency, []Violation, error) {
	var (
		deps []Dependency
		pins []Violation
	)

	for _, f := range files {
		eco := ecosystemOf(f)
		if eco == "" {
			continue
		}

		content, err := repo.ReadFile(f)
		if err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", f, err)
		}

		found, err := ScanFile(f, content)
		if err != nil {
			return nil, nil, err
		}

		deps = append(deps, found...)

		if eco == EcosystemGitHubActions {
			pins = append(pins, CheckPins(f, content)...)
		}
	}

	return deps, pins, nil
}

func gitFiles(ctx context.Context, root string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "ls-files", "-z")
	cmd.Dir = root

	var stderr bytes.Buffer

	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w: %s", err, strings.TrimSpace(stderr.String()))
	}

	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }), nil
}

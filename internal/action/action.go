package action

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/local/agent-skill-pruner/internal/policy"
	"github.com/local/agent-skill-pruner/internal/scan"
)

type Mode string

const (
	ModeArchive Mode = "archive"
	ModeDelete  Mode = "delete"
)

type Options struct {
	Mode        Mode
	ArchiveDir  string
	AllowDelete bool
	DryRun      bool
	Now         time.Time
}

type Operation struct {
	Mode        Mode   `json:"mode"`
	Source      string `json:"source"`
	Destination string `json:"destination,omitempty"`
	DryRun      bool   `json:"dry_run"`
}

type Result struct {
	Operation Operation `json:"operation"`
	Skipped   bool      `json:"skipped"`
	Message   string    `json:"message"`
}

func DefaultArchiveDir() string {
	return scan.ExpandPath("~/.local/share/agent-skill-pruner/archive")
}

func Plan(a policy.Assessment, opts Options) (Operation, error) {
	if !a.SafeToArchive {
		return Operation{}, fmt.Errorf("%s is protected", a.Skill.Name)
	}
	mode := opts.Mode
	if mode == "" {
		mode = ModeArchive
	}
	if mode != ModeArchive && mode != ModeDelete {
		return Operation{}, fmt.Errorf("unsupported mode %q", mode)
	}
	if mode == ModeDelete && !opts.AllowDelete {
		return Operation{}, errors.New("delete requires AllowDelete")
	}

	op := Operation{Mode: mode, Source: a.Skill.Path, DryRun: opts.DryRun}
	if mode == ModeArchive {
		archiveDir := opts.ArchiveDir
		if archiveDir == "" {
			archiveDir = DefaultArchiveDir()
		}
		if opts.Now.IsZero() {
			opts.Now = time.Now()
		}
		stamp := opts.Now.Format("20060102-150405")
		safeHarness := sanitize(a.Skill.Harness)
		safeName := sanitize(a.Skill.Name)
		op.Destination = filepath.Join(scan.ExpandPath(archiveDir), stamp, safeHarness, safeName)
	}
	return op, nil
}

func Execute(op Operation) (Result, error) {
	result := Result{Operation: op}
	if op.Source == "" {
		return result, errors.New("empty source")
	}
	if op.DryRun {
		result.Skipped = true
		result.Message = "dry run"
		return result, nil
	}

	switch op.Mode {
	case ModeArchive:
		if op.Destination == "" {
			return result, errors.New("archive destination required")
		}
		if err := moveDir(op.Source, op.Destination); err != nil {
			return result, err
		}
		result.Message = "archived"
		return result, nil
	case ModeDelete:
		if err := os.RemoveAll(op.Source); err != nil {
			return result, err
		}
		result.Message = "deleted"
		return result, nil
	default:
		return result, fmt.Errorf("unsupported mode %q", op.Mode)
	}
}

func ExecuteMany(assessments []policy.Assessment, opts Options) ([]Result, error) {
	var results []Result
	var errs []error
	for _, a := range assessments {
		op, err := Plan(a, opts)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		res, err := Execute(op)
		results = append(results, res)
		if err != nil {
			errs = append(errs, err)
		}
	}
	return results, errors.Join(errs...)
}

func moveDir(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := copyDir(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

func copyDir(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("source %s is not a directory", src)
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		return copyFile(path, target, info.Mode().Perm())
	})
}

func copyFile(src, dst string, perm fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()
	_, err = io.Copy(out, in)
	return err
}

func sanitize(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return "unknown"
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
			continue
		}
		b.WriteByte('-')
	}
	return strings.Trim(b.String(), "-")
}

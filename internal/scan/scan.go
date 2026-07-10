package scan

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Root describes one harness skill directory. Skill directories may be nested
// below Path because several harnesses organize skills by category.
type Root struct {
	Harness string `json:"harness"`
	Path    string `json:"path"`
}

// Skill is the normalized record shown by the dashboard and evaluated by policy.
type Skill struct {
	ID           string    `json:"id"`
	Harness      string    `json:"harness"`
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	ManifestPath string    `json:"manifest_path,omitempty"`
	Bytes        int64     `json:"bytes"`
	Files        int       `json:"files"`
	LastModified time.Time `json:"last_modified"`
	Markers      []string  `json:"markers,omitempty"`
}

// Options controls scan behavior.
type Options struct {
	Roots         []Root
	ManifestNames []string
	MarkerNames   []string
}

func DefaultManifestNames() []string {
	return []string{"SKILL.md", "skill.md", "Skill.md", "README.md"}
}

func DefaultMarkerNames() []string {
	return []string{"SKILL.md", "skill.md", "CLAUDE.md", "AGENTS.md", "agent.md", "README.md"}
}

// Discover scans all configured roots. Missing roots are ignored because agent
// harnesses are often optional per machine.
func Discover(opts Options) ([]Skill, error) {
	if len(opts.ManifestNames) == 0 {
		opts.ManifestNames = DefaultManifestNames()
	}
	if len(opts.MarkerNames) == 0 {
		opts.MarkerNames = DefaultMarkerNames()
	}

	var skills []Skill
	var errs []error
	for _, root := range opts.Roots {
		root.Path = ExpandPath(root.Path)
		found, err := scanRoot(root, opts.ManifestNames, opts.MarkerNames)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		skills = append(skills, found...)
	}

	sort.Slice(skills, func(i, j int) bool {
		if skills[i].Harness == skills[j].Harness {
			return strings.ToLower(skills[i].Name) < strings.ToLower(skills[j].Name)
		}
		return strings.ToLower(skills[i].Harness) < strings.ToLower(skills[j].Harness)
	})

	return skills, errors.Join(errs...)
}

func scanRoot(root Root, manifestNames, markerNames []string) ([]Skill, error) {
	info, err := os.Stat(root.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan root %s: %w", root.Path, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scan root %s: not a directory", root.Path)
	}

	var skills []Skill
	err = filepath.WalkDir(root.Path, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root.Path {
			return nil
		}
		if entry.IsDir() {
			if shouldSkipDir(entry.Name()) {
				return filepath.SkipDir
			}

			canonicalManifestPath, hasCanonicalManifest := findManifest(path, canonicalManifestNames())
			manifestPath, hasManifest := findManifest(path, manifestNames)
			if hasCanonicalManifest {
				manifestPath = canonicalManifestPath
			} else {
				// Avoid deleting arbitrary directories accidentally. A skill must
				// have at least one known marker file.
				if !hasManifest {
					if _, markerOK := findManifest(path, markerNames); !markerOK {
						return nil
					}
				}
				// Package and category directories sometimes have a README while
				// their actual skills live below them. Keep walking in that case.
				hasNestedSkill, err := hasNestedCanonicalSkill(path)
				if err != nil {
					return err
				}
				if hasNestedSkill {
					return nil
				}
			}

			metrics, err := collectMetrics(path, markerNames)
			if err != nil {
				return err
			}

			skills = append(skills, Skill{
				ID:           stableID(root.Harness, path),
				Harness:      root.Harness,
				Name:         entry.Name(),
				Path:         path,
				ManifestPath: manifestPath,
				Bytes:        metrics.bytes,
				Files:        metrics.files,
				LastModified: metrics.lastModified,
				Markers:      metrics.markers,
			})
			// A skill can contain arbitrary nested assets. Once its marker is
			// found, keep those assets from becoming separate skills.
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk root %s: %w", root.Path, err)
	}
	return skills, nil
}

func canonicalManifestNames() []string {
	return []string{"SKILL.md", "skill.md", "Skill.md"}
}

func hasNestedCanonicalSkill(root string) (bool, error) {
	found := false
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}
		if entry.IsDir() {
			if shouldSkipDir(entry.Name()) {
				return filepath.SkipDir
			}
			if _, ok := findManifest(path, canonicalManifestNames()); ok {
				found = true
				return filepath.SkipDir
			}
		}
		return nil
	})
	return found, err
}

func shouldSkipDir(name string) bool {
	switch name {
	case ".git", "node_modules", ".venv", "venv", "__pycache__":
		return true
	default:
		return false
	}
}

type metrics struct {
	bytes        int64
	files        int
	lastModified time.Time
	markers      []string
}

func collectMetrics(root string, markerNames []string) (metrics, error) {
	markerSet := map[string]struct{}{}
	for _, name := range markerNames {
		markerSet[name] = struct{}{}
	}

	m := metrics{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		base := d.Name()
		if d.IsDir() {
			if base == ".git" || base == "node_modules" || base == ".venv" || base == "venv" {
				return filepath.SkipDir
			}
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		m.files++
		m.bytes += info.Size()
		if info.ModTime().After(m.lastModified) {
			m.lastModified = info.ModTime()
		}
		if _, ok := markerSet[base]; ok {
			m.markers = append(m.markers, base)
		}
		return nil
	})
	if err != nil {
		return metrics{}, fmt.Errorf("walk skill %s: %w", root, err)
	}
	sort.Strings(m.markers)
	return m, nil
}

func findManifest(skillPath string, names []string) (string, bool) {
	for _, name := range names {
		candidate := filepath.Join(skillPath, name)
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

func stableID(harness, path string) string {
	sum := sha1.Sum([]byte(harness + "\x00" + filepath.Clean(path)))
	return hex.EncodeToString(sum[:8])
}

// ExpandPath expands ~, $VAR, and ${VAR}. It intentionally does not clean a
// missing env var into an absolute path, preserving easy debugging.
func ExpandPath(p string) string {
	if p == "" {
		return p
	}
	p = os.ExpandEnv(p)
	if p == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
	}
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

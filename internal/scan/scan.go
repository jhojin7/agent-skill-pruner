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

// Root describes one harness skill directory. Path points to a directory whose
// immediate children are expected to be skills.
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
	entries, err := os.ReadDir(root.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan root %s: %w", root.Path, err)
	}

	var skills []Skill
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		skillPath := filepath.Join(root.Path, entry.Name())
		manifestPath, ok := findManifest(skillPath, manifestNames)
		if !ok {
			// Avoid deleting arbitrary directories accidentally. A skill must have
			// at least one known marker file.
			if _, markerOK := findManifest(skillPath, markerNames); !markerOK {
				continue
			}
		}

		metrics, err := collectMetrics(skillPath, markerNames)
		if err != nil {
			return nil, err
		}

		skills = append(skills, Skill{
			ID:           stableID(root.Harness, skillPath),
			Harness:      root.Harness,
			Name:         entry.Name(),
			Path:         skillPath,
			ManifestPath: manifestPath,
			Bytes:        metrics.bytes,
			Files:        metrics.files,
			LastModified: metrics.lastModified,
			Markers:      metrics.markers,
		})
	}

	return skills, nil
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

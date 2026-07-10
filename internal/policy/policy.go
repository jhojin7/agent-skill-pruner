package policy

import (
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/local/agent-skill-pruner/internal/scan"
)

type Status string

const (
	StatusKeep      Status = "keep"
	StatusReview    Status = "review"
	StatusCandidate Status = "candidate"
	StatusProtected Status = "protected"
)

// Policy is intentionally conservative. The tool identifies cleanup candidates;
// it does not assert true non-use unless an external usage database is wired in.
type Policy struct {
	Now                time.Time `json:"now,omitempty"`
	StaleDays          int       `json:"stale_days"`
	BloatBytes         int64     `json:"bloat_bytes"`
	BloatFiles         int       `json:"bloat_files"`
	CandidateScore     int       `json:"candidate_score"`
	ProtectedNameGlobs []string  `json:"protected_name_globs"`
	ProtectedHarnesses []string  `json:"protected_harnesses"`
}

type Assessment struct {
	Skill         scan.Skill `json:"skill"`
	Status        Status     `json:"status"`
	Score         int        `json:"score"`
	Reasons       []string   `json:"reasons"`
	SafeToArchive bool       `json:"safe_to_archive"`
}

func DefaultPolicy() Policy {
	return Policy{
		StaleDays:      90,
		BloatBytes:     512 * 1024,
		BloatFiles:     80,
		CandidateScore: 60,
		ProtectedNameGlobs: []string{
			"core", "default", "system", "shared", "common", "base", "bootstrap",
			"*core*", "*default*", "*system*",
		},
	}
}

func Evaluate(skill scan.Skill, p Policy) Assessment {
	if p.Now.IsZero() {
		p.Now = time.Now()
	}
	if p.StaleDays <= 0 {
		p.StaleDays = DefaultPolicy().StaleDays
	}
	if p.BloatBytes <= 0 {
		p.BloatBytes = DefaultPolicy().BloatBytes
	}
	if p.BloatFiles <= 0 {
		p.BloatFiles = DefaultPolicy().BloatFiles
	}
	if p.CandidateScore <= 0 {
		p.CandidateScore = DefaultPolicy().CandidateScore
	}

	assessment := Assessment{Skill: skill, Status: StatusKeep, SafeToArchive: true}

	if isProtected(skill, p) {
		assessment.Status = StatusProtected
		assessment.SafeToArchive = false
		assessment.Reasons = append(assessment.Reasons, "protected name/harness")
		return assessment
	}

	ageDays := int(p.Now.Sub(skill.LastModified).Hours() / 24)
	if !skill.LastModified.IsZero() && ageDays >= p.StaleDays {
		assessment.Score += 45
		assessment.Reasons = append(assessment.Reasons, "stale filesystem activity")
	}
	if skill.Bytes >= p.BloatBytes {
		assessment.Score += 35
		assessment.Reasons = append(assessment.Reasons, "large on disk")
	}
	if skill.Files >= p.BloatFiles {
		assessment.Score += 25
		assessment.Reasons = append(assessment.Reasons, "many files")
	}
	if skill.ManifestPath == "" {
		assessment.Score += 20
		assessment.Reasons = append(assessment.Reasons, "missing canonical SKILL.md")
	}
	if len(skill.Markers) == 0 {
		assessment.Score += 10
		assessment.Reasons = append(assessment.Reasons, "weak skill markers")
	}

	if assessment.Score >= p.CandidateScore {
		assessment.Status = StatusCandidate
	} else if assessment.Score > 0 {
		assessment.Status = StatusReview
	} else {
		assessment.Reasons = append(assessment.Reasons, "recent and small")
	}
	return assessment
}

func EvaluateAll(skills []scan.Skill, p Policy) []Assessment {
	out := make([]Assessment, 0, len(skills))
	for _, skill := range skills {
		out = append(out, Evaluate(skill, p))
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Status != out[j].Status {
			return statusRank(out[i].Status) < statusRank(out[j].Status)
		}
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return strings.ToLower(out[i].Skill.Name) < strings.ToLower(out[j].Skill.Name)
	})
	return out
}

func statusRank(s Status) int {
	switch s {
	case StatusCandidate:
		return 0
	case StatusReview:
		return 1
	case StatusKeep:
		return 2
	case StatusProtected:
		return 3
	default:
		return 4
	}
}

func isProtected(skill scan.Skill, p Policy) bool {
	for _, harness := range p.ProtectedHarnesses {
		if strings.EqualFold(skill.Harness, harness) {
			return true
		}
	}
	patterns := p.ProtectedNameGlobs
	if len(patterns) == 0 {
		patterns = DefaultPolicy().ProtectedNameGlobs
	}
	name := strings.ToLower(skill.Name)
	for _, pattern := range patterns {
		pattern = strings.ToLower(pattern)
		matched, err := filepath.Match(pattern, name)
		if err == nil && matched {
			return true
		}
	}
	return false
}

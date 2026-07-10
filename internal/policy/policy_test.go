package policy

import (
	"testing"
	"time"

	"github.com/local/agent-skill-pruner/internal/scan"
)

func TestEvaluateMarksStaleBloatedSkillAsCandidate(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	skill := scan.Skill{
		Name:         "old-big-skill",
		Harness:      "hermes",
		Path:         "/tmp/old-big-skill",
		ManifestPath: "/tmp/old-big-skill/SKILL.md",
		Bytes:        2 * 1024 * 1024,
		Files:        120,
		LastModified: now.AddDate(0, 0, -120),
		Markers:      []string{"SKILL.md"},
	}
	assessment := Evaluate(skill, Policy{Now: now, StaleDays: 90, BloatBytes: 512 * 1024, BloatFiles: 80, CandidateScore: 60})
	if assessment.Status != StatusCandidate {
		t.Fatalf("status=%s want %s; %+v", assessment.Status, StatusCandidate, assessment)
	}
	if assessment.Score < 60 {
		t.Fatalf("score=%d want >=60", assessment.Score)
	}
	if !assessment.SafeToArchive {
		t.Fatalf("candidate should be safe to archive")
	}
}

func TestEvaluateProtectsCoreNames(t *testing.T) {
	skill := scan.Skill{Name: "system-core", Harness: "claude", LastModified: time.Now(), ManifestPath: "/x/SKILL.md"}
	assessment := Evaluate(skill, DefaultPolicy())
	if assessment.Status != StatusProtected {
		t.Fatalf("status=%s want protected", assessment.Status)
	}
	if assessment.SafeToArchive {
		t.Fatalf("protected skill should not be safe to archive")
	}
}

func TestEvaluateMarksSmallRecentSkillKeep(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	skill := scan.Skill{Name: "recent", Harness: "codex", Bytes: 1000, Files: 2, ManifestPath: "/x/SKILL.md", LastModified: now.AddDate(0, 0, -2), Markers: []string{"SKILL.md"}}
	assessment := Evaluate(skill, Policy{Now: now, StaleDays: 90, BloatBytes: 512 * 1024, BloatFiles: 80, CandidateScore: 60})
	if assessment.Status != StatusKeep {
		t.Fatalf("status=%s want keep; %+v", assessment.Status, assessment)
	}
}

func TestEvaluateAllSortsCandidateFirstByScore(t *testing.T) {
	now := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	skills := []scan.Skill{
		{Name: "keep", Harness: "h", Bytes: 1, Files: 1, ManifestPath: "/k/SKILL.md", LastModified: now, Markers: []string{"SKILL.md"}},
		{Name: "candidate", Harness: "h", Bytes: 10_000, Files: 10, LastModified: now.AddDate(0, 0, -20)},
	}
	assessments := EvaluateAll(skills, Policy{Now: now, StaleDays: 10, BloatBytes: 100, BloatFiles: 5, CandidateScore: 60})
	if len(assessments) != 2 {
		t.Fatalf("len=%d", len(assessments))
	}
	if assessments[0].Skill.Name != "candidate" {
		t.Fatalf("first=%s want candidate", assessments[0].Skill.Name)
	}
}

func TestProtectedHarness(t *testing.T) {
	skill := scan.Skill{Name: "normal", Harness: "prod", LastModified: time.Now(), ManifestPath: "/x/SKILL.md"}
	assessment := Evaluate(skill, Policy{ProtectedHarnesses: []string{"prod"}})
	if assessment.Status != StatusProtected {
		t.Fatalf("status=%s want protected", assessment.Status)
	}
}

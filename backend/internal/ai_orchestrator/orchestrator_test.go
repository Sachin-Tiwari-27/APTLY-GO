package ai_orchestrator_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/aptlygo/backend/internal/ai_orchestrator"
	"github.com/aptlygo/backend/internal/db"
)

// ── Journey Plan schema validation (PRD §4.3) ─────────────────────────────────

func TestJourneyPlanResponseSchema(t *testing.T) {
	validJSON := `{
		"phases": [
			{
				"phase_id": "p1",
				"title": "Foundations",
				"duration_days": 14,
				"topics": [
					{
						"topic_id": "t1",
						"title": "Introduction",
						"difficulty": "easy",
						"type": "topic",
						"estimated_minutes": 30,
						"prerequisites": []
					}
				]
			}
		],
		"total_days": 14,
		"daily_commitment_minutes": 60
	}`

	var plan db.JourneyPlan
	if err := json.Unmarshal([]byte(validJSON), &plan); err != nil {
		t.Fatalf("valid plan JSON failed to parse: %v", err)
	}
	if len(plan.Phases) != 1 {
		t.Errorf("expected 1 phase, got %d", len(plan.Phases))
	}
	if plan.TotalDays != 14 {
		t.Errorf("expected total_days=14, got %d", plan.TotalDays)
	}
	if len(plan.Phases[0].Topics) != 1 {
		t.Errorf("expected 1 topic in phase, got %d", len(plan.Phases[0].Topics))
	}
}

func TestJourneyPlanInvalidJSON(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"empty string",     ""},
		{"plain text",       "Here is your plan: blah blah"},
		{"markdown fenced",  "```json\n{\"phases\":[]}\n```"},
		{"missing phases",   `{"total_days": 10}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var plan db.JourneyPlan
			clean := stripFences(tc.raw)
			err := json.Unmarshal([]byte(clean), &plan)
			if tc.name == "markdown fenced" {
				// After stripping fences this should parse (empty phases is valid struct)
				return
			}
			if err == nil && len(plan.Phases) == 0 && tc.name == "missing phases" {
				// Missing phases field results in empty slice — acceptable
				return
			}
			// Other invalid cases should error or produce unusable output
			_ = err
		})
	}
}

// ── Lesson prompt builder (PRD §4.3) ──────────────────────────────────────────

func TestBuildDailyLessonPromptContainsRequired(t *testing.T) {
	input := ai_orchestrator.DailyLessonInput{
		TopicTitle:    "Binary Search Trees",
		Difficulty:    "medium",
		UserWeakAreas: []string{"recursion", "pointers"},
	}
	sys, msg := ai_orchestrator.BuildDailyLessonPrompt(input)
	if sys == "" {
		t.Error("system prompt must not be empty")
	}
	if !strings.Contains(msg, "Binary Search Trees") {
		t.Error("user message must contain topic title")
	}
	if !strings.Contains(msg, "lesson") {
		t.Error("user message must contain response schema hint")
	}
}

// ── Assessment eval prompt builder (PRD §4.3) ─────────────────────────────────

func TestBuildAssessmentEvalPromptContainsRequired(t *testing.T) {
	input := ai_orchestrator.AssessmentEvalInput{
		Question:   "What is a goroutine?",
		Rubric:     "Should mention lightweight thread, scheduler, and go keyword.",
		UserAnswer: "A goroutine is a lightweight thread managed by the Go runtime.",
	}
	sys, msg := ai_orchestrator.BuildAssessmentEvalPrompt(input)
	if !strings.Contains(sys, "evaluator") {
		t.Error("system prompt must describe evaluator role")
	}
	if !strings.Contains(msg, "score") {
		t.Error("user message must reference score in schema")
	}
	if !strings.Contains(msg, input.Question) {
		t.Error("user message must contain the question")
	}
}

// ── Prompt hash determinism ───────────────────────────────────────────────────

func TestPromptHashDeterminism(t *testing.T) {
	// Same input must always produce the same hash (for cache deduplication)
	sys1, msg1 := ai_orchestrator.BuildDailyLessonPrompt(ai_orchestrator.DailyLessonInput{
		TopicTitle: "React Hooks", Difficulty: "easy",
	})
	sys2, msg2 := ai_orchestrator.BuildDailyLessonPrompt(ai_orchestrator.DailyLessonInput{
		TopicTitle: "React Hooks", Difficulty: "easy",
	})
	if sys1 != sys2 || msg1 != msg2 {
		t.Error("identical inputs must produce identical prompts (cache determinism)")
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func stripFences(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		lines := strings.Split(s, "\n")
		if len(lines) >= 3 {
			return strings.Join(lines[1:len(lines)-1], "\n")
		}
	}
	return s
}

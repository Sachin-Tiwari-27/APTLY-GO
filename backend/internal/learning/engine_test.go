package learning_test

import (
	"testing"
)

// ── Adaptation logic tests (PRD §7.1) ─────────────────────────────────────────

func TestAdaptThresholds(t *testing.T) {
	cases := []struct {
		score    float64
		expected string
	}{
		{score: 45,  expected: "REINFORCE"},   // below pass threshold (70)
		{score: 69,  expected: "REINFORCE"},   // just below pass
		{score: 70,  expected: "CONTINUE"},    // exactly pass
		{score: 85,  expected: "CONTINUE"},    // between pass and mastery
		{score: 90,  expected: "ACCELERATE"},  // exactly mastery threshold
		{score: 100, expected: "ACCELERATE"},  // perfect score
	}

	for _, tc := range cases {
		t.Run("", func(t *testing.T) {
			action := adaptAction(tc.score)
			if action != tc.expected {
				t.Errorf("score=%.0f: expected %s, got %s", tc.score, tc.expected, action)
			}
		})
	}
}

// adaptAction mirrors the core logic in learning.Engine.Adapt without DB calls.
func adaptAction(score float64) string {
	const pass, mastery = 70.0, 90.0
	switch {
	case score < pass:
		return "REINFORCE"
	case score >= mastery:
		return "ACCELERATE"
	default:
		return "CONTINUE"
	}
}

// ── XP formula tests (PRD §10.2) ──────────────────────────────────────────────

func TestXPFormula(t *testing.T) {
	cases := []struct {
		difficulty string
		streak     int
		score      float64
		expected   int
	}{
		{difficulty: "easy",   streak: 0,  score: 80, expected: 50},        // base only
		{difficulty: "medium", streak: 0,  score: 80, expected: 75},        // base + diff bonus
		{difficulty: "hard",   streak: 0,  score: 80, expected: 100},       // base + max diff bonus
		{difficulty: "easy",   streak: 10, score: 80, expected: 100},       // base + streak bonus (capped)
		{difficulty: "medium", streak: 7,  score: 95, expected: int(float64(75+35) * 2 * 1.5)}, // trophy + streak_fire
	}

	for _, tc := range cases {
		t.Run("", func(t *testing.T) {
			got := calcXP(tc.difficulty, tc.streak, tc.score)
			if got != tc.expected {
				t.Errorf("diff=%s streak=%d score=%.0f: expected %d, got %d",
					tc.difficulty, tc.streak, tc.score, tc.expected, got)
			}
		})
	}
}

func calcXP(difficulty string, streak int, score float64) int {
	base := 50
	diffBonus := map[string]int{"easy": 0, "medium": 25, "hard": 50}[difficulty]

	streakBonus := streak * 5
	if streakBonus > 100 {
		streakBonus = 100
	}

	multiplier := 1.0
	if streak >= 7 {
		multiplier = 1.5
	}

	total := int(float64(base+diffBonus+streakBonus) * multiplier)
	if score >= 95 {
		total *= 2
	}
	return total
}

// ── Vehicle progression tests (PRD §10.3) ─────────────────────────────────────

func TestVehicleProgression(t *testing.T) {
	cases := []struct{ streak int; expected string }{
		{0, "tier_1"}, {4, "tier_1"}, {5, "tier_2"},
		{9, "tier_2"}, {10, "tier_3"}, {19, "tier_3"},
		{20, "tier_4"}, {100, "tier_4"},
	}
	for _, tc := range cases {
		got := vehicleForStreak(tc.streak)
		if got != tc.expected {
			t.Errorf("streak=%d: expected %s, got %s", tc.streak, tc.expected, got)
		}
	}
}

func vehicleForStreak(streak int) string {
	switch {
	case streak >= 20: return "tier_4"
	case streak >= 10: return "tier_3"
	case streak >= 5:  return "tier_2"
	default:           return "tier_1"
	}
}

// ── Downgrade tests ───────────────────────────────────────────────────────────

func TestVehicleDowngrade(t *testing.T) {
	cases := []struct{ in, expected string }{
		{"tier_4", "tier_3"},
		{"tier_3", "tier_2"},
		{"tier_2", "tier_1"},
		{"tier_1", "tier_1"},
	}
	for _, tc := range cases {
		got := downgrade(tc.in)
		if got != tc.expected {
			t.Errorf("in=%s: expected %s, got %s", tc.in, tc.expected, got)
		}
	}
}

func downgrade(v string) string {
	switch v {
	case "tier_4": return "tier_3"
	case "tier_3": return "tier_2"
	case "tier_2": return "tier_1"
	default:       return "tier_1"
	}
}

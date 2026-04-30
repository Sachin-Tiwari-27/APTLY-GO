package types

import (
	"time"

	"github.com/google/uuid"
)

// ── User ─────────────────────────────────────────────────────────────────────

type LearningPrefs struct {
	Style      string  `json:"style"`       // visual | reading | hands_on
	Format     string  `json:"format"`      // short | long
	DailyHours float64 `json:"daily_hours"`
	Timezone   string  `json:"timezone"`
	SkillLevel string  `json:"skill_level"` // beginner | intermediate | advanced
}

type User struct {
	ID             uuid.UUID     `json:"id"`
	Email          string        `json:"email"`
	Name           string        `json:"name"`
	LearningPrefs  LearningPrefs `json:"learning_prefs"`
	OnboardingDone bool          `json:"onboarding_done"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// ── Journey ───────────────────────────────────────────────────────────────────

type JourneyMode   = string
type JourneyStatus = string
type JourneyTheme  = string

const (
	ModeCustom  JourneyMode = "custom"
	ModeTeachMe JourneyMode = "teach_me"

	StatusDraft     JourneyStatus = "draft"
	StatusActive    JourneyStatus = "active"
	StatusPaused    JourneyStatus = "paused"
	StatusCompleted JourneyStatus = "completed"

	ThemeRainforest  JourneyTheme = "rainforest"
	ThemeDesert      JourneyTheme = "desert"
	ThemeIceMountain JourneyTheme = "ice_mountain"
	ThemeSpace       JourneyTheme = "space"
)

var Themes = []JourneyTheme{ThemeRainforest, ThemeDesert, ThemeIceMountain, ThemeSpace}

type Journey struct {
	ID        uuid.UUID     `json:"id"`
	UserID    uuid.UUID     `json:"user_id"`
	Title     string        `json:"title"`
	Goal      string        `json:"goal"`
	Mode      JourneyMode   `json:"mode"`
	Status    JourneyStatus `json:"status"`
	Theme     JourneyTheme  `json:"theme"`
	PlanJSON  *JourneyPlan  `json:"plan,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// ── Journey Plan (AI output) ──────────────────────────────────────────────────

type JourneyPlan struct {
	Phases                  []Phase `json:"phases"`
	TotalDays               int     `json:"total_days"`
	DailyCommitmentMinutes  int     `json:"daily_commitment_minutes"`
}

type Phase struct {
	PhaseID      string  `json:"phase_id"`
	Title        string  `json:"title"`
	DurationDays int     `json:"duration_days"`
	Topics       []Topic `json:"topics"`
}

type Topic struct {
	TopicID          string   `json:"topic_id"`
	Title            string   `json:"title"`
	Difficulty       string   `json:"difficulty"` // easy | medium | hard
	Type             string   `json:"type"`        // topic | assessment | milestone
	EstimatedMinutes int      `json:"estimated_minutes"`
	Prerequisites    []string `json:"prerequisites"`
}

// ── Node ─────────────────────────────────────────────────────────────────────

type NodeType   = string
type NodeStatus = string

const (
	NodeTopic      NodeType = "topic"
	NodeAssessment NodeType = "assessment"
	NodeMilestone  NodeType = "milestone"
	NodeEvent      NodeType = "event"
	NodeBoss       NodeType = "boss"

	NodeLocked     NodeStatus = "locked"
	NodeAvailable  NodeStatus = "available"
	NodeInProgress NodeStatus = "in_progress"
	NodeCompleted  NodeStatus = "completed"
	NodeFailed     NodeStatus = "failed"
	NodeSkipped    NodeStatus = "skipped"
)

type NodeRewards struct {
	XP    int `json:"xp"`
	Coins int `json:"coins"`
}

type Node struct {
	ID            uuid.UUID   `json:"id"`
	JourneyID     uuid.UUID   `json:"journey_id"`
	Type          NodeType    `json:"type"`
	Title         string      `json:"title"`
	Status        NodeStatus  `json:"status"`
	Difficulty    string      `json:"difficulty"`
	PositionX     int         `json:"position_x"`
	PositionY     int         `json:"position_y"`
	PhaseID       string      `json:"phase_id"`
	Prerequisites []uuid.UUID `json:"prerequisites"`
	Rewards       NodeRewards `json:"rewards"`
	Metadata      map[string]any `json:"metadata"`
	CreatedAt     time.Time   `json:"created_at"`
}

// ── Map ───────────────────────────────────────────────────────────────────────

type Edge struct {
	From uuid.UUID `json:"from"`
	To   uuid.UUID `json:"to"`
	Type string    `json:"type"` // default | reinforcement | challenge
}

type JourneyMap struct {
	JourneyID    uuid.UUID  `json:"journey_id"`
	Nodes        []Node     `json:"nodes"`
	Edges        []Edge     `json:"edges"`
	ActiveNodeID *uuid.UUID `json:"active_node_id"`
}

// ── Daily Task ────────────────────────────────────────────────────────────────

type DailyTaskStatus = string

const (
	DailyPending    DailyTaskStatus = "pending"
	DailyInProgress DailyTaskStatus = "in_progress"
	DailyCompleted  DailyTaskStatus = "completed"
	DailySkipped    DailyTaskStatus = "skipped"
)

type Lesson struct {
	Summary     string   `json:"summary"`
	KeyConcepts []string `json:"key_concepts"`
	Explanation string   `json:"explanation"`
	Examples    []string `json:"examples"`
}

type Practice struct {
	Prompt string   `json:"prompt"`
	Hints  []string `json:"hints"`
}

type DailyTasks struct {
	Lesson   Lesson   `json:"lesson"`
	Practice Practice `json:"practice"`
}

type DailyTask struct {
	ID            uuid.UUID       `json:"id"`
	JourneyID     uuid.UUID       `json:"journey_id"`
	NodeID        uuid.UUID       `json:"node_id"`
	ScheduledDate time.Time       `json:"scheduled_date"`
	Tasks         DailyTasks      `json:"tasks"`
	Status        DailyTaskStatus `json:"status"`
	CompletedAt   *time.Time      `json:"completed_at,omitempty"`
}

// ── Assessment ────────────────────────────────────────────────────────────────

type AssessmentType = string

const (
	AssessmentDaily    AssessmentType = "daily"
	AssessmentRecall   AssessmentType = "recall"
	AssessmentWeekly   AssessmentType = "weekly"
	AssessmentMonthly  AssessmentType = "monthly"
	AssessmentSurprise AssessmentType = "surprise"
	AssessmentCustom   AssessmentType = "custom"
)

type Question struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"` // multiple_choice | short_answer | fill_blank
	Text     string   `json:"text"`
	Options  []string `json:"options,omitempty"` // for multiple_choice
	Answer   string   `json:"answer,omitempty"`  // correct answer (not sent to client)
	Rubric   string   `json:"rubric,omitempty"`  // for AI grading
}

type Answer struct {
	QuestionID string `json:"question_id"`
	Value      string `json:"value"`
}

type AssessmentFeedback struct {
	Score           float64  `json:"score"`
	Pass            bool     `json:"pass"`
	Strengths       []string `json:"strengths"`
	Weaknesses      []string `json:"weaknesses"`
	Recommendations []string `json:"recommendations"`
	CorrectedAnswer *string  `json:"corrected_answer,omitempty"`
}

type Assessment struct {
	ID           uuid.UUID          `json:"id"`
	JourneyID    uuid.UUID          `json:"journey_id"`
	NodeID       uuid.UUID          `json:"node_id"`
	Type         AssessmentType     `json:"type"`
	Questions    []Question         `json:"questions"`
	UserAnswers  []Answer           `json:"user_answers,omitempty"`
	Score        *float64           `json:"score,omitempty"`
	AIFeedback   *AssessmentFeedback `json:"ai_feedback,omitempty"`
	AttemptCount int                `json:"attempt_count"`
	SubmittedAt  *time.Time         `json:"submitted_at,omitempty"`
	CreatedAt    time.Time          `json:"created_at"`
}

// ── Gamification ──────────────────────────────────────────────────────────────

type Avatar struct {
	Vehicle     string   `json:"vehicle"`
	Skin        string   `json:"skin"`
	Accessories []string `json:"accessories"`
}

type UserGamification struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	XPTotal        int        `json:"xp_total"`
	Level          int        `json:"level"`
	StreakDays     int        `json:"streak_days"`
	LongestStreak  int        `json:"longest_streak"`
	Coins          int        `json:"coins"`
	Avatar         Avatar     `json:"avatar"`
	LastActivityAt *time.Time `json:"last_activity_at,omitempty"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type GamificationEvent struct {
	Type    string         `json:"type"`    // trophy | storm | mystery_box | boss | streak_fire
	Payload map[string]any `json:"payload"`
}

// ── Learning Engine ───────────────────────────────────────────────────────────

type AdaptAction = string

const (
	ActionReinforce  AdaptAction = "REINFORCE"
	ActionAccelerate AdaptAction = "ACCELERATE"
	ActionContinue   AdaptAction = "CONTINUE"
)

type AdaptResult struct {
	Action     AdaptAction `json:"action"`
	InsertNode *Node       `json:"insert_node,omitempty"`
}

// ── API response helpers ──────────────────────────────────────────────────────

type ErrorResponse struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

type Dashboard struct {
	ProgressPct float64  `json:"progress_pct"`
	Streak      int      `json:"streak"`
	XP          int      `json:"xp"`
	Level       int      `json:"level"`
	SkillGaps   []string `json:"skill_gaps"`
	ScoreTrend  []float64 `json:"score_trend"`
}

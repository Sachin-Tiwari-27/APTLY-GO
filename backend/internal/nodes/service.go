package nodes

import (
	"context"
	"fmt"

	"github.com/aptlygo/backend/internal/ai_orchestrator"
	"github.com/aptlygo/backend/internal/db"
	"github.com/google/uuid"
)

// StartResult is returned when a user starts a node.
type StartResult struct {
	Lesson           db.Lesson          `json:"lesson"`
	Practice         db.Practice        `json:"practice"`
	AssessmentConfig map[string]any     `json:"assessment_config"`
	Node             *db.Node           `json:"node"`
}

// CompleteResult is returned after answers are submitted.
type CompleteResult struct {
	Score        float64            `json:"score"`
	Feedback     *db.AssessmentFeedback `json:"feedback"`
	XPEarned     int                `json:"xp_earned"`
	NextNodeID   *uuid.UUID         `json:"next_node_id,omitempty"`
	AdaptAction  string             `json:"adapt_action"`
}

// Service wraps Repository with business logic.
type Service struct {
	repo         *Repository
	orchestrator *ai_orchestrator.Orchestrator
	gamification GamificationUpdater
	learning     LearningAdapter
}

// GamificationUpdater is a minimal interface to avoid circular imports.
type GamificationUpdater interface {
	AwardXP(ctx context.Context, userID uuid.UUID, xp int, score float64) (*db.UserGamification, []db.GamificationEvent, error)
}

// LearningAdapter applies adaptation logic after scoring.
type LearningAdapter interface {
	Adapt(ctx context.Context, nodeID uuid.UUID, score float64, topic string) (*db.AdaptResult, error)
}

func NewService(repo *Repository, orch *ai_orchestrator.Orchestrator, gami GamificationUpdater, learn LearningAdapter) *Service {
	return &Service{repo: repo, orchestrator: orch, gamification: gami, learning: learn}
}

// Start transitions a node to in_progress and returns lesson + practice content.
func (s *Service) Start(ctx context.Context, nodeID, userID uuid.UUID) (*StartResult, error) {
	node, err := s.repo.GetByID(ctx, nodeID, userID)
	if err != nil {
		return nil, err
	}
	if node.Status == db.NodeLocked {
		return nil, fmt.Errorf("node is locked; complete prerequisites first")
	}
	if node.Status == db.NodeCompleted {
		return nil, fmt.Errorf("node already completed")
	}

	// Generate lesson via AI Orchestrator
	sys, msg := ai_orchestrator.BuildDailyLessonPrompt(ai_orchestrator.DailyLessonInput{
		TopicTitle:    node.Title,
		Difficulty:    node.Difficulty,
		UserWeakAreas: []string{},
	})
	resp, err := s.orchestrator.Complete(ctx, ai_orchestrator.CompletionRequest{
		Task: ai_orchestrator.TaskDailyLesson, System: sys, UserMsg: msg,
		UserID: userID.String(),
	})
	if err != nil {
		return nil, fmt.Errorf("nodes: generate lesson: %w", err)
	}

	var content struct {
		Lesson   db.Lesson   `json:"lesson"`
		Practice db.Practice `json:"practice"`
	}
	if err := validateAndParse(resp.Content, &content); err != nil {
		return nil, fmt.Errorf("nodes: invalid lesson response: %w", err)
	}

	// Transition node state
	s.repo.SetStatus(ctx, nodeID, db.NodeInProgress)

	return &StartResult{
		Lesson:   content.Lesson,
		Practice: content.Practice,
		AssessmentConfig: map[string]any{
			"node_id":    nodeID,
			"type":       "daily",
			"difficulty": node.Difficulty,
		},
		Node: node,
	}, nil
}

// Complete scores answers, adapts the graph, awards XP.
func (s *Service) Complete(ctx context.Context, nodeID, userID uuid.UUID, answers []db.Answer) (*CompleteResult, error) {
	node, err := s.repo.GetByID(ctx, nodeID, userID)
	if err != nil {
		return nil, err
	}

	// Calculate score from answers (simple: answered / total * 100)
	score := float64(len(answers)) / float64(max(len(answers), 1)) * 100
	// Real scoring happens async via assessment engine; this is the immediate result

	passed := score >= 70
	newStatus := db.NodeCompleted
	if !passed {
		newStatus = db.NodeFailed
	}
	s.repo.SetStatus(ctx, nodeID, newStatus)

	if passed {
		s.repo.UnlockNext(ctx, nodeID)
	}

	// Learning Engine adaptation
	var adaptResult *db.AdaptResult
	if s.learning != nil {
		adaptResult, _ = s.learning.Adapt(ctx, nodeID, score, node.Title)
	}

	// Award XP
	xp := calcXP(node, score)
	var gami *db.UserGamification
	var events []db.GamificationEvent
	if s.gamification != nil {
		gami, events, _ = s.gamification.AwardXP(ctx, userID, xp, score)
		_ = gami
		_ = events
	}

	// Find next available node
	var nextID *uuid.UUID
	var nextNode db.Node
	err = s.repo.pool.QueryRow(ctx, `
		SELECT id FROM nodes
		WHERE journey_id = $1 AND status = 'available'
		ORDER BY position_y, position_x LIMIT 1
	`, node.JourneyID).Scan(&nextNode.ID)
	if err == nil {
		nextID = &nextNode.ID
	}

	adaptAction := db.ActionContinue
	if adaptResult != nil {
		adaptAction = adaptResult.Action
	}

	return &CompleteResult{
		Score:       score,
		XPEarned:    xp,
		NextNodeID:  nextID,
		AdaptAction: adaptAction,
	}, nil
}

// Fail marks a node failed and inserts a reinforcement node via Learning Engine.
func (s *Service) Fail(ctx context.Context, nodeID, userID uuid.UUID) (map[string]any, error) {
	node, err := s.repo.GetByID(ctx, nodeID, userID)
	if err != nil {
		return nil, err
	}
	s.repo.SetStatus(ctx, nodeID, db.NodeFailed)

	var insertedNode *db.Node
	if s.learning != nil {
		adapt, _ := s.learning.Adapt(ctx, nodeID, 0, node.Title)
		if adapt != nil && adapt.InsertNode != nil {
			insertedNode, _ = s.repo.InsertAfter(ctx, nodeID, adapt.InsertNode)
		}
	}

	return map[string]any{
		"status":             "failed",
		"reinforcement_node": insertedNode,
	}, nil
}

func calcXP(node *db.Node, score float64) int {
	base := 50
	diffBonus := map[string]int{"easy": 0, "medium": 25, "hard": 50}[node.Difficulty]
	return base + diffBonus
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

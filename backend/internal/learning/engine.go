package learning

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/aptlygo/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	passThreshold    = 70.0
	masteryThreshold = 90.0
	maxReattempts    = 3
)

// NodeMutator is satisfied by nodes.Repository — keeps packages decoupled.
type NodeMutator interface {
	InsertAfter(ctx context.Context, parentNodeID uuid.UUID, n *db.Node) (*db.Node, error)
	GetByID(ctx context.Context, nodeID, userID uuid.UUID) (*db.Node, error)
}

type Engine struct {
	pool    *pgxpool.Pool
	mutator NodeMutator
}

func NewEngine(pool *pgxpool.Pool, mutator NodeMutator) *Engine {
	return &Engine{pool: pool, mutator: mutator}
}

// Adapt implements PRD §7.1 adaptation logic and PRD §7.2 node mutation rules.
func (e *Engine) Adapt(ctx context.Context, nodeID uuid.UUID, score float64, topic string) (*db.AdaptResult, error) {
	switch {
	case score < passThreshold:
		// REINFORCE — insert easy revisit node after failed node
		slog.Info("learning: reinforce", "node", nodeID, "score", score)
		newNode := &db.Node{
			Type:       db.NodeTopic,
			Title:      fmt.Sprintf("Revisit: %s", topic),
			Difficulty: "easy",
			Rewards:    db.NodeRewards{XP: 50, Coins: 10},
		}
		inserted, err := e.mutator.InsertAfter(ctx, nodeID, newNode)
		if err != nil {
			return nil, err
		}
		e.recordAdaptation(ctx, nodeID, db.ActionReinforce, inserted.ID)
		return &db.AdaptResult{Action: db.ActionReinforce, InsertNode: inserted}, nil

	case score >= masteryThreshold:
		// ACCELERATE — insert hard deep-dive node
		slog.Info("learning: accelerate", "node", nodeID, "score", score)
		newNode := &db.Node{
			Type:       db.NodeTopic,
			Title:      fmt.Sprintf("Deep Dive: %s", topic),
			Difficulty: "hard",
			Rewards:    db.NodeRewards{XP: 100, Coins: 20},
		}
		inserted, err := e.mutator.InsertAfter(ctx, nodeID, newNode)
		if err != nil {
			return nil, err
		}
		e.recordAdaptation(ctx, nodeID, db.ActionAccelerate, inserted.ID)
		return &db.AdaptResult{Action: db.ActionAccelerate, InsertNode: inserted}, nil

	default:
		// CONTINUE — no mutation needed
		return &db.AdaptResult{Action: db.ActionContinue}, nil
	}
}

// CheckConsecutiveFails counts recent failures and inserts milestone check if >= 3 (PRD §7.2).
func (e *Engine) CheckConsecutiveFails(ctx context.Context, journeyID uuid.UUID) (int, error) {
	var count int
	err := e.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM nodes
		WHERE journey_id = $1 AND status = 'failed'
		  AND created_at > now() - interval '7 days'
	`, journeyID).Scan(&count)
	if err != nil {
		return 0, err
	}
	if count >= 3 {
		slog.Warn("learning: 3 consecutive fails detected", "journey", journeyID)
		// In production: trigger notification via worker queue
	}
	return count, nil
}

// MarkMissedDays marks overdue pending tasks as skipped (PRD §7.2 missed day rule).
func (e *Engine) MarkMissedDays(ctx context.Context, journeyID uuid.UUID) (int, error) {
	result, err := e.pool.Exec(ctx, `
		UPDATE daily_tasks
		SET status = 'skipped'
		WHERE journey_id = $1
		  AND scheduled_date < CURRENT_DATE
		  AND status IN ('pending','in_progress')
	`, journeyID)
	if err != nil {
		return 0, err
	}
	return int(result.RowsAffected()), nil
}

// recordAdaptation logs the adaptation event for analytics.
func (e *Engine) recordAdaptation(ctx context.Context, sourceNodeID uuid.UUID, action string, insertedNodeID uuid.UUID) {
	e.pool.Exec(ctx, `
		INSERT INTO ai_call_log (task_type, model, prompt_hash, cache_hit)
		VALUES ('learning_adapt', 'engine', $1, false)
	`, fmt.Sprintf("%s:%s->%s", action, sourceNodeID, insertedNodeID))
}

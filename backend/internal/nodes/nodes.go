package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aptlygo/backend/internal/db"
	"github.com/aptlygo/backend/internal/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ── Repository ────────────────────────────────────────────────────────────────

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

// CreateFromPlan implements the map generation algorithm (PRD §9.4).
func (r *Repository) CreateFromPlan(ctx context.Context, journeyID uuid.UUID, plan *db.JourneyPlan) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// topicIDToNodeID maps plan topic_id → generated UUID for prerequisite wiring
	topicIDToNodeID := map[string]uuid.UUID{}
	count := 0
	firstNode := true

	for phaseIdx, phase := range plan.Phases {
		colX := phaseIdx * 300 // phase columns spaced 300px apart

		for topicIdx, topic := range phase.Topics {
			nodeID := uuid.New()
			topicIDToNodeID[topic.TopicID] = nodeID

			status := db.NodeLocked
			if firstNode {
				status = db.NodeAvailable
				firstNode = false
			}

			nodeType := db.NodeTopic
			switch topic.Type {
			case "assessment":
				nodeType = db.NodeAssessment
			case "milestone":
				nodeType = db.NodeMilestone
			}

			posX := colX
			posY := topicIdx * 120

			xp := xpForDifficulty(topic.Difficulty)
			rewards, _ := json.Marshal(db.NodeRewards{XP: xp, Coins: xp / 5})

			prereqs := buildPrereqs(topic.Prerequisites, topicIDToNodeID)
			prereqsJSON, _ := json.Marshal(prereqs)

			_, err := tx.Exec(ctx, `
				INSERT INTO nodes (id, journey_id, type, title, status, difficulty,
					position_x, position_y, phase_id, prerequisites, rewards, metadata)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::uuid[],$11,$12)
			`, nodeID, journeyID, nodeType, topic.Title, status, topic.Difficulty,
				posX, posY, phase.PhaseID,
				prereqsJSON, rewards,
				fmt.Sprintf(`{"estimated_minutes":%d,"topic_id":"%s"}`, topic.EstimatedMinutes, topic.TopicID),
			)
			if err != nil {
				return 0, fmt.Errorf("nodes: insert: %w", err)
			}
			count++
		}

		// Insert milestone at end of each phase
		milestoneID := uuid.New()
		milestoneX := colX
		milestoneY := len(phase.Topics) * 120
		milestoneRewards, _ := json.Marshal(db.NodeRewards{XP: 200, Coins: 40})

		// milestone prerequisites = last topic of this phase
		var lastPrereq []uuid.UUID
		if len(phase.Topics) > 0 {
			lastTopicID := phase.Topics[len(phase.Topics)-1].TopicID
			if nid, ok := topicIDToNodeID[lastTopicID]; ok {
				lastPrereq = []uuid.UUID{nid}
			}
		}
		lastPrereqJSON, _ := json.Marshal(lastPrereq)

		tx.Exec(ctx, `
			INSERT INTO nodes (id, journey_id, type, title, status, difficulty,
				position_x, position_y, phase_id, prerequisites, rewards, metadata)
			VALUES ($1,$2,'milestone',$3,'locked','medium',$4,$5,$6,$7::uuid[],$8,'{}')
		`, milestoneID, journeyID,
			fmt.Sprintf("Phase %d Complete: %s", phaseIdx+1, phase.Title),
			milestoneX, milestoneY, phase.PhaseID, lastPrereqJSON, milestoneRewards,
		)
		count++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return count, nil
}

// GetMap returns nodes + edges for the Journey Map (PRD §9).
func (r *Repository) GetMap(ctx context.Context, journeyID, userID uuid.UUID) (*db.JourneyMap, error) {
	// Verify user owns this journey
	var ownerID uuid.UUID
	err := r.pool.QueryRow(ctx, `SELECT user_id FROM journeys WHERE id=$1`, journeyID).Scan(&ownerID)
	if err != nil || ownerID != userID {
		return nil, fmt.Errorf("nodes: journey not found")
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, journey_id, type, title, status, difficulty,
			position_x, position_y, phase_id, prerequisites, rewards, metadata, created_at
		FROM nodes WHERE journey_id = $1 ORDER BY position_y, position_x
	`, journeyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodeList []db.Node
	for rows.Next() {
		var n db.Node
		var prereqJSON, rewardsJSON, metaJSON []byte
		err := rows.Scan(
			&n.ID, &n.JourneyID, &n.Type, &n.Title, &n.Status, &n.Difficulty,
			&n.PositionX, &n.PositionY, &n.PhaseID, &prereqJSON, &rewardsJSON, &metaJSON, &n.CreatedAt,
		)
		if err != nil {
			continue
		}
		json.Unmarshal(prereqJSON, &n.Prerequisites)
		json.Unmarshal(rewardsJSON, &n.Rewards)
		json.Unmarshal(metaJSON, &n.Metadata)
		nodeList = append(nodeList, n)
	}

	// Build edges from prerequisites
	edges := buildEdges(nodeList)

	// Find active node: first available node scheduled for today
	var activeNodeID *uuid.UUID
	err = r.pool.QueryRow(ctx, `
		SELECT dt.node_id FROM daily_tasks dt
		JOIN nodes n ON n.id = dt.node_id
		WHERE dt.journey_id = $1 AND dt.scheduled_date = CURRENT_DATE
		  AND dt.status IN ('pending','in_progress')
		LIMIT 1
	`, journeyID).Scan(&activeNodeID)
	// ignore not-found — activeNodeID stays nil

	return &db.JourneyMap{
		JourneyID:    journeyID,
		Nodes:        nodeList,
		Edges:        edges,
		ActiveNodeID: activeNodeID,
	}, nil
}

func (r *Repository) GetByID(ctx context.Context, nodeID, userID uuid.UUID) (*db.Node, error) {
	var n db.Node
	var prereqJSON, rewardsJSON, metaJSON []byte
	err := r.pool.QueryRow(ctx, `
		SELECT n.id, n.journey_id, n.type, n.title, n.status, n.difficulty,
			n.position_x, n.position_y, n.phase_id, n.prerequisites, n.rewards, n.metadata, n.created_at
		FROM nodes n
		JOIN journeys j ON j.id = n.journey_id
		WHERE n.id = $1 AND j.user_id = $2
	`, nodeID, userID).Scan(
		&n.ID, &n.JourneyID, &n.Type, &n.Title, &n.Status, &n.Difficulty,
		&n.PositionX, &n.PositionY, &n.PhaseID, &prereqJSON, &rewardsJSON, &metaJSON, &n.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("nodes: not found")
	}
	json.Unmarshal(prereqJSON, &n.Prerequisites)
	json.Unmarshal(rewardsJSON, &n.Rewards)
	json.Unmarshal(metaJSON, &n.Metadata)
	return &n, nil
}

func (r *Repository) SetStatus(ctx context.Context, nodeID uuid.UUID, status db.NodeStatus) error {
	_, err := r.pool.Exec(ctx, `UPDATE nodes SET status=$1 WHERE id=$2`, status, nodeID)
	return err
}

// InsertAfter inserts a new node immediately after parentNodeID (used by Learning Engine).
func (r *Repository) InsertAfter(ctx context.Context, parentNodeID uuid.UUID, n *db.Node) (*db.Node, error) {
	var parent db.Node
	var prereqJSON []byte
	r.pool.QueryRow(ctx, `
		SELECT journey_id, position_x, position_y, phase_id FROM nodes WHERE id=$1
	`, parentNodeID).Scan(&parent.JourneyID, &parent.PositionX, &parent.PositionY, &parent.PhaseID)

	// Shift existing nodes below down
	r.pool.Exec(ctx, `
		UPDATE nodes SET position_y = position_y + 120
		WHERE journey_id=$1 AND position_y > $2
	`, parent.JourneyID, parent.PositionY)

	newID := uuid.New()
	prereqs := []uuid.UUID{parentNodeID}
	prereqJSON, _ = json.Marshal(prereqs)
	rewards, _ := json.Marshal(n.Rewards)

	_, err := r.pool.Exec(ctx, `
		INSERT INTO nodes (id, journey_id, type, title, status, difficulty,
			position_x, position_y, phase_id, prerequisites, rewards, metadata)
		VALUES ($1,$2,$3,$4,'available',$5,$6,$7,$8,$9::uuid[],$10,'{}')
	`, newID, parent.JourneyID, n.Type, n.Title, n.Difficulty,
		parent.PositionX, parent.PositionY+120, parent.PhaseID, prereqJSON, rewards,
	)
	if err != nil {
		return nil, err
	}
	n.ID = newID
	n.JourneyID = parent.JourneyID
	n.Status = db.NodeAvailable
	return n, nil
}

// UnlockNext sets all directly dependent locked nodes to available.
func (r *Repository) UnlockNext(ctx context.Context, completedNodeID uuid.UUID) error {
	// Find nodes whose prerequisites are all completed
	rows, err := r.pool.Query(ctx, `
		SELECT id, prerequisites FROM nodes
		WHERE journey_id = (SELECT journey_id FROM nodes WHERE id=$1)
		  AND status = 'locked'
		  AND $1 = ANY(prerequisites)
	`, completedNodeID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var nid uuid.UUID
		var prereqJSON []byte
		rows.Scan(&nid, &prereqJSON)
		var prereqs []uuid.UUID
		json.Unmarshal(prereqJSON, &prereqs)
		if allCompleted(r, context.Background(), prereqs) {
			r.pool.Exec(context.Background(), `UPDATE nodes SET status='available' WHERE id=$1`, nid)
		}
	}
	return nil
}

func allCompleted(r *Repository, ctx context.Context, ids []uuid.UUID) bool {
	for _, id := range ids {
		var status string
		r.pool.QueryRow(ctx, `SELECT status FROM nodes WHERE id=$1`, id).Scan(&status)
		if status != db.NodeCompleted {
			return false
		}
	}
	return true
}

// ── Handler ───────────────────────────────────────────────────────────────────

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(mux *http.ServeMux, authMw func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/nodes/{id}/start", authMw(http.HandlerFunc(h.handleStart)))
	mux.Handle("POST /api/v1/nodes/{id}/complete", authMw(http.HandlerFunc(h.handleComplete)))
	mux.Handle("POST /api/v1/nodes/{id}/fail", authMw(http.HandlerFunc(h.handleFail)))
}

func (h *Handler) handleStart(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	nid, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "invalid node id")
		return
	}
	result, err := h.svc.Start(r.Context(), nid, uid)
	if err != nil {
		writeError(w, 422, err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (h *Handler) handleComplete(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	nid, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "invalid node id")
		return
	}
	var req struct {
		Answers []db.Answer `json:"answers"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	result, err := h.svc.Complete(r.Context(), nid, uid, req.Answers)
	if err != nil {
		writeError(w, 422, err.Error())
		return
	}
	writeJSON(w, 200, result)
}

func (h *Handler) handleFail(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	nid, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "invalid node id")
		return
	}
	result, err := h.svc.Fail(r.Context(), nid, uid)
	if err != nil {
		writeError(w, 422, err.Error())
		return
	}
	writeJSON(w, 200, result)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func buildEdges(nodes []db.Node) []db.Edge {
	var edges []db.Edge
	for _, n := range nodes {
		for _, prereq := range n.Prerequisites {
			edges = append(edges, db.Edge{From: prereq, To: n.ID, Type: "default"})
		}
	}
	return edges
}

func buildPrereqs(topicPrereqs []string, mapping map[string]uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, tid := range topicPrereqs {
		if nid, ok := mapping[tid]; ok {
			out = append(out, nid)
		}
	}
	return out
}

func xpForDifficulty(diff string) int {
	switch diff {
	case "hard":
		return 100
	case "medium":
		return 75
	default:
		return 50
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(db.ErrorResponse{
		Type: "https://aptlygo.dev/errors/request", Title: http.StatusText(status),
		Status: status, Detail: detail,
	})
}

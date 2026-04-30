package daily

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aptlygo/backend/internal/ai_orchestrator"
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

func (r *Repository) GetTodayTask(ctx context.Context, journeyID uuid.UUID) (*db.DailyTask, error) {
	var t db.DailyTask
	var tasksJSON []byte
	today := time.Now().Format("2006-01-02")
	err := r.pool.QueryRow(ctx, `
		SELECT id, journey_id, node_id, scheduled_date, tasks, status, completed_at
		FROM daily_tasks
		WHERE journey_id=$1 AND scheduled_date=$2
		ORDER BY created_at ASC LIMIT 1
	`, journeyID, today).Scan(
		&t.ID, &t.JourneyID, &t.NodeID, &t.ScheduledDate,
		&tasksJSON, &t.Status, &t.CompletedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("daily: no task for today")
	}
	json.Unmarshal(tasksJSON, &t.Tasks)
	return &t, nil
}

func (r *Repository) Create(ctx context.Context, journeyID, nodeID uuid.UUID, tasks db.DailyTasks) (*db.DailyTask, error) {
	tasksJSON, _ := json.Marshal(tasks)
	today := time.Now().Format("2006-01-02")
	var t db.DailyTask
	err := r.pool.QueryRow(ctx, `
		INSERT INTO daily_tasks (journey_id, node_id, scheduled_date, tasks)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (node_id, scheduled_date) DO UPDATE SET tasks = EXCLUDED.tasks
		RETURNING id, journey_id, node_id, scheduled_date, tasks, status
	`, journeyID, nodeID, today, tasksJSON).Scan(
		&t.ID, &t.JourneyID, &t.NodeID, &t.ScheduledDate, &tasksJSON, &t.Status,
	)
	if err != nil {
		return nil, fmt.Errorf("daily: create: %w", err)
	}
	json.Unmarshal(tasksJSON, &t.Tasks)
	return &t, nil
}

func (r *Repository) Complete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE daily_tasks SET status='completed', completed_at=now() WHERE id=$1
	`, id)
	return err
}

func (r *Repository) GetActiveNode(ctx context.Context, journeyID uuid.UUID) (*uuid.UUID, error) {
	// Find earliest available node (PRD §9.5 daily auto-focus)
	var nodeID uuid.UUID
	err := r.pool.QueryRow(ctx, `
		SELECT n.id FROM nodes n
		WHERE n.journey_id=$1 AND n.status='available'
		ORDER BY n.position_y, n.position_x LIMIT 1
	`, journeyID).Scan(&nodeID)
	if err != nil {
		return nil, fmt.Errorf("daily: no active node")
	}
	return &nodeID, nil
}

// ── Service ───────────────────────────────────────────────────────────────────

type Service struct {
	repo         *Repository
	orchestrator *ai_orchestrator.Orchestrator
}

func NewService(repo *Repository, orch *ai_orchestrator.Orchestrator) *Service {
	return &Service{repo: repo, orchestrator: orch}
}

// GetOrGenerate returns today's task; generates one if it doesn't exist (PRD §6.3).
func (s *Service) GetOrGenerate(ctx context.Context, journeyID, nodeID uuid.UUID, nodeTitle, difficulty string, weakAreas []string) (*db.DailyTask, error) {
	// Return existing task if already generated
	if existing, err := s.repo.GetTodayTask(ctx, journeyID); err == nil {
		return existing, nil
	}

	// Generate lesson content via AI Orchestrator
	sys, msg := ai_orchestrator.BuildDailyLessonPrompt(ai_orchestrator.DailyLessonInput{
		TopicTitle:    nodeTitle,
		Difficulty:    difficulty,
		UserWeakAreas: weakAreas,
	})
	resp, err := s.orchestrator.Complete(ctx, ai_orchestrator.CompletionRequest{
		Task: ai_orchestrator.TaskDailyLesson, System: sys, UserMsg: msg,
	})
	if err != nil {
		return nil, fmt.Errorf("daily: generate lesson: %w", err)
	}

	var content struct {
		Lesson   db.Lesson   `json:"lesson"`
		Practice db.Practice `json:"practice"`
	}
	if err := json.Unmarshal([]byte(resp.Content), &content); err != nil {
		return nil, fmt.Errorf("daily: parse lesson: %w", err)
	}

	tasks := db.DailyTasks{
		Lesson:   content.Lesson,
		Practice: content.Practice,
	}

	return s.repo.Create(ctx, journeyID, nodeID, tasks)
}

// ── Handler ───────────────────────────────────────────────────────────────────

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(mux *http.ServeMux, authMw func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/daily/generate", authMw(http.HandlerFunc(h.handleGenerate)))
	mux.Handle("GET /api/v1/daily/{journeyId}/today", authMw(http.HandlerFunc(h.handleToday)))
	mux.Handle("POST /api/v1/daily/{id}/complete", authMw(http.HandlerFunc(h.handleComplete)))
}

func (h *Handler) handleGenerate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		JourneyID  string   `json:"journey_id"`
		NodeID     string   `json:"node_id"`
		NodeTitle  string   `json:"node_title"`
		Difficulty string   `json:"difficulty"`
		WeakAreas  []string `json:"weak_areas"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	jid, _ := uuid.Parse(req.JourneyID)
	nid, _ := uuid.Parse(req.NodeID)
	task, err := h.svc.GetOrGenerate(r.Context(), jid, nid, req.NodeTitle, req.Difficulty, req.WeakAreas)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, task)
}

func (h *Handler) handleToday(w http.ResponseWriter, r *http.Request) {
	jid, err := uuid.Parse(r.PathValue("journeyId"))
	if err != nil {
		writeError(w, 400, "invalid journey id")
		return
	}
	task, err := h.svc.repo.GetTodayTask(r.Context(), jid)
	if err != nil {
		// No task yet — return 404, frontend will call generate
		writeError(w, 404, "no task for today")
		return
	}
	writeJSON(w, 200, task)
}

func (h *Handler) handleComplete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "invalid task id")
		return
	}
	if err := h.svc.repo.Complete(r.Context(), id); err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "completed"})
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

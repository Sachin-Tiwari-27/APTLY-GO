package journeys

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"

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

func (r *Repository) Create(ctx context.Context, userID uuid.UUID, title, goal, mode, theme string) (*db.Journey, error) {
	j := &db.Journey{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO journeys (user_id, title, goal, mode, theme)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, title, goal, mode, status, theme, created_at, updated_at
	`, userID, title, goal, mode, theme).Scan(
		&j.ID, &j.UserID, &j.Title, &j.Goal, &j.Mode, &j.Status, &j.Theme, &j.CreatedAt, &j.UpdatedAt,
	)
	return j, err
}

func (r *Repository) GetByID(ctx context.Context, id, userID uuid.UUID) (*db.Journey, error) {
	j := &db.Journey{}
	var planJSON []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, title, goal, mode, status, theme, plan_json, created_at, updated_at
		FROM journeys WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(
		&j.ID, &j.UserID, &j.Title, &j.Goal, &j.Mode, &j.Status, &j.Theme,
		&planJSON, &j.CreatedAt, &j.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("journeys: get: %w", err)
	}
	if planJSON != nil {
		var plan db.JourneyPlan
		json.Unmarshal(planJSON, &plan)
		j.PlanJSON = &plan
	}
	return j, nil
}

func (r *Repository) ListByUser(ctx context.Context, userID uuid.UUID) ([]db.Journey, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, title, goal, mode, status, theme, created_at, updated_at
		FROM journeys WHERE user_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []db.Journey
	for rows.Next() {
		var j db.Journey
		rows.Scan(&j.ID, &j.UserID, &j.Title, &j.Goal, &j.Mode, &j.Status, &j.Theme, &j.CreatedAt, &j.UpdatedAt)
		out = append(out, j)
	}
	return out, nil
}

func (r *Repository) SavePlan(ctx context.Context, id uuid.UUID, plan *db.JourneyPlan) error {
	b, _ := json.Marshal(plan)
	_, err := r.pool.Exec(ctx, `
		UPDATE journeys SET plan_json = $1, updated_at = now() WHERE id = $2
	`, b, id)
	return err
}

func (r *Repository) Activate(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE journeys SET status = 'active', updated_at = now() WHERE id = $1
	`, id)
	return err
}

// ── Service ───────────────────────────────────────────────────────────────────

type Service struct {
	repo        *Repository
	nodesRepo   NodeCreator
	orchestrator *ai_orchestrator.Orchestrator
}

// NodeCreator is a minimal interface so journeys can create nodes without
// a circular import on the nodes package.
type NodeCreator interface {
	CreateFromPlan(ctx context.Context, journeyID uuid.UUID, plan *db.JourneyPlan) (int, error)
	GetMap(ctx context.Context, journeyID, userID uuid.UUID) (*db.JourneyMap, error)
}

func NewService(repo *Repository, nodes NodeCreator, orch *ai_orchestrator.Orchestrator) *Service {
	return &Service{repo: repo, nodesRepo: nodes, orchestrator: orch}
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, goal, mode string, hoursPerDay float64, targetDays int) (*db.Journey, *db.JourneyPlan, error) {
	theme := db.Themes[rand.Intn(len(db.Themes))]
	title := fmt.Sprintf("Journey: %s", truncate(goal, 50))

	j, err := s.repo.Create(ctx, userID, title, goal, mode, theme)
	if err != nil {
		return nil, nil, fmt.Errorf("journeys: create: %w", err)
	}

	// Always generate an AI plan (user can edit it before confirming)
	skillLevel := "intermediate" // TODO: read from user prefs
	sys, msg := ai_orchestrator.BuildJourneyPlanPrompt(ai_orchestrator.JourneyPlanInput{
		Goal: goal, SkillLevel: skillLevel,
		HoursPerDay: hoursPerDay, TargetDays: targetDays,
	})
	resp, err := s.orchestrator.Complete(ctx, ai_orchestrator.CompletionRequest{
		Task: ai_orchestrator.TaskJourneyPlan, System: sys, UserMsg: msg,
		UserID: userID.String(),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("journeys: ai plan: %w", err)
	}

	var plan db.JourneyPlan
	if err := json.Unmarshal([]byte(resp.Content), &plan); err != nil {
		return nil, nil, fmt.Errorf("journeys: parse plan: %w", err)
	}
	if err := s.repo.SavePlan(ctx, j.ID, &plan); err != nil {
		return nil, nil, err
	}
	j.PlanJSON = &plan
	return j, &plan, nil
}

func (s *Service) ConfirmPlan(ctx context.Context, journeyID, userID uuid.UUID, plan *db.JourneyPlan) (int, error) {
	if plan.TotalDays > 365 {
		return 0, fmt.Errorf("plan exceeds 365 days; please split into multiple journeys")
	}
	if err := s.repo.SavePlan(ctx, journeyID, plan); err != nil {
		return 0, err
	}
	n, err := s.nodesRepo.CreateFromPlan(ctx, journeyID, plan)
	if err != nil {
		return 0, err
	}
	if err := s.repo.Activate(ctx, journeyID); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *Service) GetByID(ctx context.Context, id, userID uuid.UUID) (*db.Journey, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *Service) ListByUser(ctx context.Context, userID uuid.UUID) ([]db.Journey, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *Service) GetMap(ctx context.Context, journeyID, userID uuid.UUID) (*db.JourneyMap, error) {
	return s.nodesRepo.GetMap(ctx, journeyID, userID)
}

// ── Handler ───────────────────────────────────────────────────────────────────

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(mux *http.ServeMux, authMw func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/journeys", authMw(http.HandlerFunc(h.handleCreate)))
	mux.Handle("GET /api/v1/journeys", authMw(http.HandlerFunc(h.handleList)))
	mux.Handle("GET /api/v1/journeys/{id}", authMw(http.HandlerFunc(h.handleGet)))
	mux.Handle("PUT /api/v1/journeys/{id}/plan", authMw(http.HandlerFunc(h.handleConfirmPlan)))
	mux.Handle("GET /api/v1/journeys/{id}/map", authMw(http.HandlerFunc(h.handleMap)))
}

func (h *Handler) handleCreate(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	var req struct {
		Goal        string  `json:"goal"`
		Mode        string  `json:"mode"`
		HoursPerDay float64 `json:"hours_per_day"`
		TargetDays  int     `json:"target_days"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	if req.Goal == "" {
		writeError(w, 400, "goal is required")
		return
	}
	if req.Mode != "custom" && req.Mode != "teach_me" {
		req.Mode = "teach_me"
	}
	j, plan, err := h.svc.Create(r.Context(), uid, req.Goal, req.Mode, req.HoursPerDay, req.TargetDays)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, map[string]any{"journey_id": j.ID, "journey": j, "plan": plan, "status": "draft"})
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	list, err := h.svc.ListByUser(r.Context(), uid)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, list)
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "invalid journey id")
		return
	}
	j, err := h.svc.GetByID(r.Context(), id, uid)
	if err != nil {
		writeError(w, 404, "journey not found")
		return
	}
	writeJSON(w, 200, j)
}

func (h *Handler) handleConfirmPlan(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "invalid journey id")
		return
	}
	var req struct {
		Phases []db.Phase `json:"phases"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	plan := &db.JourneyPlan{Phases: req.Phases}
	for _, p := range plan.Phases {
		plan.TotalDays += p.DurationDays
	}
	n, err := h.svc.ConfirmPlan(r.Context(), id, uid, plan)
	if err != nil {
		writeError(w, 422, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"journey_id": id, "status": "active", "nodes_created": n})
}

func (h *Handler) handleMap(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "invalid journey id")
		return
	}
	m, err := h.svc.GetMap(r.Context(), id, uid)
	if err != nil {
		writeError(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, m)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.TrimSpace(s[:n]) + "…"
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

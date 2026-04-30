package gamification

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aptlygo/backend/internal/db"
	"github.com/aptlygo/backend/internal/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Level XP thresholds
var levelThresholds = []int{0, 500, 1200, 2500, 5000, 9000, 15000, 25000, 40000, 60000, 100000}

// ── Repository ────────────────────────────────────────────────────────────────

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Get(ctx context.Context, userID uuid.UUID) (*db.UserGamification, error) {
	var g db.UserGamification
	var avatarJSON []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, xp_total, level, streak_days, longest_streak,
			coins, avatar, last_activity_at, updated_at
		FROM user_gamification WHERE user_id=$1
	`, userID).Scan(
		&g.ID, &g.UserID, &g.XPTotal, &g.Level, &g.StreakDays, &g.LongestStreak,
		&g.Coins, &avatarJSON, &g.LastActivityAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("gamification: not found for user %s", userID)
	}
	json.Unmarshal(avatarJSON, &g.Avatar)
	return &g, nil
}

func (r *Repository) Update(ctx context.Context, g *db.UserGamification) error {
	avatarJSON, _ := json.Marshal(g.Avatar)
	today := time.Now().Format("2006-01-02")
	_, err := r.pool.Exec(ctx, `
		UPDATE user_gamification
		SET xp_total=$1, level=$2, streak_days=$3, longest_streak=$4,
			coins=$5, avatar=$6, last_activity_at=$7, updated_at=now()
		WHERE user_id=$8
	`, g.XPTotal, g.Level, g.StreakDays, g.LongestStreak,
		g.Coins, avatarJSON, today, g.UserID)
	return err
}

// ── Service ───────────────────────────────────────────────────────────────────

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

// AwardXP applies the XP formula (PRD §10.2) and fires events.
func (s *Service) AwardXP(ctx context.Context, userID uuid.UUID, baseXP int, score float64) (*db.UserGamification, []db.GamificationEvent, error) {
	g, err := s.repo.Get(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	var events []db.GamificationEvent

	// Streak logic (PRD §10.3)
	today := time.Now().Truncate(24 * time.Hour)
	streakBroken := false
	if g.LastActivityAt != nil {
		lastDay := g.LastActivityAt.Truncate(24 * time.Hour)
		diff := today.Sub(lastDay).Hours() / 24
		if diff == 1 {
			g.StreakDays++
		} else if diff > 1 {
			// Storm event on missed day (PRD §10.4)
			g.StreakDays = 1
			streakBroken = true
			events = append(events, db.GamificationEvent{
				Type: "storm",
				Payload: map[string]any{"message": "You missed a day! Stay consistent."},
			})
			g.Avatar.Vehicle = downgradeVehicle(g.Avatar.Vehicle)
		}
	} else {
		g.StreakDays = 1
	}
	if g.StreakDays > g.LongestStreak {
		g.LongestStreak = g.StreakDays
	}
	_ = streakBroken

	// Streak fire event (PRD §10.4)
	streakMultiplier := 1.0
	if g.StreakDays >= 7 {
		streakMultiplier = 1.5
		events = append(events, db.GamificationEvent{
			Type: "streak_fire",
			Payload: map[string]any{"streak": g.StreakDays, "multiplier": 1.5},
		})
	}

	// XP formula (PRD §10.2): streak_bonus = streak_days * 5, capped at 100
	streakBonus := g.StreakDays * 5
	if streakBonus > 100 {
		streakBonus = 100
	}
	totalXP := int(float64(baseXP+streakBonus) * streakMultiplier)

	// Trophy event: score >= 95 (PRD §10.4)
	if score >= 95 {
		totalXP *= 2
		events = append(events, db.GamificationEvent{
			Type:    "trophy",
			Payload: map[string]any{"score": score, "bonus": "2x XP"},
		})
	}

	g.XPTotal += totalXP
	g.Coins += totalXP / 5

	// Level up
	g.Level = calcLevel(g.XPTotal)

	// Avatar vehicle progression (PRD §10.3)
	g.Avatar.Vehicle = vehicleForStreak(g.StreakDays)

	// Streak milestone bonus node event (PRD §7.2)
	if g.StreakDays >= 5 && g.StreakDays%5 == 0 {
		events = append(events, db.GamificationEvent{
			Type:    "mystery_box",
			Payload: map[string]any{"streak": g.StreakDays, "reward": "bonus_node"},
		})
	}

	if err := s.repo.Update(ctx, g); err != nil {
		return nil, nil, err
	}
	return g, events, nil
}

// RecordMissedDay fires the storm event and downgrades avatar.
func (s *Service) RecordMissedDay(ctx context.Context, userID uuid.UUID) ([]db.GamificationEvent, error) {
	g, err := s.repo.Get(ctx, userID)
	if err != nil {
		return nil, err
	}
	g.StreakDays = 0
	g.Avatar.Vehicle = downgradeVehicle(g.Avatar.Vehicle)
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, err
	}
	return []db.GamificationEvent{{
		Type:    "storm",
		Payload: map[string]any{"message": "Missed day detected", "vehicle": g.Avatar.Vehicle},
	}}, nil
}

func (s *Service) GetDashboard(ctx context.Context, userID uuid.UUID, journeyID uuid.UUID) (*db.Dashboard, error) {
	g, err := s.repo.Get(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Progress percentage: completed nodes / total nodes
	var completed, total int
	s.repo.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status='completed'),
			COUNT(*)
		FROM nodes WHERE journey_id=$1
	`, journeyID).Scan(&completed, &total)

	progressPct := 0.0
	if total > 0 {
		progressPct = float64(completed) / float64(total) * 100
	}

	// Score trend: last 10 assessment scores
	rows, _ := s.repo.pool.Query(ctx, `
		SELECT score FROM assessments
		WHERE journey_id=$1 AND score IS NOT NULL
		ORDER BY created_at DESC LIMIT 10
	`, journeyID)
	defer rows.Close()
	var trend []float64
	for rows.Next() {
		var sc float64
		rows.Scan(&sc)
		trend = append(trend, sc)
	}

	// Skill gaps: topics with score < 70 in progress table
	gapRows, _ := s.repo.pool.Query(ctx, `
		SELECT topic FROM progress
		WHERE journey_id=$1 AND score < 70 AND status='needs_review'
		ORDER BY score ASC LIMIT 5
	`, journeyID)
	defer gapRows.Close()
	var gaps []string
	for gapRows.Next() {
		var t string
		gapRows.Scan(&t)
		gaps = append(gaps, t)
	}

	return &db.Dashboard{
		ProgressPct: progressPct,
		Streak:      g.StreakDays,
		XP:          g.XPTotal,
		Level:       g.Level,
		SkillGaps:   gaps,
		ScoreTrend:  trend,
	}, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func calcLevel(xp int) int {
	level := 1
	for i, threshold := range levelThresholds {
		if xp >= threshold {
			level = i + 1
		}
	}
	return level
}

func vehicleForStreak(streak int) string {
	switch {
	case streak >= 20:
		return "tier_4"
	case streak >= 10:
		return "tier_3"
	case streak >= 5:
		return "tier_2"
	default:
		return "tier_1"
	}
}

func downgradeVehicle(current string) string {
	switch current {
	case "tier_4":
		return "tier_3"
	case "tier_3":
		return "tier_2"
	case "tier_2":
		return "tier_1"
	default:
		return "tier_1"
	}
}

// ── Handler ───────────────────────────────────────────────────────────────────

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(mux *http.ServeMux, authMw func(http.Handler) http.Handler) {
	mux.Handle("GET /api/v1/users/me/gamification", authMw(http.HandlerFunc(h.handleGet)))
	mux.Handle("GET /api/v1/users/me/dashboard", authMw(http.HandlerFunc(h.handleDashboard)))
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	g, err := h.svc.repo.Get(r.Context(), uid)
	if err != nil {
		writeError(w, 404, "gamification data not found")
		return
	}
	writeJSON(w, 200, g)
}

func (h *Handler) handleDashboard(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	jidStr := r.URL.Query().Get("journey_id")
	jid, err := uuid.Parse(jidStr)
	if err != nil {
		writeError(w, 400, "journey_id query param required")
		return
	}
	dash, err := h.svc.GetDashboard(r.Context(), uid, jid)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, dash)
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

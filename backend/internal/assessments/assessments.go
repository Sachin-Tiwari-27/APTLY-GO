package assessments

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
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

func (r *Repository) Create(ctx context.Context, a *db.Assessment) (*db.Assessment, error) {
	qJSON, _ := json.Marshal(a.Questions)
	err := r.pool.QueryRow(ctx, `
		INSERT INTO assessments (journey_id, node_id, type, questions)
		VALUES ($1,$2,$3,$4)
		RETURNING id, created_at
	`, a.JourneyID, a.NodeID, a.Type, qJSON).Scan(&a.ID, &a.CreatedAt)
	return a, err
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*db.Assessment, error) {
	var a db.Assessment
	var qJSON, answersJSON, feedbackJSON []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, journey_id, node_id, type, questions, user_answers,
			score, ai_feedback, attempt_count, submitted_at, created_at
		FROM assessments WHERE id=$1
	`, id).Scan(
		&a.ID, &a.JourneyID, &a.NodeID, &a.Type, &qJSON, &answersJSON,
		&a.Score, &feedbackJSON, &a.AttemptCount, &a.SubmittedAt, &a.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("assessments: not found")
	}
	json.Unmarshal(qJSON, &a.Questions)
	json.Unmarshal(answersJSON, &a.UserAnswers)
	if feedbackJSON != nil {
		var fb db.AssessmentFeedback
		json.Unmarshal(feedbackJSON, &fb)
		a.AIFeedback = &fb
	}
	return &a, nil
}

func (r *Repository) SaveSubmission(ctx context.Context, id uuid.UUID, answers []db.Answer, score float64, feedback *db.AssessmentFeedback) error {
	answersJSON, _ := json.Marshal(answers)
	feedbackJSON, _ := json.Marshal(feedback)
	now := time.Now()
	_, err := r.pool.Exec(ctx, `
		UPDATE assessments
		SET user_answers=$1, score=$2, ai_feedback=$3, submitted_at=$4,
			attempt_count = attempt_count + 1
		WHERE id=$5
	`, answersJSON, score, feedbackJSON, now, id)
	return err
}

func (r *Repository) GetByNode(ctx context.Context, nodeID uuid.UUID) ([]db.Assessment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, type, score, attempt_count, submitted_at, created_at
		FROM assessments WHERE node_id=$1 ORDER BY created_at DESC
	`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []db.Assessment
	for rows.Next() {
		var a db.Assessment
		rows.Scan(&a.ID, &a.Type, &a.Score, &a.AttemptCount, &a.SubmittedAt, &a.CreatedAt)
		out = append(out, a)
	}
	return out, nil
}

// ── Service ───────────────────────────────────────────────────────────────────

type Service struct {
	repo         *Repository
	orchestrator *ai_orchestrator.Orchestrator
}

func NewService(repo *Repository, orch *ai_orchestrator.Orchestrator) *Service {
	return &Service{repo: repo, orchestrator: orch}
}

// Generate creates a new assessment for a node (PRD §8.1).
func (s *Service) Generate(ctx context.Context, journeyID, nodeID uuid.UUID, assessType, topic, difficulty string) (*db.Assessment, error) {
	questions, err := s.generateQuestions(ctx, topic, difficulty, assessType)
	if err != nil {
		return nil, err
	}

	a := &db.Assessment{
		JourneyID: journeyID,
		NodeID:    nodeID,
		Type:      assessType,
		Questions: questions,
	}
	return s.repo.Create(ctx, a)
}

// Submit evaluates answers via AI and records the result (PRD §8.3).
func (s *Service) Submit(ctx context.Context, assessmentID uuid.UUID, answers []db.Answer, userID string) (*db.AssessmentFeedback, error) {
	assessment, err := s.repo.GetByID(ctx, assessmentID)
	if err != nil {
		return nil, err
	}
	if assessment.AttemptCount >= 3 {
		return nil, fmt.Errorf("maximum 3 attempts reached for this assessment")
	}

	feedback, score, err := s.evaluateAnswers(ctx, assessment.Questions, answers, userID)
	if err != nil {
		return nil, err
	}

	if err := s.repo.SaveSubmission(ctx, assessmentID, answers, score, feedback); err != nil {
		return nil, err
	}
	return feedback, nil
}

// generateQuestions builds questions for each assessment type.
func (s *Service) generateQuestions(ctx context.Context, topic, difficulty, assessType string) ([]db.Question, error) {
	count := questionCount(assessType)
	sys := `You are an assessment designer. Return ONLY valid JSON.`
	msg := fmt.Sprintf(`Generate %d assessment questions for:
Topic: %s
Difficulty: %s
Assessment type: %s

Return JSON array:
[
  {
    "id": "q1",
    "type": "multiple_choice",
    "text": "string",
    "options": ["A","B","C","D"],
    "answer": "A",
    "rubric": "string"
  }
]
Mix question types: multiple_choice, short_answer, fill_blank.`, count, topic, difficulty, assessType)

	resp, err := s.orchestrator.Complete(ctx, ai_orchestrator.CompletionRequest{
		Task: ai_orchestrator.TaskDailyLesson, System: sys, UserMsg: msg,
	})
	if err != nil {
		return fallbackQuestions(topic), nil
	}

	clean := stripFences(resp.Content)
	var questions []db.Question
	if err := json.Unmarshal([]byte(clean), &questions); err != nil {
		return fallbackQuestions(topic), nil
	}
	return questions, nil
}

// evaluateAnswers calls AI evaluator for each non-MC question (PRD §4.3).
func (s *Service) evaluateAnswers(ctx context.Context, questions []db.Question, answers []db.Answer, userID string) (*db.AssessmentFeedback, float64, error) {
	answerMap := map[string]string{}
	for _, a := range answers {
		answerMap[a.QuestionID] = a.Value
	}

	var totalScore float64
	var strengths, weaknesses, recommendations []string

	for _, q := range questions {
		userAnswer := answerMap[q.ID]
		if userAnswer == "" {
			weaknesses = append(weaknesses, fmt.Sprintf("No answer provided for: %s", q.Text))
			continue
		}

		if q.Type == "multiple_choice" {
			// Exact match scoring for MC
			if strings.EqualFold(userAnswer, q.Answer) {
				totalScore += 100
				strengths = append(strengths, fmt.Sprintf("Correct: %s", q.Text))
			} else {
				weaknesses = append(weaknesses, fmt.Sprintf("Incorrect: %s (expected %s)", q.Text, q.Answer))
			}
			continue
		}

		// AI rubric grading for short_answer and fill_blank
		sys, msg := ai_orchestrator.BuildAssessmentEvalPrompt(ai_orchestrator.AssessmentEvalInput{
			Question: q.Text, Rubric: q.Rubric, UserAnswer: userAnswer,
		})
		resp, err := s.orchestrator.Complete(ctx, ai_orchestrator.CompletionRequest{
			Task: ai_orchestrator.TaskAssessmentEval, System: sys, UserMsg: msg, UserID: userID,
		})
		if err != nil {
			totalScore += 50 // neutral score on error
			continue
		}

		var evalResult struct {
			Score           float64  `json:"score"`
			Strengths       []string `json:"strengths"`
			Weaknesses      []string `json:"weaknesses"`
			Recommendations []string `json:"recommendations"`
		}
		if json.Unmarshal([]byte(stripFences(resp.Content)), &evalResult) == nil {
			totalScore += evalResult.Score
			strengths = append(strengths, evalResult.Strengths...)
			weaknesses = append(weaknesses, evalResult.Weaknesses...)
			recommendations = append(recommendations, evalResult.Recommendations...)
		}
	}

	avgScore := 0.0
	if len(questions) > 0 {
		avgScore = totalScore / float64(len(questions))
	}

	feedback := &db.AssessmentFeedback{
		Score:           avgScore,
		Pass:            avgScore >= 70,
		Strengths:       dedup(strengths),
		Weaknesses:      dedup(weaknesses),
		Recommendations: dedup(recommendations),
	}
	return feedback, avgScore, nil
}

// ShouldTriggerSurprise returns true with p=0.15 (PRD §8.1).
func ShouldTriggerSurprise() bool {
	return rand.Float64() < 0.15
}

func questionCount(assessType string) int {
	switch assessType {
	case db.AssessmentWeekly, db.AssessmentMonthly:
		return 10
	case db.AssessmentRecall:
		return 5
	default:
		return 5
	}
}

func fallbackQuestions(topic string) []db.Question {
	return []db.Question{{
		ID: "q1", Type: "short_answer",
		Text:   fmt.Sprintf("Explain the key concept of: %s", topic),
		Rubric: "Answer should demonstrate understanding of the main concept.",
	}}
}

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

func dedup(ss []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range ss {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// ── Handler ───────────────────────────────────────────────────────────────────

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Register(mux *http.ServeMux, authMw func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/assessments/generate", authMw(http.HandlerFunc(h.handleGenerate)))
	mux.Handle("POST /api/v1/assessments/submit", authMw(http.HandlerFunc(h.handleSubmit)))
	mux.Handle("GET /api/v1/assessments/{id}", authMw(http.HandlerFunc(h.handleGet)))
}

func (h *Handler) handleGenerate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		JourneyID  string `json:"journey_id"`
		NodeID     string `json:"node_id"`
		Type       string `json:"type"`
		Topic      string `json:"topic"`
		Difficulty string `json:"difficulty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	jid, _ := uuid.Parse(req.JourneyID)
	nid, _ := uuid.Parse(req.NodeID)
	a, err := h.svc.Generate(r.Context(), jid, nid, req.Type, req.Topic, req.Difficulty)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	// Strip answers before returning to client
	for i := range a.Questions {
		a.Questions[i].Answer = ""
	}
	writeJSON(w, 201, a)
}

func (h *Handler) handleSubmit(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	var req struct {
		AssessmentID string      `json:"assessment_id"`
		Answers      []db.Answer `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	aid, err := uuid.Parse(req.AssessmentID)
	if err != nil {
		writeError(w, 400, "invalid assessment_id")
		return
	}
	feedback, err := h.svc.Submit(r.Context(), aid, req.Answers, uid.String())
	if err != nil {
		writeError(w, 422, err.Error())
		return
	}
	writeJSON(w, 200, feedback)
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 400, "invalid id")
		return
	}
	a, err := h.svc.repo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, 404, "assessment not found")
		return
	}
	// Strip correct answers before sending to client
	for i := range a.Questions {
		a.Questions[i].Answer = ""
	}
	writeJSON(w, 200, a)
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

package ai_orchestrator

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/aptlygo/backend/pkg/config"
	"github.com/redis/go-redis/v9"
)

// TaskType identifies which model routing slot to use (PRD §4.2).
type TaskType string

const (
	TaskJourneyPlan    TaskType = "journey_plan"
	TaskDailyLesson    TaskType = "daily_lesson"
	TaskAssessmentEval TaskType = "assessment_eval"
	TaskEmbedding      TaskType = "embedding"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CompletionRequest struct {
	Task     TaskType
	System   string
	UserMsg  string
	UserID   string // for rate-limit tracking
}

type CompletionResponse struct {
	Content  string
	CacheHit bool
	Model    string
}

// Orchestrator routes, caches, and rate-limits all AI calls.
type Orchestrator struct {
	cfg    *config.Config
	rdb    *redis.Client
	client *http.Client
}

func New(cfg *config.Config, rdb *redis.Client) *Orchestrator {
	return &Orchestrator{
		cfg:    cfg,
		rdb:    rdb,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Complete executes an AI completion with caching, routing, and retry.
func (o *Orchestrator) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	hash := promptHash(req.System + req.UserMsg)
	cacheKey := "ai:cache:" + hash

	// Check Redis prompt cache (PRD §4.1 — deduplicate identical requests)
	cached, err := o.rdb.Get(ctx, cacheKey).Result()
	if err == nil {
		return &CompletionResponse{Content: cached, CacheHit: true}, nil
	}

	// Rate limit check: per-user 100 calls/day
	if req.UserID != "" {
		rateLimitKey := fmt.Sprintf("ai:ratelimit:%s:%s", req.UserID, time.Now().Format("2006-01-02"))
		count, _ := o.rdb.Incr(ctx, rateLimitKey).Result()
		o.rdb.Expire(ctx, rateLimitKey, 25*time.Hour)
		if count > int64(o.cfg.AICallsPerUserPerDay) {
			return nil, fmt.Errorf("ai: rate limit exceeded for user %s", req.UserID)
		}
	}

	model, apiURL, apiKey := o.route(req.Task)

	var content string
	var lastErr error
	// Retry with exponential back-off (PRD §4.1)
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(1<<attempt) * time.Second)
		}
		content, lastErr = o.call(ctx, apiURL, apiKey, model, req.System, req.UserMsg)
		if lastErr == nil {
			break
		}
		slog.Warn("ai: retry", "attempt", attempt+1, "err", lastErr)
	}
	if lastErr != nil {
		// Fall back to stale cache if available
		stale, _ := o.rdb.Get(ctx, "ai:stale:"+hash).Result()
		if stale != "" {
			return &CompletionResponse{Content: stale, CacheHit: true, Model: model}, nil
		}
		return nil, fmt.Errorf("ai: all retries failed: %w", lastErr)
	}

	// Store in Redis (24h TTL) and also as stale fallback (7 days)
	o.rdb.Set(ctx, cacheKey, content, 24*time.Hour)
	o.rdb.Set(ctx, "ai:stale:"+hash, content, 7*24*time.Hour)

	return &CompletionResponse{Content: content, CacheHit: false, Model: model}, nil
}

// route maps a TaskType to its provider (PRD §4.2). Provider is read from config,
// never hardcoded, so hot-swapping requires only env var changes.
func (o *Orchestrator) route(task TaskType) (model, apiURL, apiKey string) {
	switch task {
	case TaskJourneyPlan:
		return o.cfg.GeminiModel,
			"https://generativelanguage.googleapis.com/v1beta/openai/chat/completions",
			o.cfg.GeminiAPIKey
	case TaskAssessmentEval:
		return o.cfg.NvidiaModel,
			"https://integrate.api.nvidia.com/v1/chat/completions",
			o.cfg.NvidiaAPIKey
	default: // TaskDailyLesson, TaskEmbedding
		return o.cfg.OpenRouterModel,
			"https://openrouter.ai/api/v1/chat/completions",
			o.cfg.OpenRouterAPIKey
	}
}

// call makes a single OpenAI-compatible chat completion request.
func (o *Orchestrator) call(ctx context.Context, apiURL, apiKey, model, system, userMsg string) (string, error) {
	payload := map[string]any{
		"model": model,
		"messages": []Message{
			{Role: "system", Content: system},
			{Role: "user", Content: userMsg},
		},
		"temperature": 0.3,
	}
	body, _ := json.Marshal(payload)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := o.client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("ai: http: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ai: provider %d: %s", resp.StatusCode, b)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("ai: decode: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("ai: no choices returned")
	}
	return result.Choices[0].Message.Content, nil
}

func promptHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", h)
}

// ── Prompt builders ───────────────────────────────────────────────────────────
// Each prompt is a typed function with explicit input and output schema (PRD §4.3).

type JourneyPlanInput struct {
	Goal          string  `json:"goal"`
	SkillLevel    string  `json:"skill_level"`
	HoursPerDay   float64 `json:"hours_per_day"`
	TargetDays    int     `json:"target_days"`
}

func BuildJourneyPlanPrompt(input JourneyPlanInput) (system, userMsg string) {
	system = `You are a learning path architect. Return ONLY valid JSON matching the schema exactly. Do not include markdown fences or any other text.`
	b, _ := json.Marshal(input)
	userMsg = fmt.Sprintf(`Generate a structured learning plan for this request: %s

Return JSON with this exact schema:
{
  "phases": [
    {
      "phase_id": "string",
      "title": "string",
      "duration_days": number,
      "topics": [
        {
          "topic_id": "string",
          "title": "string",
          "difficulty": "easy|medium|hard",
          "type": "topic|assessment|milestone",
          "estimated_minutes": number,
          "prerequisites": ["topic_id"]
        }
      ]
    }
  ],
  "total_days": number,
  "daily_commitment_minutes": number
}`, string(b))
	return
}

type DailyLessonInput struct {
	TopicTitle         string   `json:"topic_title"`
	Difficulty         string   `json:"difficulty"`
	UserWeakAreas      []string `json:"user_weak_areas"`
	PriorLessonSummary *string  `json:"prior_lesson_summary"`
}

func BuildDailyLessonPrompt(input DailyLessonInput) (system, userMsg string) {
	system = `You are a concise tutor. Return ONLY valid JSON matching the schema exactly.`
	b, _ := json.Marshal(input)
	userMsg = fmt.Sprintf(`Generate a focused daily lesson for: %s

Return JSON with this exact schema:
{
  "lesson": {
    "summary": "string (max 120 words)",
    "key_concepts": ["string"],
    "explanation": "string (markdown supported)",
    "examples": ["string"]
  },
  "practice": {
    "prompt": "string",
    "hints": ["string"]
  }
}`, string(b))
	return
}

type AssessmentEvalInput struct {
	Question   string `json:"question"`
	Rubric     string `json:"rubric"`
	UserAnswer string `json:"user_answer"`
}

func BuildAssessmentEvalPrompt(input AssessmentEvalInput) (system, userMsg string) {
	system = `You are a strict but fair evaluator. Return ONLY valid JSON matching the schema exactly.`
	b, _ := json.Marshal(input)
	userMsg = fmt.Sprintf(`Evaluate this answer: %s

Return JSON with this exact schema:
{
  "score": number,
  "max_score": 100,
  "strengths": ["string"],
  "weaknesses": ["string"],
  "recommendations": ["string"],
  "corrected_answer": "string or null"
}`, string(b))
	return
}

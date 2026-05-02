# Aptly Go

> AI-native adaptive learning platform — build a system that adapts daily, not one that delivers content.

---

## Stack

| Layer              | Technology                                                   | Why                                                              |
| ------------------ | ------------------------------------------------------------ | ---------------------------------------------------------------- |
| Backend API        | Go 1.22 + `net/http` (stdlib router)                         | Zero-dependency routing, excellent concurrency                   |
| Background Workers | Go + [Asynq](https://github.com/hibiken/asynq) (Redis queue) | Async AI evaluation & embeddings without blocking HTTP           |
| Database           | PostgreSQL 16                                                | JSONB for flexible node metadata; pgvector-ready                 |
| Cache              | Redis 7                                                      | Prompt response cache (24h TTL), Asynq task queue, rate-limiting |
| Frontend           | Next.js 14 (App Router)                                      | RSC + client components, file-based routing                      |
| Journey Map        | React Flow                                                   | Custom node types, pan/zoom, animated edges                      |
| Data Fetching      | TanStack Query v5                                            | Typed caching, background refetch, optimistic updates            |
| State              | Zustand                                                      | Auth token store                                                 |
| Forms              | React Hook Form + Zod                                        | Schema-validated onboarding and assessment forms                 |
| Animation          | Framer Motion                                                | XP pop, node unlock, step transitions                            |
| Styling            | Tailwind CSS                                                 | Utility-first, dark theme                                        |

### AI Provider routing (PRD §4.2)

| Task                    | Provider                                          |
| ----------------------- | ------------------------------------------------- |
| Journey Planning        | Google Gemini Pro (long context, structured JSON) |
| Daily Lesson Generation | OpenRouter Mistral 7B (fast, low cost)            |
| Assessment Evaluation   | NVIDIA NIM Llama 3 70B (rubric reasoning)         |

All providers are **hot-swappable via env vars** — no code changes required.

---

## Project layout

```
aptlygo/
├── backend/
│   ├── cmd/
│   │   ├── api/          # HTTP server entrypoint
│   │   └── worker/       # Asynq background worker entrypoint
│   ├── internal/
│   │   ├── ai_orchestrator/  # Single gateway for all AI calls
│   │   ├── assessments/      # Assessment Engine (PRD §8)
│   │   ├── daily/            # Daily task generator (PRD §6.3)
│   │   ├── db/               # Shared types + connection pool
│   │   ├── files/            # File upload handler (PRD §6.4)
│   │   ├── gamification/     # XP, streaks, events (PRD §10)
│   │   ├── journeys/         # Journey CRUD + AI plan generation
│   │   ├── learning/         # Learning Engine — adapt/reinforce/accelerate (PRD §7)
│   │   ├── middleware/        # JWT auth, recover, request ID
│   │   └── nodes/            # Node state machine + map generation (PRD §9)
│   ├── migrations/
│   │   └── 001_init_schema.sql
│   ├── pkg/
│   │   ├── config/       # Env-based config loader
│   │   └── logger/       # slog structured logger
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   │   ├── login/
│   │   │   ├── signup/
│   │   │   ├── onboarding/
│   │   │   ├── dashboard/
│   │   │   └── journey/[id]/
│   │   │       ├── map/          # React Flow journey map
│   │   │       ├── learn/[nodeId]/   # Lesson → Practice → Assessment wizard
│   │   │       └── assess/[id]/
│   │   ├── components/
│   │   │   ├── journey-map/  # JourneyNode, MapHUD, ThemeBackground
│   │   │   ├── learning/     # LessonView, PracticeView, AssessmentView, FeedbackView
│   │   │   └── gamification/ # XPAnimation, TrophyAnimation, StormAnimation
│   │   └── lib/
│   │       ├── api/          # Typed axios client (all endpoints)
│   │       ├── hooks/        # TanStack Query hooks
│   │       ├── store/        # Zustand auth store
│   │       └── types/        # Shared TypeScript types (mirrors Go types)
│   └── Dockerfile
├── docker-compose.yml
├── .env.example
└── README.md
```

---

## Prerequisites

- Go 1.22+
- Node.js 20+
- Docker + Docker Compose (for local infra)
- `psql` client (optional, for manual migrations)

---

## Local Development Setup

### 1. Clone and configure

```bash
git clone https://github.com/your-org/aptlygo
cd aptlygo
cp .env.example .env
# Edit .env — fill in API keys for Gemini, OpenRouter, NVIDIA
```

### 2. Start infra (Postgres + Redis)

```bash
docker compose up postgres redis -d
```

### 3. Run database migrations

```bash
psql postgres://aptlygo:aptlygo_dev@localhost:5432/aptlygo -f backend/migrations/001_init_schema.sql
```

### 4. Start the Go API server

```bash
cd backend
go mod download
go run ./cmd/api
# API available at http://localhost:8080
# Health check: curl http://localhost:8080/healthz
```

### 5. Start the background worker (separate terminal)

```bash
cd backend
go run ./cmd/worker
```

### 6. Start the Next.js frontend

```bash
cd frontend
npm install
npm run dev
# App available at http://localhost:3000
```

---

## Run with Docker Compose (full stack)

```bash
docker compose up --build
```

- Frontend: http://localhost:3000
- API: http://localhost:8080
- Healthz: http://localhost:8080/healthz

---

## Run Tests

```bash
# Backend
cd backend
go test ./...

# Run specific test package
go test ./internal/learning/...
go test ./internal/ai_orchestrator/...

# Frontend type checking
cd frontend
npm run type-check
```

---

## API Quick Reference

```
POST /api/v1/auth/register          { email, name, password }
POST /api/v1/auth/login             { email, password }
GET  /api/v1/users/me
PUT  /api/v1/users/me/preferences   { prefs, mark_onboarded }
GET  /api/v1/users/me/gamification
GET  /api/v1/users/me/dashboard?journey_id=<uuid>

POST /api/v1/journeys               { goal, mode, hours_per_day, target_days }
GET  /api/v1/journeys
GET  /api/v1/journeys/:id
PUT  /api/v1/journeys/:id/plan      { phases }
GET  /api/v1/journeys/:id/map

POST /api/v1/nodes/:id/start
POST /api/v1/nodes/:id/complete     { answers }
POST /api/v1/nodes/:id/fail         { reason }

POST /api/v1/daily/generate         { journey_id, node_id, node_title, difficulty }
GET  /api/v1/daily/:journeyId/today
POST /api/v1/daily/:id/complete

POST /api/v1/assessments/generate   { journey_id, node_id, type, topic, difficulty }
GET  /api/v1/assessments/:id
POST /api/v1/assessments/submit     { assessment_id, answers }
POST /api/v1/assessments/upload     multipart/form-data { file, node_id, rubric }
```

All endpoints require `Authorization: Bearer <jwt>` except `/auth/register` and `/auth/login`.

---

## Key design decisions

**Why Go for the backend?**
Goroutine-per-request concurrency model is ideal for I/O-heavy AI API calls. The stdlib `net/http` mux (Go 1.22+) supports path parameters natively, eliminating the need for a router dependency.

**Why Asynq over a thread pool?**
Assessment evaluation and embedding generation can take 5–15s. Running them async via Redis queue keeps HTTP response times under 200ms for non-AI operations and gives automatic retries, dead-letter queues, and job visibility.

**Why Redis for prompt caching?**
Identical prompts (same topic + difficulty + user context) are common. A 24h cache keyed by `SHA-256(system+user)` eliminates redundant API spend with zero code change at call sites.

**Why TanStack Query for data fetching?**
Automatic cache invalidation after mutations (e.g. completing a node refreshes the map), background refetch for the live journey map every 30s, and skeleton loading states with a single `isLoading` check.

---

## Environment variables

See `.env.example` for the full list. Key ones:

| Variable             | Description                                                         |
| -------------------- | ------------------------------------------------------------------- |
| `JWT_SECRET`         | HS256 signing key — generate with `openssl rand -hex 32`            |
| `GEMINI_API_KEY`     | Google AI Studio API key                                            |
| `OPENROUTER_API_KEY` | OpenRouter API key                                                  |
| `NVIDIA_API_KEY`     | NVIDIA NIM API key                                                  |
| `GEMINI_MODEL`       | Hot-swappable model name (default: `gemini-1.5-pro`)                |
| `OPENROUTER_MODEL`   | Hot-swappable model name (default: `mistralai/mistral-7b-instruct`) |
| `NVIDIA_MODEL`       | Hot-swappable model name (default: `meta/llama3-70b-instruct`)      |

---

## MVP Roadmap

- [x] Backend: All 8 modules with full CRUD and AI integration
- [x] Background worker: Asynq + Redis queue
- [x] Database: Full schema with indexes
- [x] Frontend: Auth, Onboarding, Journey Map, Daily Learning wizard
- [x] Gamification: XP, streaks, events, animations
- [x] Docker Compose for local development
- [ ] File upload: wire `pdftotext` / `tesseract` subprocess calls
- [ ] Full RAG retrieval (embeddings stored; querying deferred to post-MVP per PRD §16.2)
- [ ] Social features (post-MVP)
- [ ] Certifications (post-MVP)

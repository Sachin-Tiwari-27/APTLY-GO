package users

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aptlygo/backend/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// ── Repository ────────────────────────────────────────────────────────────────

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, email, name, password string) (*db.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("users: hash password: %w", err)
	}

	var u db.User
	var prefsJSON []byte
	err = r.pool.QueryRow(ctx, `
		INSERT INTO users (email, name, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, email, name, learning_prefs, onboarding_done, created_at, updated_at
	`, email, name, string(hash)).Scan(
		&u.ID, &u.Email, &u.Name, &prefsJSON,
		&u.OnboardingDone, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("users: create: %w", err)
	}
	json.Unmarshal(prefsJSON, &u.LearningPrefs)

	// Create gamification row
	r.pool.Exec(ctx, `
		INSERT INTO user_gamification (user_id) VALUES ($1) ON CONFLICT DO NOTHING
	`, u.ID)

	return &u, nil
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (*db.User, string, error) {
	var u db.User
	var hash string
	var prefsJSON []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, name, password_hash, learning_prefs, onboarding_done, created_at, updated_at
		FROM users WHERE email = $1
	`, email).Scan(
		&u.ID, &u.Email, &u.Name, &hash, &prefsJSON,
		&u.OnboardingDone, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, "", fmt.Errorf("users: get by email: %w", err)
	}
	json.Unmarshal(prefsJSON, &u.LearningPrefs)
	return &u, hash, nil
}

func (r *Repository) GetByID(ctx context.Context, id uuid.UUID) (*db.User, error) {
	var u db.User
	var prefsJSON []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, email, name, learning_prefs, onboarding_done, created_at, updated_at
		FROM users WHERE id = $1
	`, id).Scan(
		&u.ID, &u.Email, &u.Name, &prefsJSON,
		&u.OnboardingDone, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("users: get by id: %w", err)
	}
	json.Unmarshal(prefsJSON, &u.LearningPrefs)
	return &u, nil
}

func (r *Repository) UpdatePrefs(ctx context.Context, id uuid.UUID, prefs db.LearningPrefs) error {
	b, _ := json.Marshal(prefs)
	_, err := r.pool.Exec(ctx, `
		UPDATE users SET learning_prefs = $1, updated_at = now() WHERE id = $2
	`, b, id)
	return err
}

func (r *Repository) SetOnboardingDone(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users SET onboarding_done = TRUE, updated_at = now() WHERE id = $1
	`, id)
	return err
}

// ── Service ───────────────────────────────────────────────────────────────────

type Service struct {
	repo      *Repository
	jwtSecret string
	jwtExpiry time.Duration
}

func NewService(repo *Repository, jwtSecret string, jwtExpiryHours int) *Service {
	return &Service{
		repo:      repo,
		jwtSecret: jwtSecret,
		jwtExpiry: time.Duration(jwtExpiryHours) * time.Hour,
	}
}

func (s *Service) Register(ctx context.Context, email, name, password string) (*db.User, string, error) {
	u, err := s.repo.Create(ctx, email, name, password)
	if err != nil {
		return nil, "", err
	}
	token, err := generateJWT(u.ID, s.jwtSecret, s.jwtExpiry)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*db.User, string, error) {
	u, hash, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}
	token, err := generateJWT(u.ID, s.jwtSecret, s.jwtExpiry)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

func (s *Service) GetMe(ctx context.Context, id uuid.UUID) (*db.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) UpdatePrefs(ctx context.Context, id uuid.UUID, prefs db.LearningPrefs, markOnboarded bool) error {
	if err := s.repo.UpdatePrefs(ctx, id, prefs); err != nil {
		return err
	}
	if markOnboarded {
		return s.repo.SetOnboardingDone(ctx, id)
	}
	return nil
}

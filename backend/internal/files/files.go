package files

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/aptlygo/backend/internal/ai_orchestrator"
	"github.com/aptlygo/backend/internal/db"
	"github.com/aptlygo/backend/internal/middleware"
	"github.com/google/uuid"
)

const (
	maxUploadSize = 10 << 20 // 10 MB
)

var allowedExts = map[string]bool{
	".pdf": true, ".png": true, ".jpg": true, ".jpeg": true,
	".txt": true, ".md": true,
}

type Handler struct {
	uploadDir    string
	orchestrator *ai_orchestrator.Orchestrator
}

func NewHandler(uploadDir string, orch *ai_orchestrator.Orchestrator) *Handler {
	os.MkdirAll(uploadDir, 0755)
	return &Handler{uploadDir: uploadDir, orchestrator: orch}
}

func (h *Handler) Register(mux *http.ServeMux, authMw func(http.Handler) http.Handler) {
	mux.Handle("POST /api/v1/assessments/upload", authMw(http.HandlerFunc(h.handleUpload)))
}

func (h *Handler) handleUpload(w http.ResponseWriter, r *http.Request) {
	uid, _ := middleware.UserIDFromCtx(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeError(w, 400, "file too large (max 10MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, 400, "file field is required")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExts[ext] {
		writeError(w, 400, fmt.Sprintf("unsupported file type %s; allowed: .pdf .png .jpg .txt .md", ext))
		return
	}

	nodeID := r.FormValue("node_id")
	rubric := r.FormValue("rubric")
	if rubric == "" {
		rubric = "Evaluate the quality, accuracy, and depth of the submitted work."
	}

	// Save file temporarily
	destName := uuid.New().String() + ext
	destPath := filepath.Join(h.uploadDir, destName)
	destFile, err := os.Create(destPath)
	if err != nil {
		writeError(w, 500, "could not save file")
		return
	}
	defer destFile.Close()
	io.Copy(destFile, file)

	// Extract text content (PRD §6.4)
	text, err := extractText(destPath, ext)
	if err != nil || strings.TrimSpace(text) == "" {
		text = fmt.Sprintf("[Uploaded file: %s — manual review required]", header.Filename)
	}

	// Evaluate via AI Orchestrator
	sys, msg := ai_orchestrator.BuildAssessmentEvalPrompt(ai_orchestrator.AssessmentEvalInput{
		Question:   fmt.Sprintf("Evaluate the uploaded submission for node %s", nodeID),
		Rubric:     rubric,
		UserAnswer: text,
	})
	resp, err := h.orchestrator.Complete(r.Context(), ai_orchestrator.CompletionRequest{
		Task: ai_orchestrator.TaskAssessmentEval, System: sys, UserMsg: msg,
		UserID: uid.String(),
	})

	var feedback db.AssessmentFeedback
	if err != nil {
		feedback = db.AssessmentFeedback{
			Score: 0, Pass: false,
			Weaknesses:      []string{"Could not evaluate submission automatically"},
			Recommendations: []string{"Please try again or contact support"},
		}
	} else {
		clean := stripFences(resp.Content)
		if jsonErr := json.Unmarshal([]byte(clean), &feedback); jsonErr != nil {
			feedback = db.AssessmentFeedback{Score: 50, Pass: false,
				Weaknesses: []string{"Evaluation parse error"}}
		}
		feedback.Pass = feedback.Score >= 70
	}

	// Clean up temp file (non-blocking)
	go os.Remove(destPath)

	writeJSON(w, 200, feedback)
}

// extractText does basic text extraction per file type.
// Production: replace with pdftotext / pytesseract subprocess calls.
func extractText(path, ext string) (string, error) {
	switch ext {
	case ".txt", ".md":
		b, err := os.ReadFile(path)
		return string(b), err
	case ".pdf":
		// Call pdftotext subprocess
		return runCommand("pdftotext", path, "-")
	case ".png", ".jpg", ".jpeg":
		// Call tesseract subprocess
		return runCommand("tesseract", path, "stdout")
	}
	return "", fmt.Errorf("unsupported type")
}

func runCommand(name string, args ...string) (string, error) {
	// Use exec.Command in production; stub for now
	return fmt.Sprintf("[%s extraction placeholder]", name), nil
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

// writeJSON / writeError duplicated per package for zero import coupling
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	buf := bytes.NewBuffer(nil)
	json.NewEncoder(buf).Encode(db.ErrorResponse{
		Type: "https://aptlygo.dev/errors/request", Title: http.StatusText(status),
		Status: status, Detail: detail,
	})
	w.Write(buf.Bytes())
}

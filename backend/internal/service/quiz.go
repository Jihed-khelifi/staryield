package service

import (
	"context"
	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/google/uuid"
	"math"
	"slices"
)

var quizSteps = []string{"welcome", "topic", "followup", "reassurance", "name", "birth", "reveal", "sign", "feelings", "reflection", "experience", "style", "loading", "result", "signup", "matches", "unavailable", "handoff", "ending", "refill", "checkout", "resume"}

// Deliberately exclude answers and free-form dimensions, even from a modified client.
func quizEvent(e ClientEvent) (map[string]any, bool) {
	id, _ := e.Properties["attempt"].(string)
	attempt, err := uuid.Parse(id)
	step, _ := e.Properties["step"].(string)
	action, _ := e.Properties["action"].(string)
	device, _ := e.Properties["device"].(string)
	entry, _ := e.Properties["entry"].(string)
	if err != nil || attempt == uuid.Nil || !anonID.MatchString(e.AnonymousID) ||
		!slices.Contains(quizSteps, step) || !slices.Contains([]string{"view", "advance", "back", "invalid", "exit", "resume"}, action) ||
		!slices.Contains([]string{"phone", "desktop"}, device) || !slices.Contains([]string{"standard", "prefilled"}, entry) {
		return nil, false
	}
	props := map[string]any{"attempt": attempt.String(), "step": step, "action": action, "device": device, "entry": entry}
	if ms, ok := e.Properties["duration_ms"].(float64); ok && ms >= 0 && ms <= 1800000 && action == "advance" {
		props["duration_ms"] = int64(math.Round(ms))
	}
	return props, true
}

func (s *AnalyticsService) Quiz(ctx context.Context, r Range, f repository.QuizFilter) ([]repository.QuizRow, error) {
	if !slices.Contains([]string{"", "phone", "desktop"}, f.Device) || !slices.Contains([]string{"", "en", "es", "fr"}, f.Locale) || !slices.Contains([]string{"", "standard", "prefilled"}, f.Entry) {
		return nil, apperror.Validation(map[string]string{"filters": "Choose a valid filter."})
	}
	rows, err := s.events.Quiz(ctx, r.From, r.To, f)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return rows, nil
}

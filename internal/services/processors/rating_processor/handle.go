package rating_processor

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/AlwayWL/RatingGo/internal/models"
)

// Handle разбирает JSON из Kafka и передаёт корректную оценку в ApplyRating.
func (processor *Processor) Handle(ctx context.Context, data []byte) error {
	var event models.RatingSubmitted
	err := json.Unmarshal(data, &event)
	if err != nil {
		slog.WarnContext(ctx, "invalid JSON", "error", err)
		return nil
	}
	if event.EventID <= 0 || event.MovieID <= 0 || !models.ValidScore(event.Score) {
		slog.WarnContext(ctx, "ignoring invalid RatingSubmitted", "event_id", event.EventID)
		return nil
	}
	return processor.catalogService.ApplyRating(ctx, event)
}

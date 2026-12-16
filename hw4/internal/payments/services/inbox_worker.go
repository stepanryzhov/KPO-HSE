package services

import (
	"context"
	"log/slog"
	"time"
)

func (s *Service) RunInbox(ctx context.Context, logger *slog.Logger) error {
	for ctx.Err() == nil {
		processCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		processed, err := s.repo.ProcessNextPayment(processCtx)
		cancel()
		if ctx.Err() != nil {
			return nil
		}
		if err == nil && processed {
			continue
		}

		delay := 250 * time.Millisecond
		if err != nil {
			logger.WarnContext(ctx, "ошибка обработки Inbox", "error", err)
			delay = time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
	return nil
}

package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"dbackup/internal/model"
	"dbackup/internal/repository"
	"dbackup/internal/security"
)

const (
	healthInterval = 10 * time.Minute
	healthKeepDays = 366
	healthTimeout  = 10 * time.Second
)

// Health records periodic source connectivity checks.
type Health struct {
	Store    *repository.Store
	Catalog  *Catalog
	Log      *slog.Logger
	Interval time.Duration

	mu     sync.Mutex
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func (h *Health) Start(ctx context.Context) {
	if h.Interval <= 0 {
		h.Interval = healthInterval
	}
	if h.Log == nil {
		h.Log = slog.Default()
	}
	runCtx, cancel := context.WithCancel(ctx)
	h.cancel = cancel
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		h.loop(runCtx)
	}()
}

func (h *Health) Stop() {
	if h.cancel != nil {
		h.cancel()
	}
	h.wg.Wait()
}

func (h *Health) loop(ctx context.Context) {
	h.runLogged(ctx, model.TriggerSchedule)
	ticker := time.NewTicker(h.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.runLogged(ctx, model.TriggerSchedule)
		}
	}
}

func (h *Health) runLogged(ctx context.Context, trigger string) {
	if _, err := h.Run(ctx, trigger); err != nil && ctx.Err() == nil {
		h.Log.Error("health checks", "error", err.Error())
	}
}

// Run pings every enabled source and stores the result.
func (h *Health) Run(ctx context.Context, trigger string) ([]model.HealthCheck, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if trigger != model.TriggerManual && trigger != model.TriggerSchedule {
		trigger = model.TriggerManual
	}
	sources, err := h.Store.ListSources(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.HealthCheck, 0, len(sources))
	for _, src := range sources {
		if !src.Enabled {
			continue
		}
		item, err := h.checkOne(ctx, src, trigger)
		if err != nil {
			return out, err
		}
		out = append(out, item)
	}
	return out, nil
}

func (h *Health) checkOne(ctx context.Context, src model.Source, trigger string) (model.HealthCheck, error) {
	id, err := security.NewID()
	if err != nil {
		return model.HealthCheck{}, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	start := time.Now()
	testErr := h.Catalog.Test(pingCtx, src.ID)
	item := model.HealthCheck{
		ID:         id,
		SourceID:   src.ID,
		SourceName: src.Name,
		Status:     model.HealthOK,
		LatencyMS:  int(time.Since(start).Milliseconds()),
		Trigger:    trigger,
		CheckedAt:  time.Now().UTC(),
	}
	if testErr != nil {
		item.Status = model.HealthFailed
		if api, ok := As(testErr); ok {
			item.ErrorSummary = api.Message
		} else {
			item.ErrorSummary = "connection failed"
		}
	}
	if err := h.Store.InsertHealthCheck(ctx, item); err != nil {
		return model.HealthCheck{}, err
	}
	if err := h.Store.PruneHealthChecks(ctx, src.ID, time.Now().UTC().AddDate(0, 0, -healthKeepDays)); err != nil {
		return model.HealthCheck{}, err
	}
	return item, nil
}

func (h *Health) List(ctx context.Context, filter model.HealthCheckFilter) (model.HealthCheckPage, error) {
	if filter.SourceID != "" && !security.ValidID(filter.SourceID) {
		return model.HealthCheckPage{}, E(400, "validation_error", "invalid source id")
	}
	if filter.Status != "" && filter.Status != model.HealthOK && filter.Status != model.HealthFailed {
		return model.HealthCheckPage{}, E(400, "validation_error", "status must be ok or failed")
	}
	return h.Store.ListHealthChecks(ctx, filter)
}

func (h *Health) Summary(ctx context.Context, sourceID string) (model.HealthCheckSummary, error) {
	if sourceID != "" && !security.ValidID(sourceID) {
		return model.HealthCheckSummary{}, E(400, "validation_error", "invalid source id")
	}
	to := time.Now().UTC().Truncate(24 * time.Hour).Add(24 * time.Hour)
	from := to.AddDate(0, 0, -healthKeepDays)
	days, err := h.Store.SummarizeHealthChecks(ctx, sourceID, from, to)
	if err != nil {
		return model.HealthCheckSummary{}, err
	}
	return model.HealthCheckSummary{
		From: from.Format("2006-01-02"),
		To:   to.Add(-time.Nanosecond).Format("2006-01-02"),
		Days: days,
	}, nil
}

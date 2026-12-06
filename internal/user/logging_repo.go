package user

import (
	"context"
	"log/slog"
	"time"
)

type LoggingRepo struct {
	next   Repository
	logger *slog.Logger
}

func NewLoggingRepo(n Repository, l *slog.Logger) *LoggingRepo {
	return &LoggingRepo{next: n, logger: l}
}

func (r *LoggingRepo) Create(ctx context.Context, user *userRow) (*userRow, error) {
	start := time.Now()
	u, err := r.next.Create(ctx, user)
	if err != nil {
		r.logger.Error("repo.Create", "user_id", user.ID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.Create", "user_id", user.ID, "duration", time.Since(start))
	}
	return u, err
}

func (r *LoggingRepo) GetAll(ctx context.Context) ([]userRow, error) {
	start := time.Now()
	u, err := r.next.GetAll(ctx)
	if err != nil {
		r.logger.Error("repo.GetAll", "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.GetAll", "count", len(u), "duration", time.Since(start))
	}
	return u, err
}

func (r *LoggingRepo) GetByID(ctx context.Context, id uint) (userRow, error) {
	start := time.Now()
	u, err := r.next.GetByID(ctx, id)
	if err != nil {
		r.logger.Error("repo.GetByID", "id", id, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.GetByID", "id", id, "duration", time.Since(start))
	}
	return u, err
}

func (r *LoggingRepo) Update(ctx context.Context, user *userRow) (*userRow, error) {
	start := time.Now()
	u, err := r.next.Update(ctx, user)
	if err != nil {
		r.logger.Error("repo.Update", "id", user.ID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.Update", "id", user.ID, "duration", time.Since(start))
	}
	return u, err
}

func (r *LoggingRepo) Delete(ctx context.Context, user *userRow) error {
	start := time.Now()
	err := r.next.Delete(ctx, user)
	if err != nil {
		r.logger.Error("repo.Delete", "id", user.ID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.Delete", "id", user.ID, "duration", time.Since(start))
	}
	return err
}

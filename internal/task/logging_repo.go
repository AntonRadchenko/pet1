package task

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

func (r *LoggingRepo) CountByUserID(ctx context.Context, userID uint) (int64, error) {
	start := time.Now()
	n, err := r.next.CountByUserID(ctx, userID)
	if err != nil {
		r.logger.Error("repo.CountByUserID", "user_id", userID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.CountByUserID", "user_id", userID, "duration", time.Since(start))
	}
	return n, err
}

func (r *LoggingRepo) Create(ctx context.Context, task *taskRow) (*taskRow, error) {
	start := time.Now()
	t, err := r.next.Create(ctx, task)
	if err != nil {
		r.logger.Error("repo.Create", "user_id", task.UserID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.Create", "user_id", task.UserID, "duration", time.Since(start))
	}
	return t, err
}

func (r *LoggingRepo) GetAll(ctx context.Context) ([]taskRow, error) {
	start := time.Now()
	t, err := r.next.GetAll(ctx)
	if err != nil {
		r.logger.Error("repo.GetAll", "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.GetAll", "count", len(t), "duration", time.Since(start))
	}
	return t, err
}

func (r *LoggingRepo) GetByID(ctx context.Context, id uint) (taskRow, error) {
	start := time.Now()
	t, err := r.next.GetByID(ctx, id)
	if err != nil {
		r.logger.Error("repo.GetByID", "id", id, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.GetByID", "id", id, "duration", time.Since(start))
	}
	return t, err
}

func (r *LoggingRepo) GetAllForUser(ctx context.Context, userID uint) ([]taskRow, error) {
	start := time.Now()
	t, err := r.next.GetAllForUser(ctx, userID)
	if err != nil {
		r.logger.Error("repo.GetAllForUser", "user_id", userID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.GetAllForUser", "user_id", userID, "duration", time.Since(start))
	}
	return t, err
}

func (r *LoggingRepo) Update(ctx context.Context, task *taskRow) (*taskRow, error) {
	start := time.Now()
	u, err := r.next.Update(ctx, task)
	if err != nil {
		r.logger.Error("repo.Update", "id", task.ID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.Update", "id", task.ID, "duration", time.Since(start))
	}
	return u, err
}

func (r *LoggingRepo) Delete(ctx context.Context, task *taskRow) error {
	start := time.Now()
	err := r.next.Delete(ctx, task)
	if err != nil {
		r.logger.Error("repo.Delete", "id", task.ID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.Delete", "id", task.ID, "duration", time.Since(start))
	}
	return err
}

func (r *LoggingRepo) DeleteByUserID(ctx context.Context, userID uint) error {
	start := time.Now()
	err := r.next.DeleteByUserID(ctx, userID)
	if err != nil {
		r.logger.Error("repo.DeleteByUserID", "user_id", userID, "duration", time.Since(start), "err", err)
	} else {
		r.logger.Info("repo.DeleteByUserID", "user_id", userID, "duration", time.Since(start))
	}
	return err
}

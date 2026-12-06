package task

import (
	"time"

	"gorm.io/gorm"
)

// модель базы данных
type taskRow struct {
	ID        uint `gorm:"primaryKey;autoIncrement"`
	UserID    uint `gorm:"not null"`
	Task      string
	IsDone    bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (taskRow) TableName() string {
	return "task_structs" // как в миграции
}

func toTask(r taskRow) Task {
	return Task{
		ID:     r.ID,
		Task:   r.Task,
		IsDone: &r.IsDone,
		UserID: r.UserID,
	}
}

func toTasks(rows []taskRow) []Task {
	tasks := make([]Task, 0, len(rows))
	for _, r := range rows {
		tasks = append(tasks, toTask(r))
	}
	return tasks
}

// единый формат ошибок
// type ErrorStruct struct {
// 	Error string `json:"error"`
// }

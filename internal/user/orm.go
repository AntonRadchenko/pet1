package user

import (
	"time"

	"gorm.io/gorm"
)

// модель базы данных
type userRow struct {
	ID        uint `gorm:"primaryKey;autoIncrement"`
	Email     string
	Password  string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (userRow) TableName() string {
	return "user_structs" // как в миграции
}

func toUser(r userRow) User {
	return User{
		ID:    r.ID,
		Email: r.Email,
	}
}

func toUsers(rows []userRow) []User {
	users := make([]User, 0, len(rows))
	for _, r := range rows {
		users = append(users, toUser(r))
	}
	return users
}

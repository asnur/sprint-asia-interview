package model

import "time"

type (
	Tasks struct {
		BaseModel
		ID          int64      `gorm:"column:id;primaryKey;autoIncrement"`
		Title       string     `gorm:"column:title;type:text;not null"`
		Description string     `gorm:"column:description;type:text"`
		UserID      int64      `gorm:"column:user_id;type:bigint;not null"`
		Status      string     `gorm:"column:status;type:task_status;not null;default:'pending'"`
		Priority    int16      `gorm:"column:priority;type:smallint;default:0"`
		Deadline    time.Time  `gorm:"column:deadline;type:timestamp"`
		CompletedAt *time.Time `gorm:"column:completed_at;type:timestamp"`
		SubTasks    []SubTasks `gorm:"foreignKey:TaskID;references:ID"`
	}
)

func (Tasks) TableName() string {
	return "tasks"
}

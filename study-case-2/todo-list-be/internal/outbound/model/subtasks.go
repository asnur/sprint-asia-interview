package model

import "time"

type (
	SubTasks struct {
		BaseModel
		ID          int64      `gorm:"column:id;primaryKey;autoIncrement"`
		TaskID      int64      `gorm:"column:task_id;type:bigint;not null"`
		Title       string     `gorm:"column:title;type:text;not null"`
		IsCompleted bool       `gorm:"column:is_completed;type:boolean;not null;default:false"`
		DueDate     time.Time  `gorm:"column:due_date;type:timestamp"`
		Position    int16      `gorm:"column:position;type:smallint;default:0"`
		CompletedAt *time.Time `gorm:"column:completed_at;type:timestamp"`
	}
)

func (SubTasks) TableName() string {
	return "subtasks"
}

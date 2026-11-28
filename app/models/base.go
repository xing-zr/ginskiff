package models

import "time"

type Timestamps struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TimestampsIndex struct {
	CreatedAt time.Time `gorm:"index"`
	UpdatedAt time.Time
}

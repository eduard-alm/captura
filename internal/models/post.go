package models

import "time"

type Post struct {
	ID			int64		`json:"id"`
	UserID		int64		`json:"user_id" gorm:"not null;index"`
	Species		string		`json:"species" gorm:"not null"`
	CaughtAt	time.Time	`json:"caught_at" gorm:"not null"`
	Place 		string		`json:"place" gorm:"not null"`
	Size 		*float64	`json:"size,omitempty"`
	Weight		*float64	`json:"weight,omitempty"`
	Bait		*string		`json:"bait,omitempty"`
	CreatedAt	time.Time	`json:"created_at"`	
}
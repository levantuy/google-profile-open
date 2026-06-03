package model

import "time"

type GoogleProfile struct {
	ID             int64      `json:"id" gorm:"column:id;primaryKey"`
	ComputerID     *int       `json:"computerId,omitempty" gorm:"column:computer_id"`
	ProfileID      string     `json:"profileId" gorm:"column:profile_id"`
	Status         *int       `json:"status,omitempty" gorm:"column:status"`
	Description    *string    `json:"description,omitempty" gorm:"column:description"`
	CreateAt       time.Time  `json:"createAt" gorm:"column:create_at"`
	WindowPosition string     `json:"windowPosition" gorm:"column:window_position"`
	EmailID        *int64     `json:"emailId,omitempty" gorm:"column:email_id"`
	Email          *EmailLite `json:"email,omitempty" gorm:"foreignKey:EmailID;references:ID"`
}

func (GoogleProfile) TableName() string {
	return "google_profile"
}

type EmailLite struct {
	ID    int64  `json:"id" gorm:"column:id;primaryKey"`
	Email string `json:"email" gorm:"column:email"`
}

func (EmailLite) TableName() string {
	return "email"
}

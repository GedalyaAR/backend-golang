package models

import "time"

// User is a registered account in the application.
type User struct {
    Id        uint      `json:"id" gorm:"primaryKey"`
    Name      string    `json:"name"`
    Username  string    `json:"username" gorm:"unique;not null"`
    Email     string    `json:"email" gorm:"unique;not null"`
    Password  string    `json:"password"` // shortcut: stored as plain text, hash it before saving real users
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

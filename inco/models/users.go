package models

type User struct {
	ID       int    `gorm:"serial primaryKey" json:"id"`
	Username string `gorm:"unique;not null;size:100" json:"username"`
	Password string `gorm:"not null" json:"password"`
}

package model_todo

type Todo struct {
	ID          int    `gorm:"serial primaryKey" json:"id"`
	Title       string `gorm:"unique;not null;size:255" json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

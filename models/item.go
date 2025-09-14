package models


type Item struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	ImageURL string `json:"image_url"`
	UserID   string `json:"user_id"`
}

type Message struct {
	ID         int    `json:"id"`
	UserID     string `json:"user_id"`     
	SenderID   string `json:"sender_id"`   
	SenderName string `json:"sender_name"`
	Content    string `json:"content"`    
}
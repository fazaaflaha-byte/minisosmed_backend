package services

import (
	"encoding/json"
	"log"

	"github.com/gofiber/websocket/v2"
)

type Hub struct {
	clients    map[*websocket.Conn]bool
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	broadcast  chan any
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]bool),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
		broadcast:  make(chan any, 32),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true
		case c := <-h.unregister:
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				_ = c.Close()
			}
		case msg := <-h.broadcast:
			data, err := json.Marshal(msg)
			if err != nil {
				log.Println("ws marshal error:", err)
				continue
			}
			for c := range h.clients {
				if err := c.WriteMessage(websocket.TextMessage, data); err != nil {
					delete(h.clients, c)
					_ = c.Close()
				}
			}
		}
	}
}

func (h *Hub) Register(c *websocket.Conn)   { h.register <- c }
func (h *Hub) Unregister(c *websocket.Conn) { h.unregister <- c }
func (h *Hub) Broadcast(msg any)            { h.broadcast <- msg }

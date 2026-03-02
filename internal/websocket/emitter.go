package websocket

import (
	"log"

	"github.com/airpaste/airpaste/internal/clipboard"
	"github.com/airpaste/airpaste/internal/model"
)

type WebSocketEventEmitter struct {
	hub *Hub
}

func NewWebSocketEventEmitter(hub *Hub) clipboard.EventEmitter {
	return &WebSocketEventEmitter{
		hub: hub,
	}
}

func (e *WebSocketEventEmitter) EmitItemCreated(item *model.ClipboardItem) {
	log.Printf("Emitting item_created event: %s", item.ID)
	e.hub.BroadcastEvent(Event{
		Type: EventTypeItemCreated,
		Data: map[string]any{
			"id":           item.ID,
			"type":         string(item.Type),
			"title":        item.Title,
			"size":         item.Size,
			"mime_type":    item.MIMEType,
			"storage":      string(item.Storage),
			"created_at":   item.CreatedAt,
			"last_access_at": item.LastAccessAt,
			"expires_at":   item.ExpiresAt,
		},
	})
}

func (e *WebSocketEventEmitter) EmitItemDeleted(id string) {
	log.Printf("Emitting item_deleted event: %s", id)
	e.hub.BroadcastEvent(Event{
		Type: EventTypeItemDeleted,
		Data: map[string]any{
			"id": id,
		},
	})
}

func (e *WebSocketEventEmitter) EmitItemExpired(id string) {
	log.Printf("Emitting item_expired event: %s", id)
	e.hub.BroadcastEvent(Event{
		Type: EventTypeItemExpired,
		Data: map[string]any{
			"id": id,
		},
	})
}

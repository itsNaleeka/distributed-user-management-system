package ws

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"

	"user-management/internal/models"

	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
)

type UserClient interface {
	CreateUser(req models.CreateUserRequest) (*models.UserData, error)
	GetUser(id string) (*models.UserData, error)
	ListUsers() ([]models.UserData, error)
	UpdateUser(req models.UpdateUserRequest) (*models.UserData, error)
	DeleteUser(id string) error
	Subscribe(eventType string, handler func(models.UserEvent)) (*nats.Subscription, error)
	Unsubscribe(sub *nats.Subscription) error
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Handler struct {
	client UserClient
}

func NewHandler(client UserClient) *Handler {
	return &Handler{client: client}
}

type conn struct {
	mu sync.Mutex
	ws *websocket.Conn
}

func (c *conn) send(msg OutgoingMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		slog.Error("Failed to marshal WS message", "error", err)
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.ws.WriteMessage(websocket.TextMessage, data); err != nil {
		slog.Error("Failed to write WS message", "error", err)
	}
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	wsConn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("WebSocket upgrade failed", "error", err)
		return
	}

	c := &conn{ws: wsConn}
	slog.Info("WebSocket client connected", "remote", r.RemoteAddr)

	var subsMu sync.Mutex
	subs := map[string]*nats.Subscription{}

	defer func() {
		wsConn.Close()
		slog.Info("WebSocket client disconnected", "remote", r.RemoteAddr)

		subsMu.Lock()
		defer subsMu.Unlock()
		for eventType, sub := range subs {
			if err := h.client.Unsubscribe(sub); err != nil {
				slog.Error("Failed to unsubscribe on disconnect", "event", eventType, "error", err)
			}
		}
	}()

	for {
		_, data, err := wsConn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				slog.Error("WebSocket read error", "error", err)
			}
			break
		}

		var msg IncomingMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			c.send(OutgoingMessage{Type: "response", Error: "invalid message format"})
			continue
		}

		slog.Info("WebSocket message received", "action", msg.Action, "request_id", msg.RequestID)

		switch msg.Action {

		case "create_user":
			req, err := decodePayload[models.CreateUserRequest](msg.Payload)
			if err != nil {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "invalid payload"})
				continue
			}
			user, err := h.client.CreateUser(req)
			if err != nil {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: err.Error()})
				continue
			}
			c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Payload: user})

		case "get_user":
			id, _ := msg.Payload["user_id"].(string)
			if id == "" {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "missing user_id"})
				continue
			}
			user, err := h.client.GetUser(id)
			if err != nil {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "user not found"})
				continue
			}
			c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Payload: user})

		case "list_users":
			users, err := h.client.ListUsers()
			if err != nil {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: err.Error()})
				continue
			}
			c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Payload: users})

		case "update_user":
			req, err := decodePayload[models.UpdateUserRequest](msg.Payload)
			if err != nil {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "invalid payload"})
				continue
			}
			user, err := h.client.UpdateUser(req)
			if err != nil {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: err.Error()})
				continue
			}
			c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Payload: user})

		case "delete_user":
			id, _ := msg.Payload["user_id"].(string)
			if id == "" {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "missing user_id"})
				continue
			}
			if err := h.client.DeleteUser(id); err != nil {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: err.Error()})
				continue
			}
			c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Payload: map[string]string{"status": "deleted"}})

		case "subscribe":
			eventType, _ := msg.Payload["event"].(string)
			if eventType == "" {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "missing event"})
				continue
			}

			subsMu.Lock()
			if _, exists := subs[eventType]; exists {
				subsMu.Unlock()
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "already subscribed"})
				continue
			}

			sub, err := h.client.Subscribe(eventType, func(event models.UserEvent) {
				c.send(OutgoingMessage{
					Type:    "event",
					Event:   "user." + event.Type,
					Payload: event.User,
				})
			})
			if err != nil {
				subsMu.Unlock()
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "failed to subscribe"})
				continue
			}
			subs[eventType] = sub
			subsMu.Unlock()

			slog.Info("WebSocket subscribed to event", "event", eventType)
			c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Payload: map[string]string{"subscribed": eventType}})

		case "unsubscribe":
			eventType, _ := msg.Payload["event"].(string)
			if eventType == "" {
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "missing event"})
				continue
			}

			subsMu.Lock()
			sub, exists := subs[eventType]
			if !exists {
				subsMu.Unlock()
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "not subscribed"})
				continue
			}
			if err := h.client.Unsubscribe(sub); err != nil {
				subsMu.Unlock()
				c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "failed to unsubscribe"})
				continue
			}
			delete(subs, eventType)
			subsMu.Unlock()

			slog.Info("WebSocket unsubscribed from event", "event", eventType)
			c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Payload: map[string]string{"unsubscribed": eventType}})

		default:
			c.send(OutgoingMessage{RequestID: msg.RequestID, Type: "response", Error: "unknown action: " + msg.Action})
		}
	}
}

func decodePayload[T any](payload map[string]any) (T, error) {
	var result T
	data, err := json.Marshal(payload)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(data, &result)
	return result, err
}

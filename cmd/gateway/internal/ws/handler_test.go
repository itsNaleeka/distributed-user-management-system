package ws

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"user-management/internal/models"

	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
)

type mockClient struct {
	createFn      func(req models.CreateUserRequest) (*models.UserData, error)
	getFn         func(id string) (*models.UserData, error)
	listFn        func() ([]models.UserData, error)
	updateFn      func(req models.UpdateUserRequest) (*models.UserData, error)
	deleteFn      func(id string) error
	subscribeFn   func(eventType string, handler func(models.UserEvent)) (*nats.Subscription, error)
	unsubscribeFn func(sub *nats.Subscription) error
}

func (m *mockClient) CreateUser(req models.CreateUserRequest) (*models.UserData, error) {
	return m.createFn(req)
}
func (m *mockClient) GetUser(id string) (*models.UserData, error) { return m.getFn(id) }
func (m *mockClient) ListUsers() ([]models.UserData, error)       { return m.listFn() }
func (m *mockClient) UpdateUser(req models.UpdateUserRequest) (*models.UserData, error) {
	return m.updateFn(req)
}
func (m *mockClient) DeleteUser(id string) error { return m.deleteFn(id) }
func (m *mockClient) Subscribe(eventType string, h func(models.UserEvent)) (*nats.Subscription, error) {
	return m.subscribeFn(eventType, h)
}

func (m *mockClient) Unsubscribe(sub *nats.Subscription) error {
	return m.unsubscribeFn(sub)
}

func startTestServer(t *testing.T, mock *mockClient) *websocket.Conn {
	t.Helper()
	h := NewHandler(mock)
	srv := httptest.NewServer(http.HandlerFunc(h.ServeWS))
	t.Cleanup(srv.Close)

	url := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("failed to connect to WS: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func sendAndReceive(t *testing.T, conn *websocket.Conn, msg IncomingMessage) OutgoingMessage {
	t.Helper()
	data, _ := json.Marshal(msg)
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		t.Fatalf("failed to send WS message: %v", err)
	}
	_, resp, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("failed to read WS message: %v", err)
	}
	var out OutgoingMessage
	if err := json.Unmarshal(resp, &out); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	return out
}

func TestWS_CreateUser(t *testing.T) {
	mock := &mockClient{
		createFn: func(req models.CreateUserRequest) (*models.UserData, error) {
			return &models.UserData{UserID: "abc-123", Email: req.Email}, nil
		},
	}
	conn := startTestServer(t, mock)

	resp := sendAndReceive(t, conn, IncomingMessage{
		Action:    "create_user",
		RequestID: "req-1",
		Payload: map[string]any{
			"first_name": "John",
			"last_name":  "Doe",
			"email":      "john@example.com",
		},
	})

	if resp.Error != "" {
		t.Errorf("unexpected error: %s", resp.Error)
	}
	if resp.RequestID != "req-1" {
		t.Errorf("expected request_id req-1, got %s", resp.RequestID)
	}
}

func TestWS_GetUser(t *testing.T) {
	mock := &mockClient{
		getFn: func(id string) (*models.UserData, error) {
			return &models.UserData{UserID: id, FirstName: "Jane"}, nil
		},
	}
	conn := startTestServer(t, mock)

	resp := sendAndReceive(t, conn, IncomingMessage{
		Action:    "get_user",
		RequestID: "req-2",
		Payload:   map[string]any{"user_id": "abc-123"},
	})

	if resp.Error != "" {
		t.Errorf("unexpected error: %s", resp.Error)
	}
}

func TestWS_ListUsers(t *testing.T) {
	mock := &mockClient{
		listFn: func() ([]models.UserData, error) {
			return []models.UserData{{UserID: "abc-123"}}, nil
		},
	}
	conn := startTestServer(t, mock)

	resp := sendAndReceive(t, conn, IncomingMessage{
		Action:    "list_users",
		RequestID: "req-3",
	})

	if resp.Error != "" {
		t.Errorf("unexpected error: %s", resp.Error)
	}
}

func TestWS_DeleteUser(t *testing.T) {
	mock := &mockClient{
		deleteFn: func(id string) error { return nil },
	}
	conn := startTestServer(t, mock)

	resp := sendAndReceive(t, conn, IncomingMessage{
		Action:    "delete_user",
		RequestID: "req-4",
		Payload:   map[string]any{"user_id": "abc-123"},
	})

	if resp.Error != "" {
		t.Errorf("unexpected error: %s", resp.Error)
	}
}

func TestWS_UnknownAction(t *testing.T) {
	conn := startTestServer(t, &mockClient{})

	resp := sendAndReceive(t, conn, IncomingMessage{
		Action:    "do_something_weird",
		RequestID: "req-5",
	})

	if resp.Error == "" {
		t.Error("expected error for unknown action, got none")
	}
}

func TestWS_SubscribeReceivesEvent(t *testing.T) {
	var capturedHandler func(models.UserEvent)

	mock := &mockClient{
		subscribeFn: func(eventType string, h func(models.UserEvent)) (*nats.Subscription, error) {
			capturedHandler = h
			return &nats.Subscription{}, nil
		},
		unsubscribeFn: func(sub *nats.Subscription) error { return nil },
	}
	conn := startTestServer(t, mock)

	resp := sendAndReceive(t, conn, IncomingMessage{
		Action:    "subscribe",
		RequestID: "req-6",
		Payload:   map[string]any{"event": "created"},
	})
	if resp.Error != "" {
		t.Fatalf("subscribe failed: %s", resp.Error)
	}

	go func() {
		time.Sleep(50 * time.Millisecond)
		capturedHandler(models.UserEvent{
			Type: "created",
			User: &models.UserData{UserID: "new-user"},
		})
	}()

	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("failed to read event: %v", err)
	}
	var event OutgoingMessage
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatalf("failed to unmarshal event: %v", err)
	}

	if event.Type != "event" {
		t.Errorf("expected type 'event', got '%s'", event.Type)
	}
	if event.Event != "user.created" {
		t.Errorf("expected event 'user.created', got '%s'", event.Event)
	}
}

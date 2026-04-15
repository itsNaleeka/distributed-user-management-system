package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"user-management/internal/db"
	"user-management/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/nats-io/nats.go"
)

func setupTest(t *testing.T) (*UserHandler, *nats.Conn) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, "postgres://postgres:postgres123@localhost:5435/user_management?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to connect to DB: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		t.Fatalf("failed to connect to NATS: %v", err)
	}
	t.Cleanup(func() { nc.Close() })

	queries := db.New(conn)
	h := New(queries, nc)

	if err := h.Register(nc); err != nil {
		t.Fatalf("failed to register handlers: %v", err)
	}

	return h, nc
}

func natsRequest(t *testing.T, nc *nats.Conn, subject string, payload any, target any) {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}
	msg, err := nc.Request(subject, data, 5*time.Second)
	if err != nil {
		t.Fatalf("NATS request failed: %v", err)
	}
	if err := json.Unmarshal(msg.Data, target); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
}

func TestHandleCreate(t *testing.T) {
	_, nc := setupTest(t)

	req := models.CreateUserRequest{
		FirstName: "John",
		LastName:  "Doe",
		Email:     fmt.Sprintf("john_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	}

	var resp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.create", req, &resp)

	if resp.Error != "" {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
	if resp.User == nil {
		t.Fatal("expected user in response, got nil")
	}
	if resp.User.Email != req.Email {
		t.Errorf("expected email %s, got %s", req.Email, resp.User.Email)
	}
	if resp.User.UserID == "" {
		t.Error("expected user_id to be set")
	}
}

func TestHandleGet(t *testing.T) {
	_, nc := setupTest(t)

	// first create a user
	createReq := models.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     fmt.Sprintf("jane_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	}
	var createResp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.create", createReq, &createResp)

	if createResp.User == nil {
		t.Fatal("setup failed: user not created")
	}

	// now get it
	var getResp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.get", models.GetUserRequest{
		UserID: createResp.User.UserID,
	}, &getResp)

	if getResp.Error != "" {
		t.Fatalf("unexpected error: %s", getResp.Error)
	}
	if getResp.User.Email != createReq.Email {
		t.Errorf("expected email %s, got %s", createReq.Email, getResp.User.Email)
	}
}

func TestHandleList(t *testing.T) {
	_, nc := setupTest(t)

	var resp models.ListUserResponse
	natsRequest(t, nc, "user.v1.rpc.list", struct{}{}, &resp)

	if resp.Error != "" {
		t.Fatalf("unexpected error: %s", resp.Error)
	}
}

func TestHandleUpdate(t *testing.T) {
	_, nc := setupTest(t)

	// create first
	createReq := models.CreateUserRequest{
		FirstName: "Update",
		LastName:  "Me",
		Email:     fmt.Sprintf("update_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	}
	var createResp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.create", createReq, &createResp)

	if createResp.User == nil {
		t.Fatal("setup failed: user not created")
	}

	// now update
	var updateResp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.update", models.UpdateUserRequest{
		UserID:    createResp.User.UserID,
		FirstName: "Updated",
		LastName:  "Name",
		Email:     createReq.Email,
		Status:    "Active",
	}, &updateResp)

	if updateResp.Error != "" {
		t.Fatalf("unexpected error: %s", updateResp.Error)
	}
	if updateResp.User.FirstName != "Updated" {
		t.Errorf("expected FirstName 'Updated', got %s", updateResp.User.FirstName)
	}
}

func TestHandleDelete(t *testing.T) {
	_, nc := setupTest(t)

	createReq := models.CreateUserRequest{
		FirstName: "Delete",
		LastName:  "Me",
		Email:     fmt.Sprintf("delete_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	}
	var createResp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.create", createReq, &createResp)

	if createResp.User == nil {
		t.Fatal("setup failed: user not created")
	}

	var deleteResp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.delete", models.DeleteUserRequest{
		UserID: createResp.User.UserID,
	}, &deleteResp)

	if deleteResp.Error != "" {
		t.Fatalf("unexpected error: %s", deleteResp.Error)
	}

	var getResp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.get", models.GetUserRequest{
		UserID: createResp.User.UserID,
	}, &getResp)

	if getResp.Error == "" {
		t.Error("expected error after delete, got none")
	}
}

func TestUserCreatedEvent(t *testing.T) {
	_, nc := setupTest(t)

	received := make(chan models.UserEvent, 1)

	sub, err := nc.Subscribe("user.v1.events.created", func(msg *nats.Msg) {
		var event models.UserEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			t.Errorf("failed to unmarshal event: %v", err)
			return
		}
		received <- event
	})
	if err != nil {
		t.Fatalf("failed to subscribe to event: %v", err)
	}
	defer func() {
		_ = sub.Unsubscribe()
	}()

	req := models.CreateUserRequest{
		FirstName: "Event",
		LastName:  "Test",
		Email:     fmt.Sprintf("event_%d@test.com", time.Now().UnixNano()),
		Status:    "Active",
	}
	var resp models.UserResponse
	natsRequest(t, nc, "user.v1.rpc.create", req, &resp)

	if resp.User == nil {
		t.Fatal("user not created")
	}

	select {
	case event := <-received:
		if event.Type != "created" {
			t.Errorf("expected event type 'created', got '%s'", event.Type)
		}
		if event.User == nil {
			t.Error("expected user in event, got nil")
		}
		if event.User.Email != req.Email {
			t.Errorf("expected email %s, got %s", req.Email, event.User.Email)
		}
	case <-time.After(3 * time.Second):
		t.Error("timed out waiting for event")
	}
}

package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"user-management/internal/db"
	"user-management/internal/models"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nats-io/nats.go"
)

type UserHandler struct {
	queries *db.Queries
	nc      *nats.Conn
}

func New(queries *db.Queries, nc *nats.Conn) *UserHandler {
	return &UserHandler{queries: queries, nc: nc}
}

func (h *UserHandler) Register(nc *nats.Conn) error {
	subjects := map[string]nats.MsgHandler{
		"user.v1.rpc.create": h.handleCreate,
		"user.v1.rpc.get":    h.handleGet,
		"user.v1.rpc.list":   h.handleList,
		"user.v1.rpc.update": h.handleUpdate,
		"user.v1.rpc.delete": h.handleDelete,
	}

	for subject, handler := range subjects {
		if _, err := nc.Subscribe(subject, handler); err != nil {
			return err
		}
		slog.Info("Subscribed to NATS subject", "subject", subject)
	}

	return nil
}

func respond(msg *nats.Msg, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		slog.Error("Failed to marshal response", "error", err)
		return
	}

	if err := msg.Respond(data); err != nil {
		slog.Error("Failed to send NATS response", "Error", err)
	}
}

func respondError(msg *nats.Msg, errMsg string) {
	respond(msg, models.UserResponse{Error: errMsg})
}

func (h *UserHandler) publish(subject string, event models.UserEvent) {
	data, err := json.Marshal(event)
	if err != nil {
		slog.Error("Failed to marshal event", "subject", subject, "error", err)
		return
	}
	if err := h.nc.Publish(subject, data); err != nil {
		slog.Error("Failed to publish event", "subject", subject, "error", err)
		return
	}
	slog.Info("Published event", "subject", subject)
}

func (h *UserHandler) handleCreate(msg *nats.Msg) {
	var req models.CreateUserRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, "invalid request body")
		return
	}

	slog.Info("RPC create user", "email", req.Email)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := h.queries.CreateUser(ctx, db.CreateUserParams{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     pgtype.Text{String: req.Phone, Valid: req.Phone != ""},
		Age:       pgtype.Int4{Int32: req.Age, Valid: req.Age != 0},
		Status:    db.UserStatus(req.Status),
	})
	if err != nil {
		slog.Error("Failed to create user", "error", err)
		respondError(msg, "failed to create user")
		return
	}

	userData := dbUserToData(user)
	respond(msg, models.UserResponse{User: userData})
	h.publish("user.v1.events.created", models.UserEvent{Type: "created", User: userData})
}

func (h *UserHandler) handleGet(msg *nats.Msg) {
	var req models.GetUserRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, "invalid request body")
		return
	}

	slog.Info("RPC get user", "user_id", req.UserID)

	var uid pgtype.UUID
	if err := uid.Scan(req.UserID); err != nil {
		respondError(msg, "invalid user_id")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := h.queries.GetUser(ctx, uid)
	if err != nil {
		respondError(msg, "user not found")
		return
	}

	respond(msg, models.UserResponse{User: dbUserToData(user)})
}

func (h *UserHandler) handleList(msg *nats.Msg) {
	slog.Info("RPC list users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	users, err := h.queries.ListUsers(ctx)
	if err != nil {
		respondError(msg, "failed to list users")
		return
	}

	var result []models.UserData
	for _, u := range users {
		result = append(result, *dbUserToData(u))
	}

	respond(msg, models.ListUserResponse{Users: result})
}

func (h *UserHandler) handleUpdate(msg *nats.Msg) {
	var req models.UpdateUserRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, "invalid request body")
		return
	}

	slog.Info("RPC update user", "user_id", req.UserID)

	var uid pgtype.UUID
	if err := uid.Scan(req.UserID); err != nil {
		respondError(msg, "invalid user_id")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := h.queries.UpdateUser(ctx, db.UpdateUserParams{
		UserID:    uid,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     pgtype.Text{String: req.Phone, Valid: req.Phone != ""},
		Age:       pgtype.Int4{Int32: req.Age, Valid: req.Age != 0},
		Status:    db.UserStatus(req.Status),
	})
	if err != nil {
		slog.Error("Failed to update user", "error", err)
		respondError(msg, "failed to update user")
		return
	}
	userData := dbUserToData(user)
	respond(msg, models.UserResponse{User: userData})
	h.publish("user.v1.events.updated", models.UserEvent{Type: "updated", User: userData})
}

func (h *UserHandler) handleDelete(msg *nats.Msg) {
	var req models.DeleteUserRequest
	if err := json.Unmarshal(msg.Data, &req); err != nil {
		respondError(msg, "invalid request body")
		return
	}

	slog.Info("RPC delete user", "user_id", req.UserID)

	var uid pgtype.UUID
	if err := uid.Scan(req.UserID); err != nil {
		respondError(msg, "invalid user_id")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.queries.DeleteUser(ctx, uid); err != nil {
		slog.Error("Failed to delete user", "error", err)
		respondError(msg, "failed to delete user")
		return
	}
	respond(msg, models.UserResponse{})
	h.publish("user.v1.events.deleted", models.UserEvent{Type: "deleted", User: &models.UserData{UserID: req.UserID}})
}

func dbUserToData(u db.User) *models.UserData {
	return &models.UserData{
		UserID:    u.UserID.String(),
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Email:     u.Email,
		Phone:     u.Phone.String,
		Age:       u.Age.Int32,
		Status:    string(u.Status),
	}
}

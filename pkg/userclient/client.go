package userclient

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"user-management/internal/models"

	"github.com/nats-io/nats.go"
)

const defaultTimeout = 10 * time.Second

type Clients struct {
	nc *nats.Conn
}

func New(nc *nats.Conn) *Clients {
	return &Clients{nc: nc}
}

func (c *Clients) request(subject string, payload any, target any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	slog.Info("NATS RPC request", "subject", subject)

	msg, err := c.nc.Request(subject, data, defaultTimeout)
	if err != nil {
		return fmt.Errorf("NATS request failed: %w", err)
	}

	if err := json.Unmarshal(msg.Data, target); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}

func (c *Clients) CreateUser(req models.CreateUserRequest) (*models.UserData, error) {
	var resp models.UserResponse
	if err := c.request("user.v1.rpc.create", req, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.User, nil
}

func (c *Clients) GetUser(userID string) (*models.UserData, error) {
	var resp models.UserResponse
	if err := c.request("user.v1.rpc.get", models.GetUserRequest{UserID: userID}, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.User, nil
}

func (c *Clients) ListUsers() ([]models.UserData, error) {
	var resp models.ListUserResponse
	if err := c.request("user.v1.rpc.list", struct{}{}, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.Users, nil
}

func (c *Clients) UpdateUser(req models.UpdateUserRequest) (*models.UserData, error) {
	var resp models.UserResponse
	if err := c.request("user.v1.rpc.update", req, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.User, nil
}

func (c *Clients) DeleteUser(userID string) error {
	var resp models.UserResponse
	if err := c.request("user.v1.rpc.delete", models.DeleteUserRequest{UserID: userID}, &resp); err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf("%s", resp.Error)
	}
	return nil
}

func (c *Clients) Subscribe(eventType string, handler func(models.UserEvent)) (*nats.Subscription, error) {
	subject := "user.v1.events." + eventType
	slog.Info("Subscribing to user events", "subject", subject)

	sub, err := c.nc.Subscribe(subject, func(msg *nats.Msg) {
		var event models.UserEvent
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			slog.Error("Failed to unmarshal event", "subject", subject, "error", err)
			return
		}
		handler(event)
	})
	if err != nil {
		return nil, fmt.Errorf("failed to subscribe to %s: %w", subject, err)
	}

	return sub, nil
}

func (c *Clients) Unsubscribe(sub *nats.Subscription) error {
	if err := sub.Unsubscribe(); err != nil {
		return fmt.Errorf("failed to unsubscribe: %w", err)
	}
	slog.Info("Unsubscribed from user events", "subject", sub.Subject)
	return nil
}

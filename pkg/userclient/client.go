package userclient

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"user-management/internal/models"

	"github.com/nats-io/nats.go"
)

const defaultTimeout = 10 * time.Second

type cache struct {
	mu    sync.RWMutex
	users map[string]models.UserData
}

func (c *cache) set(user models.UserData) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.users[user.UserID] = user
	slog.Info("Cache set", "user_id", user.UserID)
}

func (c *cache) delete(userID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.users, userID)
	slog.Info("Cache delete", "user_id", userID)
}

func (c *cache) get(userID string) (models.UserData, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	user, ok := c.users[userID]
	return user, ok
}

func (c *cache) list() []models.UserData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]models.UserData, 0, len(c.users))
	for _, u := range c.users {
		result = append(result, u)
	}
	return result
}

type ClientOptions struct {
	CacheEnabled bool
}

type Client struct {
	nc           *nats.Conn
	cache        *cache
	subs         []*nats.Subscription
	cacheEnabled bool
}

func New(nc *nats.Conn, opts ClientOptions) (*Client, error) {
	c := &Client{
		nc:           nc,
		cache:        &cache{users: make(map[string]models.UserData)},
		cacheEnabled: opts.CacheEnabled,
	}

	if opts.CacheEnabled {
		if err := c.loadCache(); err != nil {
			return nil, fmt.Errorf("failed to load cache: %w", err)
		}
		if err := c.startEventSync(); err != nil {
			return nil, fmt.Errorf("failed to start event sync: %w", err)
		}
	}

	return c, nil
}

func (c *Client) loadCache() error {
	users, err := c.listFromRPC()
	if err != nil {
		return err
	}
	for _, u := range users {
		c.cache.set(u)
	}
	slog.Info("Cache loaded", "count", len(users))
	return nil
}

func (c *Client) startEventSync() error {
	events := map[string]func(models.UserEvent){
		"user.v1.events.created": func(e models.UserEvent) {
			if e.User != nil {
				c.cache.set(*e.User)
			}
		},
		"user.v1.events.updated": func(e models.UserEvent) {
			if e.User != nil {
				c.cache.set(*e.User)
			}
		},
		"user.v1.events.deleted": func(e models.UserEvent) {
			if e.User != nil {
				c.cache.delete(e.User.UserID)
			}
		},
	}

	for subject, handler := range events {
		h := handler
		sub, err := c.nc.Subscribe(subject, func(msg *nats.Msg) {
			var event models.UserEvent
			if err := json.Unmarshal(msg.Data, &event); err != nil {
				slog.Error("Failed to unmarshal event", "subject", subject, "error", err)
				return
			}
			h(event)
		})
		if err != nil {
			return fmt.Errorf("failed to subscribe to %s: %w", subject, err)
		}
		c.subs = append(c.subs, sub)
		slog.Info("Cache syncing on", "subject", subject)
	}

	return nil
}

func (c *Client) Close() {
	for _, sub := range c.subs {
		if err := sub.Unsubscribe(); err != nil {
			slog.Error("Failed to unsubscribe", "error", err)
		}
	}
}

func (c *Client) request(subject string, payload any, target any) error {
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

func (c *Client) CreateUser(req models.CreateUserRequest) (*models.UserData, error) {
	var resp models.UserResponse
	if err := c.request("user.v1.rpc.create", req, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.User, nil
}

func (c *Client) GetUser(userID string) (*models.UserData, error) {
	if c.cacheEnabled {
		if user, ok := c.cache.get(userID); ok {
			slog.Info("Cache hit", "user_id", userID)
			return &user, nil
		}
		slog.Info("Cache miss", "user_id", userID)
	}
	return c.getUserFromRPC(userID)
}

func (c *Client) ListUsers() ([]models.UserData, error) {
	if c.cacheEnabled {
		users := c.cache.list()
		slog.Info("Cache list", "count", len(users))
		return users, nil
	}
	return c.listFromRPC()
}

func (c *Client) UpdateUser(req models.UpdateUserRequest) (*models.UserData, error) {
	var resp models.UserResponse
	if err := c.request("user.v1.rpc.update", req, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.User, nil
}

func (c *Client) DeleteUser(userID string) error {
	var resp models.UserResponse
	if err := c.request("user.v1.rpc.delete", models.DeleteUserRequest{UserID: userID}, &resp); err != nil {
		return err
	}
	if resp.Error != "" {
		return fmt.Errorf("%s", resp.Error)
	}
	return nil
}

func (c *Client) getUserFromRPC(userID string) (*models.UserData, error) {
	var resp models.UserResponse
	if err := c.request("user.v1.rpc.get", models.GetUserRequest{UserID: userID}, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.User, nil
}

func (c *Client) listFromRPC() ([]models.UserData, error) {
	var resp models.ListUserResponse
	if err := c.request("user.v1.rpc.list", struct{}{}, &resp); err != nil {
		return nil, err
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	return resp.Users, nil
}

func (c *Client) Subscribe(eventType string, handler func(models.UserEvent)) (*nats.Subscription, error) {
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

func (c *Client) Unsubscribe(sub *nats.Subscription) error {
	if err := sub.Unsubscribe(); err != nil {
		return fmt.Errorf("failed to unsubscribe: %w", err)
	}
	slog.Info("Unsubscribed from user events", "subject", sub.Subject)
	return nil
}

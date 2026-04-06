package userclient

import (
	"context"

	"github.com/nats-io/nats.go"
)

type Clients struct {
	nc *nats.Conn
}

func NewClient(url string) (*Clients, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	return &Clients{nc: nc}, nil
}

func (c *Clients) GetUser(ctx context.Context, id string) (string, error) {
	return "user data", nil
}

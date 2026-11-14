package messaging

import (
    "log"

    "github.com/nats-io/nats.go"
)

type NATSClient struct {
	conn *nats.Conn
}

func NewNATSConnection(url string) (*NATSClient, error) {
	nc, err := nats.Connect(
		url,
		nats.Name("auth-service"),
	)

	if err != nil {
		return nil, err
	}

	log.Println("Connected to NATS")

	return &NATSClient{
		conn: nc,
	}, nil
}

func (n *NATSClient) Conn() *nats.Conn {
    return n.conn
}

func (n *NATSClient) Close() error {
	return n.conn.Drain()
}
package smtp

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"time"
)

type Client struct {
	host    string
	port    string
	from    string
	timeout time.Duration
}

type Config struct {
	Host    string
	Port    string
	From    string
	Timeout time.Duration
}

func NewClient(cfg Config) *Client {
	return &Client{
		host:    cfg.Host,
		port:    cfg.Port,
		from:    cfg.From,
		timeout: cfg.Timeout,
	}
}

func (c *Client) Send(ctx context.Context, to, subject, body string) error {
	addr := net.JoinHostPort(c.host, c.port)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		c.from, to, subject, body)

	done := make(chan error, 1)
	go func() {
		done <- smtp.SendMail(addr, nil, c.from, []string{to}, []byte(msg))
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}
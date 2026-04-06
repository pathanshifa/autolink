package smtp

import (
	"fmt"
	gsmtp "net/smtp"
)

type Client struct {
	cfg Config
}

func NewClient(cfg Config) *Client {
	return &Client{cfg: cfg}
}

func (c *Client) Send(to, subject, body string) error {
	auth := gsmtp.PlainAuth("", c.cfg.Username, c.cfg.Password, c.cfg.Host)

	from := fmt.Sprintf("%s <%s>", c.cfg.FromName, c.cfg.FromAddr)
	msg := buildMessage(from, to, subject, body)
	addr := fmt.Sprintf("%s:%d", c.cfg.Host, c.cfg.Port)

	return gsmtp.SendMail(addr, auth, c.cfg.FromAddr, []string{to}, []byte(msg))
}

func buildMessage(from, to, subject, body string) string {
	return fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		from, to, subject, body,
	)
}

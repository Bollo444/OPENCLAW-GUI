package openclaw

import (
    "openclaw-gui/pkg/logger"
)

type Client struct {
    host    string
    port    int
    logger  *logger.Logger
}

func New(host string, port int, l *logger.Logger) *Client {
    return &Client{host: host, port: port, logger: l}
}

func (c *Client) Connect() error {
    c.logger.Info().Str("host", c.host).Int("port", c.port).Msg("Connecting to OpenClaw")
    return nil // TODO: implement actual connection
}

func (c *Client) Send(event map[string]interface{}) error {
    c.logger.Debug().Interface("event", event).Msg("Sending to OpenClaw")
    return nil
}

package channels

import (
    "openclaw-gui/internal/config"
    "openclaw-gui/pkg/logger"
)

type Service struct {
    cfg    *config.Config
    logger *logger.Logger
}

type ChannelStatus struct {
    Name    string `json:"name"`
    Enabled bool   `json:"enabled"`
    Error   string `json:"error"`
}

func NewService(cfg *config.Config, broadcast func([]byte)) *Service {
    s := &Service{cfg: cfg, logger: logger.NewZerolog()}
    return s
}

func (s *Service) GetStatus() map[string]ChannelStatus {
    status := make(map[string]ChannelStatus)
    for _, name := range s.cfg.EnableChannels {
        enabled := false
        switch name {
        case "telegram": enabled = s.cfg.Credentials.TelegramToken != ""
        case "whatsapp": enabled = s.cfg.Credentials.WhatsAppToken != ""
        case "linkedin": enabled = s.cfg.Credentials.LinkedInToken != ""
        case "twitter": enabled = s.cfg.Credentials.TwitterToken != ""
        case "email": enabled = s.cfg.Credentials.EmailSMTPHost != "" && s.cfg.Credentials.EmailUsername != ""
        case "sms": enabled = s.cfg.Credentials.SMSSID != "" && s.cfg.Credentials.SMSToken != ""
        case "wechat": enabled = s.cfg.Credentials.WeChatToken != ""
        case "feishu": enabled = s.cfg.Credentials.FeishuToken != ""
        case "slack": enabled = s.cfg.Credentials.SlackToken != ""
        case "discord": enabled = s.cfg.Credentials.DiscordToken != ""
        }
        status[name] = ChannelStatus{Name: name, Enabled: enabled}
    }
    return status
}

func (s *Service) Start() error { return nil }
func (s *Service) Stop() {}

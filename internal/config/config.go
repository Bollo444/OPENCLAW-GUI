package config

import (
    "encoding/json"
    "os"
    "strconv"
)

type Config struct {
    BindAddress    string   `json:"bind_address"`
    OpenClawHost   string   `json:"openclaw_host"`
    OpenClawPort   int      `json:"openclaw_port"`
    DataDir        string   `json:"data_dir"`
    EnableChannels []string `json:"enable_channels"`
    Credentials    Credentials `json:"credentials"`
}

type Credentials struct {
    TelegramToken  string `json:"telegram_token"`
    WhatsAppToken  string `json:"whatsapp_token"`
    LinkedInToken  string `json:"linkedin_token"`
    TwitterToken   string `json:"twitter_token"`
    EmailSMTPHost  string `json:"email_smtp_host"`
    EmailSMTPPort  int    `json:"email_smtp_port"`
    EmailUsername  string `json:"email_username"`
    EmailPassword  string `json:"email_password"`
    SMSSID         string `json:"sms_twilio_sid"`
    SMSToken       string `json:"sms_twilio_token"`
    SMSFrom        string `json:"sms_twilio_from"`
    WeChatToken    string `json:"wechat_token"`
    FeishuToken    string `json:"feishu_token"`
    SlackToken     string `json:"slack_token"`
    DiscordToken   string `json:"discord_token"`
}

func Load() (*Config, error) {
    cfg := &Config{
        BindAddress:    ":8080",
        OpenClawHost:   "127.0.0.1",
        OpenClawPort:   5678,
        DataDir:        "./data",
        EnableChannels: []string{"telegram","whatsapp","linkedin","twitter","email","sms","wechat","feishu","slack","discord"},
    }

    if f, err := os.Open("config.json"); err == nil {
        defer f.Close()
        if err := json.NewDecoder(f).Decode(cfg); err != nil {
            return nil, err
        }
    }

    // Env overrides
    if v := os.Getenv("BIND_ADDRESS"); v != "" { cfg.BindAddress = v }
    if v := os.Getenv("OPENCLAW_HOST"); v != "" { cfg.OpenClawHost = v }
    if v := os.Getenv("OPENCLAW_PORT"); v != "" {
        if p, err := strconv.Atoi(v); err == nil { cfg.OpenClawPort = p }
    }
    if v := os.Getenv("DATA_DIR"); v != "" { cfg.DataDir = v }

    // Channel credentials from env
    if v := os.Getenv("TELEGRAM_TOKEN"); v != "" { cfg.Credentials.TelegramToken = v }
    if v := os.Getenv("WHATSAPP_TOKEN"); v != "" { cfg.Credentials.WhatsAppToken = v }
    if v := os.Getenv("LINKEDIN_TOKEN"); v != "" { cfg.Credentials.LinkedInToken = v }
    if v := os.Getenv("TWITTER_TOKEN"); v != "" { cfg.Credentials.TwitterToken = v }
    if v := os.Getenv("EMAIL_SMTP_HOST"); v != "" { cfg.Credentials.EmailSMTPHost = v }
    if v := os.Getenv("EMAIL_SMTP_PORT"); v != "" {
        if p, err := strconv.Atoi(v); err == nil { cfg.Credentials.EmailSMTPPort = p }
    }
    if v := os.Getenv("EMAIL_USERNAME"); v != "" { cfg.Credentials.EmailUsername = v }
    if v := os.Getenv("EMAIL_PASSWORD"); v != "" { cfg.Credentials.EmailPassword = v }
    if v := os.Getenv("SMS_TWILIO_SID"); v != "" { cfg.Credentials.SMSSID = v }
    if v := os.Getenv("SMS_TWILIO_TOKEN"); v != "" { cfg.Credentials.SMSToken = v }
    if v := os.Getenv("SMS_TWILIO_FROM"); v != "" { cfg.Credentials.SMSFrom = v }
    if v := os.Getenv("WECHAT_TOKEN"); v != "" { cfg.Credentials.WeChatToken = v }
    if v := os.Getenv("FEISHU_TOKEN"); v != "" { cfg.Credentials.FeishuToken = v }
    if v := os.Getenv("SLACK_TOKEN"); v != "" { cfg.Credentials.SlackToken = v }
    if v := os.Getenv("DISCORD_TOKEN"); v != "" { cfg.Credentials.DiscordToken = v }

    return cfg, nil
}

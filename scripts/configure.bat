@echo off
if not exist config.json (
    echo {
    echo   "bind_address": ":8080",
    echo   "openclaw_host": "127.0.0.1",
    echo   "openclaw_port": 5678,
    echo   "data_dir": "./data",
    echo   "enable_channels": ["telegram","whatsapp","linkedin","twitter","email","sms","wechat","feishu","slack","discord"],
    echo   "credentials": {
    echo     "telegram_token": "",
    echo     "whatsapp_token": "",
    echo     "linkedin_token": "",
    echo     "twitter_token": "",
    echo     "email_smtp_host": "",
    echo     "email_smtp_port": 587,
    echo     "email_username": "",
    echo     "email_password": "",
    echo     "sms_twilio_sid": "",
    echo     "sms_twilio_token": "",
    echo     "sms_twilio_from": "",
    echo     "wechat_token": "",
    echo     "feishu_token": "",
    echo     "slack_token": "",
    echo     "discord_token": ""
    echo   }
    echo }
) > config.json

echo Running Python configuration wizard...
python -c "
import json
with open('config.json') as f: cfg = json.load(f)
print('=== OpenClaw GUI Configuration ===\n')

def get(path):
    parts = path.split('.')
    cur = cfg
    for p in parts[:-1]: cur = cur[p]
    return cur.get(parts[-1], '')

bind = input(f'Bind address [{get("bind_address")}]: ') or get('bind_address')
host = input(f'OpenClaw host [{get("openclaw_host")}]: ') or get('openclaw_host')
port = input(f'OpenClaw port [{get("openclaw_port")}]: ') or get('openclaw_port')
data = input(f'Data directory [{get("data_dir")}]: ') or get('data_dir')

cfg['bind_address'] = bind
cfg['openclaw_host'] = host
cfg['openclaw_port'] = int(port) if port else 5678
cfg['data_dir'] = data

cur = ','.join(cfg['enable_channels'])
ch = input(f'Channels (comma separated) [{cur}]: ') or cur
cfg['enable_channels'] = [c.strip() for c in ch.split(',') if c.strip()]

print('\nEnter credentials for enabled channels:')
for channel in cfg['enable_channels']:
    creds = cfg['credentials']
    if channel == 'telegram':
        t = input(f'Telegram Bot Token [{get("credentials.telegram_token")}]: ') or get('credentials.telegram_token')
        creds['telegram_token'] = t
    elif channel == 'whatsapp':
        t = input(f'WhatsApp Business Token [{get("credentials.whatsapp_token")}]: ') or get('credentials.whatsapp_token')
        creds['whatsapp_token'] = t
    elif channel == 'linkedin':
        t = input(f'LinkedIn Access Token [{get("credentials.linkedin_token")}]: ') or get('credentials.linkedin_token')
        creds['linkedin_token'] = t
    elif channel == 'twitter':
        t = input(f'Twitter/X Bearer Token [{get("credentials.twitter_token")}]: ') or get('credentials.twitter_token')
        creds['twitter_token'] = t
    elif channel == 'email':
        h = input(f'SMTP Host [{get("credentials.email_smtp_host")}]: ') or get('credentials.email_smtp_host')
        p = input(f'SMTP Port [{get("credentials.email_smtp_port")}]: ') or get('credentials.email_smtp_port')
        u = input(f'SMTP Username [{get("credentials.email_username")}]: ') or get('credentials.email_username')
        pw = input('SMTP Password: ')
        if h: creds['email_smtp_host'] = h
        if p: creds['email_smtp_port'] = int(p) if p else 587
        if u: creds['email_username'] = u
        if pw: creds['email_password'] = pw
    elif channel == 'sms':
        s = input(f'Twilio Account SID [{get("credentials.sms_twilio_sid")}]: ') or get('credentials.sms_twilio_sid')
        t = input('Twilio Auth Token: ')
        f = input(f'Twilio From Number [{get("credentials.sms_twilio_from")}]: ') or get('credentials.sms_twilio_from')
        if s: creds['sms_twilio_sid'] = s
        if t: creds['sms_twilio_token'] = t
        if f: creds['sms_twilio_from'] = f
    elif channel == 'wechat':
        t = input(f'WeChat Token [{get("credentials.wechat_token")}]: ') or get('credentials.wechat_token')
        creds['wechat_token'] = t
    elif channel == 'feishu':
        t = input(f'Feishu Token [{get("credentials.feishu_token")}]: ') or get('credentials.feishu_token')
        creds['feishu_token'] = t
    elif channel == 'slack':
        t = input(f'Slack Bot Token [{get("credentials.slack_token")}]: ') or get('credentials.slack_token')
        creds['slack_token'] = t
    elif channel == 'discord':
        t = input(f'Discord Bot Token [{get("credentials.discord_token")}]: ') or get('credentials.discord_token')
        creds['discord_token'] = t

with open('config.json', 'w') as f:
    json.dump(cfg, f, indent=2)

print('\n✅ Configuration saved to config.json')
print('🚀 Run: openclaw-gui-windows.exe')
print('🌐 Then open http://localhost:8080 in your browser')
"

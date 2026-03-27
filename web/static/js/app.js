const ws = new WebSocket('ws://' + location.host + '/ws');
const channelList = document.getElementById('channel-list');
const events = document.getElementById('events');
const configForm = document.getElementById('config-form');
const credentialsForm = document.getElementById('credentials-form');
const connection = document.getElementById('connection');
const channelsStatus = document.getElementById('channels');

async function loadConfig() {
    const res = await fetch('/api/config');
    const cfg = await res.json();
    configForm.openclaw_host.value = cfg.openclaw_host;
    configForm.openclaw_port.value = cfg.openclaw_port;
    configForm.bind_address.value = cfg.bind_address;
    configForm.enable_channels.value = cfg.enable_channels.join(',');
    credentialsForm.innerHTML = '';
    const credFields = [
        {key:'telegram_token',label:'Telegram Bot Token',type:'password'},
        {key:'whatsapp_token',label:'WhatsApp Business Token',type:'password'},
        {key:'linkedin_token',label:'LinkedIn Access Token',type:'password'},
        {key:'twitter_token',label:'Twitter/X Bearer Token',type:'password'},
        {key:'email_smtp_host',label:'SMTP Host',type:'text'},
        {key:'email_smtp_port',label:'SMTP Port',type:'number'},
        {key:'email_username',label:'SMTP Username',type:'text'},
        {key:'email_password',label:'SMTP Password',type:'password'},
        {key:'sms_twilio_sid',label:'Twilio Account SID',type:'text'},
        {key:'sms_twilio_token',label:'Twilio Auth Token',type:'password'},
        {key:'sms_twilio_from',label:'Twilio From Number',type:'text'},
        {key:'wechat_token',label:'WeChat Token',type:'password'},
        {key:'feishu_token',label:'Feishu Token',type:'password'},
        {key:'slack_token',label:'Slack Bot Token',type:'password'},
        {key:'discord_token',label:'Discord Bot Token',type:'password'}
    ];
    credFields.forEach(f => {
        const group = document.createElement('div');
        group.className = 'form-group';
        group.innerHTML = `<label>${f.label}:</label><input type="${f.type}" name="${f.key}" value="${cfg.credentials[f.key]||''}">`;
        credentialsForm.appendChild(group);
    });
}

configForm.onsubmit = async (e) => {
    e.preventDefault();
    const formData = new FormData(configForm);
    const data = {
        bind_address: formData.get('bind_address'),
        openclaw_host: formData.get('openclaw_host'),
        openclaw_port: parseInt(formData.get('openclaw_port')),
        enable_channels: formData.get('enable_channels').split(',').map(s=>s.trim())
    };
    await fetch('/api/config', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(data)});
    alert('Configuration saved. Reload to apply.');
};

async function loadChannels() {
    const res = await fetch('/api/channels');
    const status = await res.json();
    channelList.innerHTML = '';
    Object.values(status).forEach(ch => {
        const div = document.createElement('div');
        div.className = 'channel-item';
        div.innerHTML = `<div class="name">${ch.name}</div><div class="status ${ch.enabled?'enabled':'disabled'}">${ch.enabled?'✅ Enabled':'❌ Disabled'}</div>`;
        channelList.appendChild(div);
    });
    const active = Object.values(status).filter(c=>c.enabled).length;
    channelsStatus.textContent = `Channels: ${active}/${Object.keys(status).length}`;
}

ws.onopen = () => connection.textContent = '🟢 Connected';
ws.onclose = () => connection.textContent = '🔴 Disconnected';
ws.onmessage = (e) => {
    const msg = JSON.parse(e.data);
    const li = document.createElement('li');
    li.textContent = new Date().toLocaleTimeString() + ' - ' + msg;
    events.insertBefore(li, events.firstChild);
    if (events.children.length > 50) events.removeChild(events.lastChild);
};

document.querySelectorAll('.tab').forEach(btn => {
    btn.onclick = () => {
        document.querySelectorAll('.tab').forEach(t=>t.classList.remove('active'));
        document.querySelectorAll('.content').forEach(c=>c.classList.remove('active'));
        btn.classList.add('active');
        document.getElementById(btn.dataset.tab).classList.add('active');
    }
});

loadConfig(); loadChannels(); setInterval(loadChannels, 5000);

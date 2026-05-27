const reposEl = document.getElementById('repos');
const tabsEl = document.getElementById('tabs');
const panelsEl = document.getElementById('panels');
const emptyEl = document.getElementById('empty');
const statusEl = document.getElementById('status');
const addRepoBtn = document.getElementById('addRepo');
const bannerEl = document.getElementById('banner');
const bannerTextEl = document.getElementById('bannerText');
const bannerCloseBtn = document.getElementById('bannerClose');

let bannerTimer;
function showError(msg) {
  bannerTextEl.textContent = msg;
  bannerEl.hidden = false;
  clearTimeout(bannerTimer);
  bannerTimer = setTimeout(() => { bannerEl.hidden = true; }, 6000);
}
bannerCloseBtn.onclick = () => { bannerEl.hidden = true; clearTimeout(bannerTimer); };

const enc = new TextEncoder();
const MAX_RECONNECT_DELAY = 5000;
const MAX_RECONNECT_ATTEMPTS = 10;

const TOKEN = (() => {
  const params = new URLSearchParams(location.search);
  const fromUrl = params.get('token');
  if (fromUrl) {
    localStorage.setItem('pier_token', fromUrl);
    params.delete('token');
    const q = params.toString();
    history.replaceState({}, '', location.pathname + (q ? '?' + q : ''));
    return fromUrl;
  }
  return localStorage.getItem('pier_token') || '';
})();

let repos = [];
let sessions = [];
const tabs = new Map();
let activeId = null;

const setStatus = (text, cls) => {
  statusEl.textContent = text;
  statusEl.className = `status ${cls || ''}`;
};

async function api(method, path, body) {
  const opts = { method, headers: {} };
  if (TOKEN) opts.headers['Authorization'] = `Bearer ${TOKEN}`;
  if (body !== undefined) {
    opts.headers['Content-Type'] = 'application/json';
    opts.body = JSON.stringify(body);
  }
  const r = await fetch(path, opts);
  if (r.status === 401) {
    setStatus('unauthorized — paste URL with ?token=', 'err');
    throw new Error('unauthorized');
  }
  if (!r.ok) throw new Error(`${r.status} ${await r.text()}`);
  if (r.status === 204) return null;
  return r.json();
}

function makeTerm() {
  return new Terminal({
    cursorBlink: true,
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
    fontSize: 13,
    theme: { background: '#0e1116', foreground: '#e6edf3', cursor: '#e6edf3' },
  });
}

function fmtUptime(createdAt) {
  const t = Math.max(0, Math.floor((Date.now() - new Date(createdAt).getTime()) / 1000));
  if (t < 60) return `${t}s`;
  if (t < 3600) return `${Math.floor(t / 60)}m ${t % 60}s`;
  const h = Math.floor(t / 3600);
  const m = Math.floor((t % 3600) / 60);
  return `${h}h ${m}m`;
}

const uptimeEls = new Map();
const gitEls = new Map();
const gitInfo = new Map();

function renderRepos() {
  reposEl.replaceChildren();
  uptimeEls.clear();
  gitEls.clear();
  const sessionsByRepo = new Map();
  for (const s of sessions) {
    const arr = sessionsByRepo.get(s.repo_id) || [];
    arr.push(s);
    sessionsByRepo.set(s.repo_id, arr);
  }
  for (const r of repos) {
    const li = document.createElement('li');
    li.className = 'repo';

    const head = document.createElement('div');
    head.className = 'repo-head';
    const name = document.createElement('span');
    name.className = 'repo-name';
    name.textContent = r.name;
    head.appendChild(name);
    const del = document.createElement('button');
    del.className = 'icon-btn';
    del.textContent = '✕';
    del.title = 'unregister repo';
    del.onclick = async () => {
      try { await api('DELETE', `/api/repos/${r.id}`); await refresh(); }
      catch (e) { showError(e.message); }
    };
    head.appendChild(del);
    li.appendChild(head);

    const path = document.createElement('div');
    path.className = 'repo-path';
    path.textContent = r.url;
    li.appendChild(path);

    const sessList = document.createElement('ul');
    sessList.className = 'repo-sessions';
    for (const s of sessionsByRepo.get(r.id) || []) {
      const sli = document.createElement('li');
      sli.className = 'sess-item' + (s.id === activeId ? ' active' : '');
      const idSpan = document.createElement('span');
      idSpan.textContent = s.id.slice(0, 6);
      const statusSpan = document.createElement('span');
      statusSpan.className = 'sess-status';
      statusSpan.textContent = s.status;
      const upSpan = document.createElement('span');
      upSpan.className = 'sess-uptime';
      upSpan.textContent = fmtUptime(s.created_at);
      const delBtn = document.createElement('button');
      delBtn.className = 'icon-btn';
      delBtn.textContent = '×';
      delBtn.title = 'remove session';
      delBtn.onclick = async (e) => {
        e.stopPropagation();
        try {
          await api('DELETE', `/api/sessions/${s.id}`);
          sessions = sessions.filter(x => x.id !== s.id);
          if (tabs.has(s.id)) closeTab(s.id);
          renderRepos();
        } catch (err) { showError(err.message); }
      };
      const head = document.createElement('div');
      head.className = 'sess-item-head';
      head.append(idSpan, statusSpan, upSpan, delBtn);
      const gitLine = document.createElement('div');
      gitLine.className = 'sess-git';
      const info = gitInfo.get(s.id);
      if (info && info.branch) gitLine.textContent = info.branch + (info.dirty ? ' *' : '');
      sli.append(head, gitLine);
      sli.onclick = () => activate(s.id);
      sessList.appendChild(sli);
      uptimeEls.set(s.id, upSpan);
      gitEls.set(s.id, gitLine);
    }
    li.appendChild(sessList);

    const actions = document.createElement('div');
    actions.className = 'repo-actions';

    const start = document.createElement('button');
    start.className = 'btn';
    start.textContent = '+ session';
    start.onclick = () => startSession(r, null, false);
    actions.appendChild(start);

    const tokens = document.createElement('button');
    tokens.className = 'btn';
    tokens.textContent = 'tokens…';
    actions.appendChild(tokens);
    li.appendChild(actions);

    const { form, setCreds } = buildCredForm(r);
    form.hidden = true;
    tokens.onclick = async () => {
      const willShow = form.hidden;
      form.hidden = !form.hidden;
      if (willShow) {
        setCreds(null);
        try {
          const creds = await api('GET', `/api/repos/${r.id}/creds`);
          setCreds(creds);
        } catch { setCreds('error'); }
      }
    };
    li.appendChild(form);

    reposEl.appendChild(li);
  }
}

async function startSession(repo, credentials, skipPermissions) {
  try {
    const body = { repo_id: repo.id };
    if (credentials) body.credentials = credentials;
    if (skipPermissions) body.skip_permissions = true;
    const s = await api('POST', '/api/sessions', body);
    sessions.push(s);
    renderRepos();
    openTab(s);
  } catch (e) { showError(e.message); }
}

function buildCredForm(repo) {
  const wrap = document.createElement('div');
  wrap.className = 'cred-form';

  const status = document.createElement('div');
  status.className = 'cred-current';
  status.textContent = 'checking…';
  wrap.appendChild(status);

  const setCreds = (creds) => {
    if (creds === null) { status.textContent = 'checking…'; return; }
    if (creds === 'error') { status.textContent = 'could not probe tokens — leaving fields blank keeps any saved values'; return; }
    const parts = [];
    if (creds.gh) parts.push('gh');
    if (creds.glab) parts.push('glab');
    if (creds.aws) parts.push('aws');
    if (creds.gcp) parts.push('gcp');
    if (creds.momentic) parts.push('momentic');
    status.textContent = parts.length
      ? `already configured: ${parts.join(', ')} — leave a field blank to keep its current value`
      : 'no tokens configured yet for this repo';
  };

  const fields = [
    { key: 'gh_token',         label: 'GitHub token',           type: 'password' },
    { key: 'glab_token',       label: 'GitLab token',           type: 'password' },
    { key: 'aws_access_key',   label: 'AWS access key',         type: 'text' },
    { key: 'aws_secret_key',   label: 'AWS secret key',         type: 'password' },
    { key: 'aws_region',       label: 'AWS region (optional)',  type: 'text' },
    { key: 'momentic_api_key', label: 'Momentic API key',       type: 'password' },
  ];
  const inputs = {};
  for (const f of fields) {
    const input = document.createElement('input');
    input.type = f.type;
    input.placeholder = f.label;
    input.autocomplete = 'off';
    input.spellcheck = false;
    wrap.appendChild(input);
    inputs[f.key] = input;
  }
  const gcp = document.createElement('textarea');
  gcp.placeholder = 'GCP service account JSON (paste full file)';
  gcp.rows = 3;
  gcp.spellcheck = false;
  wrap.appendChild(gcp);

  const skipLabel = document.createElement('label');
  skipLabel.className = 'cred-skip';
  const skip = document.createElement('input');
  skip.type = 'checkbox';
  skipLabel.append(skip, document.createTextNode(' skip permissions (claude runs tools without asking — only safe if no tokens)'));
  wrap.appendChild(skipLabel);

  const submit = document.createElement('button');
  submit.className = 'btn';
  submit.textContent = 'start with tokens';
  submit.onclick = () => {
    const creds = {};
    for (const k of Object.keys(inputs)) {
      const v = inputs[k].value.trim();
      if (v) creds[k] = v;
    }
    const gcpVal = gcp.value.trim();
    if (gcpVal) creds.gcp_sa_json = gcpVal;
    startSession(repo, Object.keys(creds).length ? creds : null, skip.checked);
    for (const k of Object.keys(inputs)) inputs[k].value = '';
    gcp.value = '';
    skip.checked = false;
    wrap.hidden = true;
  };
  wrap.appendChild(submit);
  return { form: wrap, setCreds };
}

async function pollGit() {
  for (const s of sessions) {
    if (s.status !== 'running') continue;
    try {
      const info = await api('GET', `/api/sessions/${s.id}/git`);
      gitInfo.set(s.id, info);
      const el = gitEls.get(s.id);
      if (el) {
        const next = info.branch ? info.branch + (info.dirty ? ' *' : '') : '';
        if (el.textContent !== next) el.textContent = next;
      }
    } catch {}
  }
}
setInterval(pollGit, 15000);

function tickUptime() {
  if (uptimeEls.size === 0) return;
  for (const s of sessions) {
    const el = uptimeEls.get(s.id);
    if (!el) continue;
    const next = fmtUptime(s.created_at);
    if (el.textContent !== next) el.textContent = next;
  }
}
setInterval(tickUptime, 1000);

function buildWS(sessId) {
  const proto = location.protocol === 'https:' ? 'wss' : 'ws';
  const tokenQ = TOKEN ? `?token=${encodeURIComponent(TOKEN)}` : '';
  return new WebSocket(`${proto}://${location.host}/api/sessions/${sessId}/pty${tokenQ}`);
}

function connectTab(state) {
  const ws = buildWS(state.sess.id);
  ws.binaryType = 'arraybuffer';
  state.ws = ws;

  const sendResize = () => {
    if (ws.readyState !== WebSocket.OPEN) return;
    ws.send(JSON.stringify({ t: 'resize', cols: state.term.cols, rows: state.term.rows }));
  };
  state.sendResize = sendResize;

  ws.onopen = () => {
    state.attempt = 0;
    setStatus('connected', 'ok');
    if (activeId === state.sess.id) { state.fit.fit(); sendResize(); state.term.focus(); }
  };
  ws.onmessage = (e) => {
    if (typeof e.data === 'string') state.term.write(e.data);
    else state.term.write(new Uint8Array(e.data));
  };
  ws.onclose = () => {
    if (state.userClosed) return;
    if (state.attempt >= MAX_RECONNECT_ATTEMPTS) {
      state.term.write('\r\n\x1b[31m[connection lost — reload page to retry]\x1b[0m\r\n');
      setStatus('disconnected', 'err');
      return;
    }
    const delay = Math.min(200 * 2 ** state.attempt, MAX_RECONNECT_DELAY);
    state.attempt++;
    state.term.write(`\r\n\x1b[33m[reconnecting in ${delay}ms (attempt ${state.attempt})]\x1b[0m\r\n`);
    setStatus('reconnecting', 'err');
    state.reconnectTimer = setTimeout(() => connectTab(state), delay);
  };
}

function openTab(sess) {
  if (tabs.has(sess.id)) { activate(sess.id); return; }

  const repo = repos.find(r => r.id === sess.repo_id);

  const tab = document.createElement('div');
  tab.className = 'tab';
  const label = document.createElement('span');
  label.textContent = `${repo ? repo.name : '?'} · ${sess.id.slice(0, 6)}`;
  label.onclick = () => activate(sess.id);
  tab.appendChild(label);
  const close = document.createElement('button');
  close.className = 'icon-btn';
  close.textContent = '×';
  close.onclick = async (e) => {
    e.stopPropagation();
    try {
      await api('DELETE', `/api/sessions/${sess.id}`);
      sessions = sessions.filter(s => s.id !== sess.id);
      closeTab(sess.id);
      renderRepos();
    } catch (err) { showError(err.message); }
  };
  tab.appendChild(close);
  tabsEl.appendChild(tab);

  const panel = document.createElement('div');
  panel.className = 'panel';
  panel.style.display = 'none';
  panelsEl.appendChild(panel);

  const term = makeTerm();
  const fit = new FitAddon.FitAddon();
  term.loadAddon(fit);
  term.open(panel);
  panel.addEventListener('click', () => term.focus());

  const state = {
    sess, term, fit, panel, tab,
    ws: null, sendResize: () => {},
    attempt: 0, reconnectTimer: null, userClosed: false,
  };

  term.onData((data) => {
    if (state.ws && state.ws.readyState === WebSocket.OPEN) {
      state.ws.send(enc.encode(data));
    }
  });

  tabs.set(sess.id, state);
  connectTab(state);
  activate(sess.id);
}

function activate(id) {
  if (!tabs.has(id)) return;
  activeId = id;
  emptyEl.style.display = 'none';
  for (const [tid, t] of tabs) {
    const isActive = tid === id;
    t.panel.style.display = isActive ? 'block' : 'none';
    t.tab.classList.toggle('active', isActive);
    if (isActive) {
      requestAnimationFrame(() => {
        t.fit.fit();
        t.sendResize();
        t.term.focus();
      });
    }
  }
  renderRepos();
}

function closeTab(id) {
  const t = tabs.get(id);
  if (!t) return;
  t.userClosed = true;
  if (t.reconnectTimer) clearTimeout(t.reconnectTimer);
  if (t.ws) {
    t.ws.onopen = t.ws.onclose = t.ws.onmessage = t.ws.onerror = null;
    try { t.ws.close(); } catch {}
  }
  t.tab.remove();
  t.panel.remove();
  t.term.dispose();
  tabs.delete(id);
  if (activeId === id) {
    const next = tabs.keys().next().value;
    if (next) activate(next);
    else {
      activeId = null;
      emptyEl.style.display = 'flex';
    }
  }
}

async function refresh() {
  try {
    [repos, sessions] = await Promise.all([
      api('GET', '/api/repos'),
      api('GET', '/api/sessions'),
    ]);
    renderRepos();
    for (const s of sessions) {
      if (s.status === 'running' && !tabs.has(s.id)) openTab(s);
    }
    setStatus(tabs.size ? 'connected' : 'ready', tabs.size ? 'ok' : '');
    pollGit();
  } catch (e) {
    console.error(e);
  }
}

addRepoBtn.onclick = async () => {
  const url = prompt('Git URL (SSH or HTTPS)');
  if (!url) return;
  try {
    await api('POST', '/api/repos', { url });
    await refresh();
  } catch (e) { showError(e.message); }
};

let resizeTimer;
window.addEventListener('resize', () => {
  clearTimeout(resizeTimer);
  resizeTimer = setTimeout(() => {
    if (!activeId) return;
    const t = tabs.get(activeId);
    if (!t) return;
    t.fit.fit();
    t.sendResize();
  }, 100);
});

refresh();

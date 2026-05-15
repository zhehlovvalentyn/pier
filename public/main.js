const reposEl = document.getElementById('repos');
const tabsEl = document.getElementById('tabs');
const panelsEl = document.getElementById('panels');
const emptyEl = document.getElementById('empty');
const statusEl = document.getElementById('status');
const addRepoBtn = document.getElementById('addRepo');

const enc = new TextEncoder();

let repos = [];
let sessions = [];
const tabs = new Map();
let activeId = null;

const setStatus = (text, cls) => {
  statusEl.textContent = text;
  statusEl.className = `status ${cls || ''}`;
};

async function api(method, path, body) {
  const opts = { method };
  if (body !== undefined) {
    opts.headers = { 'Content-Type': 'application/json' };
    opts.body = JSON.stringify(body);
  }
  const r = await fetch(path, opts);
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

function renderRepos() {
  reposEl.replaceChildren();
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
      catch (e) { alert(e.message); }
    };
    head.appendChild(del);
    li.appendChild(head);

    const path = document.createElement('div');
    path.className = 'repo-path';
    path.textContent = r.path;
    li.appendChild(path);

    const sessList = document.createElement('ul');
    sessList.className = 'repo-sessions';
    for (const s of sessions.filter(x => x.repo_id === r.id)) {
      const sli = document.createElement('li');
      sli.className = 'sess-item' + (s.id === activeId ? ' active' : '');
      sli.textContent = `${s.id.slice(0, 6)} · ${s.status}`;
      sli.onclick = () => activate(s.id);
      sessList.appendChild(sli);
    }
    li.appendChild(sessList);

    const start = document.createElement('button');
    start.className = 'btn';
    start.textContent = '+ session';
    start.onclick = async () => {
      try {
        const s = await api('POST', '/api/sessions', { repo_id: r.id });
        sessions.push(s);
        renderRepos();
        openTab(s);
      } catch (e) { alert(e.message); }
    };
    li.appendChild(start);

    reposEl.appendChild(li);
  }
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
    } catch (err) { alert(err.message); }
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

  const wsURL = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/sessions/${sess.id}/pty`;
  const ws = new WebSocket(wsURL);
  ws.binaryType = 'arraybuffer';

  const sendResize = () => {
    if (ws.readyState !== WebSocket.OPEN) return;
    ws.send(JSON.stringify({ t: 'resize', cols: term.cols, rows: term.rows }));
  };

  ws.onopen = () => {
    setStatus('connected', 'ok');
    if (activeId === sess.id) { fit.fit(); sendResize(); term.focus(); }
  };
  ws.onclose = () => {
    setStatus('disconnected', 'err');
    term.write('\r\n\x1b[31m[connection closed]\x1b[0m\r\n');
  };
  ws.onmessage = (e) => {
    if (typeof e.data === 'string') term.write(e.data);
    else term.write(new Uint8Array(e.data));
  };
  term.onData((data) => {
    if (ws.readyState === WebSocket.OPEN) ws.send(enc.encode(data));
  });

  tabs.set(sess.id, { term, fit, ws, panel, tab, sendResize });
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
  try { t.ws.close(); } catch {}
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
    repos = await api('GET', '/api/repos');
    sessions = await api('GET', '/api/sessions');
    renderRepos();
    for (const s of sessions) {
      if (s.status === 'running' && !tabs.has(s.id)) openTab(s);
    }
    setStatus(tabs.size ? 'connected' : 'ready', tabs.size ? 'ok' : '');
  } catch (e) {
    setStatus('error', 'err');
    console.error(e);
  }
}

addRepoBtn.onclick = async () => {
  const path = prompt('Absolute repo path');
  if (!path) return;
  try {
    await api('POST', '/api/repos', { path });
    await refresh();
  } catch (e) { alert(e.message); }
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

const term = new Terminal({
  cursorBlink: true,
  fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
  fontSize: 13,
  theme: {
    background: '#0e1116',
    foreground: '#e6edf3',
    cursor: '#e6edf3',
  },
});

const fit = new FitAddon.FitAddon();
term.loadAddon(fit);

const termEl = document.getElementById('terminal');
term.open(termEl);
fit.fit();
term.focus();
termEl.addEventListener('click', () => term.focus());

const statusEl = document.getElementById('status');
const setStatus = (text, cls) => {
  statusEl.textContent = text;
  statusEl.className = `status ${cls}`;
};

const wsURL = `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/pty`;
const ws = new WebSocket(wsURL);
ws.binaryType = 'arraybuffer';

const enc = new TextEncoder();

const sendResize = () => {
  if (ws.readyState !== WebSocket.OPEN) return;
  ws.send(JSON.stringify({ t: 'resize', cols: term.cols, rows: term.rows }));
};

ws.onopen = () => {
  setStatus('connected', 'ok');
  fit.fit();
  sendResize();
  term.focus();
};
ws.onclose = () => {
  setStatus('disconnected', 'err');
  term.write('\r\n\x1b[31m[connection closed]\x1b[0m\r\n');
};
ws.onerror = () => setStatus('error', 'err');

ws.onmessage = (e) => {
  if (typeof e.data === 'string') {
    term.write(e.data);
  } else {
    term.write(new Uint8Array(e.data));
  }
};

term.onData((data) => {
  if (ws.readyState === WebSocket.OPEN) ws.send(enc.encode(data));
});

let resizeTimer;
const onWindowResize = () => {
  clearTimeout(resizeTimer);
  resizeTimer = setTimeout(() => {
    fit.fit();
    sendResize();
  }, 100);
};
window.addEventListener('resize', onWindowResize);

if (typeof ResizeObserver !== 'undefined') {
  new ResizeObserver(onWindowResize).observe(termEl);
}

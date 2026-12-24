// Walk every screen of the game in a real browser, save a screenshot of each,
// and fail if any of them renders with no visible text.
//
//   node scripts/screens.js            (needs the linux build in dist/ and chrome)
//
// This exists because a blank screen shipped once: a stray apostrophe killed the
// whole script and every screen after it was empty. A picture per screen, and a
// length check on the text, is the cheapest way to make that impossible again.
const { spawn, execSync } = require('child_process');
const fs = require('fs'), http = require('http');
const sleep = ms => new Promise(r => setTimeout(r, ms));
const BIN = process.env.CRAVE_BIN || './dist/crave-linux-amd64';
const OUT = process.env.SHOTS || './shots';
const W = 1280, H = 700;

function getJson(u) { return new Promise((res, rej) => { const r = http.get(u, x => { let d = ''; x.on('data', c => d += c); x.on('end', () => { try { res(JSON.parse(d)) } catch (e) { rej(e) } }) }); r.on('error', rej) }) }
function post(url, body) { return new Promise((res, rej) => { const data = JSON.stringify(body || {}); const u = new URL(url); const r = http.request({ hostname: u.hostname, port: u.port, path: u.pathname, method: 'POST', headers: { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(data) } }, resp => { let d = ''; resp.on('data', c => d += c); resp.on('end', () => { try { res(JSON.parse(d)) } catch (e) { res({ raw: d }) } }) }); r.on('error', rej); r.write(data); r.end() }) }

(async () => {
  fs.mkdirSync(OUT, { recursive: true });
  const API = 'http://127.0.0.1:8799';
  try { execSync('fuser -k 8799/tcp', { stdio: 'ignore' }) } catch (e) {}
  try { execSync('rm -rf ~/.config/Crave', { stdio: 'ignore' }) } catch (e) {}
  await sleep(400);
  const app = spawn(BIN, [], { detached: true, stdio: ['ignore', fs.openSync('/tmp/crave-screens.log', 'a'), fs.openSync('/tmp/crave-screens.log', 'a')] });
  app.unref();
  for (let i = 0; i < 60; i++) { try { await getJson(API + '/api/state'); break } catch (e) {} await sleep(200) }

  const port = 9600 + Math.floor(Math.random() * 300);
  const profile = '/tmp/crave-shots-' + process.pid;
  const ch = spawn('/usr/bin/google-chrome', ['--headless=new', '--disable-gpu', '--no-sandbox', '--disable-dev-shm-usage',
    '--remote-debugging-port=' + port, '--window-size=' + W + ',' + H, '--hide-scrollbars', '--user-data-dir=' + profile,
    'http://127.0.0.1:8799/'], { stdio: 'ignore' });
  let list = null;
  for (let i = 0; i < 100; i++) { try { list = await getJson('http://127.0.0.1:' + port + '/json/list'); if (list && list.find(t => t.webSocketDebuggerUrl)) break } catch (e) {} await sleep(200) }
  const target = list.find(t => t.type === 'page' && t.webSocketDebuggerUrl);
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((res, rej) => { ws.onopen = res; ws.onerror = rej });
  let id = 0; const pend = new Map();
  ws.onmessage = e => { const m = JSON.parse(e.data); if (m.id && pend.has(m.id)) { pend.get(m.id)(m); pend.delete(m.id) } };
  const send = (method, params) => { const i = ++id; return new Promise(r => { pend.set(i, r); ws.send(JSON.stringify({ id: i, method, params: params || {} })) }) };
  await send('Page.enable'); await send('Runtime.enable');
  await send('Emulation.setDeviceMetricsOverride', { width: W, height: H, deviceScaleFactor: 1, mobile: false });
  await sleep(1200);
  const ev = async js => { const r = await send('Runtime.evaluate', { expression: js, returnByValue: true }); return r.result && r.result.result && r.result.result.value };
  const errors = [];
  async function shot(name, label) {
    const text = await ev("(function(){var w=document.getElementById('wrap');return (w.innerText||'').trim()})()");
    const overflow = await ev("(function(){var w=document.getElementById('wrap');return JSON.stringify({need:w.scrollHeight,have:w.clientHeight,scale:w.style.transform||''})})()");
    const o = JSON.parse(overflow);
    const r = await send('Page.captureScreenshot', { format: 'png' });
    fs.writeFileSync(OUT + '/' + name + '.png', Buffer.from(r.result.data, 'base64'));
    const ok = text.length >= 30;
    console.log((ok ? 'ok   ' : 'FAIL ') + name.padEnd(16) + String(text.length).padStart(5) + ' chars  need=' + o.need + ' have=' + o.have + ' ' + o.scale);
    if (!ok) errors.push(name + ': only ' + text.length + ' characters of text');
    if (o.scale && o.scale.indexOf('scale(') === 0) errors.push(name + ': had to be scaled to fit (' + o.scale + ')');
    return text;
  }

  await shot('01-start', 'first screen');
  await ev('showTwo()'); await sleep(400);
  await shot('02-two-devices', 'two devices');
  await post(API + '/api/local', { n1: 'Mohamed', n2: 'Reem' }); await sleep(900);
  await shot('03-who-leads', 'who leads');
  await post(API + '/api/act', { kind: 'lead', id: 'dice' }); await sleep(1400);
  await shot('04-card', 'card');
  await ev('goMenu()'); await sleep(700); await shot('05-menu', 'menu');
  await ev('goHow()'); await sleep(700); await shot('06-how', 'how it works');
  await ev('goCat()'); await sleep(700); await shot('07-library', 'library');
  await ev("goCat('talk')"); await sleep(700); await shot('08-library-group', 'library group');
  await ev('goCards()'); await sleep(700); await shot('09-your-cards', 'your cards');
  await ev('openEditor(null)'); await sleep(700); await shot('10-editor', 'editor');
  await ev('goRoom()'); await sleep(700); await shot('11-room', 'room');
  await ev('goPhotos()'); await sleep(700); await shot('12-photos', 'photos');

  ws.close(); ch.kill('SIGKILL'); app.kill('SIGKILL');
  if (errors.length) { console.error('\nPROBLEMS:\n' + errors.join('\n')); process.exit(1) }
  console.log('\nall screens drew text and fitted the window');
  process.exit(0);
})().catch(e => { console.error('ERR', e); process.exit(1) });

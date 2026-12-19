// Capturas del README con Chrome sin interfaz, en modo claro y oscuro, con los archivos de ejemplo.
// Habla con Chrome por el protocolo DevTools con el WebSocket nativo de Node: no instala nada.
//
// Uso:
//   npm run dev                      # en otra terminal
//   npm run capturas                 # o: node scripts/capturas.mjs http://localhost:5242/
//   CHROME="/ruta/a/chrome" npm run capturas

import { spawn } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const BASE = (process.argv[2] ?? 'http://localhost:5242/').replace(/\/?$/, '/');
const OUT = fileURLToPath(new URL('../docs/', import.meta.url));
const PORT = 9363;
mkdirSync(OUT, { recursive: true });

const chromePath = [
  process.env.CHROME,
  'C:/Program Files/Google/Chrome/Application/chrome.exe',
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
]
  .filter(Boolean)
  .find((p) => existsSync(p));
if (!chromePath) throw new Error('No encontré Chrome. Indica la ruta con la variable CHROME.');

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const perfil = mkdtempSync(join(tmpdir(), 'glosa-capturas-'));
const chrome = spawn(chromePath, ['--headless=new', '--hide-scrollbars', '--no-first-run', `--remote-debugging-port=${PORT}`, `--user-data-dir=${perfil}`, 'about:blank']);
const limite = setTimeout(() => { console.error('Se tardó demasiado.'); cerrar(1); }, 90_000);

function cerrar(codigo = 0) {
  clearTimeout(limite);
  chrome.kill();
  setTimeout(() => { try { rmSync(perfil, { recursive: true, force: true }); } catch { /* Chrome aún lo usa */ } process.exit(codigo); }, 500);
}

async function pestana() {
  for (let i = 0; i < 50; i++) {
    try {
      const lista = await (await fetch(`http://127.0.0.1:${PORT}/json/list`)).json();
      const p = lista.find((t) => t.type === 'page');
      if (p) return p;
    } catch { /* todavía no arranca */ }
    await sleep(200);
  }
  throw new Error('Chrome no respondió.');
}

const objetivo = await pestana();
const ws = new WebSocket(objetivo.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener('open', r, { once: true }));
let id = 0;
const pendientes = new Map();
ws.addEventListener('message', (e) => {
  const m = JSON.parse(e.data);
  if (m.id && pendientes.has(m.id)) {
    const { ok, mal } = pendientes.get(m.id);
    pendientes.delete(m.id);
    if (m.error) mal(new Error(m.error.message));
    else ok(m.result);
  }
});
const cdp = (method, params = {}) => new Promise((ok, mal) => { const n = ++id; pendientes.set(n, { ok, mal }); ws.send(JSON.stringify({ id: n, method, params })); });
const js = async (expr) => (await cdp('Runtime.evaluate', { expression: expr, awaitPromise: true, returnByValue: true })).result.value;
const esperar = async (expr, ms = 15_000) => {
  const fin = Date.now() + ms;
  while (Date.now() < fin) { if (await js(expr)) return; await sleep(100); }
  throw new Error(`No se cumplió: ${expr}`);
};
const clic = (texto, sel = 'button') => js(`[...document.querySelectorAll(${JSON.stringify(sel)})].find((b) => b.textContent.includes(${JSON.stringify(texto)}))?.click()`);

/** Captura una región de la página: de lo alto de `desde` a lo bajo de `hasta`, al ancho de la región. */
async function region(nombre, desde, hasta = desde, margen = 16, todaLaPagina = true) {
  await sleep(300);
  const r = await js(`(() => {
    const a = document.querySelector(${JSON.stringify(desde)}).getBoundingClientRect();
    const b = document.querySelector(${JSON.stringify(hasta)}).getBoundingClientRect();
    const izq = Math.min(a.left, b.left), der = Math.max(a.right, b.right);
    return { y: a.top + scrollY, alto: b.bottom - a.top, x: izq, ancho: der - izq };
  })()`);
  if (!r || !Number.isFinite(r.alto)) throw new Error(`No encontré ${desde} o ${hasta}`);
  const { data } = await cdp('Page.captureScreenshot', { format: 'png', captureBeyondViewport: todaLaPagina, clip: { x: Math.max(0, r.x - margen), y: Math.max(0, r.y - margen), width: Math.min(1280, r.ancho + margen * 2), height: r.alto + margen * 2, scale: 1 } });
  writeFileSync(join(OUT, `${nombre}.png`), Buffer.from(data, 'base64'));
  console.log(`docs/${nombre}.png`);
}

/** Captura la ventana tal como se ve. */
async function ventana(nombre) {
  await sleep(300);
  const { data } = await cdp('Page.captureScreenshot', { format: 'png' });
  writeFileSync(join(OUT, `${nombre}.png`), Buffer.from(data, 'base64'));
  console.log(`docs/${nombre}.png`);
}

const abrir = async (ancho, alto, movil = false) => {
  await cdp('Emulation.setDeviceMetricsOverride', { width: ancho, height: alto, deviceScaleFactor: movil ? 2 : 1, mobile: movil });
  await cdp('Page.navigate', { url: BASE });
  await esperar(`document.fonts.status === 'loaded' && !!document.querySelector('.ejemplo')`);
};
const ejemplo = async (titulo) => {
  await clic(titulo, '.ejemplo');
  await esperar(`!!document.querySelector('.veredicto')`);
};

try {
  await cdp('Page.enable');
  await cdp('Runtime.enable');
  // El descargo ya aceptado, para que no tape las capturas
  await cdp('Page.addScriptToEvaluateOnNewDocument', { source: "try { localStorage.setItem('glosa:descargo:v1', '2026-12-18') } catch {}" });
  for (const modo of ['claro', 'oscuro']) {
    await cdp('Emulation.setEmulatedMedia', { features: [{ name: 'prefers-color-scheme', value: modo === 'claro' ? 'light' : 'dark' }, { name: 'prefers-reduced-motion', value: 'reduce' }] });

    await abrir(1280, 900);
    await region(`portada-${modo}`, '.cabecera', '.entrada', 0);

    // Un archivo con errores, con un hallazgo elegido para que se vea dónde cae
    await ejemplo('Con errores');
    await js(`[...document.querySelectorAll('.hallazgo')].find((b) => b.textContent.includes('Línea 8'))?.click()`);
    await js(`scrollTo(0, 0)`);
    await ventana(`errores-${modo}`);

    // El resumen de un pedimento sin errores
    await abrir(1280, 1000);
    await ejemplo('Importación correcta');
    await clic('Resumen del pedimento', '[role=tab]');
    await esperar(`!!document.querySelector('.ficha')`);
    await region(`resumen-${modo}`, '.mesa__panel');

    await abrir(390, 844, true);
    await ejemplo('Con errores');
    await ventana(`movil-${modo}`);
  }
  cerrar(0);
} catch (e) {
  console.error(e);
  cerrar(1);
}

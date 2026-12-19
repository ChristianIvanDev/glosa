// Compila el motor de Go a WebAssembly y copia el puente de JavaScript que trae Go.
// Deja public/motor/glosa.wasm y src/motor/wasm_exec.js (los dos se generan, no van en git).
import { execFileSync } from 'node:child_process';
import { copyFileSync, mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const raiz = fileURLToPath(new URL('..', import.meta.url));
const go = process.env.GO ?? 'go';
const correr = (args, env = {}) =>
  execFileSync(go, args, { cwd: join(raiz, 'motor'), env: { ...process.env, ...env }, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] }).trim();

let goroot;
try {
  goroot = correr(['env', 'GOROOT']);
} catch {
  console.error('No encontré Go. Instálalo (https://go.dev/dl/) o indica su ruta con la variable GO.');
  process.exit(1);
}

mkdirSync(join(raiz, 'public', 'motor'), { recursive: true });
correr(['build', '-trimpath', '-ldflags=-s -w', '-o', join(raiz, 'public', 'motor', 'glosa.wasm'), './cmd/wasm'], { GOOS: 'js', GOARCH: 'wasm' });
copyFileSync(join(goroot, 'lib', 'wasm', 'wasm_exec.js'), join(raiz, 'src', 'motor', 'wasm_exec.js'));
console.log('motor: public/motor/glosa.wasm');

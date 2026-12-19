/// <reference lib="webworker" />
// El motor corre en un hilo aparte para que un archivo grande no congele la página.
import { arrancar, type Motor } from './arranque';

export type Pedido = { id: number; tipo: 'validar'; texto: string; nombre: string } | { id: number; tipo: 'registros' };
export type Respuesta = { id: number; ok: true; datos: unknown } | { id: number; ok: false; error: string };

const url = new URL(`${import.meta.env.BASE_URL}motor/glosa.wasm`, self.location.origin);
const motor: Promise<Motor> = fetch(url).then((r) => {
  if (!r.ok) throw new Error(`No se pudo cargar el motor (${r.status}).`);
  return arrancar(r);
});

self.onmessage = async (e: MessageEvent<Pedido>) => {
  const p = e.data;
  try {
    const m = await motor;
    const datos = p.tipo === 'validar' ? m.validar(p.texto, p.nombre) : m.registros();
    self.postMessage({ id: p.id, ok: true, datos } satisfies Respuesta);
  } catch (err) {
    self.postMessage({ id: p.id, ok: false, error: err instanceof Error ? err.message : String(err) } satisfies Respuesta);
  }
};

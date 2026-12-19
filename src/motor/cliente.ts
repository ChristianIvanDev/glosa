import type { Pedido, Respuesta } from './glosa.worker';
import type { Registros, Reporte } from './tipos';

let hilo: Worker | null = null;
let siguiente = 1;
const pendientes = new Map<number, { ok: (v: unknown) => void; mal: (e: Error) => void }>();

function worker(): Worker {
  if (hilo) return hilo;
  hilo = new Worker(new URL('./glosa.worker.ts', import.meta.url), { type: 'module' });
  hilo.onmessage = (e: MessageEvent<Respuesta>) => {
    const p = pendientes.get(e.data.id);
    if (!p) return;
    pendientes.delete(e.data.id);
    if (e.data.ok) p.ok(e.data.datos);
    else p.mal(new Error(e.data.error));
  };
  hilo.onerror = () => {
    for (const p of pendientes.values()) p.mal(new Error('No se pudo cargar el motor de validación.'));
    pendientes.clear();
  };
  return hilo;
}

type SinId<T> = T extends unknown ? Omit<T, 'id'> : never;

function pedir<T>(pedido: SinId<Pedido>): Promise<T> {
  const id = siguiente++;
  return new Promise<T>((ok, mal) => {
    pendientes.set(id, { ok: ok as (v: unknown) => void, mal });
    worker().postMessage({ ...pedido, id });
  });
}

export const validar = (texto: string, nombre = '') => pedir<Reporte>({ tipo: 'validar', texto, nombre });
export const registros = () => pedir<Registros>({ tipo: 'registros' });

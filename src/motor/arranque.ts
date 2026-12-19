import './wasm_exec.js';
import type { Registros, Reporte } from './tipos';

/** El puente que trae Go (wasm_exec.js) deja esta clase en globalThis. */
interface GoRuntime {
  importObject: WebAssembly.Imports;
  run(instancia: WebAssembly.Instance): Promise<void>;
}
type Global = typeof globalThis & {
  Go: new () => GoRuntime;
  glosaValidar?: (texto: string, nombre: string) => string;
  glosaRegistros?: () => string;
};

export interface Motor {
  validar(texto: string, nombre?: string): Reporte;
  registros(): Registros;
}

/** Arranca el motor de Go a partir del .wasm (como respuesta de fetch o como bytes). */
export async function arrancar(fuente: Response | BufferSource): Promise<Motor> {
  const g = globalThis as Global;
  const go = new g.Go();
  const { instance } =
    fuente instanceof Response
      ? await WebAssembly.instantiateStreaming(fuente, go.importObject)
      : await WebAssembly.instantiate(fuente, go.importObject);
  // main() registra las funciones y se queda esperando: run no termina nunca.
  void go.run(instance);
  if (!g.glosaValidar || !g.glosaRegistros) throw new Error('El motor no registró sus funciones.');
  const validar = g.glosaValidar;
  const registros = g.glosaRegistros;
  return {
    validar(texto, nombre = '') {
      const r = JSON.parse(validar(texto, nombre)) as Reporte & { falla?: string };
      if (r.falla) throw new Error(r.falla);
      return r;
    },
    registros: () => JSON.parse(registros()) as Registros,
  };
}

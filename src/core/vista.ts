import type { Hallazgo, Nivel, Reporte } from '../motor/tipos';

/** Un campo de un renglón, con su posición en el texto. */
export interface Trozo {
  campo: number; // 1 = clave del registro
  texto: string;
}

/** Separa un renglón en campos tal como los lee el motor (por «|»). */
export function partir(renglon: string): Trozo[] {
  return renglon.split('|').map((texto, i) => ({ campo: i + 1, texto }));
}

/** Renglones del texto, igual que el motor: LF separa registros y el último salto no cuenta. */
export function renglones(texto: string): string[] {
  const r = texto.replace(/\r\n/g, '\n').split('\n');
  if (r.length > 0 && r[r.length - 1] === '') r.pop();
  return r;
}

/** Hallazgos agrupados por línea y, dentro de cada línea, por campo. */
export function porLinea(hallazgos: Hallazgo[]): Map<number, Hallazgo[]> {
  const m = new Map<number, Hallazgo[]>();
  for (const h of hallazgos) {
    const l = m.get(h.linea);
    if (l) l.push(h);
    else m.set(h.linea, [h]);
  }
  return m;
}

/** El nivel más grave de una lista: basta un error para que la línea sea de error. */
export function peor(hs: Hallazgo[] | undefined): Nivel | null {
  if (!hs || hs.length === 0) return null;
  return hs.some((h) => h.nivel === 'error') ? 'error' : 'aviso';
}

export function nivelDeCampo(hs: Hallazgo[] | undefined, campo: number): Nivel | null {
  return peor(hs?.filter((h) => h.campo === campo));
}

export type Veredicto = 'limpio' | 'avisos' | 'errores';

export function veredicto(r: Reporte): Veredicto {
  if (r.errores > 0) return 'errores';
  return r.avisos > 0 ? 'avisos' : 'limpio';
}

const mxn = new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN', maximumFractionDigits: 0 });
const usd = new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'USD', currencyDisplay: 'code', minimumFractionDigits: 2 });

export const pesos = (x: number) => mxn.format(x);
export const dolares = (x: number) => usd.format(x).replace('USD', '').trim() + ' USD';

/** 2026-12-15 → 15 dic 2026 */
export function fechaCorta(iso: string): string {
  const [a, m, d] = iso.split('-').map(Number);
  const meses = ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic'];
  return `${d} ${meses[m - 1]} ${a}`;
}

export const plural = (n: number, uno: string, varios: string) => `${n.toLocaleString('es-MX')} ${n === 1 ? uno : varios}`;

/** Filtra los hallazgos por nivel y por pedimento («archivo» = los que no son de ningún pedimento). */
export function filtrar(r: Reporte, nivel: Nivel | 'todos', pedimento: string | 'todos'): Hallazgo[] {
  return r.hallazgos.filter((h) => {
    if (nivel !== 'todos' && h.nivel !== nivel) return false;
    if (pedimento === 'todos') return true;
    if (pedimento === 'archivo') return !h.pedimento;
    return h.pedimento === pedimento;
  });
}

/** Lo que cabe en un archivo para revisarlo en el navegador sin problemas. */
export const LIMITE_BYTES = 20 * 1024 * 1024;

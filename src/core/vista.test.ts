import { describe, expect, it } from 'vitest';
import { fechaCorta, filtrar, nivelDeCampo, partir, peor, porLinea, renglones, veredicto } from './vista';
import type { Hallazgo, Reporte } from '../motor/tipos';

const h = (linea: number, nivel: Hallazgo['nivel'], campo?: number, pedimento?: string): Hallazgo => ({
  linea,
  nivel,
  campo,
  pedimento,
  mensaje: 'x',
  fuente: 'x',
});

const reporte = (hallazgos: Hallazgo[]): Reporte =>
  ({
    nombre: '',
    lineas: 1,
    pedimentos: [],
    hallazgos,
    errores: hallazgos.filter((x) => x.nivel === 'error').length,
    avisos: hallazgos.filter((x) => x.nivel === 'aviso').length,
  }) as unknown as Reporte;

describe('vista', () => {
  it('parte los renglones por campos, con la clave como campo 1', () => {
    expect(partir('500|1|9999|')).toEqual([
      { campo: 1, texto: '500' },
      { campo: 2, texto: '1' },
      { campo: 3, texto: '9999' },
      { campo: 4, texto: '' },
    ]);
  });

  it('cuenta los renglones como el motor', () => {
    expect(renglones('a\r\nb\n')).toEqual(['a', 'b']);
    expect(renglones('a\n\nb')).toEqual(['a', '', 'b']);
  });

  it('un error pesa más que un aviso', () => {
    const hs = [h(1, 'aviso', 2), h(1, 'error', 3)];
    expect(peor(hs)).toBe('error');
    expect(peor([])).toBeNull();
    expect(nivelDeCampo(hs, 2)).toBe('aviso');
    expect(nivelDeCampo(hs, 9)).toBeNull();
    expect(porLinea(hs).get(1)).toHaveLength(2);
  });

  it('da el veredicto y filtra por nivel y pedimento', () => {
    const r = reporte([h(1, 'error', 2, '6000123'), h(2, 'aviso', undefined, '6000123'), h(9, 'error')]);
    expect(veredicto(r)).toBe('errores');
    expect(veredicto(reporte([h(1, 'aviso')]))).toBe('avisos');
    expect(veredicto(reporte([]))).toBe('limpio');
    expect(filtrar(r, 'error', 'todos')).toHaveLength(2);
    expect(filtrar(r, 'todos', 'archivo')).toHaveLength(1);
    expect(filtrar(r, 'aviso', '6000123')).toHaveLength(1);
  });

  it('escribe las fechas cortas en español', () => {
    expect(fechaCorta('2026-12-15')).toBe('15 dic 2026');
  });
});

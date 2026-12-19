import { readFileSync } from 'node:fs';
import { beforeAll, describe, expect, it } from 'vitest';
import { arrancar, type Motor } from './arranque';
import { EJEMPLOS } from '../ejemplos';

// Prueba el mismo .wasm que se publica (npm test lo compila antes con `npm run motor`).
let motor: Motor;
beforeAll(async () => {
  motor = await arrancar(readFileSync(new URL('../../public/motor/glosa.wasm', import.meta.url)));
});

const ejemplo = (archivo: string) => {
  const e = EJEMPLOS.find((x) => x.nombre === archivo);
  if (!e) throw new Error(`falta el ejemplo ${archivo}`);
  return e;
};

describe('motor en WebAssembly', () => {
  it('la importación de ejemplo pasa limpia y trae su resumen', () => {
    const e = ejemplo('m9999001.352');
    const r = motor.validar(e.texto, e.nombre);
    expect(r.errores).toBe(0);
    expect(r.avisos).toBe(0);
    expect(r.pedimentos).toHaveLength(1);
    const p = r.pedimentos[0];
    expect(p.numero).toBe('6000123');
    expect(p.partidas).toHaveLength(2);
    expect(p.efectivo).toBe(854 + 290 + 46 + 13599 + 3373 + 4166);
  });

  it('la exportación con desistimiento pasa limpia', () => {
    const e = ejemplo('m9999002.352');
    const r = motor.validar(e.texto, e.nombre);
    expect(r.errores).toBe(0);
    expect(r.pedimentos).toHaveLength(2);
  });

  it('el ejemplo con errores los señala en su línea y campo', () => {
    const e = ejemplo('m9999003.352');
    const r = motor.validar(e.texto, e.nombre);
    expect(r.errores).toBeGreaterThanOrEqual(15);
    const aduana = r.hallazgos.find((h) => h.linea === 1 && h.campo === 5);
    expect(aduana?.nivel).toBe('error');
    expect(aduana?.mensaje).toMatch(/Apéndice 1/);
    expect(r.hallazgos.every((h) => h.mensaje.length > 0)).toBe(true);
  });

  it('un archivo vacío no rompe el motor', () => {
    const r = motor.validar('', '');
    expect(r.errores).toBeGreaterThan(0);
  });

  it('expone la definición de los registros', () => {
    const regs = motor.registros();
    expect(regs['500']?.campos.length).toBeGreaterThan(0);
    expect(regs['551']?.nombre).toBeTruthy();
  });
});

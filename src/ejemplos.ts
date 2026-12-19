// Archivos de ejemplo. Son ficticios: RFC y CURP genéricos, la patente 9999 y nombres inventados.
import correcto from '../ejemplos/m9999001.352?raw';
import exportacion from '../ejemplos/m9999002.352?raw';
import conErrores from '../ejemplos/m9999003.352?raw';

export interface Ejemplo {
  nombre: string;
  titulo: string;
  detalle: string;
  texto: string;
}

export const EJEMPLOS: Ejemplo[] = [
  { nombre: 'm9999001.352', titulo: 'Importación correcta', detalle: 'A1 por Nuevo Laredo, dos partidas', texto: correcto },
  { nombre: 'm9999002.352', titulo: 'Exportación y desistimiento', detalle: 'Dos pedimentos en un archivo', texto: exportacion },
  { nombre: 'm9999003.352', titulo: 'Con errores', detalle: 'Veinte errores para ver cómo se reportan', texto: conErrores },
];

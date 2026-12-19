// Lo que devuelve el motor de Go (ver motor/motor.go). Los nombres de los campos son los del JSON.

export type Nivel = 'error' | 'aviso';

export interface Hallazgo {
  linea: number;
  registro?: string;
  campo?: number;
  nombreCampo?: string;
  valor?: string;
  nivel: Nivel;
  mensaje: string;
  fuente: string;
  pedimento?: string;
}

export interface Importe {
  clave: string;
  abreviatura: string;
  nombre: string;
  formaPago: string;
  nombrePago: string;
  pesos: number;
  nivel: 'pedimento' | 'partidas';
}

export interface Partida {
  numero: string;
  fraccion: string;
  descripcion: string;
  valorAduana: number;
  precioPagado: number;
  dolares: number;
  linea: number;
}

export interface Pedimento {
  numero: string;
  patente: string;
  aduana: string;
  aduanaNombre: string;
  movimiento: string;
  operacion: string;
  clave: string;
  claveNombre: string;
  importador: string;
  rfc: string;
  tipoCambio: string;
  pesoBruto: string;
  incrementables: number;
  partidas: Partida[];
  valorAduana: number;
  precioPagado: number;
  dolares: number;
  liquidacion: Importe[];
  efectivo: number;
  fechas: { tipo: string; nombre: string; fecha: string }[];
  registros: number;
  lineaInicio: number;
  lineaFin: number;
  errores: number;
  avisos: number;
}

export interface Reporte {
  nombre: string;
  lineas: number;
  pedimentos: Pedimento[];
  hallazgos: Hallazgo[];
  errores: number;
  avisos: number;
  catalogo: string;
  erroresArchivo: number;
}

export interface RegistroInfo {
  clave: string;
  nombre: string;
  campos: string[];
}

export type Registros = Record<string, RegistroInfo>;

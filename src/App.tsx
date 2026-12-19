import { useCallback, useEffect, useMemo, useState } from 'react';
import { Aviso, abrirDescargo } from './components/Aviso';
import { Entrada } from './components/Entrada';
import { Hallazgos } from './components/Hallazgos';
import { Resumen } from './components/Resumen';
import { Visor } from './components/Visor';
import { plural, porLinea, renglones, veredicto } from './core/vista';
import { registros as pedirRegistros, validar } from './motor/cliente';
import type { Hallazgo, Registros, Reporte } from './motor/tipos';

interface Revision {
  texto: string;
  nombre: string;
  reporte: Reporte;
}

type Pestana = 'hallazgos' | 'resumen';

export function App() {
  const [revision, setRevision] = useState<Revision | null>(null);
  const [registros, setRegistros] = useState<Registros | null>(null);
  const [cargando, setCargando] = useState(false);
  const [falla, setFalla] = useState<string | null>(null);
  const [seleccion, setSeleccion] = useState<{ linea: number; campo?: number } | null>(null);
  const [pestana, setPestana] = useState<Pestana>('hallazgos');

  // El motor se carga en cuanto abre la página, para que la primera revisión sea inmediata.
  useEffect(() => {
    pedirRegistros().then(setRegistros, () => setFalla('No se pudo cargar el motor de validación. Recarga la página.'));
  }, []);

  const revisar = useCallback(async (texto: string, nombre: string) => {
    setCargando(true);
    setFalla(null);
    try {
      const reporte = await validar(texto, nombre);
      setRevision({ texto, nombre, reporte });
      setSeleccion(null);
      setPestana(reporte.hallazgos.length ? 'hallazgos' : 'resumen');
      window.scrollTo({ top: 0 });
    } catch (e) {
      setFalla(e instanceof Error ? e.message : 'No se pudo revisar el archivo.');
    } finally {
      setCargando(false);
    }
  }, []);

  const elegirLinea = useCallback((linea: number) => setSeleccion({ linea }), []);
  const elegirHallazgo = useCallback((h: Hallazgo) => setSeleccion({ linea: h.linea, campo: h.campo || undefined }), []);

  return (
    <div className="pagina">
      <header className="cabecera">
        <button type="button" className="marca" onClick={() => setRevision(null)} aria-label="Glosa, volver al inicio">
          <svg viewBox="0 0 32 32" aria-hidden="true"><rect width="32" height="32" rx="8" fill="var(--marca)" /><path d="M9 10h14M9 16h9M9 22h6" stroke="var(--sobre-marca)" strokeWidth="2.4" strokeLinecap="round" /><path d="m18.5 22 2.6 2.6 5-5.6" stroke="var(--acento)" strokeWidth="2.6" strokeLinecap="round" strokeLinejoin="round" fill="none" /></svg>
          <span>Glosa</span>
        </button>
        {revision && (
          <button type="button" className="boton boton--chico" onClick={() => setRevision(null)}>Revisar otro archivo</button>
        )}
      </header>

      <main className="principal">
        {revision ? (
          <Resultado
            revision={revision}
            registros={registros}
            seleccion={seleccion}
            pestana={pestana}
            setPestana={setPestana}
            onLinea={elegirLinea}
            onHallazgo={elegirHallazgo}
          />
        ) : (
          <Entrada onArchivo={revisar} cargando={cargando} falla={falla} />
        )}
      </main>

      <footer className="pie">
        <p>
          Reglas de los{' '}
          <a href="https://www.anam.gob.mx/wp-content/uploads/2024/03/Lineamientos-Tecnicos-de-Registros_V9.0.pdf" rel="noreferrer" target="_blank">Lineamientos Técnicos de Registros VOCE-SAAI M3 v9.0</a>{' '}
          y catálogos del{' '}
          <a href="https://www.sat.gob.mx/minisitio/NormatividadRMFyRGCE/documentos2026/rgce/compiladas/CompiladoAnexo22_3raRMRGCE2026.pdf" rel="noreferrer" target="_blank">Anexo 22 de las RGCE 2026</a>.
          El archivo se revisa en tu navegador y no se envía a ningún servidor.
        </p>
        <p>
          Glosa no es el validador oficial ni sustituye a tu prevalidador. Lee el{' '}
          <button type="button" className="enlace-descargo" onClick={abrirDescargo}>descargo de responsabilidad</button>.{' '}
          <a href="https://github.com/ChristianIvanDev/glosa" rel="noreferrer" target="_blank">Código en GitHub</a>.
        </p>
      </footer>

      <Aviso
        clave="glosa:descargo:v1"
        nombre="Glosa"
        fuenteOficial="el validador oficial (tu prevalidador autorizado), tu agente aduanal y los lineamientos vigentes del SAT y la ANAM"
        especificos={[
          <><strong>No es la validación oficial.</strong> Glosa revisa una parte de las reglas de los lineamientos y del Anexo 22; un archivo sin errores aquí todavía puede ser rechazado por el prevalidador o por el SAAI.</>,
          <><strong>No consulta padrones ni sistemas del SAT:</strong> no sabe si la patente, el RFC, el CFDI, la fracción arancelaria o los permisos existen y están vigentes, ni recalcula las contribuciones.</>,
        ]}
      />
    </div>
  );
}

interface ResultadoProps {
  revision: Revision;
  registros: Registros | null;
  seleccion: { linea: number; campo?: number } | null;
  pestana: Pestana;
  setPestana: (p: Pestana) => void;
  onLinea: (linea: number) => void;
  onHallazgo: (h: Hallazgo) => void;
}

function Resultado({ revision, registros, seleccion, pestana, setPestana, onLinea, onHallazgo }: ResultadoProps) {
  const { reporte, texto, nombre } = revision;
  const lineas = useMemo(() => renglones(texto), [texto]);
  const mapa = useMemo(() => porLinea(reporte.hallazgos), [reporte]);
  const v = veredicto(reporte);
  const titulo = {
    limpio: 'Sin errores',
    avisos: 'Sin errores, con avisos',
    errores: `${plural(reporte.errores, 'error', 'errores')} por corregir`,
  }[v];

  return (
    <section className="resultado">
      <div className={`veredicto veredicto--${v}`}>
        <div>
          <p className="etiqueta">{nombre ? <span className="etiqueta__archivo">{nombre}</span> : 'Texto pegado'} · {plural(reporte.lineas, 'renglón', 'renglones')} · {plural(reporte.pedimentos.length, 'pedimento', 'pedimentos')}</p>
          <h2>{titulo}</h2>
          <p className="veredicto__bajada">
            {v === 'errores'
              ? 'El prevalidador rechazaría el archivo por estos errores. Elige uno para verlo en su línea.'
              : v === 'avisos'
                ? `Hay ${plural(reporte.avisos, 'aviso', 'avisos')} que conviene revisar, pero ningún error de lo que Glosa revisa.`
                : 'Cada registro cumple con lo que Glosa revisa. La validación oficial la hace tu prevalidador.'}
          </p>
        </div>
        <dl className="cuentas">
          <div className={reporte.errores ? 'cuentas__error' : 'cuentas__cero'}><dt>Errores</dt><dd>{reporte.errores}</dd></div>
          <div className={reporte.avisos ? 'cuentas__aviso' : 'cuentas__cero'}><dt>Avisos</dt><dd>{reporte.avisos}</dd></div>
        </dl>
      </div>

      <div className="mesa">
        <div className="mesa__archivo">
          <h2 className="mesa__titulo">Archivo</h2>
          <Visor lineas={lineas} hallazgos={mapa} registros={registros} seleccion={seleccion} onElegir={onLinea} />
          <p className="mesa__ayuda">Pasa el cursor sobre un campo para ver su nombre. Los espacios se ven como «·».</p>
        </div>
        <div className="mesa__panel">
          <div className="pestanas" role="tablist">
            <button type="button" role="tab" aria-selected={pestana === 'hallazgos'} onClick={() => setPestana('hallazgos')}>
              Hallazgos <span className="pestanas__cuenta">{reporte.hallazgos.length}</span>
            </button>
            <button type="button" role="tab" aria-selected={pestana === 'resumen'} onClick={() => setPestana('resumen')}>
              Resumen del pedimento{reporte.pedimentos.length > 1 ? 's' : ''}
            </button>
          </div>
          <div role="tabpanel">
            {pestana === 'hallazgos' ? (
              <Hallazgos reporte={reporte} seleccion={seleccion} onElegir={onHallazgo} />
            ) : (
              <Resumen pedimentos={reporte.pedimentos} onLinea={onLinea} />
            )}
          </div>
        </div>
      </div>
    </section>
  );
}

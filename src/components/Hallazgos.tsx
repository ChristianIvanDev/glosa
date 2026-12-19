import { useEffect, useRef, useState } from 'react';
import type { Hallazgo, Nivel, Reporte } from '../motor/tipos';
import { filtrar, plural } from '../core/vista';

interface Props {
  reporte: Reporte;
  seleccion: { linea: number; campo?: number } | null;
  onElegir: (h: Hallazgo) => void;
}

/** La lista de errores y avisos, con filtros por nivel y por pedimento. */
export function Hallazgos({ reporte, seleccion, onElegir }: Props) {
  const [nivel, setNivel] = useState<Nivel | 'todos'>('todos');
  const [ped, setPed] = useState<string>('todos');
  const lista = useRef<HTMLOListElement>(null);
  const visibles = filtrar(reporte, nivel, ped);

  // Al elegir una línea en el archivo, la lista va a su primer hallazgo.
  useEffect(() => {
    if (!seleccion) return;
    lista.current?.querySelector<HTMLElement>(`[data-linea="${seleccion.linea}"]`)?.scrollIntoView({ block: 'nearest' });
  }, [seleccion]);

  if (reporte.hallazgos.length === 0) {
    return (
      <div className="vacio-hallazgos">
        <p className="vacio-hallazgos__titulo">Sin errores ni avisos</p>
        <p>Cada registro cumple con lo que Glosa revisa de los lineamientos y del Anexo 22. Aun así, la validación oficial la hace tu prevalidador.</p>
      </div>
    );
  }

  const archivo = reporte.hallazgos.some((h) => !h.pedimento);

  return (
    <div className="hallazgos">
      <div className="filtros">
        <div className="segmentos" role="group" aria-label="Nivel">
          {(['todos', 'error', 'aviso'] as const).map((n) => (
            <button key={n} type="button" aria-pressed={nivel === n} onClick={() => setNivel(n)}>
              {n === 'todos' ? `Todos ${reporte.hallazgos.length}` : n === 'error' ? `Errores ${reporte.errores}` : `Avisos ${reporte.avisos}`}
            </button>
          ))}
        </div>
        {(reporte.pedimentos.length > 1 || archivo) && (
          <select aria-label="Pedimento" value={ped} onChange={(e) => setPed(e.target.value)}>
            <option value="todos">Todo el archivo</option>
            {reporte.pedimentos.map((p) => (
              <option key={p.lineaInicio} value={p.numero}>Pedimento {p.numero}</option>
            ))}
            {archivo && <option value="archivo">Fuera de un pedimento</option>}
          </select>
        )}
      </div>

      {visibles.length === 0 ? (
        <p className="hallazgos__nada">Nada con este filtro.</p>
      ) : (
        <ol className="hallazgos__lista" ref={lista}>
          {visibles.map((h, i) => {
            const elegido = seleccion?.linea === h.linea && (seleccion.campo === undefined || seleccion.campo === h.campo);
            return (
              <li key={i} data-linea={h.linea}>
                <button type="button" className={`hallazgo hallazgo--${h.nivel}${elegido ? ' hallazgo--elegido' : ''}`} onClick={() => onElegir(h)}>
                  <span className="hallazgo__donde">
                    <span className={`insignia insignia--${h.nivel}`}>{h.nivel === 'error' ? 'Error' : 'Aviso'}</span>
                    Línea {h.linea}
                    {h.registro && <> · registro {h.registro}</>}
                    {h.campo ? <> · campo {h.campo}</> : null}
                  </span>
                  {h.nombreCampo && <span className="hallazgo__campo">{h.nombreCampo}{h.valor ? <>: <code>{h.valor}</code></> : null}</span>}
                  <span className="hallazgo__mensaje">{h.mensaje}</span>
                  <span className="hallazgo__fuente">{h.fuente}</span>
                </button>
              </li>
            );
          })}
        </ol>
      )}
      <p className="hallazgos__pie">{plural(visibles.length, 'hallazgo', 'hallazgos')} con este filtro.</p>
    </div>
  );
}

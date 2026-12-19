import { memo, useEffect, useRef } from 'react';
import type { Hallazgo, Registros } from '../motor/tipos';
import { nivelDeCampo, partir, peor } from '../core/vista';

interface Props {
  lineas: string[];
  hallazgos: Map<number, Hallazgo[]>;
  registros: Registros | null;
  seleccion: { linea: number; campo?: number } | null;
  onElegir: (linea: number) => void;
}

/** El archivo tal cual, con cada campo separado y marcado si tiene un error o un aviso. */
export function Visor({ lineas, hallazgos, registros, seleccion, onElegir }: Props) {
  const caja = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!seleccion) return;
    const el = caja.current?.querySelector<HTMLElement>(`[data-linea="${seleccion.linea}"]`);
    el?.scrollIntoView({ block: 'center', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
  }, [seleccion]);

  return (
    <div className="visor" ref={caja} role="list" aria-label="Contenido del archivo">
      {lineas.map((texto, i) => {
        const n = i + 1;
        return (
          <Renglon
            key={n}
            n={n}
            texto={texto}
            hs={hallazgos.get(n)}
            registros={registros}
            elegido={seleccion?.linea === n}
            campoElegido={seleccion?.linea === n ? seleccion.campo : undefined}
            onElegir={onElegir}
          />
        );
      })}
    </div>
  );
}

interface RenglonProps {
  n: number;
  texto: string;
  hs: Hallazgo[] | undefined;
  registros: Registros | null;
  elegido: boolean;
  campoElegido: number | undefined;
  onElegir: (linea: number) => void;
}

const Renglon = memo(function Renglon({ n, texto, hs, registros, elegido, campoElegido, onElegir }: RenglonProps) {
  const nivel = peor(hs);
  const trozos = partir(texto);
  const def = registros?.[trozos[0]?.texto.trim()];
  return (
    <div
      role="listitem"
      data-linea={n}
      className={`renglon${nivel ? ` renglon--${nivel}` : ''}${elegido ? ' renglon--elegido' : ''}`}
      onClick={() => onElegir(n)}
      title={def ? `Registro ${def.clave}: ${def.nombre}` : undefined}
    >
      <span className="renglon__num">{n}</span>
      <code className="renglon__texto">
        {texto === '' ? <span className="renglon__vacio">(vacío)</span> : trozos.map((t, i) => {
          const nv = nivelDeCampo(hs, t.campo);
          const nombre = def?.campos[t.campo - 1];
          return (
            <span key={i}>
              {i > 0 && <span className="pipe">|</span>}
              <span
                className={`trozo${i === 0 ? ' trozo--clave' : ''}${nv ? ` trozo--${nv}` : ''}${campoElegido === t.campo ? ' trozo--elegido' : ''}`}
                title={nombre ? `Campo ${t.campo}: ${nombre}` : undefined}
              >
                {t.texto === '' ? '\u2002' : t.texto.replace(/ /g, '\u00b7')}
              </span>
            </span>
          );
        })}
      </code>
      {nivel && (
        <span className={`renglon__marca renglon__marca--${nivel}`} aria-label={`${hs!.length} ${hs!.length === 1 ? 'hallazgo' : 'hallazgos'}`}>
          {hs!.length}
        </span>
      )}
    </div>
  );
});

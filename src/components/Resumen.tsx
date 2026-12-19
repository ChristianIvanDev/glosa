import type { Pedimento } from '../motor/tipos';
import { dolares, fechaCorta, pesos, plural } from '../core/vista';

interface Props {
  pedimentos: Pedimento[];
  onLinea: (linea: number) => void;
}

/** Lo que dice el archivo de cada pedimento: datos generales, partidas y cuadro de liquidación. */
export function Resumen({ pedimentos, onLinea }: Props) {
  if (pedimentos.length === 0) return <p className="hallazgos__nada">El archivo no tiene ningún registro 500, así que no hay pedimentos que resumir.</p>;
  return (
    <div className="resumenes">
      {pedimentos.map((p) => <Ficha key={p.lineaInicio} p={p} onLinea={onLinea} />)}
    </div>
  );
}

function Ficha({ p, onLinea }: { p: Pedimento; onLinea: (linea: number) => void }) {
  const nuevo = p.movimiento === 'Pedimento nuevo';
  // El número completo que se imprime: año, aduana, patente y número (el año sale de la fecha de pago).
  const anio = p.fechas.find((f) => f.tipo === '2')?.fecha.slice(2, 4);
  return (
    <article className="ficha">
      <header className="ficha__cabeza">
        <div>
          <p className="etiqueta">{p.movimiento || 'Movimiento desconocido'}{p.operacion && ` · ${p.operacion}`}</p>
          <h3>
            <button type="button" className="enlace" onClick={() => onLinea(p.lineaInicio)}>
              {anio && <>{anio}&nbsp;&nbsp;</>}{p.aduana.slice(0, 2)}&nbsp;&nbsp;{p.patente}&nbsp;&nbsp;{p.numero}
            </button>
          </h3>
          <p className="ficha__sub">{p.aduanaNombre || `Aduana ${p.aduana}`} · líneas {p.lineaInicio} a {p.lineaFin}</p>
        </div>
        <span className={`insignia insignia--${p.errores ? 'error' : p.avisos ? 'aviso' : 'bien'}`}>
          {p.errores ? plural(p.errores, 'error', 'errores') : p.avisos ? plural(p.avisos, 'aviso', 'avisos') : 'Sin errores'}
        </span>
      </header>

      {nuevo && (
        <dl className="datos">
          <div><dt>Clave</dt><dd><strong>{p.clave}</strong> {p.claveNombre}</dd></div>
          <div><dt>{p.operacion === 'Exportación' ? 'Exportador' : 'Importador'}</dt><dd>{p.importador || '—'}<br /><code>{p.rfc}</code></dd></div>
          <div><dt>Tipo de cambio</dt><dd>{p.tipoCambio || '—'}</dd></div>
          <div><dt>Peso bruto</dt><dd>{p.pesoBruto ? `${Number(p.pesoBruto).toLocaleString('es-MX')} kg` : '—'}</dd></div>
          {p.fechas.map((f) => <div key={f.tipo + f.fecha}><dt>Fecha de {f.nombre.toLowerCase()}</dt><dd>{fechaCorta(f.fecha)}</dd></div>)}
        </dl>
      )}

      {p.partidas.length > 0 && (
        <div className="tabla-caja">
          <table className="tabla">
            <caption>{plural(p.partidas.length, 'partida', 'partidas')}</caption>
            <thead>
              <tr><th>Partida</th><th className="num">Precio pagado</th><th className="num">Valor en aduana</th></tr>
            </thead>
            <tbody>
              {p.partidas.map((t) => (
                <tr key={t.linea} onClick={() => onLinea(t.linea)}>
                  <td className="desc">
                    <span className="partida__num">{t.numero}</span> <code>{t.fraccion}</code>
                    <span className="partida__desc">{t.descripcion}</span>
                  </td>
                  <td className="num">
                    {pesos(t.precioPagado)}
                    <span className="partida__desc">{dolares(t.dolares)}</span>
                  </td>
                  <td className="num">{pesos(t.valorAduana)}</td>
                </tr>
              ))}
            </tbody>
            {p.partidas.length > 1 && (
              <tfoot>
                <tr><td>Total</td><td className="num">{pesos(p.precioPagado)}<span className="partida__desc">{dolares(p.dolares)}</span></td><td className="num">{pesos(p.valorAduana)}</td></tr>
              </tfoot>
            )}
          </table>
        </div>
      )}

      {p.liquidacion.length > 0 && (
        <div className="tabla-caja">
          <table className="tabla tabla--liquidacion">
            <caption>Cuadro de liquidación</caption>
            <thead><tr><th>Concepto</th><th>Pago</th><th className="num">Importe</th></tr></thead>
            <tbody>
              {p.liquidacion.map((c) => (
                <tr key={c.clave + c.formaPago + c.nivel}>
                  <td>
                    <strong>{c.abreviatura || c.clave}</strong> <span className="tenue">{c.nombre}</span>
                    <span className="partida__desc">{c.nivel === 'pedimento' ? 'Registro 510' : 'Suma de los 557'}</span>
                  </td>
                  <td>{c.formaPago} · {c.nombrePago}</td>
                  <td className="num">{pesos(c.pesos)}</td>
                </tr>
              ))}
            </tbody>
            <tfoot><tr><td colSpan={2}>Total en efectivo (forma de pago 0)</td><td className="num">{pesos(p.efectivo)}</td></tr></tfoot>
          </table>
        </div>
      )}
      <p className="ficha__nota">Glosa suma lo que declara el archivo; no vuelve a calcular las contribuciones.</p>
    </article>
  );
}

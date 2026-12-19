import { useRef, useState, type DragEvent } from 'react';
import { EJEMPLOS, type Ejemplo } from '../ejemplos';
import { LIMITE_BYTES } from '../core/vista';

interface Props {
  onArchivo: (texto: string, nombre: string) => void;
  cargando: boolean;
  falla: string | null;
}

/** La portada: arrastrar el archivo, elegirlo, pegar el texto o abrir un ejemplo. */
export function Entrada({ onArchivo, cargando, falla }: Props) {
  const [encima, setEncima] = useState(false);
  const [pegado, setPegado] = useState('');
  const [aviso, setAviso] = useState<string | null>(null);
  const input = useRef<HTMLInputElement>(null);

  const leer = async (f: File) => {
    setAviso(null);
    if (f.size > LIMITE_BYTES) {
      setAviso(`El archivo pesa ${(f.size / 1024 / 1024).toFixed(1)} MB. Glosa revisa archivos de hasta 20 MB.`);
      return;
    }
    onArchivo(await f.text(), f.name);
  };

  const soltar = (e: DragEvent) => {
    e.preventDefault();
    setEncima(false);
    const f = e.dataTransfer.files[0];
    if (f) void leer(f);
  };

  const abrir = (ej: Ejemplo) => onArchivo(ej.texto, ej.nombre);

  return (
    <section className="entrada">
      <div className="entrada__texto">
        <p className="etiqueta">Archivo de validación de pedimentos · SAAI M3</p>
        <h1>Revisa tu archivo M antes de mandarlo a validar.</h1>
        <p className="entrada__bajada">
          Glosa lee el archivo registro por registro y lo compara con los Lineamientos Técnicos de Registros VOCE-SAAI M3 y los catálogos del Anexo 22.
          Cada error sale con su línea y su campo, y al final ves el resumen del pedimento.
        </p>
      </div>

      <div
        className={`soltar${encima ? ' soltar--encima' : ''}`}
        onDragOver={(e) => { e.preventDefault(); setEncima(true); }}
        onDragLeave={() => setEncima(false)}
        onDrop={soltar}
      >
        <svg className="soltar__icono" viewBox="0 0 48 48" aria-hidden="true">
          <path d="M14 6h14l10 10v24a2 2 0 0 1-2 2H14a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2Z" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinejoin="round" />
          <path d="M28 6v10h10M18 25h12M18 31h12M18 37h7" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" />
        </svg>
        <p className="soltar__titulo">Arrastra aquí tu archivo</p>
        <p className="soltar__nota">Por ejemplo <code>m9999001.352</code>. Se revisa en tu navegador: no se sube a ningún lado.</p>
        <button type="button" className="boton boton--primario" onClick={() => input.current?.click()} disabled={cargando}>
          {cargando ? 'Revisando…' : 'Elegir archivo'}
        </button>
        <input
          ref={input}
          type="file"
          hidden
          onChange={(e) => {
            const f = e.target.files?.[0];
            if (f) void leer(f);
            e.target.value = '';
          }}
        />
      </div>

      <form
        className="pegar"
        onSubmit={(e) => {
          e.preventDefault();
          if (pegado.trim()) onArchivo(pegado, '');
        }}
      >
        <label htmlFor="pegar">O pega el contenido del archivo</label>
        <textarea
          id="pegar"
          spellCheck={false}
          value={pegado}
          onChange={(e) => setPegado(e.target.value)}
          placeholder={'500|1|9999|6000123|240||\n501|9999|6000123|240|1|A1|…'}
          rows={5}
        />
        <button type="submit" className="boton" disabled={!pegado.trim() || cargando}>Revisar texto</button>
      </form>

      {(aviso || falla) && <p className="entrada__falla" role="alert">{aviso ?? falla}</p>}

      <div className="ejemplos">
        <p className="ejemplos__titulo">¿No tienes uno a la mano? Abre un ejemplo ficticio:</p>
        <div className="ejemplos__lista">
          {EJEMPLOS.map((ej) => (
            <button key={ej.nombre} type="button" className="ejemplo" onClick={() => abrir(ej)} disabled={cargando}>
              <span className="ejemplo__titulo">{ej.titulo}</span>
              <span className="ejemplo__detalle">{ej.detalle}</span>
              <code className="ejemplo__archivo">{ej.nombre}</code>
            </button>
          ))}
        </div>
      </div>
    </section>
  );
}

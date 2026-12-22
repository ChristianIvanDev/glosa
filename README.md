<img src="public/favicon.svg" width="72" height="72" alt="">

# Glosa

**Revisa el archivo de validación de pedimentos (el «archivo M») antes de mandarlo a validar.**

Glosa lee el archivo registro por registro y lo compara con los Lineamientos Técnicos de Registros VOCE-SAAI M3 y con los catálogos del Anexo 22 de las Reglas Generales de Comercio Exterior. Cada error sale en español, con la línea y el campo exactos, y al final ves el resumen de cada pedimento: partidas, valores y cuadro de liquidación. Todo pasa en tu navegador; el archivo no se sube a ningún lado.

**Pruébalo:** https://christianivandev.github.io/glosa/

![Un archivo con errores: a la izquierda el archivo con los campos marcados, a la derecha la lista de hallazgos](docs/errores-claro.png)

<p>
  <img src="docs/resumen-claro.png" alt="Resumen de un pedimento: datos generales, partidas y cuadro de liquidación" width="49%">
  <img src="docs/movil-claro.png" alt="Glosa en el teléfono" width="24%">
  <img src="docs/portada-oscuro.png" alt="La portada en modo oscuro" width="24%">
</p>

## Qué hace

- **Entrada:** arrastra el archivo (`m9999001.352`), elígelo, pega su texto o abre uno de los tres ejemplos.
- **Estructura:** registros desconocidos, registros antes del 500, el 501 y el 800 de cada pedimento, el orden de los registros, el 801 único y al final, renglones vacíos, saltos CRLF y BOM.
- **Campos:** número de campos por registro, obligatorios vacíos, longitudes exactas y máximas, numéricos, decimales (enteros y decimales permitidos), fechas DDMMAAAA reales, caracteres fuera de ASCII, espacios junto al separador y campos de uso futuro.
- **Catálogos del Anexo 22:** aduana-sección, clave de pedimento, medio de transporte, país, moneda, unidad de medida, identificadores (con su nivel G o P), contenedores, método de valoración, contribuciones (con su nivel), formas de pago, términos de facturación, destino y tipo de tasa.
- **Relaciones:** el mismo número de pedimento en todos los registros, patente y aduana del 501 contra el 500, partidas consecutivas, cada 551 con sus registros hijos, la misma fracción en el 556 y el 557, cada tasa (556) con su contribución (557), contribuciones y formas de pago repetidas, la forma del RFC y la CURP, el precio pagado contra el valor en dólares por el tipo de cambio, y el nombre del archivo contra el 801 (patente, día juliano, número de pedimentos y de registros).
- **Resumen:** número completo del pedimento, clave, importador, tipo de cambio, fechas, partidas con sus totales y el cuadro de liquidación, que suma lo que declaran los registros 510 y 557.

Cada hallazgo es un **error** (el prevalidador rechazaría el archivo) o un **aviso** (algo que conviene revisar pero no siempre está mal), y dice de dónde sale la regla: los lineamientos, el Anexo 22 o una revisión propia de Glosa.

## Qué no hace

- No es la validación oficial ni la sustituye. Revisa una parte de las reglas; un archivo sin errores aquí todavía puede ser rechazado.
- No consulta padrones ni sistemas del SAT: no sabe si la patente, el RFC, el COVE, la fracción o los permisos existen y están vigentes.
- No vuelve a calcular las contribuciones (IGI, IVA, DTA): solo suma lo que declara el archivo.
- Reconoce los registros 301 a 358, 508, 512 a 515, 520, 553, 555, 560, 601, 701 y 702, pero no revisa sus campos.

## Fuentes

- [Lineamientos Técnicos de Registros VOCE-SAAI M3, versión 9.0](https://www.anam.gob.mx/wp-content/uploads/2024/03/Lineamientos-Tecnicos-de-Registros_V9.0.pdf) (ANAM, agosto de 2021). Es la versión que publica la ANAM; si sale una nueva, algunas reglas pueden cambiar.
- [Anexo 22 de las RGCE para 2026](https://www.sat.gob.mx/minisitio/NormatividadRMFyRGCE/documentos2026/rgce/compiladas/CompiladoAnexo22_3raRMRGCE2026.pdf), compilado a la Tercera Modificación (DOF 23 nov 2026).

Los catálogos están en [`motor/catalogo/anexo22.json`](motor/catalogo/anexo22.json) y salen del PDF del Anexo 22 con [`scripts/catalogos.py`](scripts/catalogos.py) (PyMuPDF). Algunas claves de pedimento cuya tabla se lee mal en el PDF están transcritas a mano en el mismo script.

Dos cosas que la fuente deja abiertas:

- Once aduanas aparecen en el Apéndice 1 sin sección (Puerto el Mezquital, Mesa de Otay, El Chaparral y otras). Glosa no las inventa: quedan anotadas en `notas.aduanasSinSeccion`.
- Los lineamientos no aclaran si el 801 se cuenta en el número de registros del archivo. Glosa acepta las dos cuentas.

Los tres archivos de [`ejemplos/`](ejemplos/) son ficticios: usan el RFC y la CURP genéricos (`XAXX010101000`, `XEXX010101HNEXXXA4`), el RFC de pruebas `EKU9003173C9`, la patente 9999 y nombres inventados.

## Cómo está hecho

El motor está escrito en Go ([`motor/`](motor/)) y se compila a WebAssembly. Corre en un Web Worker para que un archivo grande no congele la página. La interfaz es React con TypeScript y Vite. El mismo motor tiene una línea de comandos:

```sh
cd motor
go run ./cmd/glosa ../ejemplos/m9999003.352
```

## Descargo de responsabilidad

Al abrir Glosa por primera vez tienes que aceptar un descargo: es una herramienta informativa, no asesoría aduanera ni fiscal; las reglas oficiales cambian y un archivo sin errores aquí puede no pasar la validación oficial. Lo que vale es la validación de tu prevalidador autorizado y lo que te diga tu agente aduanal. La aceptación se guarda en tu navegador (`localStorage`) con la fecha, y puedes volver a leer el descargo desde el pie de la página.

## Privacidad

Glosa no tiene servidor, cuentas, cookies ni analítica. El archivo se lee en tu navegador y se revisa ahí mismo; nunca sale de tu equipo. Lo único que se guarda en tu navegador (`localStorage`) es que aceptaste el descargo. La página publicada lleva una política de seguridad del contenido que solo deja cargar archivos del propio sitio.

## Desarrollo

Hace falta [Go](https://go.dev/dl/) 1.24 o más nuevo y Node 24.

```sh
npm install
npm run dev        # compila el motor a WebAssembly y abre Vite
npm test           # pruebas de Vitest, con el motor ya compilado
npm run test:go    # pruebas del motor en Go
npm run build      # versión publicable en dist/
npm run capturas   # vuelve a tomar las capturas de docs/ (con npm run dev abierto)
```

Para volver a sacar los catálogos de un Anexo 22 nuevo:

```sh
pip install pymupdf
python scripts/catalogos.py ruta/al/anexo22.pdf
```

## Licencia

[MIT](LICENSE)

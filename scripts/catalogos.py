"""Extrae los catálogos del Anexo 22 de las RGCE (PDF oficial del SAT) a motor/catalogo/anexo22.json.

Las tablas del PDF no traen estructura: se reconstruyen los renglones con la posición de cada palabra
y luego cada apéndice se lee con su propio patrón. El resultado se revisa a mano antes de guardarlo.

Uso:
    pip install pymupdf
    python scripts/catalogos.py ruta/al/CompiladoAnexo22.pdf
"""

import json
import re
import sys
from pathlib import Path

import fitz  # PyMuPDF

SALIDA = Path(__file__).resolve().parent.parent / "motor" / "catalogo" / "anexo22.json"
FUENTE = "Anexo 22 de las RGCE para 2026, compilado a la Tercera Modificación (DOF 23 nov 2026)"

RUIDO = re.compile(r"NOTA: Este documento|de dar a conocer el texto|de los Derechos del Contribuyente|^\s*de la Federación\.\s*$|Página \d+ de \d+")


def renglones(pdf: str, hasta_x: float = 10_000) -> list[str]:
    """El texto del PDF como renglones, con las columnas aproximadas por espacios.
    Con hasta_x solo se toman las palabras que empiezan antes de esa posición (la primera columna)."""
    salida = []
    for pagina in fitz.open(pdf):
        filas: dict[int, list] = {}
        for p in pagina.get_text("words"):
            if p[0] < hasta_x:
                filas.setdefault(round(p[1] / 3), []).append(p)
        for y in sorted(filas):
            linea = ""
            for p in sorted(filas[y], key=lambda p: p[0]):
                col = int(p[0] / 6)
                linea = (linea.ljust(col) if len(linea) < col else linea + " ") + p[4]
            if not RUIDO.search(linea):
                salida.append(linea.rstrip())
    return salida


def seccion(lineas: list[str], n: int) -> list[str]:
    """Los renglones del apéndice n: desde su título hasta el del siguiente."""
    titulo = re.compile(rf"^\s+Apéndice {n}\s*$")
    siguiente = re.compile(rf"^\s+Apéndice {n + 1}\s*$")
    inicio = next(i for i, l in enumerate(lineas) if titulo.match(l) and i > 200)
    fin = next(i for i in range(inicio + 1, len(lineas)) if siguiente.match(lineas[i]))
    return lineas[inicio + 1 : fin]


def limpia(t: str) -> str:
    return re.sub(r"\s+", " ", t).strip().rstrip(".").strip()


def simple(lineas: list[str], patron: str = r"^\s*(\d{1,2})\s{2,}(\S.*)$") -> dict[str, str]:
    """Clave y descripción; los renglones sin clave continúan la descripción anterior."""
    r: dict[str, str] = {}
    ultima = None
    for l in lineas:
        m = re.match(patron, l)
        if m:
            ultima = m.group(1)
            r[ultima] = m.group(2)
        elif ultima and l.strip() and re.match(r"^\s{20,}\S", l) and not re.search(r"Clave|Descripción", l):
            r[ultima] += " " + l.strip()
    return {k: limpia(v) for k, v in r.items()}


def aduanas(lineas):
    r, sin_seccion = {}, []
    for i, l in enumerate(lineas):
        m = re.match(r"^\s*(\d{2})\s+(\d)\s+(\S.*)$", l)
        if m:
            r[m.group(1) + m.group(2)] = limpia(m.group(3))
            continue
        # Denominación de dos renglones: la clave queda sola, centrada entre ambos
        m = re.match(r"^\s*(\d{2})\s+(\d)\s*$", l)
        if m:
            r[m.group(1) + m.group(2)] = limpia(lineas[i - 1] + " " + lineas[i + 1])
            continue
        m = re.match(r"^\s*(\d{2})\s{5,}(\S.*)$", l)
        if m:
            sin_seccion.append(f"{m.group(1)} {limpia(m.group(2))}")
    return r, sin_seccion


def claves_pedimento(pdf: str) -> dict[str, str]:
    """El apéndice 2 sí trae la tabla con bordes: la primera celda de cada fila es «A1 - Nombre»."""
    r: dict[str, str] = {}
    doc = fitz.open(pdf)
    paginas = [i for i, pg in enumerate(doc) if "Claves de pedimento" in pg.get_text() and i > 30]
    fin = next(i for i, pg in enumerate(doc) if "Medios de transporte" in pg.get_text() and i > paginas[0])
    for i in range(paginas[0], fin + 1):
        for tabla in doc[i].find_tables().tables:
            for fila in tabla.extract():
                celda = re.sub(r"\s+", " ", fila[0] or "").strip()
                m = re.match(r"^([A-Z0-9]{2})\s?[-–]\s?(.+)$", celda)
                if m:
                    r.setdefault(m.group(1), limpia(m.group(2)))
    # Unas pocas filas cruzan de página y find_tables no las ve: esas salen de la primera columna
    # del texto, donde el nombre a veces se mezcla con la segunda; se guarda solo la clave.
    for clave in claves_texto(renglones(pdf, hasta_x=225)):
        r.setdefault(clave, "")
    for clave, nombre in CLAVES_REVISADAS.items():
        if not r.get(clave):
            r[clave] = nombre
    faltan = [k for k, v in r.items() if not v]
    if faltan:
        raise SystemExit(f"Claves de pedimento sin nombre: {faltan}")
    return r


# Filas que find_tables no separa bien (páginas 40 y 48 del compilado): transcritas a mano del PDF.
CLAVES_REVISADAS = {
    "A1": "Importación o exportación definitiva",
    "BC": "Importación y exportación temporal de mercancías destinadas a eventos culturales o deportivos e investigación (artículo 106, fracción III, incisos b) y f) de la Ley)",
    "BD": "Importación y exportación temporal de equipo para filmación (artículos 106, fracción III, inciso c) y 116, fracción II inciso d) de la Ley)",
    "BE": "Importación y exportación temporal de vehículos de prueba (artículo 106, fracción III, inciso d) de la Ley)",
    "BF": "Exportación temporal de mercancías destinadas a exposiciones, convenciones o eventos culturales o deportivos (artículo 116, fracción III de la Ley)",
    "BH": "Importación temporal de contenedores, aviones, helicópteros, embarcaciones y carros de ferrocarril (artículo 106, fracción VI, incisos a), b) y c) de la Ley)",
    "BI": "Importación temporal (artículo 106, fracción III, inciso e) de la Ley)",
}


def claves_texto(lineas: list[str]) -> list[str]:
    inicio = next(i for i, l in enumerate(lineas) if re.match(r"^\s*A1 - Importación", l))
    fin = next(i for i in range(inicio, len(lineas)) if "Nota: Para los efectos" in lineas[i])
    return re.findall(r"(?:^|\s)([A-Z0-9]{2}) ?[-–] [A-ZÁÉÍÓÚ]", "\n".join(lineas[inicio:fin]), re.M)


def paises(lineas):
    r = {}
    for l in lineas:
        m = re.match(r"^\s*(?:[A-Z0-9]{2}\s+)?([A-Z]{3})\s+(\S.*)$", l)
        if m and m.group(1) not in ("SAAI",):
            r[m.group(1)] = limpia(m.group(2))
    return r


def monedas(lineas):
    r = {}
    for l in lineas:
        m = re.match(r"^\s*(.*?)\s{2,}([A-Z]{3})\s{2,}(\S.*)$", l)
        if m:
            pais, nombre = limpia(m.group(1)), limpia(m.group(3))
            r.setdefault(m.group(2), f"{nombre} ({pais})" if pais else nombre)
    return r


def identificadores(lineas):
    """Clave, nombre y nivel (G = pedimento, P = partida). Algunas claves existen en los dos niveles."""
    r: dict[str, dict] = {}
    ultima = None
    for l in lineas:
        sola = re.match(r"^\s+(G|P)\s*$", l)
        if sola and ultima and not r[ultima]["niveles"]:
            r[ultima]["niveles"] = sola.group(1)
            continue
        m = re.match(r"^\s{0,12}([A-Z0-9]{2})\s?-\s?(.+?)\s+(G|P)(?=\s|$)", l)
        if m:
            ultima = m.group(1)
        if not m:
            m2 = re.match(r"^\s{0,12}([A-Z0-9]{2})\s?-\s?(\S.+?)(?:\s{2,}|$)", l)
            if m2:
                ultima = m2.group(1)
                r.setdefault(ultima, {"nombre": limpia(m2.group(2)), "niveles": ""})
            continue
        e = r.setdefault(m.group(1), {"nombre": limpia(m.group(2)), "niveles": ""})
        if m.group(3) not in e["niveles"]:
            e["niveles"] += m.group(3)
    return r


def identificadores_tabla(pdf: str, del_texto: dict[str, dict]) -> dict[str, dict]:
    """Nombres completos y nivel desde la tabla con bordes; lo que no se lee ahí queda como salió del texto."""
    doc = fitz.open(pdf)
    inicio = next(i for i, pg in enumerate(doc) if "Identificadores" in pg.get_text() and "AC- Almacén" in pg.get_text().replace("\n", " "))
    fin = next(i for i in range(inicio, len(doc)) if "Apéndice 9" in doc[i].get_text())
    r: dict[str, dict] = {}
    for i in range(inicio, fin + 1):
        for tabla in doc[i].find_tables().tables:
            for fila in tabla.extract():
                celda = re.sub(r"\s+", " ", fila[0] or "").strip()
                m = re.match(r"^([A-Z0-9]{2}) ?[-–] ?(.+)$", celda)
                nivel = (fila[1] or "").strip() if len(fila) > 1 else ""
                if m and nivel in ("G", "P"):
                    e = r.setdefault(m.group(1), {"nombre": limpia(m.group(2)), "niveles": ""})
                    if nivel not in e["niveles"]:
                        e["niveles"] += nivel
    for clave, e in del_texto.items():
        if clave not in r:
            r[clave] = e
    return r


def contribuciones(lineas):
    r = {}
    ultima = None
    for l in lineas:
        m = re.match(r"^\s*(\d{1,2})\s+(\S.*?)\s+(\S+)\s+([GPC](?:/[GPC])*)\s*$", l)
        if m:
            ultima = m.group(1)
            r[ultima] = {"nombre": limpia(m.group(2)), "abreviatura": m.group(3), "nivel": m.group(4)}
        elif ultima and re.match(r"^\s{15,}\S", l) and "Nota" not in l:
            r[ultima]["nombre"] = limpia(r[ultima]["nombre"] + " " + l.strip())
        elif "Nota" in l:
            ultima = None
    return r


def main(pdf: str):
    l = renglones(pdf)
    ap1, sin_seccion = aduanas(seccion(l, 1))
    ident = identificadores_tabla(pdf, identificadores(seccion(l, 8)))
    datos = {
        "fuente": FUENTE,
        "notas": {
            "aduanasSinSeccion": sin_seccion,
            "identificadoresSinNivel": sorted(k for k, v in ident.items() if not v["niveles"]),
        },
        "aduanas": ap1,
        "clavesPedimento": claves_pedimento(pdf),
        "mediosTransporte": simple(seccion(l, 3)),
        "paises": paises(seccion(l, 4)),
        "monedas": monedas(seccion(l, 5)),
        "unidades": simple(seccion(l, 7)),
        "identificadores": ident,
        "contenedores": simple(seccion(l, 10)),
        "metodosValoracion": simple(seccion(l, 11)),
        "contribuciones": contribuciones(seccion(l, 12)),
        "formasPago": simple(seccion(l, 13)),
        "terminosFacturacion": simple(seccion(l, 14), r"^\s*([A-Z]{3})\s+(\S.*)$"),
        "destinos": simple(seccion(l, 15)),
        "tiposTasa": simple(seccion(l, 18)),
    }
    SALIDA.parent.mkdir(parents=True, exist_ok=True)
    SALIDA.write_text(json.dumps(datos, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    for k, v in datos.items():
        if isinstance(v, dict) and k not in ("notas",):
            print(f"{k}: {len(v)}")


if __name__ == "__main__":
    main(sys.argv[1])
